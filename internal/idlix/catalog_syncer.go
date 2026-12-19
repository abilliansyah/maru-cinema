package idlix

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/ingest"
)

// ErrSyncAlreadyRunning is returned when a sync is requested while another sync is in progress.
var ErrSyncAlreadyRunning = errors.New("catalog sync already running")

// ErrInvalidImportInput is returned when search or import parameters fail validation.
var ErrInvalidImportInput = errors.New("invalid import input")

var validIDLIXSlugRe = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)

const (
	defaultInitialSyncDelay = 2 * time.Minute
	defaultTriggerTimeout   = 10 * time.Minute
	defaultSyncPages        = 5
)

// SyncOptions configures a catalog sync run.
type SyncOptions struct {
	Target    string `json:"target"`     // "all" | "movies" | "series"
	Mode      string `json:"mode"`       // "incremental" | "backfill"
	StartPage int    `json:"start_page"` // 1-based starting page
	Pages     int    `json:"pages"`      // number of pages to scan
}

// SyncResult summarizes the outcome of a single sync run.
type SyncResult struct {
	MoviesAdded   int    `json:"movies_added"`
	MoviesUpdated int    `json:"movies_updated"`
	SeriesAdded   int    `json:"series_added"`
	SeriesUpdated int    `json:"series_updated"`
	PagesScanned  int    `json:"pages_scanned"`
	Error         string `json:"error,omitempty"`
}

// CatalogCounts reports live counts of films and series in MySQL.
type CatalogCounts struct {
	Films  int `json:"films"`
	Series int `json:"series"`
}

// SyncStatus is a thread-safe snapshot of the syncer state and catalog counts.
type SyncStatus struct {
	Running        bool          `json:"running"`
	Mode           string        `json:"mode,omitempty"`
	Target         string        `json:"target,omitempty"`
	StartedAt      *time.Time    `json:"started_at,omitempty"`
	FinishedAt     *time.Time    `json:"finished_at,omitempty"`
	NextAutoSyncAt *time.Time    `json:"next_auto_sync_at,omitempty"`
	LastResult     *SyncResult   `json:"last_result,omitempty"`
	CatalogCounts  CatalogCounts `json:"catalog_counts"`
}

// IDLIXSearchResult represents a single item returned from live IDLIX search.
type IDLIXSearchResult struct {
	MediaType   string  `json:"media_type"`
	Slug        string  `json:"slug"`
	Title       string  `json:"title"`
	ReleaseYear int     `json:"release_year"`
	PosterURL   string  `json:"poster_url"`
	Rating      float64 `json:"rating"`
	Overview    string  `json:"overview"`
	AlreadyInDB bool    `json:"already_in_db"`
}

// ImportResult summarizes a single on-demand movie or series import.
type ImportResult struct {
	MediaType string `json:"media_type"`
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	PosterURL string `json:"poster_url"`
}

// CatalogSyncer synchronizes movies and TV series from the active IDLIX mirror into MySQL.
type CatalogSyncer struct {
	db       *sql.DB
	mirrors  *MirrorManager
	interval time.Duration

	mu             sync.Mutex
	client          *http.Client
	resolver        *Resolver
	allowAutoSolver bool
	initialDelay   time.Duration
	baseCtx        context.Context
	done           chan struct{}
	running        bool
	mode           string
	target         string
	startedAt      *time.Time
	finishedAt     *time.Time
	nextAutoSyncAt *time.Time
	lastResult     *SyncResult

	genreCache sync.Map
}

// NewCatalogSyncer creates a CatalogSyncer backed by MySQL and MirrorManager.
func NewCatalogSyncer(db *sql.DB, mirrors *MirrorManager, interval time.Duration) *CatalogSyncer {
	closedDone := make(chan struct{})
	close(closedDone)
	return &CatalogSyncer{
		db:           db,
		mirrors:      mirrors,
		interval:     interval,
		client:       ingest.NewBrowserClient(),
		initialDelay: defaultInitialSyncDelay,
		done:         closedDone,
	}
}

// SetAllowAutoSolver enables or disables automatic session-solver refresh on HTTP 403 in CatalogSyncer.
func (s *CatalogSyncer) SetAllowAutoSolver(allow bool) {
	s.mu.Lock()
	s.allowAutoSolver = allow
	s.mu.Unlock()
}

func (s *CatalogSyncer) canAutoSolve() bool {
	s.mu.Lock()
	allow := s.allowAutoSolver
	s.mu.Unlock()
	return allow
}

// SetHTTPClient overrides the HTTP client used for upstream IDLIX API calls (useful for tests).
func (s *CatalogSyncer) SetHTTPClient(client *http.Client) {
	if client == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.client = client
}

// SetResolver attaches an IDLIX Resolver so catalog requests reuse session cookies,
// matching User-Agent, and automatic session-solver refresh on HTTP 403.
func (s *CatalogSyncer) SetResolver(r *Resolver) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resolver = r
}

func (s *CatalogSyncer) getResolver() *Resolver {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.resolver
}

// SetInitialDelay overrides the initial wait before the first auto-sync run (useful for tests).
func (s *CatalogSyncer) SetInitialDelay(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.initialDelay = d
}

// Done returns a channel that is closed when the background Start loop exits.
func (s *CatalogSyncer) Done() <-chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.done
}

// Start launches the periodic background incremental sync loop.
// If interval <= 0, Start returns immediately without launching a goroutine.
func (s *CatalogSyncer) Start(ctx context.Context) {
	if s.interval <= 0 {
		return
	}

	s.mu.Lock()
	s.baseCtx = ctx
	delay := s.initialDelay
	if delay < 0 {
		delay = 0
	}
	done := make(chan struct{})
	s.done = done
	next := time.Now().Add(delay)
	s.nextAutoSyncAt = &next
	s.mu.Unlock()

	autoOpts := SyncOptions{
		Target:    "all",
		Mode:      "incremental",
		StartPage: 1,
		Pages:     defaultSyncPages,
	}

	go func() {
		defer close(done)

		initialTimer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			initialTimer.Stop()
			s.clearNextAutoSync()
			return
		case <-initialTimer.C:
		}

		s.RunSync(ctx, autoOpts)
		if ctx.Err() != nil {
			s.clearNextAutoSync()
			return
		}
		s.setNextAutoSync(time.Now().Add(s.interval))

		ticker := time.NewTicker(s.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				s.clearNextAutoSync()
				return
			case <-ticker.C:
				s.RunSync(ctx, autoOpts)
				if ctx.Err() != nil {
					s.clearNextAutoSync()
					return
				}
				s.setNextAutoSync(time.Now().Add(s.interval))
			}
		}
	}()
}

// TriggerSync validates opts, acquires the concurrency lock, and starts an asynchronous sync job.
// It uses a detached lifecycle context bounded by a 10-minute timeout so HTTP request cancellation
// does not abort the background sync.
func (s *CatalogSyncer) TriggerSync(_ context.Context, opts SyncOptions) error {
	normalized, err := normalizeSyncOptions(opts)
	if err != nil {
		return err
	}

	if err := s.tryAcquireRun(normalized); err != nil {
		return err
	}

	s.mu.Lock()
	parentCtx := s.baseCtx
	s.mu.Unlock()
	if parentCtx == nil {
		parentCtx = context.Background()
	}

	runCtx, cancel := context.WithTimeout(parentCtx, defaultTriggerTimeout)
	go func() {
		defer cancel()
		s.executeSync(runCtx, normalized)
	}()

	return nil
}

// RunSync executes a catalog sync synchronously, acquiring the concurrency lock.
func (s *CatalogSyncer) RunSync(ctx context.Context, opts SyncOptions) SyncResult {
	normalized, err := normalizeSyncOptions(opts)
	if err != nil {
		return SyncResult{Error: err.Error()}
	}

	if err := s.tryAcquireRun(normalized); err != nil {
		return SyncResult{Error: err.Error()}
	}

	return s.executeSync(ctx, normalized)
}

// GetStatus returns a thread-safe snapshot of the current sync status and live catalog counts.
func (s *CatalogSyncer) GetStatus(ctx context.Context) SyncStatus {
	s.mu.Lock()
	st := SyncStatus{
		Running: s.running,
		Mode:    s.mode,
		Target:  s.target,
	}
	if s.startedAt != nil {
		t := *s.startedAt
		st.StartedAt = &t
	}
	if s.finishedAt != nil {
		t := *s.finishedAt
		st.FinishedAt = &t
	}
	if s.nextAutoSyncAt != nil {
		t := *s.nextAutoSyncAt
		st.NextAutoSyncAt = &t
	}
	if s.lastResult != nil {
		resCopy := *s.lastResult
		st.LastResult = &resCopy
	}
	s.mu.Unlock()

	if s.db != nil {
		var filmCount, seriesCount int
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM films WHERE licensed = 1").Scan(&filmCount); err == nil {
			st.CatalogCounts.Films = filmCount
		}
		if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM series").Scan(&seriesCount); err == nil {
			st.CatalogCounts.Series = seriesCount
		}
	}

	return st
}

// ParseIDLIXURL extracts mediaType ("film" or "series") and slug from an HTTP(S) IDLIX URL.
func ParseIDLIXURL(raw string) (mediaType, slug string, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", false
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return "", "", false
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", false
	}
	if !strings.HasPrefix(u.Path, "/") {
		return "", "", false
	}

	cleanPath := strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/")
	parts := strings.Split(cleanPath, "/")
	if len(parts) != 2 {
		return "", "", false
	}

	switch parts[0] {
	case "movie":
		mediaType = "film"
	case "series":
		mediaType = "series"
	default:
		return "", "", false
	}

	slug = parts[1]
	if !validIDLIXSlugRe.MatchString(slug) {
		return "", "", false
	}
	return mediaType, slug, true
}

type flexFloat64 float64

func (f *flexFloat64) UnmarshalJSON(data []byte) error {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		*f = 0
		return nil
	}
	if len(trimmed) >= 2 && trimmed[0] == '"' && trimmed[len(trimmed)-1] == '"' {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		*f = flexFloat64(parseFloatRating(s))
		return nil
	}
	var v float64
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*f = flexFloat64(v)
	return nil
}

type syncSearchItem struct {
	ContentType  string      `json:"contentType"`
	Title        string      `json:"title"`
	Slug         string      `json:"slug"`
	Overview     string      `json:"overview"`
	PosterPath   string      `json:"posterPath"`
	ReleaseDate  string      `json:"releaseDate"`
	FirstAirDate string      `json:"firstAirDate"`
	VoteAverage  flexFloat64 `json:"voteAverage"`
}

type syncSearchResponse struct {
	Results []syncSearchItem `json:"results"`
}

// SearchIDLIX queries the active IDLIX mirror search API and flags items already present in MySQL.
func (s *CatalogSyncer) SearchIDLIX(ctx context.Context, query string) ([]IDLIXSearchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, ErrInvalidImportInput
	}

	baseURL := s.activeMirror()
	if baseURL == "" {
		return nil, errors.New("no active IDLIX mirror configured")
	}

	searchURL := fmt.Sprintf("%s/api/search?q=%s", baseURL, url.QueryEscape(q))
	var resp syncSearchResponse
	if err := s.getJSON(ctx, baseURL, searchURL, &resp); err != nil {
		return nil, fmt.Errorf("searching IDLIX for %q: %w", q, err)
	}

	results := make([]IDLIXSearchResult, 0, len(resp.Results))
	var filmSlugs []string
	var seriesSlugs []string
	seenFilm := make(map[string]bool)
	seenSeries := make(map[string]bool)

	for _, item := range resp.Results {
		slug := strings.TrimSpace(item.Slug)
		if slug == "" {
			continue
		}

		var mediaType string
		switch strings.ToLower(strings.TrimSpace(item.ContentType)) {
		case "movie":
			mediaType = "film"
		case "tv_series", "series":
			mediaType = "series"
		default:
			continue
		}

		dateStr := item.ReleaseDate
		if dateStr == "" {
			dateStr = item.FirstAirDate
		}

		results = append(results, IDLIXSearchResult{
			MediaType:   mediaType,
			Slug:        slug,
			Title:       strings.TrimSpace(item.Title),
			ReleaseYear: ingest.ParseYear(dateStr),
			PosterURL:   ingest.FormatImagePath(item.PosterPath),
			Rating:      float64(item.VoteAverage),
			Overview:    strings.TrimSpace(item.Overview),
		})

		if mediaType == "film" {
			if !seenFilm[slug] {
				seenFilm[slug] = true
				filmSlugs = append(filmSlugs, slug)
			}
		} else {
			if !seenSeries[slug] {
				seenSeries[slug] = true
				seriesSlugs = append(seriesSlugs, slug)
			}
		}
	}

	var existingFilms map[string]bool
	if len(filmSlugs) > 0 {
		var err error
		existingFilms, err = s.fetchExistingSlugs(ctx, "films", filmSlugs)
		if err != nil {
			return nil, fmt.Errorf("checking existing film slugs: %w", err)
		}
	}

	var existingSeries map[string]bool
	if len(seriesSlugs) > 0 {
		var err error
		existingSeries, err = s.fetchExistingSlugs(ctx, "series", seriesSlugs)
		if err != nil {
			return nil, fmt.Errorf("checking existing series slugs: %w", err)
		}
	}

	for i := range results {
		if results[i].MediaType == "film" {
			results[i].AlreadyInDB = existingFilms[results[i].Slug]
		} else {
			results[i].AlreadyInDB = existingSeries[results[i].Slug]
		}
	}

	return results, nil
}

// ImportItem fetches full metadata for a single movie or series (by IDLIX URL or explicit mediaType+slug)
// from the active mirror and upserts it into MySQL.
func (s *CatalogSyncer) ImportItem(ctx context.Context, mediaType, slugOrURL string) (ImportResult, error) {
	input := strings.TrimSpace(slugOrURL)
	if input == "" {
		return ImportResult{}, ErrInvalidImportInput
	}

	var resolvedType, slug string
	lowerInput := strings.ToLower(input)
	if strings.HasPrefix(lowerInput, "http://") || strings.HasPrefix(lowerInput, "https://") {
		var ok bool
		resolvedType, slug, ok = ParseIDLIXURL(input)
		if !ok {
			return ImportResult{}, ErrInvalidImportInput
		}
	} else {
		resolvedType = strings.ToLower(strings.TrimSpace(mediaType))
		if resolvedType != "film" && resolvedType != "series" {
			return ImportResult{}, ErrInvalidImportInput
		}
		if !validIDLIXSlugRe.MatchString(input) {
			return ImportResult{}, ErrInvalidImportInput
		}
		slug = input
	}

	baseURL := s.activeMirror()
	if baseURL == "" {
		return ImportResult{}, errors.New("no active IDLIX mirror configured")
	}

	switch resolvedType {
	case "film":
		return s.importMovie(ctx, baseURL, slug)
	case "series":
		return s.importSeries(ctx, baseURL, slug)
	default:
		return ImportResult{}, ErrInvalidImportInput
	}
}

func (s *CatalogSyncer) importMovie(ctx context.Context, baseURL, slug string) (ImportResult, error) {
	detailURL := fmt.Sprintf("%s/api/movies/%s", baseURL, slug)
	var detail syncMovieDetail
	if err := s.getJSON(ctx, baseURL, detailURL, &detail); err != nil {
		return ImportResult{}, fmt.Errorf("fetching movie %q: %w", slug, err)
	}
	if strings.TrimSpace(detail.Title) == "" {
		return ImportResult{}, fmt.Errorf("movie %q returned empty title", slug)
	}

	film, genres := buildFilmFromDetail(baseURL, slug, detail, nil)
	if err := s.upsertFilm(ctx, film, genres); err != nil {
		return ImportResult{}, err
	}

	return ImportResult{
		MediaType: "film",
		Slug:      film.Slug,
		Title:     film.Title,
		PosterURL: film.PosterURL,
	}, nil
}

func (s *CatalogSyncer) importSeries(ctx context.Context, baseURL, slug string) (ImportResult, error) {
	detailURL := fmt.Sprintf("%s/api/series/%s", baseURL, slug)
	var detail syncSeriesDetail
	if err := s.getJSON(ctx, baseURL, detailURL, &detail); err != nil {
		return ImportResult{}, fmt.Errorf("fetching series %q: %w", slug, err)
	}
	if strings.TrimSpace(detail.Title) == "" {
		return ImportResult{}, fmt.Errorf("series %q returned empty title", slug)
	}

	ser, seasons, genres := s.buildSeriesFromDetail(ctx, baseURL, slug, detail, nil)
	seriesID, err := s.upsertSeries(ctx, ser, genres)
	if err != nil {
		return ImportResult{}, err
	}

	for _, sn := range seasons {
		snID, err := s.upsertSeason(ctx, seriesID, sn)
		if err == nil && snID > 0 {
			for _, ep := range sn.Episodes {
				_ = s.upsertEpisode(ctx, seriesID, snID, ep)
			}
		}
	}

	return ImportResult{
		MediaType: "series",
		Slug:      ser.Slug,
		Title:     ser.Title,
		PosterURL: ser.PosterPath,
	}, nil
}

func normalizeSyncOptions(opts SyncOptions) (SyncOptions, error) {
	opts.Target = strings.ToLower(strings.TrimSpace(opts.Target))
	if opts.Target == "" {
		opts.Target = "all"
	}
	switch opts.Target {
	case "all", "movies", "series":
	default:
		return SyncOptions{}, fmt.Errorf("invalid sync target %q: must be all, movies, or series", opts.Target)
	}

	opts.Mode = strings.ToLower(strings.TrimSpace(opts.Mode))
	if opts.Mode == "" {
		opts.Mode = "incremental"
	}
	switch opts.Mode {
	case "incremental", "backfill":
	default:
		return SyncOptions{}, fmt.Errorf("invalid sync mode %q: must be incremental or backfill", opts.Mode)
	}

	if opts.StartPage <= 0 {
		opts.StartPage = 1
	}
	if opts.Pages <= 0 {
		opts.Pages = defaultSyncPages
	}
	return opts, nil
}

func (s *CatalogSyncer) tryAcquireRun(opts SyncOptions) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return ErrSyncAlreadyRunning
	}
	now := time.Now()
	s.running = true
	s.mode = opts.Mode
	s.target = opts.Target
	s.startedAt = &now
	s.finishedAt = nil
	return nil
}

func (s *CatalogSyncer) finishRun(res SyncResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	resCopy := res
	s.running = false
	s.finishedAt = &now
	s.lastResult = &resCopy
}

func (s *CatalogSyncer) setNextAutoSync(t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextAutoSyncAt = &t
}

func (s *CatalogSyncer) clearNextAutoSync() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextAutoSyncAt = nil
}

func (s *CatalogSyncer) httpClient() *http.Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.client
}

func (s *CatalogSyncer) activeMirror() string {
	if s.mirrors == nil {
		return ""
	}
	return strings.TrimRight(strings.TrimSpace(s.mirrors.GetActiveMirror()), "/")
}

func (s *CatalogSyncer) executeSync(ctx context.Context, opts SyncOptions) SyncResult {
	var res SyncResult
	defer func() {
		s.finishRun(res)
	}()

	baseURL := s.activeMirror()
	if baseURL == "" {
		res.Error = "no active IDLIX mirror configured"
		return res
	}

	if opts.Target == "all" || opts.Target == "movies" {
		if err := s.syncMovies(ctx, baseURL, opts, &res); err != nil && res.Error == "" {
			res.Error = err.Error()
		}
	}

	if ctx.Err() == nil && (opts.Target == "all" || opts.Target == "series") {
		if err := s.syncSeries(ctx, baseURL, opts, &res); err != nil && res.Error == "" {
			res.Error = err.Error()
		}
	}

	return res
}

type syncMovieBrowseItem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Overview    string `json:"overview"`
	PosterPath  string `json:"posterPath"`
	ReleaseDate string `json:"releaseDate"`
	Runtime     int    `json:"runtime"`
}

type syncMovieBrowseResponse struct {
	Data       []syncMovieBrowseItem `json:"data"`
	Pagination struct {
		TotalPages int `json:"totalPages"`
	} `json:"pagination"`
}

type syncMovieDetail struct {
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Overview    string `json:"overview"`
	PosterPath  string `json:"posterPath"`
	ReleaseDate string `json:"releaseDate"`
	Runtime     int    `json:"runtime"`
	TrailerURL  string `json:"trailerUrl"`
	Genres      []struct {
		Name string `json:"name"`
	} `json:"genres"`
}

func (s *CatalogSyncer) syncMovies(ctx context.Context, baseURL string, opts SyncOptions, res *SyncResult) error {
	for page := opts.StartPage; page < opts.StartPage+opts.Pages; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		browseURL := fmt.Sprintf("%s/api/movies?page=%d", baseURL, page)
		var browseResp syncMovieBrowseResponse
		if err := s.getJSON(ctx, baseURL, browseURL, &browseResp); err != nil {
			return fmt.Errorf("fetching movies page %d: %w", page, err)
		}

		if len(browseResp.Data) == 0 {
			break
		}

		slugs := make([]string, 0, len(browseResp.Data))
		for _, item := range browseResp.Data {
			if sl := strings.TrimSpace(item.Slug); sl != "" {
				slugs = append(slugs, sl)
			}
		}

		existing, err := s.fetchExistingSlugs(ctx, "films", slugs)
		if err != nil {
			return fmt.Errorf("checking existing film slugs: %w", err)
		}

		newCount := 0
		for _, sl := range slugs {
			if !existing[sl] {
				newCount++
			}
		}

		res.PagesScanned++

		if opts.Mode == "incremental" && newCount == 0 {
			break
		}

		for _, item := range browseResp.Data {
			if err := ctx.Err(); err != nil {
				return err
			}
			slug := strings.TrimSpace(item.Slug)
			if slug == "" {
				continue
			}
			isExisting := existing[slug]
			if opts.Mode == "incremental" && isExisting {
				continue
			}

			film, genres := s.fetchMovieDetailWithFallback(ctx, baseURL, item)
			if film.Title == "" {
				continue
			}

			if err := s.upsertFilm(ctx, film, genres); err != nil {
				log.Printf("[CatalogSyncer] Failed to upsert film %q: %v", slug, err)
				continue
			}

			if isExisting {
				res.MoviesUpdated++
			} else {
				res.MoviesAdded++
			}
		}

		if browseResp.Pagination.TotalPages > 0 && page >= browseResp.Pagination.TotalPages {
			break
		}
	}

	return nil
}

func (s *CatalogSyncer) fetchMovieDetailWithFallback(ctx context.Context, baseURL string, item syncMovieBrowseItem) (domain.Film, []string) {
	slug := strings.TrimSpace(item.Slug)
	detailURL := fmt.Sprintf("%s/api/movies/%s", baseURL, slug)

	var detail syncMovieDetail
	if err := s.getJSON(ctx, baseURL, detailURL, &detail); err == nil && strings.TrimSpace(detail.Title) != "" {
		return buildFilmFromDetail(baseURL, slug, detail, &item)
	}

	runtime := item.Runtime
	if runtime <= 0 {
		runtime = 120
	}

	return domain.Film{
		Title:       strings.TrimSpace(item.Title),
		Slug:        slug,
		Synopsis:    strings.TrimSpace(item.Overview),
		PosterURL:   ingest.FormatImagePath(item.PosterPath),
		StreamURL:   fmt.Sprintf("%s/movie/%s", baseURL, slug),
		ReleaseYear: ingest.ParseYear(item.ReleaseDate),
		RuntimeMin:  runtime,
		Licensed:    true,
		PublishedAt: time.Now(),
	}, nil
}

func buildFilmFromDetail(baseURL, slug string, detail syncMovieDetail, fallback *syncMovieBrowseItem) (domain.Film, []string) {
	poster := ingest.FormatImagePath(detail.PosterPath)
	if poster == "" && fallback != nil {
		poster = ingest.FormatImagePath(fallback.PosterPath)
	}
	releaseDate := detail.ReleaseDate
	if releaseDate == "" && fallback != nil {
		releaseDate = fallback.ReleaseDate
	}
	runtime := detail.Runtime
	if runtime <= 0 && fallback != nil {
		runtime = fallback.Runtime
	}
	if runtime <= 0 {
		runtime = 120
	}

	var genres []string
	for _, g := range detail.Genres {
		if name := strings.TrimSpace(g.Name); name != "" {
			genres = append(genres, name)
		}
	}

	return domain.Film{
		Title:       strings.TrimSpace(detail.Title),
		Slug:        slug,
		Synopsis:    strings.TrimSpace(detail.Overview),
		PosterURL:   poster,
		TrailerURL:  normalizeYouTubeEmbed(detail.TrailerURL),
		StreamURL:   fmt.Sprintf("%s/movie/%s", baseURL, slug),
		ReleaseYear: ingest.ParseYear(releaseDate),
		RuntimeMin:  runtime,
		Licensed:    true,
		PublishedAt: time.Now(),
	}, genres
}

type syncSeriesBrowseItem struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Slug             string `json:"slug"`
	PosterPath       string `json:"posterPath"`
	BackdropPath     string `json:"backdropPath"`
	FirstAirDate     string `json:"firstAirDate"`
	NumberOfSeasons  int    `json:"numberOfSeasons"`
	NumberOfEpisodes int    `json:"numberOfEpisodes"`
	VoteAverage      string `json:"voteAverage"`
	Genres           []struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	} `json:"genres"`
}

type syncSeriesBrowseResponse struct {
	Data       []syncSeriesBrowseItem `json:"data"`
	Pagination struct {
		TotalPages int `json:"totalPages"`
	} `json:"pagination"`
}

type syncSeriesDetail struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	OriginalTitle    string `json:"originalTitle"`
	Slug             string `json:"slug"`
	Overview         string `json:"overview"`
	PosterPath       string `json:"posterPath"`
	BackdropPath     string `json:"backdropPath"`
	FirstAirDate     string `json:"firstAirDate"`
	NumberOfSeasons  int    `json:"numberOfSeasons"`
	NumberOfEpisodes int    `json:"numberOfEpisodes"`
	VoteAverage      string `json:"voteAverage"`
	TrailerURL       string `json:"trailerUrl"`
	Genres           []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Seasons []struct {
		ID           string `json:"id"`
		SeasonNumber int    `json:"seasonNumber"`
		Name         string `json:"name"`
		Overview     string `json:"overview"`
		PosterPath   string `json:"posterPath"`
		AirDate      string `json:"airDate"`
		EpisodeCount int    `json:"episodeCount"`
	} `json:"seasons"`
}

type syncSeasonDetail struct {
	Season struct {
		Episodes []struct {
			ID            string `json:"id"`
			EpisodeNumber int    `json:"episodeNumber"`
			Name          string `json:"name"`
			Overview      string `json:"overview"`
			StillPath     string `json:"stillPath"`
			AirDate       string `json:"airDate"`
			Runtime       int    `json:"runtime"`
		} `json:"episodes"`
	} `json:"season"`
}

func (s *CatalogSyncer) syncSeries(ctx context.Context, baseURL string, opts SyncOptions, res *SyncResult) error {
	for page := opts.StartPage; page < opts.StartPage+opts.Pages; page++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		browseURL := fmt.Sprintf("%s/api/series?page=%d", baseURL, page)
		var browseResp syncSeriesBrowseResponse
		if err := s.getJSON(ctx, baseURL, browseURL, &browseResp); err != nil {
			return fmt.Errorf("fetching series page %d: %w", page, err)
		}

		if len(browseResp.Data) == 0 {
			break
		}

		slugs := make([]string, 0, len(browseResp.Data))
		for _, item := range browseResp.Data {
			if sl := strings.TrimSpace(item.Slug); sl != "" {
				slugs = append(slugs, sl)
			}
		}

		existing, err := s.fetchExistingSlugs(ctx, "series", slugs)
		if err != nil {
			return fmt.Errorf("checking existing series slugs: %w", err)
		}

		newCount := 0
		for _, sl := range slugs {
			if !existing[sl] {
				newCount++
			}
		}

		res.PagesScanned++

		if opts.Mode == "incremental" && newCount == 0 {
			break
		}

		for _, item := range browseResp.Data {
			if err := ctx.Err(); err != nil {
				return err
			}
			slug := strings.TrimSpace(item.Slug)
			if slug == "" {
				continue
			}
			isExisting := existing[slug]
			if opts.Mode == "incremental" && isExisting {
				continue
			}

			ser, seasons, genres := s.fetchSeriesDetailWithFallback(ctx, baseURL, item)
			if ser.Title == "" {
				continue
			}

			seriesID, err := s.upsertSeries(ctx, ser, genres)
			if err != nil {
				log.Printf("[CatalogSyncer] Failed to upsert series %q: %v", slug, err)
				continue
			}

			for _, sn := range seasons {
				snID, err := s.upsertSeason(ctx, seriesID, sn)
				if err == nil && snID > 0 {
					for _, ep := range sn.Episodes {
						_ = s.upsertEpisode(ctx, seriesID, snID, ep)
					}
				}
			}

			if isExisting {
				res.SeriesUpdated++
			} else {
				res.SeriesAdded++
			}
		}

		if browseResp.Pagination.TotalPages > 0 && page >= browseResp.Pagination.TotalPages {
			break
		}
	}

	return nil
}

func (s *CatalogSyncer) fetchSeriesDetailWithFallback(ctx context.Context, baseURL string, item syncSeriesBrowseItem) (domain.Series, []domain.Season, []string) {
	slug := strings.TrimSpace(item.Slug)
	detailURL := fmt.Sprintf("%s/api/series/%s", baseURL, slug)

	var detail syncSeriesDetail
	if err := s.getJSON(ctx, baseURL, detailURL, &detail); err == nil && strings.TrimSpace(detail.Title) != "" {
		return s.buildSeriesFromDetail(ctx, baseURL, slug, detail, &item)
	}

	var genreNames []string
	for _, g := range item.Genres {
		if name := strings.TrimSpace(g.Name); name != "" {
			genreNames = append(genreNames, name)
		}
	}

	ser := domain.Series{
		IDLIXID:          item.ID,
		Slug:             slug,
		Title:            strings.TrimSpace(item.Title),
		PosterPath:       ingest.FormatImagePath(item.PosterPath),
		BackdropPath:     ingest.FormatImagePath(item.BackdropPath),
		FirstAirDate:     item.FirstAirDate,
		FirstAirYear:     ingest.ParseYear(item.FirstAirDate),
		NumberOfSeasons:  item.NumberOfSeasons,
		NumberOfEpisodes: item.NumberOfEpisodes,
		VoteAverage:      parseFloatRating(item.VoteAverage),
		StreamURL:        fmt.Sprintf("%s/series/%s", baseURL, slug),
		Licensed:         true,
		PublishedAt:      time.Now(),
	}

	return ser, nil, genreNames
}

func (s *CatalogSyncer) buildSeriesFromDetail(ctx context.Context, baseURL, slug string, detail syncSeriesDetail, fallback *syncSeriesBrowseItem) (domain.Series, []domain.Season, []string) {
	firstAirDate := detail.FirstAirDate
	if firstAirDate == "" && fallback != nil {
		firstAirDate = fallback.FirstAirDate
	}
	poster := ingest.FormatImagePath(detail.PosterPath)
	if poster == "" && fallback != nil {
		poster = ingest.FormatImagePath(fallback.PosterPath)
	}
	backdrop := ingest.FormatImagePath(detail.BackdropPath)
	if backdrop == "" && fallback != nil {
		backdrop = ingest.FormatImagePath(fallback.BackdropPath)
	}
	voteAvg := detail.VoteAverage
	if voteAvg == "" && fallback != nil {
		voteAvg = fallback.VoteAverage
	}
	numSeasons := detail.NumberOfSeasons
	if numSeasons <= 0 && fallback != nil {
		numSeasons = fallback.NumberOfSeasons
	}
	numEpisodes := detail.NumberOfEpisodes
	if numEpisodes <= 0 && fallback != nil {
		numEpisodes = fallback.NumberOfEpisodes
	}
	idlixID := detail.ID
	if idlixID == "" && fallback != nil {
		idlixID = fallback.ID
	}

	ser := domain.Series{
		IDLIXID:          idlixID,
		Slug:             slug,
		Title:            strings.TrimSpace(detail.Title),
		OriginalTitle:    strings.TrimSpace(detail.OriginalTitle),
		Overview:         strings.TrimSpace(detail.Overview),
		PosterPath:       poster,
		BackdropPath:     backdrop,
		FirstAirDate:     firstAirDate,
		FirstAirYear:     ingest.ParseYear(firstAirDate),
		NumberOfSeasons:  numSeasons,
		NumberOfEpisodes: numEpisodes,
		VoteAverage:      parseFloatRating(voteAvg),
		TrailerURL:       normalizeYouTubeEmbed(detail.TrailerURL),
		StreamURL:        fmt.Sprintf("%s/series/%s", baseURL, slug),
		Licensed:         true,
		PublishedAt:      time.Now(),
	}

	var genreNames []string
	for _, g := range detail.Genres {
		if name := strings.TrimSpace(g.Name); name != "" {
			genreNames = append(genreNames, name)
		}
	}
	if len(genreNames) == 0 && fallback != nil {
		for _, g := range fallback.Genres {
			if name := strings.TrimSpace(g.Name); name != "" {
				genreNames = append(genreNames, name)
			}
		}
	}

	seasons := make([]domain.Season, 0, len(detail.Seasons))
	for _, rawSn := range detail.Seasons {
		sn := domain.Season{
			IDLIXSeasonID: rawSn.ID,
			SeasonNumber:  rawSn.SeasonNumber,
			Name:          rawSn.Name,
			Overview:      rawSn.Overview,
			PosterPath:    ingest.FormatImagePath(rawSn.PosterPath),
			AirDate:       rawSn.AirDate,
			EpisodeCount:  rawSn.EpisodeCount,
		}
		sn.Episodes = s.fetchSeasonEpisodes(ctx, baseURL, slug, rawSn.SeasonNumber)
		seasons = append(seasons, sn)
	}

	return ser, seasons, genreNames
}

func (s *CatalogSyncer) fetchSeasonEpisodes(ctx context.Context, baseURL, seriesSlug string, seasonNum int) []domain.Episode {
	var data syncSeasonDetail
	epURL := fmt.Sprintf("%s/api/series/%s/season/%d", baseURL, seriesSlug, seasonNum)
	if err := s.getJSON(ctx, baseURL, epURL, &data); err != nil {
		// Fallback to pluralized endpoint used by some mirror builds
		altURL := fmt.Sprintf("%s/api/series/%s/seasons/%d", baseURL, seriesSlug, seasonNum)
		if altErr := s.getJSON(ctx, baseURL, altURL, &data); altErr != nil {
			return nil
		}
	}

	episodes := make([]domain.Episode, 0, len(data.Season.Episodes))
	for _, ep := range data.Season.Episodes {
		episodes = append(episodes, domain.Episode{
			IDLIXEpisodeID: ep.ID,
			EpisodeNumber:  ep.EpisodeNumber,
			Name:           ep.Name,
			Overview:       ep.Overview,
			StillPath:      ingest.FormatImagePath(ep.StillPath),
			AirDate:        ep.AirDate,
			RuntimeMin:     ep.Runtime,
			StreamURL:      fmt.Sprintf("%s/series/%s?s=%d&e=%d", baseURL, seriesSlug, seasonNum, ep.EpisodeNumber),
		})
	}
	return episodes
}

func (s *CatalogSyncer) getJSON(ctx context.Context, baseURL, targetURL string, out any) error {
	status, err := s.doGetJSON(ctx, baseURL, targetURL, out)
	if err != nil && status == http.StatusForbidden {
		if resolver := s.getResolver(); resolver != nil && resolver.autoSolverEnabled() && s.canAutoSolve() {
			log.Printf("[CatalogSyncer] HTTP 403 on %s, refreshing session via session-solver...", targetURL)
			if _, rErr := resolver.RefreshCookiesFromSolver(ctx); rErr == nil {
				_, err = s.doGetJSON(ctx, baseURL, targetURL, out)
				return err
			} else {
				log.Printf("[CatalogSyncer] Session-solver refresh failed: %v", rErr)
			}
		} else {
			log.Printf("[CatalogSyncer] HTTP 403 on %s (auto-solver refresh disabled, keeping configured cookies)", targetURL)
		}
	}
	return err
}

func (s *CatalogSyncer) doGetJSON(ctx context.Context, baseURL, targetURL string, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return 0, err
	}
	ingest.SetBrowserHeaders(req)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", baseURL+"/")

	if resolver := s.getResolver(); resolver != nil {
		cookie, ua := resolver.getSessionCredentials()
		if ua != "" {
			req.Header.Set("User-Agent", ua)
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
	}

	resp, err := s.httpClient().Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	return resp.StatusCode, json.NewDecoder(resp.Body).Decode(out)
}

func (s *CatalogSyncer) fetchExistingSlugs(ctx context.Context, table string, slugs []string) (map[string]bool, error) {
	existing := make(map[string]bool)
	if s.db == nil || len(slugs) == 0 {
		return existing, nil
	}

	placeholders := make([]string, len(slugs))
	args := make([]any, len(slugs))
	for i, sl := range slugs {
		placeholders[i] = "?"
		args[i] = sl
	}

	query := fmt.Sprintf("SELECT slug FROM %s WHERE slug IN (%s)", table, strings.Join(placeholders, ","))
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var sl string
		if err := rows.Scan(&sl); err != nil {
			return nil, err
		}
		existing[sl] = true
	}
	return existing, rows.Err()
}

func (s *CatalogSyncer) upsertFilm(ctx context.Context, film domain.Film, genres []string) error {
	if s.db == nil {
		return nil
	}

	const filmQuery = `
		INSERT INTO films (
			slug, title, synopsis, poster_url, trailer_url, stream_url,
			release_year, runtime_min, licensed, published_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			synopsis = VALUES(synopsis),
			poster_url = VALUES(poster_url),
			trailer_url = VALUES(trailer_url),
			stream_url = VALUES(stream_url),
			release_year = VALUES(release_year),
			runtime_min = VALUES(runtime_min),
			licensed = VALUES(licensed),
			published_at = VALUES(published_at)`

	res, err := s.db.ExecContext(ctx, filmQuery,
		film.Slug, film.Title, film.Synopsis, film.PosterURL, film.TrailerURL, film.StreamURL,
		film.ReleaseYear, film.RuntimeMin, film.Licensed, film.PublishedAt,
	)
	if err != nil {
		return fmt.Errorf("upserting film record: %w", err)
	}

	filmID, err := res.LastInsertId()
	if err != nil || filmID == 0 {
		_ = s.db.QueryRowContext(ctx, "SELECT id FROM films WHERE slug = ?", film.Slug).Scan(&filmID)
	}

	if filmID > 0 && len(genres) > 0 {
		s.linkGenres(ctx, "film_genres", "film_id", filmID, genres)
	}
	return nil
}

func (s *CatalogSyncer) upsertSeries(ctx context.Context, ser domain.Series, genres []string) (int64, error) {
	if s.db == nil {
		return 0, nil
	}

	const query = `
		INSERT INTO series (
			idlix_id, slug, title, original_title, overview, poster_path, backdrop_path,
			first_air_date, first_air_year, number_of_seasons, number_of_episodes,
			vote_average, trailer_url, stream_url, licensed, published_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			idlix_id = COALESCE(VALUES(idlix_id), idlix_id),
			title = VALUES(title),
			original_title = VALUES(original_title),
			overview = CASE WHEN VALUES(overview) != '' THEN VALUES(overview) ELSE overview END,
			poster_path = CASE WHEN VALUES(poster_path) != '' THEN VALUES(poster_path) ELSE poster_path END,
			backdrop_path = CASE WHEN VALUES(backdrop_path) != '' THEN VALUES(backdrop_path) ELSE backdrop_path END,
			first_air_date = VALUES(first_air_date),
			first_air_year = VALUES(first_air_year),
			number_of_seasons = GREATEST(number_of_seasons, VALUES(number_of_seasons)),
			number_of_episodes = GREATEST(number_of_episodes, VALUES(number_of_episodes)),
			vote_average = VALUES(vote_average),
			trailer_url = CASE WHEN VALUES(trailer_url) != '' THEN VALUES(trailer_url) ELSE trailer_url END,
			stream_url = VALUES(stream_url),
			licensed = 1,
			updated_at = NOW()`

	res, err := s.db.ExecContext(ctx, query,
		ser.IDLIXID, ser.Slug, ser.Title, ser.OriginalTitle, ser.Overview,
		ser.PosterPath, ser.BackdropPath, ser.FirstAirDate, ser.FirstAirYear,
		ser.NumberOfSeasons, ser.NumberOfEpisodes, ser.VoteAverage,
		ser.TrailerURL, ser.StreamURL, 1, ser.PublishedAt,
	)
	if err != nil {
		return 0, fmt.Errorf("upserting series record: %w", err)
	}

	seriesID, err := res.LastInsertId()
	if err != nil || seriesID == 0 {
		_ = s.db.QueryRowContext(ctx, "SELECT id FROM series WHERE slug = ?", ser.Slug).Scan(&seriesID)
	}

	if seriesID > 0 && len(genres) > 0 {
		s.linkGenres(ctx, "series_genres", "series_id", seriesID, genres)
	}

	return seriesID, nil
}

func (s *CatalogSyncer) upsertSeason(ctx context.Context, seriesID int64, sn domain.Season) (int64, error) {
	const query = `
		INSERT INTO series_seasons (
			series_id, idlix_season_id, season_number, name, overview, poster_path, air_date, episode_count
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			idlix_season_id = COALESCE(VALUES(idlix_season_id), idlix_season_id),
			name = VALUES(name),
			overview = CASE WHEN VALUES(overview) != '' THEN VALUES(overview) ELSE overview END,
			poster_path = CASE WHEN VALUES(poster_path) != '' THEN VALUES(poster_path) ELSE poster_path END,
			air_date = VALUES(air_date),
			episode_count = GREATEST(episode_count, VALUES(episode_count))`

	res, err := s.db.ExecContext(ctx, query,
		seriesID, sn.IDLIXSeasonID, sn.SeasonNumber, sn.Name, sn.Overview, sn.PosterPath, sn.AirDate, sn.EpisodeCount,
	)
	if err != nil {
		return 0, err
	}

	snID, err := res.LastInsertId()
	if err != nil || snID == 0 {
		_ = s.db.QueryRowContext(ctx, "SELECT id FROM series_seasons WHERE series_id = ? AND season_number = ?", seriesID, sn.SeasonNumber).Scan(&snID)
	}
	return snID, nil
}

func (s *CatalogSyncer) upsertEpisode(ctx context.Context, seriesID, seasonID int64, ep domain.Episode) error {
	const query = `
		INSERT INTO series_episodes (
			series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			idlix_episode_id = COALESCE(VALUES(idlix_episode_id), idlix_episode_id),
			name = VALUES(name),
			overview = CASE WHEN VALUES(overview) != '' THEN VALUES(overview) ELSE overview END,
			still_path = CASE WHEN VALUES(still_path) != '' THEN VALUES(still_path) ELSE still_path END,
			air_date = VALUES(air_date),
			runtime_min = VALUES(runtime_min),
			stream_url = VALUES(stream_url)`

	_, err := s.db.ExecContext(ctx, query,
		seriesID, seasonID, ep.IDLIXEpisodeID, ep.EpisodeNumber, ep.Name, ep.Overview, ep.StillPath, ep.AirDate, ep.RuntimeMin, ep.StreamURL,
	)
	return err
}

func (s *CatalogSyncer) linkGenres(ctx context.Context, joinTable, ownerCol string, ownerID int64, genres []string) {
	insertJoin := fmt.Sprintf("INSERT IGNORE INTO %s (%s, genre_id) VALUES (?, ?)", joinTable, ownerCol)
	for _, name := range genres {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		genreSlug := ingest.Slugify(name)
		if genreSlug == "" {
			continue
		}

		var genreID int64
		if cachedID, ok := s.genreCache.Load(genreSlug); ok {
			genreID = cachedID.(int64)
		} else {
			err := s.db.QueryRowContext(ctx, "SELECT id FROM genres WHERE slug = ?", genreSlug).Scan(&genreID)
			if err == sql.ErrNoRows {
				insertRes, err := s.db.ExecContext(ctx, "INSERT INTO genres (slug, name) VALUES (?, ?)", genreSlug, name)
				if err == nil {
					genreID, _ = insertRes.LastInsertId()
				}
			}
			if genreID > 0 {
				s.genreCache.Store(genreSlug, genreID)
			}
		}

		if genreID > 0 {
			_, _ = s.db.ExecContext(ctx, insertJoin, ownerID, genreID)
		}
	}
}

func parseFloatRating(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}

func normalizeYouTubeEmbed(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	if strings.Contains(u, "youtube.com/embed/") {
		return u
	}
	if strings.Contains(u, "youtube.com/watch") {
		if parts := strings.Split(u, "v="); len(parts) > 1 {
			videoID := parts[1]
			if idx := strings.IndexAny(videoID, "&?#"); idx != -1 {
				videoID = videoID[:idx]
			}
			return "https://www.youtube.com/embed/" + videoID
		}
	}
	if strings.Contains(u, "youtu.be/") {
		if parts := strings.Split(u, "youtu.be/"); len(parts) > 1 {
			videoID := parts[1]
			if idx := strings.IndexAny(videoID, "&?#"); idx != -1 {
				videoID = videoID[:idx]
			}
			return "https://www.youtube.com/embed/" + videoID
		}
	}
	return u
}

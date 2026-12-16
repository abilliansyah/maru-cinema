package archive

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/idlix"
	"github.com/abilliansyah/film-api/internal/ingest"
)

const (
	defaultInitialSyncDelay = 2 * time.Minute
	defaultTriggerTimeout   = 10 * time.Minute
	defaultSyncPages        = 5
	defaultPageSize         = 24
	maxGenresPerFilm        = 4
	maxSynopsisChars        = 4000
	maxSlugChars            = 120
)

var (
	htmlTagRe    = regexp.MustCompile(`<[^>]+>`)
	whitespaceRe = regexp.MustCompile(`\s+`)
	yearRe       = regexp.MustCompile(`\b(18[89]\d|19\d\d|20\d\d)\b`)
)

type advancedSearchResponse struct {
	Response struct {
		NumFound int                 `json:"numFound"`
		Start    int                 `json:"start"`
		Docs     []advancedSearchDoc `json:"docs"`
	} `json:"response"`
}

type advancedSearchDoc struct {
	Identifier  string `json:"identifier"`
	Title       any    `json:"title"`
	Year        any    `json:"year"`
	Description any    `json:"description"`
	Subject     any    `json:"subject"`
	Runtime     any    `json:"runtime"`
}

// CatalogSyncer synchronizes public-domain feature films from Internet Archive into MySQL
// and provides live search and on-demand import compatible with handler.SyncManager.
type CatalogSyncer struct {
	db       *sql.DB
	interval time.Duration

	mu             sync.RWMutex
	running        bool
	currentMode    string
	currentTarget  string
	startedAt      *time.Time
	finishedAt     *time.Time
	nextAutoSyncAt *time.Time
	lastResult     *idlix.SyncResult

	client       *http.Client
	baseURL      string
	initialDelay time.Duration
	genreCache   sync.Map // slug -> genreID
	doneCh       chan struct{}
}

// NewCatalogSyncer constructs an Internet Archive CatalogSyncer.
func NewCatalogSyncer(db *sql.DB, interval time.Duration) *CatalogSyncer {
	return &CatalogSyncer{
		db:           db,
		interval:     interval,
		client:       &http.Client{Timeout: 20 * time.Second},
		baseURL:      DefaultBaseURL,
		initialDelay: defaultInitialSyncDelay,
		doneCh:       make(chan struct{}),
	}
}

// SetBaseURL overrides the Internet Archive base URL (primarily for testing).
func (s *CatalogSyncer) SetBaseURL(baseURL string) {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" {
		return
	}
	s.mu.Lock()
	s.baseURL = trimmed
	s.mu.Unlock()
}

// SetHTTPClient overrides the HTTP client used for Internet Archive requests.
func (s *CatalogSyncer) SetHTTPClient(client *http.Client) {
	if client == nil {
		return
	}
	s.mu.Lock()
	s.client = client
	s.mu.Unlock()
}

// SetInitialDelay overrides the delay before the first automatic sync cycle.
func (s *CatalogSyncer) SetInitialDelay(d time.Duration) {
	s.mu.Lock()
	s.initialDelay = d
	s.mu.Unlock()
}

// Done returns a channel closed when the background sync goroutine exits.
func (s *CatalogSyncer) Done() <-chan struct{} {
	return s.doneCh
}

// Start launches the periodic background incremental sync loop until ctx is canceled.
func (s *CatalogSyncer) Start(ctx context.Context) {
	s.mu.RLock()
	delay := s.initialDelay
	interval := s.interval
	s.mu.RUnlock()

	go func() {
		defer close(s.doneCh)
		if interval <= 0 {
			return
		}

		s.setNextAutoSync(time.Now().Add(delay))
		timer := time.NewTimer(delay)
		defer timer.Stop()

		select {
		case <-ctx.Done():
			s.clearNextAutoSync()
			return
		case <-timer.C:
		}

		s.runAutoCycle(ctx)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			s.setNextAutoSync(time.Now().Add(interval))
			select {
			case <-ctx.Done():
				s.clearNextAutoSync()
				return
			case <-ticker.C:
				s.runAutoCycle(ctx)
			}
		}
	}()
}

func (s *CatalogSyncer) runAutoCycle(ctx context.Context) {
	opts := idlix.SyncOptions{
		Target:    "movies",
		Mode:      "incremental",
		StartPage: 1,
		Pages:     defaultSyncPages,
	}
	if err := s.tryAcquireRun(opts); err != nil {
		return
	}
	res := s.executeSync(ctx, opts)
	s.finishRun(res)
}

// TriggerSync starts an asynchronous catalog sync run if one is not already active.
func (s *CatalogSyncer) TriggerSync(_ context.Context, opts idlix.SyncOptions) error {
	normalized, err := normalizeSyncOptions(opts)
	if err != nil {
		return err
	}
	if err := s.tryAcquireRun(normalized); err != nil {
		return err
	}

	go func() {
		runCtx, cancel := context.WithTimeout(context.Background(), defaultTriggerTimeout)
		defer cancel()
		res := s.executeSync(runCtx, normalized)
		s.finishRun(res)
	}()

	return nil
}

// RunSync executes a catalog sync synchronously.
func (s *CatalogSyncer) RunSync(ctx context.Context, opts idlix.SyncOptions) idlix.SyncResult {
	normalized, err := normalizeSyncOptions(opts)
	if err != nil {
		return idlix.SyncResult{Error: err.Error()}
	}
	if err := s.tryAcquireRun(normalized); err != nil {
		return idlix.SyncResult{Error: err.Error()}
	}
	res := s.executeSync(ctx, normalized)
	s.finishRun(res)
	return res
}

// GetStatus returns a thread-safe snapshot of the syncer state and catalog counts.
func (s *CatalogSyncer) GetStatus(ctx context.Context) idlix.SyncStatus {
	s.mu.RLock()
	status := idlix.SyncStatus{
		Running: s.running,
		Mode:    s.currentMode,
		Target:  s.currentTarget,
	}
	if s.startedAt != nil {
		t := *s.startedAt
		status.StartedAt = &t
	}
	if s.finishedAt != nil {
		t := *s.finishedAt
		status.FinishedAt = &t
	}
	if s.nextAutoSyncAt != nil {
		t := *s.nextAutoSyncAt
		status.NextAutoSyncAt = &t
	}
	if s.lastResult != nil {
		resCopy := *s.lastResult
		status.LastResult = &resCopy
	}
	s.mu.RUnlock()

	if s.db != nil {
		_ = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM films").Scan(&status.CatalogCounts.Films)
		_ = s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM series").Scan(&status.CatalogCounts.Series)
	}
	return status
}

// SearchIDLIX searches Internet Archive feature films (keeps the SyncManager method name for handler compatibility).
func (s *CatalogSyncer) SearchIDLIX(ctx context.Context, query string) ([]idlix.IDLIXSearchResult, error) {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil, fmt.Errorf("%w: query is required", idlix.ErrInvalidImportInput)
	}

	baseURL := s.getBaseURL()
	safeQ := sanitizeArchiveQuery(q)
	luceneQuery := fmt.Sprintf("mediatype:movies AND format:MPEG4 AND (%s)", safeQ)

	endpoint := buildAdvancedSearchURL(baseURL, luceneQuery, 1, 20)
	var resp advancedSearchResponse
	if err := s.getJSON(ctx, endpoint, &resp); err != nil {
		return nil, fmt.Errorf("searching internet archive: %w", err)
	}

	slugs := make([]string, 0, len(resp.Response.Docs))
	for _, doc := range resp.Response.Docs {
		if sl := makeFilmSlug(doc.Identifier); sl != "" {
			slugs = append(slugs, sl)
		}
	}
	existing, _ := s.fetchExistingSlugs(ctx, "films", slugs)

	results := make([]idlix.IDLIXSearchResult, 0, len(resp.Response.Docs))
	for _, doc := range resp.Response.Docs {
		id := strings.TrimSpace(doc.Identifier)
		if id == "" || !validIdentifierRe.MatchString(id) {
			continue
		}
		slug := makeFilmSlug(id)
		title := firstString(doc.Title)
		if title == "" {
			title = id
		}
		results = append(results, idlix.IDLIXSearchResult{
			MediaType:   "film",
			Slug:        id,
			Title:       title,
			ReleaseYear: parseArchiveYear(doc.Year),
			PosterURL:   fmt.Sprintf("%s/services/img/%s", baseURL, url.PathEscape(id)),
			Overview:    cleanDescription(doc.Description, 240),
			AlreadyInDB: existing[slug],
		})
	}
	return results, nil
}

// ImportItem imports a single movie from Internet Archive by identifier or archive.org URL.
func (s *CatalogSyncer) ImportItem(ctx context.Context, _ string, slugOrURL string) (idlix.ImportResult, error) {
	id, ok := ExtractIdentifier(slugOrURL)
	if !ok {
		return idlix.ImportResult{}, fmt.Errorf("%w: masukkan identifier atau URL archive.org/details/<id> yang valid", idlix.ErrInvalidImportInput)
	}

	baseURL := s.getBaseURL()
	meta, err := fetchMetadata(ctx, s.httpClient(), baseURL, id)
	if err != nil {
		return idlix.ImportResult{}, err
	}

	mp4, ok := pickBestMP4(meta.Files)
	if !ok {
		return idlix.ImportResult{}, fmt.Errorf("%w: %s", ErrNoPlayableStream, id)
	}

	slug := makeFilmSlug(id)
	title := firstString(meta.Metadata["title"])
	if title == "" {
		title = id
	}
	runtimeMin := parseRuntimeMinutes(meta.Metadata["runtime"])
	if runtimeMin == 0 {
		runtimeMin = parseRuntimeMinutes(mp4.Length)
	}

	film := domain.Film{
		Slug:        slug,
		Title:       title,
		Synopsis:    cleanDescription(meta.Metadata["description"], maxSynopsisChars),
		PosterURL:   fmt.Sprintf("%s/services/img/%s", baseURL, url.PathEscape(id)),
		TrailerURL:  "",
		StreamURL:   fmt.Sprintf("%s/details/%s", baseURL, url.PathEscape(id)),
		ReleaseYear: parseArchiveYear(meta.Metadata["year"]),
		RuntimeMin:  runtimeMin,
		Licensed:    true,
		PublishedAt: time.Now(),
	}
	genres := extractGenres(meta.Metadata["subject"])

	if err := s.upsertFilm(ctx, film, genres); err != nil {
		return idlix.ImportResult{}, err
	}

	return idlix.ImportResult{
		MediaType: "film",
		Slug:      film.Slug,
		Title:     film.Title,
		PosterURL: film.PosterURL,
	}, nil
}

func (s *CatalogSyncer) executeSync(ctx context.Context, opts idlix.SyncOptions) idlix.SyncResult {
	var res idlix.SyncResult

	if opts.Target == "series" {
		return res
	}

	baseURL := s.getBaseURL()
	if err := s.syncMovies(ctx, baseURL, opts, &res); err != nil {
		res.Error = err.Error()
		log.Printf("[archive-sync] sync failed: %v", err)
	}
	return res
}

func (s *CatalogSyncer) syncMovies(ctx context.Context, baseURL string, opts idlix.SyncOptions, res *idlix.SyncResult) error {
	const catalogQuery = "mediatype:movies AND collection:feature_films AND format:MPEG4"

	for i := 0; i < opts.Pages; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}

		page := opts.StartPage + i
		endpoint := buildAdvancedSearchURL(baseURL, catalogQuery, page, defaultPageSize)

		var searchResp advancedSearchResponse
		if err := s.getJSON(ctx, endpoint, &searchResp); err != nil {
			return fmt.Errorf("fetching internet archive page %d: %w", page, err)
		}
		res.PagesScanned++

		docs := searchResp.Response.Docs
		if len(docs) == 0 {
			break
		}

		slugs := make([]string, 0, len(docs))
		for _, d := range docs {
			if sl := makeFilmSlug(d.Identifier); sl != "" {
				slugs = append(slugs, sl)
			}
		}
		existing, err := s.fetchExistingSlugs(ctx, "films", slugs)
		if err != nil {
			return fmt.Errorf("checking existing films: %w", err)
		}

		newOnPage := 0
		for _, doc := range docs {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			id := strings.TrimSpace(doc.Identifier)
			if id == "" || !validIdentifierRe.MatchString(id) {
				continue
			}
			slug := makeFilmSlug(id)
			if slug == "" {
				continue
			}

			alreadyExists := existing[slug]
			if opts.Mode == "incremental" && alreadyExists {
				continue
			}

			title := firstString(doc.Title)
			if title == "" {
				title = id
			}

			film := domain.Film{
				Slug:        slug,
				Title:       title,
				Synopsis:    cleanDescription(doc.Description, maxSynopsisChars),
				PosterURL:   fmt.Sprintf("%s/services/img/%s", baseURL, url.PathEscape(id)),
				TrailerURL:  "",
				StreamURL:   fmt.Sprintf("%s/details/%s", baseURL, url.PathEscape(id)),
				ReleaseYear: parseArchiveYear(doc.Year),
				RuntimeMin:  parseRuntimeMinutes(doc.Runtime),
				Licensed:    true,
				PublishedAt: time.Now(),
			}
			genres := extractGenres(doc.Subject)

			if err := s.upsertFilm(ctx, film, genres); err != nil {
				log.Printf("[archive-sync] upsert failed for %s: %v", id, err)
				continue
			}

			if alreadyExists {
				res.MoviesUpdated++
			} else {
				res.MoviesAdded++
				newOnPage++
			}
		}

		if opts.Mode == "incremental" && newOnPage == 0 {
			break
		}
	}

	return nil
}

func (s *CatalogSyncer) getJSON(ctx context.Context, targetURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("HTTP %d from %s: %s", resp.StatusCode, targetURL, strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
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

func (s *CatalogSyncer) tryAcquireRun(opts idlix.SyncOptions) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return idlix.ErrSyncAlreadyRunning
	}
	now := time.Now()
	s.running = true
	s.currentMode = opts.Mode
	s.currentTarget = opts.Target
	s.startedAt = &now
	return nil
}

func (s *CatalogSyncer) finishRun(res idlix.SyncResult) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.running = false
	s.finishedAt = &now
	resCopy := res
	s.lastResult = &resCopy
}

func (s *CatalogSyncer) setNextAutoSync(t time.Time) {
	s.mu.Lock()
	s.nextAutoSyncAt = &t
	s.mu.Unlock()
}

func (s *CatalogSyncer) clearNextAutoSync() {
	s.mu.Lock()
	s.nextAutoSyncAt = nil
	s.mu.Unlock()
}

func (s *CatalogSyncer) httpClient() *http.Client {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.client
}

func (s *CatalogSyncer) getBaseURL() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.baseURL
}

func normalizeSyncOptions(opts idlix.SyncOptions) (idlix.SyncOptions, error) {
	opts.Target = strings.ToLower(strings.TrimSpace(opts.Target))
	if opts.Target == "" {
		opts.Target = "all"
	}
	switch opts.Target {
	case "all", "movies", "series":
	default:
		return opts, fmt.Errorf("invalid target: %q", opts.Target)
	}

	opts.Mode = strings.ToLower(strings.TrimSpace(opts.Mode))
	if opts.Mode == "" {
		opts.Mode = "incremental"
	}
	switch opts.Mode {
	case "incremental", "backfill":
	default:
		return opts, fmt.Errorf("invalid mode: %q", opts.Mode)
	}

	if opts.StartPage < 1 {
		opts.StartPage = 1
	}
	if opts.Pages < 1 {
		opts.Pages = defaultSyncPages
	}
	if opts.Pages > 50 {
		opts.Pages = 50
	}
	return opts, nil
}

func buildAdvancedSearchURL(baseURL, luceneQuery string, page, rows int) string {
	params := url.Values{}
	params.Set("q", luceneQuery)
	params.Add("fl[]", "identifier")
	params.Add("fl[]", "title")
	params.Add("fl[]", "year")
	params.Add("fl[]", "description")
	params.Add("fl[]", "subject")
	params.Add("fl[]", "runtime")
	params.Add("sort[]", "downloads desc")
	params.Set("rows", strconv.Itoa(rows))
	params.Set("page", strconv.Itoa(page))
	params.Set("output", "json")
	return fmt.Sprintf("%s/advancedsearch.php?%s", strings.TrimRight(baseURL, "/"), params.Encode())
}

func sanitizeArchiveQuery(raw string) string {
	// Strip Lucene control characters so user queries cannot break query syntax.
	replacer := strings.NewReplacer(
		`"`, " ",
		`(`, " ",
		`)`, " ",
		`[`, " ",
		`]`, " ",
		`{`, " ",
		`}`, " ",
		`:`, " ",
		`^`, " ",
		`~`, " ",
		`\`, " ",
	)
	cleaned := strings.TrimSpace(whitespaceRe.ReplaceAllString(replacer.Replace(raw), " "))
	if cleaned == "" {
		return "movie"
	}
	return cleaned
}

func makeFilmSlug(identifier string) string {
	slug := ingest.Slugify(identifier)
	if len(slug) > maxSlugChars {
		slug = strings.TrimRight(slug[:maxSlugChars], "-")
	}
	return slug
}

func firstString(v any) string {
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case []any:
		for _, item := range val {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	case []string:
		for _, s := range val {
			if strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ""
}

func cleanDescription(v any, maxLen int) string {
	raw := firstString(v)
	if raw == "" {
		return ""
	}
	noHTML := htmlTagRe.ReplaceAllString(raw, " ")
	unescaped := html.UnescapeString(noHTML)
	cleaned := strings.TrimSpace(whitespaceRe.ReplaceAllString(unescaped, " "))
	if maxLen > 0 && len(cleaned) > maxLen {
		cleaned = strings.TrimSpace(cleaned[:maxLen])
	}
	return cleaned
}

func parseArchiveYear(v any) int {
	switch val := v.(type) {
	case float64:
		y := int(val)
		if y >= 1880 && y <= 2100 {
			return y
		}
	case int:
		if val >= 1880 && val <= 2100 {
			return val
		}
	case string:
		if m := yearRe.FindString(val); m != "" {
			if y, err := strconv.Atoi(m); err == nil {
				return y
			}
		}
	case []any:
		for _, item := range val {
			if y := parseArchiveYear(item); y > 0 {
				return y
			}
		}
	}
	return 0
}

func parseRuntimeMinutes(v any) int {
	raw := firstString(v)
	if raw == "" {
		return 0
	}
	lower := strings.ToLower(raw)

	// Handle HH:MM:SS or MM:SS
	if strings.Contains(lower, ":") {
		parts := strings.Split(lower, ":")
		if len(parts) == 3 {
			h, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			m, err2 := strconv.Atoi(strings.TrimSpace(parts[1]))
			if err1 == nil && err2 == nil {
				return h*60 + m
			}
		} else if len(parts) == 2 {
			m, err1 := strconv.Atoi(strings.TrimSpace(parts[0]))
			if err1 == nil {
				return m
			}
		}
	}

	// Handle "92 min" or plain seconds like "5520.4"
	fields := strings.Fields(lower)
	if len(fields) > 0 {
		if f, err := strconv.ParseFloat(fields[0], 64); err == nil && f > 0 {
			if strings.Contains(lower, "min") {
				return int(f)
			}
			if f > 300 {
				return int(f / 60)
			}
			return int(f)
		}
	}
	return 0
}

var knownGenres = map[string]string{
	"action":      "Action",
	"adventure":   "Adventure",
	"animation":   "Animation",
	"biography":   "Biography",
	"comedy":      "Comedy",
	"crime":       "Crime",
	"documentary": "Documentary",
	"drama":       "Drama",
	"family":      "Family",
	"fantasy":     "Fantasy",
	"film noir":   "Film Noir",
	"history":     "History",
	"horror":      "Horror",
	"music":       "Music",
	"musical":     "Musical",
	"mystery":     "Mystery",
	"romance":     "Romance",
	"sci-fi":      "Sci-Fi",
	"science fiction": "Sci-Fi",
	"short":       "Short",
	"thriller":    "Thriller",
	"war":         "War",
	"western":     "Western",
}

func extractGenres(v any) []string {
	var rawTags []string
	switch val := v.(type) {
	case string:
		rawTags = strings.Split(val, ";")
		if len(rawTags) == 1 {
			rawTags = strings.Split(val, ",")
		}
	case []any:
		for _, item := range val {
			if s, ok := item.(string); ok {
				rawTags = append(rawTags, s)
			}
		}
	case []string:
		rawTags = val
	}

	seen := make(map[string]bool)
	genres := make([]string, 0, maxGenresPerFilm)
	for _, tag := range rawTags {
		lower := strings.ToLower(strings.TrimSpace(tag))
		if lower == "" {
			continue
		}
		for key, canonical := range knownGenres {
			if strings.Contains(lower, key) && !seen[canonical] {
				seen[canonical] = true
				genres = append(genres, canonical)
				if len(genres) >= maxGenresPerFilm {
					return genres
				}
			}
		}
	}
	if len(genres) == 0 {
		genres = append(genres, "Classic")
	}
	return genres
}

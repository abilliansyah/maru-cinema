package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/abilliansyah/film-api/internal/config"
	"github.com/abilliansyah/film-api/internal/domain"
)

// RawMovie handles flexible JSON payloads from various external movie APIs.
type RawMovie struct {
	ID          any    `json:"id"`
	Title       string `json:"title"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Synopsis    string `json:"synopsis"`
	Overview    string `json:"overview"`
	Description string `json:"description"`
	PosterURL   string `json:"poster_url"`
	Poster      string `json:"poster"`
	PosterPath  string `json:"poster_path"`
	TrailerURL  string `json:"trailer_url"`
	Trailer     string `json:"trailer"`
	StreamURL   string `json:"stream_url"`
	VideoURL    string `json:"video_url"`
	EmbedURL    string `json:"embed_url"`
	URL         string `json:"url"`
	ReleaseYear int    `json:"release_year"`
	Year        any    `json:"year"`
	ReleaseDate string `json:"release_date"`
	RuntimeMin  int    `json:"runtime_min"`
	Duration    any    `json:"duration"`
	Runtime     any    `json:"runtime"`
	Genres      any    `json:"genres"`
}

func main() {
	filePath := flag.String("file", "", "Path to local JSON file containing movies")
	apiURL := flag.String("url", "", "URL to external movies API or IDLIX source")
	limitFlag := flag.Int("limit", 0, "Maximum number of movies to ingest (0 = all in specified pages)")
	pagesFlag := flag.Int("pages", 0, "Number of pages to ingest (0 = all remaining pages until last page)")
	startPageFlag := flag.Int("start-page", 1, "Page number to start ingestion from (default 1)")
	delayFlag := flag.Int("delay", 10, "Delay in ms between scraper requests")
	concurrencyFlag := flag.Int("concurrency", 10, "Number of concurrent workers for movie ingestion")
	idlixFlag := flag.Bool("idlix", false, "Ingest directly from IDLIX Catalog")
	seriesFlag := flag.Bool("series", false, "Ingest TV Series directly from IDLIX Series Catalog")
	flag.Parse()

	if *seriesFlag && *apiURL == "" {
		*apiURL = "https://z2.idlixku.com/series"
	} else if *idlixFlag && *apiURL == "" {
		*apiURL = "https://z2.idlixku.com/movie"
	}

	if *filePath == "" && *apiURL == "" {
		fmt.Println("Usage: go run ./cmd/ingest -idlix [-pages 250] [-start-page 76] [-limit 5000] [-delay 10] [-concurrency 10]")
		fmt.Println("Or Series: go run ./cmd/ingest -series [-pages 214] [-start-page 1] [-delay 10] [-concurrency 8]")
		os.Exit(1)
	}

	if err := run(*filePath, *apiURL, *startPageFlag, *pagesFlag, *limitFlag, *delayFlag, *concurrencyFlag); err != nil {
		fmt.Fprintf(os.Stderr, "ingest error: %v\n", err)
		os.Exit(1)
	}
}

func run(filePath, apiURL string, startPage, pages, limit, delayMs, concurrency int) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}
	log.Println("✓ Connected to MySQL")

	ctx := context.Background()
	if err := ensureStreamURLColumn(ctx, db); err != nil {
		log.Printf("Warning checking stream_url column: %v", err)
	}

	// Route 0: IDLIX Series Mode
	if apiURL != "" && strings.Contains(strings.ToLower(apiURL), "series") {
		return ingestIDLIXSeries(ctx, db, startPage, pages, limit, delayMs, concurrency)
	}

	// Route 1: IDLIX Web Scraper Mode
	if apiURL != "" && isIDLIXSource(apiURL) {
		return ingestIDLIX(ctx, db, apiURL, startPage, pages, limit, delayMs, concurrency)
	}

	// Route 2: Local JSON File or Generic REST API
	var data []byte
	if filePath != "" {
		log.Printf("Reading from file: %s", filePath)
		var err error
		data, err = os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("reading file: %w", err)
		}
	} else if apiURL != "" {
		log.Printf("Fetching from API: %s", apiURL)
		client := &http.Client{Timeout: 20 * time.Second}
		req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
		if err != nil {
			return fmt.Errorf("creating request: %w", err)
		}
		setBrowserHeaders(req)
		req.Header.Set("Accept", "application/json")

		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("fetching API: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("API returned HTTP %d", resp.StatusCode)
		}
		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("reading response: %w", err)
		}
	}

	movies, err := parseMovies(data)
	if err != nil {
		return fmt.Errorf("parsing movies JSON: %w", err)
	}
	log.Printf("Parsed %d movie(s). Starting ingestion...", len(movies))

	if limit > 0 && limit < len(movies) {
		movies = movies[:limit]
		log.Printf("Limiting ingestion to first %d movies (as per --limit flag)", limit)
	}

	insertedCount := 0
	for _, raw := range movies {
		film, genres := normalizeMovie(raw)
		if film.Title == "" || film.Slug == "" {
			continue
		}

		if err := upsertFilm(ctx, db, film, genres); err != nil {
			log.Printf("Failed to upsert film %q: %v", film.Title, err)
			continue
		}
		insertedCount++
		log.Printf("✓ Ingested: %s (Slug: %s, Year: %d, Stream: %s)", film.Title, film.Slug, film.ReleaseYear, film.StreamURL)
	}

	log.Printf("\n🎉 Ingestion complete! Successfully processed %d/%d films.\n", insertedCount, len(movies))
	return nil
}

func isIDLIXSource(rawURL string) bool {
	low := strings.ToLower(rawURL)
	return strings.Contains(low, "idlix") || strings.Contains(low, "/movie")
}

func newBrowserClient() *http.Client {
	return &http.Client{
		Timeout: 25 * time.Second,
	}
}

func setBrowserHeaders(req *http.Request) {
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")
	req.Header.Set("Sec-Ch-Ua", `"Chromium";v="124", "Google Chrome";v="124", "Not-A.Brand";v="99"`)
	req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
	req.Header.Set("Sec-Ch-Ua-Platform", `"Windows"`)
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
}

func ingestIDLIX(ctx context.Context, db *sql.DB, targetURL string, startPage, pages, limit, delayMs, concurrency int) error {
	client := newBrowserClient()

	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("parsing URL: %w", err)
	}
	baseURL := fmt.Sprintf("%s://%s", parsedURL.Scheme, parsedURL.Host)

	// Single movie detail URL
	slugRegex := regexp.MustCompile(`^/movie/([a-zA-Z0-9-]+)/?$`)
	if match := slugRegex.FindStringSubmatch(parsedURL.Path); len(match) > 1 && match[1] != "" {
		slug := match[1]
		log.Printf("Single movie target detected: %s", slug)
		film, genres, err := fetchIDLIXMovie(ctx, client, baseURL, slug)
		if err != nil {
			return err
		}
		return upsertFilm(ctx, db, film, genres)
	}

	// Progressive multi-page ingestion (Fast worker pool)
	if startPage <= 0 {
		startPage = 1
	}
	if concurrency <= 0 {
		concurrency = 10
	}

	log.Printf("🎬 Fast Progressive IDLIX Ingestion: Mulai Hal=%d, Target Hal=%d (0=sampai selesai), Target Film=%d (0=unlimited), Workers=%d, Delay=%dms", startPage, pages, limit, concurrency, delayMs)

	totalIngested := 0
	currentPage := startPage

	for {
		if pages > 0 && (currentPage-startPage) >= pages {
			break
		}
		if limit > 0 && totalIngested >= limit {
			break
		}

		browseURL := fmt.Sprintf("%s/api/browse?type=movie&page=%d", baseURL, currentPage)
		log.Printf("\n📄 [Halaman %d] Mengambil daftar film: %s", currentPage, browseURL)

		var resp *http.Response
		var reqErr error
		for attempt := 1; attempt <= 5; attempt++ {
			req, err := http.NewRequestWithContext(ctx, "GET", browseURL, nil)
			if err != nil {
				reqErr = err
				break
			}
			setBrowserHeaders(req)
			req.Header.Set("Accept", "application/json, text/plain, */*")

			resp, reqErr = client.Do(req)
			if reqErr == nil && resp.StatusCode == http.StatusOK {
				break
			}
			if resp != nil {
				if resp.StatusCode == http.StatusTooManyRequests {
					resp.Body.Close()
					log.Printf("⚠ Halaman %d terkena rate limit (HTTP 429). Menunggu 12 detik (Percobaan %d/5)...", currentPage, attempt)
					time.Sleep(12 * time.Second)
					continue
				}
				resp.Body.Close()
				log.Printf("⚠ Halaman %d mengembalikan HTTP %d (Percobaan %d/5)", currentPage, resp.StatusCode, attempt)
			}
			time.Sleep(3 * time.Second)
		}

		if resp == nil || resp.StatusCode != http.StatusOK {
			log.Printf("❌ Gagal memuat halaman %d setelah 5 percobaan: %v", currentPage, reqErr)
			break
		}

		type browseItem struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			Slug        string `json:"slug"`
			PosterPath  string `json:"posterPath"`
			ReleaseDate string `json:"releaseDate"`
			Runtime     int    `json:"runtime"`
			ContentType string `json:"contentType"`
		}

		var browseResult struct {
			Data       []browseItem `json:"data"`
			Pagination struct {
				TotalPages int `json:"totalPages"`
			} `json:"pagination"`
		}

		decodeErr := json.NewDecoder(resp.Body).Decode(&browseResult)
		resp.Body.Close()

		if decodeErr != nil || len(browseResult.Data) == 0 {
			log.Printf("ℹ Selesai: Tidak ada data lagi di halaman %d.", currentPage)
			break
		}

		type job struct {
			idx  int
			item browseItem
		}

		jobs := make(chan job, len(browseResult.Data))
		var wg sync.WaitGroup
		var mu sync.Mutex
		pageIngested := 0

		workerCount := concurrency
		if workerCount > len(browseResult.Data) {
			workerCount = len(browseResult.Data)
		}

		for w := 0; w < workerCount; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := range jobs {
					slug := strings.TrimSpace(j.item.Slug)
					if slug == "" {
						continue
					}

					mCtx, mCancel := context.WithTimeout(ctx, 4*time.Second)
					film, genres, err := fetchIDLIXMovie(mCtx, client, baseURL, slug)
					mCancel()

					if err != nil || film.Title == "" {
						year := time.Now().Year()
						if j.item.ReleaseDate != "" {
							if parts := strings.Split(j.item.ReleaseDate, "-"); len(parts) > 0 {
								if y, err := strconv.Atoi(parts[0]); err == nil && y > 1900 {
									year = y
								}
							}
						}
						poster := ""
						if j.item.PosterPath != "" {
							if strings.HasPrefix(j.item.PosterPath, "http") {
								poster = j.item.PosterPath
							} else {
								poster = "https://image.tmdb.org/t/p/w500" + j.item.PosterPath
							}
						}
						runtime := j.item.Runtime
						if runtime <= 0 {
							runtime = 120
						}
						film = domain.Film{
							Title:       j.item.Title,
							Slug:        slug,
							PosterURL:   poster,
							ReleaseYear: year,
							RuntimeMin:  runtime,
							StreamURL:   fmt.Sprintf("https://z2.idlixku.com/api/watch/session/media?slug=%s", slug),
							Licensed:    true,
							PublishedAt: time.Now(),
						}
					}

					if err := upsertFilm(ctx, db, film, genres); err != nil {
						log.Printf("  ✗ Gagal upsert %s: %v", film.Title, err)
						continue
					}

					mu.Lock()
					totalIngested++
					pageIngested++
					currTotal := totalIngested
					mu.Unlock()

					log.Printf("  [%4d] [Hal %d-%2d] ✓ Ingested: %-32s (%d) | %s", currTotal, currentPage, j.idx+1, film.Title, film.ReleaseYear, strings.Join(genres, ", "))

					if delayMs > 0 {
						time.Sleep(time.Duration(delayMs) * time.Millisecond)
					}
				}
			}()
		}

		for idx, item := range browseResult.Data {
			mu.Lock()
			hitLimit := limit > 0 && totalIngested >= limit
			mu.Unlock()
			if hitLimit {
				break
			}
			jobs <- job{idx: idx, item: item}
		}
		close(jobs)
		wg.Wait()

		log.Printf("✅ Selesai Halaman %d: %d film baru disimpan (Total Akumulasi: %d film)", currentPage, pageIngested, totalIngested)

		if browseResult.Pagination.TotalPages > 0 && currentPage >= browseResult.Pagination.TotalPages {
			log.Printf("🎉 Mencapai halaman terakhir IDLIX (Total %d halaman).", browseResult.Pagination.TotalPages)
			break
		}

		currentPage++
		time.Sleep(1500 * time.Millisecond)
	}

	log.Printf("\n🎉 Fast Progressive Ingestion Selesai! Berhasil menyimpan %d film ke MySQL.\n", totalIngested)
	return nil
}

func fetchCatalogSlugsWithPagination(ctx context.Context, client *http.Client, baseURL string, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 50
	}
	var slugs []string
	seen := make(map[string]bool)

	// Fetch via official browse JSON API with pagination
	for page := 1; len(slugs) < limit; page++ {
		browseURL := fmt.Sprintf("%s/api/browse?type=movie&page=%d", baseURL, page)
		req, err := http.NewRequestWithContext(ctx, "GET", browseURL, nil)
		if err != nil {
			break
		}
		setBrowserHeaders(req)
		req.Header.Set("Accept", "application/json, text/plain, */*")

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("Warning fetching browse page %d: %v", page, err)
			break
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			break
		}

		var browseResult struct {
			Data []struct {
				Slug string `json:"slug"`
			} `json:"data"`
			Pagination struct {
				TotalPages int `json:"totalPages"`
			} `json:"pagination"`
		}

		decodeErr := json.NewDecoder(resp.Body).Decode(&browseResult)
		resp.Body.Close()

		if decodeErr != nil || len(browseResult.Data) == 0 {
			break
		}

		for _, item := range browseResult.Data {
			slug := strings.TrimSpace(item.Slug)
			if slug != "" && !seen[slug] {
				seen[slug] = true
				slugs = append(slugs, slug)
				if len(slugs) >= limit {
					break
				}
			}
		}

		if page >= browseResult.Pagination.TotalPages {
			break
		}
	}

	// Fallback to HTML catalog if API returned no slugs
	if len(slugs) == 0 {
		return fetchCatalogSlugs(ctx, client, fmt.Sprintf("%s/movie", baseURL))
	}

	return slugs, nil
}

func fetchCatalogSlugs(ctx context.Context, client *http.Client, catalogURL string) ([]string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", catalogURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	setBrowserHeaders(req)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog request returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	htmlStr := string(body)

	// Match all /movie/{slug} links
	re := regexp.MustCompile(`/movie/([a-zA-Z0-9-]+)`)
	matches := re.FindAllStringSubmatch(htmlStr, -1)

	seen := make(map[string]bool)
	var slugs []string
	for _, m := range matches {
		if len(m) > 1 {
			slug := strings.TrimSpace(m[1])
			if slug == "" || slug == "movie" || strings.HasPrefix(slug, "page-") {
				continue
			}
			if !seen[slug] {
				seen[slug] = true
				slugs = append(slugs, slug)
			}
		}
	}

	return slugs, nil
}

func fetchIDLIXMovie(ctx context.Context, client *http.Client, baseURL, slug string) (domain.Film, []string, error) {
	// 1. Try native JSON detail API first (clean, fast, complete metadata)
	apiURL := fmt.Sprintf("%s/api/movies/%s", baseURL, slug)
	film, genres, err := fetchIDLIXMovieFromAPI(ctx, client, apiURL, slug)
	if err == nil && film.Title != "" {
		return film, genres, nil
	}

	// 2. Fallback to HTML scraping
	detailURL := fmt.Sprintf("%s/movie/%s", baseURL, slug)
	return fetchIDLIXMovieFromHTML(ctx, client, detailURL, slug)
}

func fetchIDLIXMovieFromAPI(ctx context.Context, client *http.Client, apiURL, slug string) (domain.Film, []string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return domain.Film{}, nil, err
	}
	setBrowserHeaders(req)
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := client.Do(req)
	if err != nil {
		return domain.Film{}, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Film{}, nil, fmt.Errorf("API HTTP %d", resp.StatusCode)
	}

	var detail struct {
		Title       string `json:"title"`
		Slug        string `json:"slug"`
		Overview    string `json:"overview"`
		PosterPath  string `json:"posterPath"`
		ReleaseDate string `json:"releaseDate"`
		Runtime     int    `json:"runtime"`
		TrailerURL  string `json:"trailerUrl"`
		HasVideo    bool   `json:"hasVideo"`
		Genres      []struct {
			Name string `json:"name"`
		} `json:"genres"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return domain.Film{}, nil, err
	}

	if detail.Title == "" {
		return domain.Film{}, nil, fmt.Errorf("empty title")
	}

	poster := ""
	if detail.PosterPath != "" {
		if strings.HasPrefix(detail.PosterPath, "http") {
			poster = detail.PosterPath
		} else {
			poster = "https://image.tmdb.org/t/p/w500" + detail.PosterPath
		}
	}

	year := time.Now().Year()
	if detail.ReleaseDate != "" {
		parts := strings.Split(detail.ReleaseDate, "-")
		if len(parts) > 0 {
			if y, err := strconv.Atoi(parts[0]); err == nil && y > 1900 {
				year = y
			}
		}
	}

	runtime := detail.Runtime
	if runtime <= 0 {
		runtime = 120
	}

	var genres []string
	for _, g := range detail.Genres {
		if t := strings.TrimSpace(g.Name); t != "" {
			genres = append(genres, t)
		}
	}

	film := domain.Film{
		Title:       detail.Title,
		Slug:        slug,
		Synopsis:    detail.Overview,
		PosterURL:   poster,
		TrailerURL:  normalizeYouTubeEmbedURL(detail.TrailerURL),
		StreamURL:   fmt.Sprintf("https://z2.idlixku.com/api/watch/session/media?slug=%s", slug),
		ReleaseYear: year,
		RuntimeMin:  runtime,
		Licensed:    true,
		PublishedAt: time.Now(),
	}

	return film, genres, nil
}

func fetchIDLIXMovieFromHTML(ctx context.Context, client *http.Client, detailURL, fallbackSlug string) (domain.Film, []string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", detailURL, nil)
	if err != nil {
		return domain.Film{}, nil, fmt.Errorf("creating request: %w", err)
	}
	setBrowserHeaders(req)

	resp, err := client.Do(req)
	if err != nil {
		return domain.Film{}, nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Film{}, nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return domain.Film{}, nil, fmt.Errorf("reading body: %w", err)
	}

	htmlStr := string(body)
	return parseIDLIXMovieHTML(htmlStr, detailURL, fallbackSlug)
}

func parseIDLIXMovieHTML(htmlStr, detailURL, fallbackSlug string) (domain.Film, []string, error) {
	// Extract JSON-LD script blocks
	reScript := regexp.MustCompile(`(?s)<script[^>]*type=["']application/ld\+json["'][^>]*>(.*?)</script>`)
	matches := reScript.FindAllStringSubmatch(htmlStr, -1)

	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		scriptContent := strings.TrimSpace(m[1])
		if scriptContent == "" {
			continue
		}

		film, genres, ok := tryParseMovieSchema(scriptContent, fallbackSlug)
		if ok {
			// If stream URL is empty, set official IDLIX stream API URL
			if film.StreamURL == "" {
				film.StreamURL = fmt.Sprintf("https://z2.idlixku.com/api/watch/session/media?slug=%s", film.Slug)
			}
			return film, genres, nil
		}
	}

	// Fallback to HTML meta tags if JSON-LD Movie object was not found
	return parseMovieFromMetaTags(htmlStr, detailURL, fallbackSlug)
}

func tryParseMovieSchema(scriptContent, fallbackSlug string) (domain.Film, []string, bool) {
	var rawItems []json.RawMessage

	// Could be an array of objects
	if err := json.Unmarshal([]byte(scriptContent), &rawItems); err != nil {
		// Or a single object
		var single json.RawMessage
		if err := json.Unmarshal([]byte(scriptContent), &single); err == nil {
			rawItems = []json.RawMessage{single}
		}
	}

	for _, item := range rawItems {
		var obj map[string]any
		if err := json.Unmarshal(item, &obj); err != nil {
			continue
		}

		typeVal, ok := obj["@type"]
		if !ok {
			continue
		}

		isMovie := false
		switch t := typeVal.(type) {
		case string:
			if strings.EqualFold(t, "Movie") {
				isMovie = true
			}
		case []any:
			for _, elem := range t {
				if s, ok := elem.(string); ok && strings.EqualFold(s, "Movie") {
					isMovie = true
					break
				}
			}
		}

		if !isMovie {
			continue
		}

		// Extract fields
		title := getString(obj, "name")
		if title == "" {
			title = getString(obj, "headline")
		}

		slug := fallbackSlug
		if slug == "" {
			if u := getString(obj, "url"); u != "" {
				parts := strings.Split(strings.Trim(u, "/"), "/")
				slug = parts[len(parts)-1]
			}
			if slug == "" {
				slug = slugify(title)
			}
		}

		synopsis := getString(obj, "description")

		// Poster image: can be array or string
		var posterURL string
		if imgRaw, ok := obj["image"]; ok {
			switch img := imgRaw.(type) {
			case []any:
				if len(img) > 0 {
					if s, ok := img[0].(string); ok {
						posterURL = s
					}
				}
			case string:
				posterURL = img
			case map[string]any:
				if u, ok := img["url"].(string); ok {
					posterURL = u
				}
			}
		}

		// Release year
		releaseYear := 0
		if dp := getString(obj, "datePublished"); dp != "" {
			reYear := regexp.MustCompile(`\d{4}`)
			if yMatch := reYear.FindString(dp); yMatch != "" {
				releaseYear, _ = strconv.Atoi(yMatch)
			}
		}
		if releaseYear == 0 {
			releaseYear = time.Now().Year()
		}

		// Runtime duration (ISO 8601 e.g. "PT123M")
		durationStr := getString(obj, "duration")
		runtimeMin := parseISODuration(durationStr)
		if runtimeMin == 0 {
			runtimeMin = 120
		}

		// Genres
		var genres []string
		if genreRaw, ok := obj["genre"]; ok {
			switch g := genreRaw.(type) {
			case []any:
				for _, item := range g {
					if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
						genres = append(genres, strings.TrimSpace(s))
					}
				}
			case string:
				for _, part := range strings.Split(g, ",") {
					if trimmed := strings.TrimSpace(part); trimmed != "" {
						genres = append(genres, trimmed)
					}
				}
			}
		}

		// Trailer URL
		var trailerURL string
		if trailerRaw, ok := obj["trailer"]; ok {
			switch tr := trailerRaw.(type) {
			case map[string]any:
				if u, ok := tr["embedUrl"].(string); ok && u != "" {
					trailerURL = normalizeYouTubeEmbedURL(u)
				} else if u, ok := tr["url"].(string); ok && u != "" {
					trailerURL = normalizeYouTubeEmbedURL(u)
				}
			case string:
				trailerURL = normalizeYouTubeEmbedURL(tr)
			}
		}

		// Stream URL
		var streamURL string
		if paRaw, ok := obj["potentialAction"]; ok {
			if paMap, ok := paRaw.(map[string]any); ok {
				if targetRaw, ok := paMap["target"]; ok {
					if targetMap, ok := targetRaw.(map[string]any); ok {
						if ut, ok := targetMap["urlTemplate"].(string); ok {
							streamURL = ut
						}
					}
				}
			}
		}

		film := domain.Film{
			Title:       title,
			Slug:        slug,
			Synopsis:    synopsis,
			PosterURL:   posterURL,
			TrailerURL:  trailerURL,
			StreamURL:   streamURL,
			ReleaseYear: releaseYear,
			RuntimeMin:  runtimeMin,
			Licensed:    true,
			PublishedAt: time.Now(),
		}

		return film, genres, true
	}

	return domain.Film{}, nil, false
}

func parseMovieFromMetaTags(htmlStr, detailURL, fallbackSlug string) (domain.Film, []string, error) {
	title := extractMetaContent(htmlStr, "property", "og:title")
	if title == "" {
		reTitle := regexp.MustCompile(`(?i)<title>(.*?)</title>`)
		if m := reTitle.FindStringSubmatch(htmlStr); len(m) > 1 {
			title = strings.TrimSpace(m[1])
			if idx := strings.Index(title, " - "); idx != -1 {
				title = title[:idx]
			}
		}
	}

	synopsis := extractMetaContent(htmlStr, "property", "og:description")
	if synopsis == "" {
		synopsis = extractMetaContent(htmlStr, "name", "description")
	}

	poster := extractMetaContent(htmlStr, "property", "og:image")
	slug := fallbackSlug
	if slug == "" {
		slug = slugify(title)
	}

	streamURL := fmt.Sprintf("https://z2.idlixku.com/api/watch/session/media?slug=%s", slug)

	film := domain.Film{
		Title:       title,
		Slug:        slug,
		Synopsis:    synopsis,
		PosterURL:   poster,
		StreamURL:   streamURL,
		ReleaseYear: time.Now().Year(),
		RuntimeMin:  120,
		Licensed:    true,
		PublishedAt: time.Now(),
	}

	return film, []string{"Movie"}, nil
}

func extractMetaContent(htmlStr, attrName, attrVal string) string {
	pattern := fmt.Sprintf(`(?i)<meta[^>]*%s=["']%s["'][^>]*content=["']([^"']*)["']`, attrName, regexp.QuoteMeta(attrVal))
	re := regexp.MustCompile(pattern)
	if m := re.FindStringSubmatch(htmlStr); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	patternRev := fmt.Sprintf(`(?i)<meta[^>]*content=["']([^"']*)["'][^>]*%s=["']%s["']`, attrName, regexp.QuoteMeta(attrVal))
	reRev := regexp.MustCompile(patternRev)
	if m := reRev.FindStringSubmatch(htmlStr); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

func getString(m map[string]any, key string) string {
	if val, ok := m[key]; ok {
		if s, ok := val.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func parseISODuration(s string) int {
	s = strings.ToUpper(strings.TrimSpace(s))
	if !strings.HasPrefix(s, "PT") {
		return parseAnyInt(s)
	}
	s = strings.TrimPrefix(s, "PT")
	hours := 0
	minutes := 0

	if hIdx := strings.Index(s, "H"); hIdx != -1 {
		if h, err := strconv.Atoi(s[:hIdx]); err == nil {
			hours = h
		}
		s = s[hIdx+1:]
	}
	if mIdx := strings.Index(s, "M"); mIdx != -1 {
		if m, err := strconv.Atoi(s[:mIdx]); err == nil {
			minutes = m
		}
	}
	total := hours*60 + minutes
	if total == 0 {
		return parseAnyInt(s)
	}
	return total
}

func normalizeYouTubeEmbedURL(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return ""
	}
	if strings.Contains(u, "youtube.com/embed/") {
		return u
	}
	// Check for watch?v=VIDEO_ID
	if strings.Contains(u, "youtube.com/watch") {
		if parts := strings.Split(u, "v="); len(parts) > 1 {
			videoID := parts[1]
			if idx := strings.IndexAny(videoID, "&?#"); idx != -1 {
				videoID = videoID[:idx]
			}
			return fmt.Sprintf("https://www.youtube.com/embed/%s", videoID)
		}
	}
	// Check for youtu.be/VIDEO_ID
	if strings.Contains(u, "youtu.be/") {
		parts := strings.Split(u, "youtu.be/")
		if len(parts) > 1 {
			videoID := parts[1]
			if idx := strings.IndexAny(videoID, "&?#"); idx != -1 {
				videoID = videoID[:idx]
			}
			return fmt.Sprintf("https://www.youtube.com/embed/%s", videoID)
		}
	}
	return u
}

func parseMovies(data []byte) ([]RawMovie, error) {
	var list []RawMovie
	if err := json.Unmarshal(data, &list); err == nil && len(list) > 0 {
		return list, nil
	}

	var single RawMovie
	if err := json.Unmarshal(data, &single); err == nil && (single.Title != "" || single.Name != "") {
		return []RawMovie{single}, nil
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(data, &envelope); err == nil {
		for _, key := range []string{"data", "movies", "results", "items"} {
			if rawSub, ok := envelope[key]; ok {
				var subList []RawMovie
				if err := json.Unmarshal(rawSub, &subList); err == nil && len(subList) > 0 {
					return subList, nil
				}
				var subSingle RawMovie
				if err := json.Unmarshal(rawSub, &subSingle); err == nil && (subSingle.Title != "" || subSingle.Name != "") {
					return []RawMovie{subSingle}, nil
				}
			}
		}
	}

	return nil, fmt.Errorf("unrecognized movie JSON format")
}

func normalizeMovie(raw RawMovie) (domain.Film, []string) {
	title := strings.TrimSpace(raw.Title)
	if title == "" {
		title = strings.TrimSpace(raw.Name)
	}

	slug := strings.TrimSpace(raw.Slug)
	if slug == "" {
		slug = slugify(title)
	}

	synopsis := strings.TrimSpace(raw.Synopsis)
	if synopsis == "" {
		synopsis = strings.TrimSpace(raw.Overview)
	}
	if synopsis == "" {
		synopsis = strings.TrimSpace(raw.Description)
	}

	poster := strings.TrimSpace(raw.PosterURL)
	if poster == "" {
		poster = strings.TrimSpace(raw.Poster)
	}
	if poster == "" {
		poster = strings.TrimSpace(raw.PosterPath)
	}

	trailer := strings.TrimSpace(raw.TrailerURL)
	if trailer == "" {
		trailer = strings.TrimSpace(raw.Trailer)
	}
	trailer = normalizeYouTubeEmbedURL(trailer)

	stream := strings.TrimSpace(raw.StreamURL)
	if stream == "" {
		stream = strings.TrimSpace(raw.VideoURL)
	}
	if stream == "" {
		stream = strings.TrimSpace(raw.EmbedURL)
	}
	if stream == "" {
		stream = strings.TrimSpace(raw.URL)
	}

	year := raw.ReleaseYear
	if year == 0 && raw.Year != nil {
		year = parseAnyInt(raw.Year)
	}
	if year == 0 && raw.ReleaseDate != "" {
		parts := strings.Split(raw.ReleaseDate, "-")
		if len(parts) > 0 {
			if y, err := strconv.Atoi(parts[0]); err == nil {
				year = y
			}
		}
	}
	if year == 0 {
		year = time.Now().Year()
	}

	runtime := raw.RuntimeMin
	if runtime == 0 && raw.Runtime != nil {
		runtime = parseAnyInt(raw.Runtime)
	}
	if runtime == 0 && raw.Duration != nil {
		runtime = parseISODuration(fmt.Sprintf("%v", raw.Duration))
	}
	if runtime == 0 {
		runtime = 120
	}

	var genreNames []string
	if raw.Genres != nil {
		switch g := raw.Genres.(type) {
		case []any:
			for _, item := range g {
				if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
					genreNames = append(genreNames, strings.TrimSpace(s))
				} else if m, ok := item.(map[string]any); ok {
					if name, ok := m["name"].(string); ok && strings.TrimSpace(name) != "" {
						genreNames = append(genreNames, strings.TrimSpace(name))
					}
				}
			}
		case string:
			for _, part := range strings.Split(g, ",") {
				if t := strings.TrimSpace(part); t != "" {
					genreNames = append(genreNames, t)
				}
			}
		}
	}

	film := domain.Film{
		Title:       title,
		Slug:        slug,
		Synopsis:    synopsis,
		PosterURL:   poster,
		TrailerURL:  trailer,
		StreamURL:   stream,
		ReleaseYear: year,
		RuntimeMin:  runtime,
		Licensed:    true,
		PublishedAt: time.Now(),
	}

	return film, genreNames
}

var genreCache sync.Map

func upsertFilm(ctx context.Context, db *sql.DB, film domain.Film, genres []string) error {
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

	res, err := db.ExecContext(ctx, filmQuery,
		film.Slug, film.Title, film.Synopsis, film.PosterURL, film.TrailerURL, film.StreamURL,
		film.ReleaseYear, film.RuntimeMin, film.Licensed, film.PublishedAt,
	)
	if err != nil {
		return fmt.Errorf("upserting film record: %w", err)
	}

	var filmID int64
	filmID, err = res.LastInsertId()
	if err != nil || filmID == 0 {
		_ = db.QueryRowContext(ctx, "SELECT id FROM films WHERE slug = ?", film.Slug).Scan(&filmID)
	}

	// Link genres with in-memory caching
	for _, name := range genres {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		genreSlug := slugify(name)

		var genreID int64
		if cachedID, ok := genreCache.Load(genreSlug); ok {
			genreID = cachedID.(int64)
		} else {
			err := db.QueryRowContext(ctx, "SELECT id FROM genres WHERE slug = ?", genreSlug).Scan(&genreID)
			if err == sql.ErrNoRows {
				insertRes, err := db.ExecContext(ctx, "INSERT INTO genres (slug, name) VALUES (?, ?)", genreSlug, name)
				if err == nil {
					genreID, _ = insertRes.LastInsertId()
				}
			}
			if genreID > 0 {
				genreCache.Store(genreSlug, genreID)
			}
		}

		if genreID > 0 && filmID > 0 {
			_, _ = db.ExecContext(ctx,
				"INSERT IGNORE INTO film_genres (film_id, genre_id) VALUES (?, ?)",
				filmID, genreID,
			)
		}
	}

	return nil
}

func slugify(s string) string {
	s = strings.ToLower(s)
	reg := regexp.MustCompile("[^a-z0-9]+")
	s = reg.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func parseAnyInt(v any) int {
	switch val := v.(type) {
	case float64:
		return int(val)
	case int:
		return val
	case string:
		re := regexp.MustCompile(`\d+`)
		match := re.FindString(val)
		if match != "" {
			n, _ := strconv.Atoi(match)
			return n
		}
	}
	return 0
}

func ensureStreamURLColumn(ctx context.Context, db *sql.DB) error {
	var count int
	query := `SELECT COUNT(*) FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'films' AND COLUMN_NAME = 'stream_url'`
	if err := db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		_, err := db.ExecContext(ctx, "ALTER TABLE films ADD COLUMN stream_url VARCHAR(1000) NOT NULL DEFAULT '' AFTER trailer_url")
		if err != nil {
			return err
		}
		log.Println("✓ Added stream_url column to films table")
	}
	return nil
}

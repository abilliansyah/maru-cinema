package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

type idlixSeriesBrowseItem struct {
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

type idlixSeriesDetail struct {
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

type idlixSeasonDetail struct {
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

func ingestIDLIXSeries(ctx context.Context, db *sql.DB, startPage, pages, limit, delayMs, concurrency int) error {
	client := newBrowserClient()
	baseURL := "https://z2.idlixku.com"

	if startPage <= 0 {
		startPage = 1
	}
	if concurrency <= 0 {
		concurrency = 8
	}

	log.Printf("📺 Memulai Ingestion TV Series IDLIX: Mulai Hal=%d, Target Hal=%d (0=sampai selesai), Target Series=%d (0=unlimited), Workers=%d",
		startPage, pages, limit, concurrency)

	totalIngested := 0
	currentPage := startPage

	for {
		if pages > 0 && (currentPage-startPage) >= pages {
			break
		}
		if limit > 0 && totalIngested >= limit {
			break
		}

		browseURL := fmt.Sprintf("%s/api/series?page=%d", baseURL, currentPage)
		log.Printf("\n📄 [Series Hal %d] Mengambil daftar: %s", currentPage, browseURL)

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
					log.Printf("⚠ Halaman %d terkena rate limit (429). Menunggu 12s...", currentPage)
					time.Sleep(12 * time.Second)
					continue
				}
				resp.Body.Close()
				log.Printf("⚠ Halaman %d HTTP %d (percobaan %d/5)", currentPage, resp.StatusCode, attempt)
			}
			time.Sleep(3 * time.Second)
		}

		if resp == nil || resp.StatusCode != http.StatusOK {
			log.Printf("❌ Gagal memuat series halaman %d: %v", currentPage, reqErr)
			break
		}

		var browseResult struct {
			Data       []idlixSeriesBrowseItem `json:"data"`
			Pagination struct {
				TotalPages int `json:"totalPages"`
			} `json:"pagination"`
		}

		decodeErr := json.NewDecoder(resp.Body).Decode(&browseResult)
		resp.Body.Close()

		if decodeErr != nil || len(browseResult.Data) == 0 {
			log.Printf("ℹ Selesai: Tidak ada data series lagi di halaman %d.", currentPage)
			break
		}

		type job struct {
			idx  int
			item idlixSeriesBrowseItem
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

					mCtx, mCancel := context.WithTimeout(ctx, 6*time.Second)
					ser, seasons, genres, err := fetchIDLIXSeriesDetail(mCtx, client, baseURL, j.item)
					mCancel()

					if err != nil || ser.Title == "" {
						ser = buildSeriesFromBrowseItem(j.item)
					}

					seriesID, err := upsertSeries(ctx, db, ser, genres)
					if err != nil {
						log.Printf("  ✗ Gagal upsert series %s: %v", ser.Title, err)
						continue
					}

					// Upsert seasons & episodes
					for _, sn := range seasons {
						snID, err := upsertSeason(ctx, db, seriesID, sn)
						if err == nil && len(sn.Episodes) > 0 {
							for _, ep := range sn.Episodes {
								_ = upsertEpisode(ctx, db, seriesID, snID, ep)
							}
						}
					}

					mu.Lock()
					totalIngested++
					pageIngested++
					currTotal := totalIngested
					mu.Unlock()

					log.Printf("  [%4d] [Hal %d-%2d] ✓ Series: %-32s (%d) | S:%d E:%d",
						currTotal, currentPage, j.idx+1, ser.Title, ser.FirstAirYear, ser.NumberOfSeasons, ser.NumberOfEpisodes)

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

		log.Printf("✅ Selesai Series Hal %d: %d baru disimpan (Total: %d series)", currentPage, pageIngested, totalIngested)

		if browseResult.Pagination.TotalPages > 0 && currentPage >= browseResult.Pagination.TotalPages {
			log.Printf("🎉 Mencapai halaman terakhir series IDLIX (Total %d halaman).", browseResult.Pagination.TotalPages)
			break
		}

		currentPage++
		time.Sleep(1500 * time.Millisecond)
	}

	log.Printf("\n🎉 Ingestion Series Selesai! Berhasil menyimpan %d series ke MySQL.\n", totalIngested)
	return nil
}

func fetchIDLIXSeriesDetail(ctx context.Context, client *http.Client, baseURL string, item idlixSeriesBrowseItem) (domain.Series, []domain.Season, []string, error) {
	detailURL := fmt.Sprintf("%s/api/series/%s", baseURL, item.Slug)
	req, err := http.NewRequestWithContext(ctx, "GET", detailURL, nil)
	if err != nil {
		return domain.Series{}, nil, nil, err
	}
	setBrowserHeaders(req)
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := client.Do(req)
	if err != nil {
		return domain.Series{}, nil, nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Series{}, nil, nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var detail idlixSeriesDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return domain.Series{}, nil, nil, err
	}

	year := parseYear(detail.FirstAirDate)
	if year == 0 {
		year = parseYear(item.FirstAirDate)
	}

	poster := formatImagePath(detail.PosterPath)
	if poster == "" {
		poster = formatImagePath(item.PosterPath)
	}
	backdrop := formatImagePath(detail.BackdropPath)
	if backdrop == "" {
		backdrop = formatImagePath(item.BackdropPath)
	}

	voteAvg := detail.VoteAverage
	if voteAvg == "" {
		voteAvg = item.VoteAverage
	}
	numSeasons := detail.NumberOfSeasons
	if numSeasons <= 0 {
		numSeasons = item.NumberOfSeasons
	}
	numEps := detail.NumberOfEpisodes
	if numEps <= 0 {
		numEps = item.NumberOfEpisodes
	}

	ser := domain.Series{
		IDLIXID:          detail.ID,
		Slug:             detail.Slug,
		Title:            detail.Title,
		OriginalTitle:    detail.OriginalTitle,
		Overview:         detail.Overview,
		PosterPath:       poster,
		BackdropPath:     backdrop,
		FirstAirDate:     detail.FirstAirDate,
		FirstAirYear:     year,
		NumberOfSeasons:  numSeasons,
		NumberOfEpisodes: numEps,
		VoteAverage:      parseRating(voteAvg),
		TrailerURL:       detail.TrailerURL,
		StreamURL:        fmt.Sprintf("https://z2.idlixku.com/series/%s?play=1", detail.Slug),
		Licensed:         true,
		PublishedAt:      time.Now(),
	}

	var genreNames []string
	for _, g := range detail.Genres {
		if g.Name != "" {
			genreNames = append(genreNames, g.Name)
		}
	}
	if len(genreNames) == 0 {
		for _, g := range item.Genres {
			if g.Name != "" {
				genreNames = append(genreNames, g.Name)
			}
		}
	}

	var seasons []domain.Season
	for _, s := range detail.Seasons {
		sn := domain.Season{
			IDLIXSeasonID: s.ID,
			SeasonNumber:  s.SeasonNumber,
			Name:          s.Name,
			Overview:      s.Overview,
			PosterPath:    formatImagePath(s.PosterPath),
			AirDate:       s.AirDate,
			EpisodeCount:  s.EpisodeCount,
		}

		// Fetch season episodes
		epCtx, epCancel := context.WithTimeout(ctx, 3*time.Second)
		eps, _ := fetchSeasonEpisodes(epCtx, client, baseURL, detail.Slug, s.SeasonNumber)
		epCancel()
		sn.Episodes = eps

		seasons = append(seasons, sn)
	}

	return ser, seasons, genreNames, nil
}

func fetchSeasonEpisodes(ctx context.Context, client *http.Client, baseURL, seriesSlug string, seasonNum int) ([]domain.Episode, error) {
	url := fmt.Sprintf("%s/api/series/%s/season/%d", baseURL, seriesSlug, seasonNum)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	setBrowserHeaders(req)
	req.Header.Set("Accept", "application/json, text/plain, */*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	var data idlixSeasonDetail
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	var episodes []domain.Episode
	for _, ep := range data.Season.Episodes {
		episodes = append(episodes, domain.Episode{
			IDLIXEpisodeID: ep.ID,
			EpisodeNumber:  ep.EpisodeNumber,
			Name:           ep.Name,
			Overview:       ep.Overview,
			StillPath:      formatImagePath(ep.StillPath),
			AirDate:        ep.AirDate,
			RuntimeMin:     ep.Runtime,
			StreamURL:      fmt.Sprintf("https://z2.idlixku.com/series/%s?s=%d&e=%d", seriesSlug, seasonNum, ep.EpisodeNumber),
		})
	}
	return episodes, nil
}

func buildSeriesFromBrowseItem(item idlixSeriesBrowseItem) domain.Series {
	year := parseYear(item.FirstAirDate)
	return domain.Series{
		IDLIXID:          item.ID,
		Slug:             item.Slug,
		Title:            item.Title,
		PosterPath:       formatImagePath(item.PosterPath),
		BackdropPath:     formatImagePath(item.BackdropPath),
		FirstAirDate:     item.FirstAirDate,
		FirstAirYear:     year,
		NumberOfSeasons:  item.NumberOfSeasons,
		NumberOfEpisodes: item.NumberOfEpisodes,
		VoteAverage:      parseRating(item.VoteAverage),
		StreamURL:        fmt.Sprintf("https://z2.idlixku.com/series/%s?play=1", item.Slug),
		Licensed:         true,
		PublishedAt:      time.Now(),
	}
}

func parseRating(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0.0
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0.0
	}
	return v
}

func formatImagePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if strings.HasPrefix(path, "http") {
		return path
	}
	return "https://image.tmdb.org/t/p/w500" + path
}

func parseYear(dateStr string) int {
	if dateStr == "" {
		return time.Now().Year()
	}
	parts := strings.Split(dateStr, "-")
	if len(parts) > 0 {
		if y, err := strconv.Atoi(parts[0]); err == nil && y > 1900 {
			return y
		}
	}
	return time.Now().Year()
}

func upsertSeries(ctx context.Context, db *sql.DB, s domain.Series, genreNames []string) (int64, error) {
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

	res, err := db.ExecContext(ctx, query,
		s.IDLIXID, s.Slug, s.Title, s.OriginalTitle, s.Overview,
		s.PosterPath, s.BackdropPath, s.FirstAirDate, s.FirstAirYear,
		s.NumberOfSeasons, s.NumberOfEpisodes, s.VoteAverage,
		s.TrailerURL, s.StreamURL, 1, s.PublishedAt,
	)
	if err != nil {
		return 0, err
	}

	seriesID, err := res.LastInsertId()
	if err != nil || seriesID == 0 {
		// Fetch existing ID by slug
		_ = db.QueryRowContext(ctx, "SELECT id FROM series WHERE slug = ?", s.Slug).Scan(&seriesID)
	}

	if seriesID > 0 && len(genreNames) > 0 {
		for _, gName := range genreNames {
			gName = strings.TrimSpace(gName)
			if gName == "" {
				continue
			}
			genreSlug := slugify(gName)

			var genreID int64
			if cachedID, ok := genreCache.Load(genreSlug); ok {
				genreID = cachedID.(int64)
			} else {
				err := db.QueryRowContext(ctx, "SELECT id FROM genres WHERE slug = ?", genreSlug).Scan(&genreID)
				if err == sql.ErrNoRows {
					insertRes, err := db.ExecContext(ctx, "INSERT INTO genres (slug, name) VALUES (?, ?)", genreSlug, gName)
					if err == nil {
						genreID, _ = insertRes.LastInsertId()
					}
				}
				if genreID > 0 {
					genreCache.Store(genreSlug, genreID)
				}
			}

			if genreID > 0 {
				_, _ = db.ExecContext(ctx, `INSERT IGNORE INTO series_genres (series_id, genre_id) VALUES (?, ?)`, seriesID, genreID)
			}
		}
	}

	return seriesID, nil
}

func upsertSeason(ctx context.Context, db *sql.DB, seriesID int64, s domain.Season) (int64, error) {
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

	res, err := db.ExecContext(ctx, query,
		seriesID, s.IDLIXSeasonID, s.SeasonNumber, s.Name, s.Overview, s.PosterPath, s.AirDate, s.EpisodeCount,
	)
	if err != nil {
		return 0, err
	}

	snID, err := res.LastInsertId()
	if err != nil || snID == 0 {
		_ = db.QueryRowContext(ctx, "SELECT id FROM series_seasons WHERE series_id = ? AND season_number = ?", seriesID, s.SeasonNumber).Scan(&snID)
	}
	return snID, nil
}

func upsertEpisode(ctx context.Context, db *sql.DB, seriesID, seasonID int64, e domain.Episode) error {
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

	_, err := db.ExecContext(ctx, query,
		seriesID, seasonID, e.IDLIXEpisodeID, e.EpisodeNumber, e.Name, e.Overview, e.StillPath, e.AirDate, e.RuntimeMin, e.StreamURL,
	)
	return err
}

package idlix

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newTestMirrorManager(url string) *MirrorManager {
	return newMirrorManagerWithOptions([]string{url}, nil, false)
}

func TestCatalogSyncer_IncrementalStopsWhenPageAllKnown(t *testing.T) {
	var page1Hits atomic.Int32
	var page2Hits atomic.Int32
	var detailHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/movies":
			page := r.URL.Query().Get("page")
			if page == "1" {
				page1Hits.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": "1", "title": "Known One", "slug": "known-one", "releaseDate": "2025-01-01", "runtime": 110},
						{"id": "2", "title": "Known Two", "slug": "known-two", "releaseDate": "2025-02-01", "runtime": 120},
					},
					"pagination": map[string]any{"totalPages": 5},
				})
				return
			}
			page2Hits.Add(1)
			http.Error(w, "should not fetch page 2", http.StatusInternalServerError)
		default:
			detailHits.Add(1)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// Both slugs on page 1 already exist in films table.
	mock.ExpectQuery(`SELECT slug FROM films WHERE slug IN \(\?,\?\)`).
		WithArgs("known-one", "known-two").
		WillReturnRows(sqlmock.NewRows([]string{"slug"}).AddRow("known-one").AddRow("known-two"))

	mm := newTestMirrorManager(srv.URL)
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 0)
	syncer.SetHTTPClient(srv.Client())

	res := syncer.RunSync(context.Background(), SyncOptions{
		Target:    "movies",
		Mode:      "incremental",
		StartPage: 1,
		Pages:     3,
	})

	if res.Error != "" {
		t.Fatalf("unexpected sync error: %s", res.Error)
	}
	if res.PagesScanned != 1 {
		t.Errorf("PagesScanned = %d, want 1", res.PagesScanned)
	}
	if res.MoviesAdded != 0 {
		t.Errorf("MoviesAdded = %d, want 0", res.MoviesAdded)
	}
	if page1Hits.Load() != 1 {
		t.Errorf("page 1 hits = %d, want 1", page1Hits.Load())
	}
	if page2Hits.Load() != 0 {
		t.Errorf("page 2 hits = %d, want 0 (incremental should stop early)", page2Hits.Load())
	}
	if detailHits.Load() != 0 {
		t.Errorf("detail hits = %d, want 0", detailHits.Load())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

func TestCatalogSyncer_IncrementalUpsertsNewMoviesAndContinues(t *testing.T) {
	var page1Hits atomic.Int32
	var page2Hits atomic.Int32
	var detailHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/movies":
			page := r.URL.Query().Get("page")
			switch page {
			case "1":
				page1Hits.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": "10", "title": "Brand New Film", "slug": "brand-new-film", "posterPath": "/new.jpg", "releaseDate": "2026-05-10", "runtime": 135},
						{"id": "11", "title": "Existing Film", "slug": "existing-film", "posterPath": "/old.jpg", "releaseDate": "2024-03-01", "runtime": 100},
					},
					"pagination": map[string]any{"totalPages": 5},
				})
			case "2":
				page2Hits.Add(1)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []map[string]any{
						{"id": "12", "title": "Older Known", "slug": "older-known", "releaseDate": "2023-01-01", "runtime": 95},
					},
					"pagination": map[string]any{"totalPages": 5},
				})
			default:
				http.Error(w, "unexpected page", http.StatusInternalServerError)
			}
		case "/api/movies/brand-new-film":
			detailHits.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"title":       "Brand New Film",
				"slug":        "brand-new-film",
				"overview":    "An exciting new release.",
				"posterPath":  "/new.jpg",
				"releaseDate": "2026-05-10",
				"runtime":     135,
				"trailerUrl":  "https://www.youtube.com/watch?v=abc123",
				"genres": []map[string]any{
					{"name": "Action"},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	// Page 1: "existing-film" is known, "brand-new-film" is new.
	mock.ExpectQuery(`SELECT slug FROM films WHERE slug IN \(\?,\?\)`).
		WithArgs("brand-new-film", "existing-film").
		WillReturnRows(sqlmock.NewRows([]string{"slug"}).AddRow("existing-film"))

	// Upsert brand-new-film
	mock.ExpectExec(`INSERT INTO films`).
		WithArgs(
			"brand-new-film",
			"Brand New Film",
			"An exciting new release.",
			"https://image.tmdb.org/t/p/w500/new.jpg",
			"https://www.youtube.com/embed/abc123",
			srv.URL+"/movie/brand-new-film",
			2026,
			135,
			true,
			sqlmock.AnyArg(),
		).
		WillReturnResult(sqlmock.NewResult(42, 1))

	// Genre lookup & link for Action
	mock.ExpectQuery(`SELECT id FROM genres WHERE slug = \?`).
		WithArgs("action").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	mock.ExpectExec(`INSERT IGNORE INTO film_genres`).
		WithArgs(int64(42), int64(7)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	// Page 2: all known -> stop early
	mock.ExpectQuery(`SELECT slug FROM films WHERE slug IN \(\?\)`).
		WithArgs("older-known").
		WillReturnRows(sqlmock.NewRows([]string{"slug"}).AddRow("older-known"))

	mm := newTestMirrorManager(srv.URL)
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 0)
	syncer.SetHTTPClient(srv.Client())

	res := syncer.RunSync(context.Background(), SyncOptions{
		Target:    "movies",
		Mode:      "incremental",
		StartPage: 1,
		Pages:     5,
	})

	if res.Error != "" {
		t.Fatalf("unexpected sync error: %s", res.Error)
	}
	if res.MoviesAdded != 1 {
		t.Errorf("MoviesAdded = %d, want 1", res.MoviesAdded)
	}
	if res.MoviesUpdated != 0 {
		t.Errorf("MoviesUpdated = %d, want 0", res.MoviesUpdated)
	}
	if res.PagesScanned != 2 {
		t.Errorf("PagesScanned = %d, want 2", res.PagesScanned)
	}
	if page1Hits.Load() != 1 || page2Hits.Load() != 1 {
		t.Errorf("expected 1 hit each for page 1 and page 2, got p1=%d p2=%d", page1Hits.Load(), page2Hits.Load())
	}
	if detailHits.Load() != 1 {
		t.Errorf("detailHits = %d, want 1", detailHits.Load())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

func TestCatalogSyncer_ConcurrencyGuardReturnsErrSyncAlreadyRunning(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-started:
		default:
			close(started)
		}
		<-release
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       []any{},
			"pagination": map[string]any{"totalPages": 1},
		})
	}))
	defer srv.Close()

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mm := newTestMirrorManager(srv.URL)
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 0)
	syncer.SetHTTPClient(srv.Client())

	// First trigger starts async sync
	if err := syncer.TriggerSync(context.Background(), SyncOptions{Target: "movies", Mode: "incremental", StartPage: 1, Pages: 1}); err != nil {
		t.Fatalf("first TriggerSync returned unexpected error: %v", err)
	}

	// Wait until the first sync is actively inside the HTTP request
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first sync to start")
	}

	// Second trigger while running MUST return ErrSyncAlreadyRunning
	err = syncer.TriggerSync(context.Background(), SyncOptions{Target: "movies", Mode: "incremental", StartPage: 1, Pages: 1})
	if !errors.Is(err, ErrSyncAlreadyRunning) {
		t.Errorf("second TriggerSync error = %v, want ErrSyncAlreadyRunning", err)
	}

	// Status should report running=true
	st := syncer.GetStatus(context.Background())
	if !st.Running {
		t.Error("expected status.Running to be true while sync is in progress")
	}

	// Release the blocked request and wait for sync to finish
	close(release)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !syncer.GetStatus(context.Background()).Running {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if syncer.GetStatus(context.Background()).Running {
		t.Fatal("expected sync to finish after releasing request")
	}
}

func TestCatalogSyncer_StartStopsCleanlyOnContextCancel(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data":       []any{},
			"pagination": map[string]any{"totalPages": 1},
		})
	}))
	defer srv.Close()

	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mm := newTestMirrorManager(srv.URL)
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 50*time.Millisecond)
	syncer.SetHTTPClient(srv.Client())
	syncer.SetInitialDelay(15 * time.Millisecond)

	ctx, cancel := context.WithCancel(context.Background())
	syncer.Start(ctx)

	// Wait until at least one auto-sync cycle has executed
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if hits.Load() >= 1 && syncer.GetStatus(context.Background()).LastResult != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if hits.Load() < 1 {
		cancel()
		t.Fatal("expected background auto-sync to run at least once")
	}

	// Cancel context and verify background loop stops cleanly
	cancel()
	select {
	case <-syncer.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("expected Start background goroutine to exit cleanly on context cancel")
	}
}

func TestCatalogSyncer_GetStatusReturnsCounts(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM films WHERE licensed = 1`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(driver.Value(125)))
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM series`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(driver.Value(48)))

	mm := newTestMirrorManager("http://example.invalid")
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 0)
	status := syncer.GetStatus(context.Background())

	if status.CatalogCounts.Films != 125 {
		t.Errorf("CatalogCounts.Films = %d, want 125", status.CatalogCounts.Films)
	}
	if status.CatalogCounts.Series != 48 {
		t.Errorf("CatalogCounts.Series = %d, want 48", status.CatalogCounts.Series)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

func TestParseIDLIXURL(t *testing.T) {
	tests := []struct {
		name      string
		raw       string
		wantType  string
		wantSlug  string
		wantValid bool
	}{
		{
			name:      "valid movie URL",
			raw:       "https://z3.idlixku.com/movie/dune-part-two-2024",
			wantType:  "film",
			wantSlug:  "dune-part-two-2024",
			wantValid: true,
		},
		{
			name:      "valid movie URL with trailing slash and query",
			raw:       "http://idlix.example.com/movie/Inception-2010/?ref=home",
			wantType:  "film",
			wantSlug:  "Inception-2010",
			wantValid: true,
		},
		{
			name:      "valid series URL",
			raw:       "https://z3.idlixku.com/series/breaking-bad-2008/",
			wantType:  "series",
			wantSlug:  "breaking-bad-2008",
			wantValid: true,
		},
		{
			name:      "empty string rejected",
			raw:       "   ",
			wantValid: false,
		},
		{
			name:      "non-http scheme rejected",
			raw:       "ftp://z3.idlixku.com/movie/dune-2024",
			wantValid: false,
		},
		{
			name:      "unsupported path rejected",
			raw:       "https://z3.idlixku.com/genre/action",
			wantValid: false,
		},
		{
			name:      "extra path segments rejected",
			raw:       "https://z3.idlixku.com/movie/dune-2024/watch",
			wantValid: false,
		},
		{
			name:      "invalid slug characters rejected",
			raw:       "https://z3.idlixku.com/movie/bad_slug!",
			wantValid: false,
		},
		{
			name:      "missing slug rejected",
			raw:       "https://z3.idlixku.com/series/",
			wantValid: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotType, gotSlug, ok := ParseIDLIXURL(tc.raw)
			if ok != tc.wantValid {
				t.Fatalf("ParseIDLIXURL(%q) ok = %v, want %v", tc.raw, ok, tc.wantValid)
			}
			if gotType != tc.wantType || gotSlug != tc.wantSlug {
				t.Errorf("ParseIDLIXURL(%q) = (%q, %q), want (%q, %q)", tc.raw, gotType, gotSlug, tc.wantType, tc.wantSlug)
			}
		})
	}
}

func TestCatalogSyncer_SearchIDLIX_MarksAlreadyInDBAndHandlesEmpty(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/search" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Accept") == "" || r.Header.Get("Referer") == "" {
			http.Error(w, "missing required headers", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("q") {
		case "dune":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"results": []map[string]any{
					{
						"contentType": "movie",
						"title":       "Dune: Part Two",
						"slug":        "dune-part-two",
						"overview":    "Paul Atreides unites with the Fremen.",
						"posterPath":  "/dune2.jpg",
						"releaseDate": "2024-03-01",
						"voteAverage": 8.4,
					},
					{
						"contentType":  "tv_series",
						"title":        "Dune: Prophecy",
						"slug":         "dune-prophecy",
						"overview":     "Origins of the Bene Gesserit.",
						"posterPath":   "/prophecy.jpg",
						"firstAirDate": "2024-11-17",
						"voteAverage":  "7.3",
					},
				},
			})
		case "empty":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"results": []any{},
			})
		case "movies-only":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"results": []map[string]any{
					{
						"contentType": "movie",
						"title":       "Solo Movie",
						"slug":        "solo-movie",
						"releaseDate": "2025-01-15",
						"voteAverage": "6.5",
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mm := newTestMirrorManager(srv.URL)
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 0)
	syncer.SetHTTPClient(srv.Client())

	t.Run("blank query returns ErrInvalidImportInput", func(t *testing.T) {
		_, err := syncer.SearchIDLIX(context.Background(), "   ")
		if !errors.Is(err, ErrInvalidImportInput) {
			t.Fatalf("expected ErrInvalidImportInput, got %v", err)
		}
	})

	t.Run("marks existing films and series from DB", func(t *testing.T) {
		mock.ExpectQuery(`SELECT slug FROM films WHERE slug IN \(\?\)`).
			WithArgs("dune-part-two").
			WillReturnRows(sqlmock.NewRows([]string{"slug"}).AddRow("dune-part-two"))
		mock.ExpectQuery(`SELECT slug FROM series WHERE slug IN \(\?\)`).
			WithArgs("dune-prophecy").
			WillReturnRows(sqlmock.NewRows([]string{"slug"}))

		results, err := syncer.SearchIDLIX(context.Background(), "dune")
		if err != nil {
			t.Fatalf("SearchIDLIX error: %v", err)
		}
		if len(results) != 2 {
			t.Fatalf("len(results) = %d, want 2", len(results))
		}

		if results[0].MediaType != "film" || results[0].Slug != "dune-part-two" || !results[0].AlreadyInDB {
			t.Errorf("unexpected film result: %+v", results[0])
		}
		if results[0].ReleaseYear != 2024 || results[0].Rating != 8.4 || results[0].PosterURL != "https://image.tmdb.org/t/p/w500/dune2.jpg" {
			t.Errorf("unexpected film metadata: %+v", results[0])
		}

		if results[1].MediaType != "series" || results[1].Slug != "dune-prophecy" || results[1].AlreadyInDB {
			t.Errorf("unexpected series result: %+v", results[1])
		}
		if results[1].ReleaseYear != 2024 || results[1].Rating != 7.3 {
			t.Errorf("unexpected series metadata: %+v", results[1])
		}
	})

	t.Run("empty results returns non-nil slice and executes no SQL", func(t *testing.T) {
		results, err := syncer.SearchIDLIX(context.Background(), "empty")
		if err != nil {
			t.Fatalf("SearchIDLIX error: %v", err)
		}
		if results == nil || len(results) != 0 {
			t.Fatalf("expected non-nil empty slice, got %#v", results)
		}
		raw, err := json.Marshal(results)
		if err != nil || string(raw) != "[]" {
			t.Errorf("expected JSON [], got %s (err=%v)", string(raw), err)
		}
	})

	t.Run("movies-only skips series SQL IN query", func(t *testing.T) {
		mock.ExpectQuery(`SELECT slug FROM films WHERE slug IN \(\?\)`).
			WithArgs("solo-movie").
			WillReturnRows(sqlmock.NewRows([]string{"slug"}))

		results, err := syncer.SearchIDLIX(context.Background(), "movies-only")
		if err != nil {
			t.Fatalf("SearchIDLIX error: %v", err)
		}
		if len(results) != 1 || results[0].AlreadyInDB {
			t.Errorf("unexpected results: %+v", results)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

func TestCatalogSyncer_ImportItem_MovieAndInvalidInput(t *testing.T) {
	var outboundHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		outboundHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/movies/interstellar-2014":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"title":       "Interstellar",
				"slug":        "interstellar-2014",
				"overview":    "Explorers travel through a wormhole in space.",
				"posterPath":  "/interstellar.jpg",
				"releaseDate": "2014-11-07",
				"runtime":     169,
				"trailerUrl":  "https://youtu.be/zSWdZVtXT7E",
				"genres": []map[string]any{
					{"name": "Sci-Fi"},
				},
			})
		case "/api/series/dark-2017":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":               "ser-99",
				"title":            "Dark",
				"originalTitle":    "Dark",
				"slug":             "dark-2017",
				"overview":         "A missing child sets four families on a frantic hunt.",
				"posterPath":       "/dark.jpg",
				"backdropPath":     "/dark-bg.jpg",
				"firstAirDate":     "2017-12-01",
				"numberOfSeasons":  1,
				"numberOfEpisodes": 1,
				"voteAverage":      "8.7",
				"genres":           []map[string]any{{"name": "Mystery"}},
				"seasons": []map[string]any{
					{
						"id":           "sn-1",
						"seasonNumber": 1,
						"name":         "Season 1",
						"episodeCount": 1,
					},
				},
			})
		case "/api/series/dark-2017/season/1":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"season": map[string]any{
					"episodes": []map[string]any{
						{
							"id":            "ep-1",
							"episodeNumber": 1,
							"name":          "Secrets",
							"overview":      "In 2019, a local boy's disappearance stokes fear.",
							"stillPath":     "/ep1.jpg",
							"airDate":       "2017-12-01",
							"runtime":       52,
						},
					},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mm := newTestMirrorManager(srv.URL)
	defer mm.Close()

	syncer := NewCatalogSyncer(db, mm, 0)
	syncer.SetHTTPClient(srv.Client())

	t.Run("invalid inputs return ErrInvalidImportInput without HTTP calls", func(t *testing.T) {
		invalidCases := []struct {
			mediaType string
			slugOrURL string
		}{
			{"film", ""},
			{"anime", "interstellar-2014"},
			{"film", "bad_slug!"},
			{"", "https://z3.idlixku.com/invalid/path"},
			{"film", "ftp://z3.idlixku.com/movie/interstellar-2014"},
		}
		for _, tc := range invalidCases {
			_, err := syncer.ImportItem(context.Background(), tc.mediaType, tc.slugOrURL)
			if !errors.Is(err, ErrInvalidImportInput) {
				t.Errorf("ImportItem(%q, %q) err = %v, want ErrInvalidImportInput", tc.mediaType, tc.slugOrURL, err)
			}
		}
		if outboundHits.Load() != 0 {
			t.Errorf("expected 0 outbound HTTP calls for invalid inputs, got %d", outboundHits.Load())
		}
	})

	t.Run("imports movie by IDLIX URL", func(t *testing.T) {
		mock.ExpectExec(`INSERT INTO films`).
			WithArgs(
				"interstellar-2014",
				"Interstellar",
				"Explorers travel through a wormhole in space.",
				"https://image.tmdb.org/t/p/w500/interstellar.jpg",
				"https://www.youtube.com/embed/zSWdZVtXT7E",
				srv.URL+"/movie/interstellar-2014",
				2014,
				169,
				true,
				sqlmock.AnyArg(),
			).
			WillReturnResult(sqlmock.NewResult(101, 1))
		mock.ExpectQuery(`SELECT id FROM genres WHERE slug = \?`).
			WithArgs("sci-fi").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(12))
		mock.ExpectExec(`INSERT IGNORE INTO film_genres`).
			WithArgs(int64(101), int64(12)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		res, err := syncer.ImportItem(context.Background(), "", "https://z3.idlixku.com/movie/interstellar-2014/")
		if err != nil {
			t.Fatalf("ImportItem movie error: %v", err)
		}
		if res.MediaType != "film" || res.Slug != "interstellar-2014" || res.Title != "Interstellar" || res.PosterURL != "https://image.tmdb.org/t/p/w500/interstellar.jpg" {
			t.Errorf("unexpected ImportResult: %+v", res)
		}
	})

	t.Run("imports series by explicit mediaType and slug with seasons and episodes", func(t *testing.T) {
		mock.ExpectExec(`INSERT INTO series `).
			WithArgs(
				"ser-99",
				"dark-2017",
				"Dark",
				"Dark",
				"A missing child sets four families on a frantic hunt.",
				"https://image.tmdb.org/t/p/w500/dark.jpg",
				"https://image.tmdb.org/t/p/w500/dark-bg.jpg",
				"2017-12-01",
				2017,
				1,
				1,
				8.7,
				"",
				srv.URL+"/series/dark-2017",
				1,
				sqlmock.AnyArg(),
			).
			WillReturnResult(sqlmock.NewResult(201, 1))
		mock.ExpectQuery(`SELECT id FROM genres WHERE slug = \?`).
			WithArgs("mystery").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(15))
		mock.ExpectExec(`INSERT IGNORE INTO series_genres`).
			WithArgs(int64(201), int64(15)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`INSERT INTO series_seasons`).
			WithArgs(int64(201), "sn-1", 1, "Season 1", "", "", "", 1).
			WillReturnResult(sqlmock.NewResult(301, 1))
		mock.ExpectExec(`INSERT INTO series_episodes`).
			WithArgs(
				int64(201),
				int64(301),
				"ep-1",
				1,
				"Secrets",
				"In 2019, a local boy's disappearance stokes fear.",
				"https://image.tmdb.org/t/p/w500/ep1.jpg",
				"2017-12-01",
				52,
				srv.URL+"/series/dark-2017?s=1&e=1",
			).
			WillReturnResult(sqlmock.NewResult(401, 1))

		res, err := syncer.ImportItem(context.Background(), "series", "dark-2017")
		if err != nil {
			t.Fatalf("ImportItem series error: %v", err)
		}
		if res.MediaType != "series" || res.Slug != "dark-2017" || res.Title != "Dark" || res.PosterURL != "https://image.tmdb.org/t/p/w500/dark.jpg" {
			t.Errorf("unexpected ImportResult: %+v", res)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet SQL expectations: %v", err)
	}
}

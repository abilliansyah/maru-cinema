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

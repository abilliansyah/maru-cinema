package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubFilmRepo struct {
	films            []domain.Film
	genres           []domain.GenreWithCount
	related          []domain.Film
	lastGenresType   string
	lastRelatedID    int64
	lastRelatedLimit int
	err              error
	countCalls       int
}

func (s *stubFilmRepo) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	if s.err != nil {
		return domain.Film{}, s.err
	}
	for _, f := range s.films {
		if f.Slug == slug {
			return f, nil
		}
	}
	return domain.Film{}, domain.ErrFilmNotFound
}

func (s *stubFilmRepo) ByID(ctx context.Context, id int64) (domain.Film, error) {
	for _, f := range s.films {
		if f.ID == id {
			return f, nil
		}
	}
	return domain.Film{}, domain.ErrFilmNotFound
}

func (s *stubFilmRepo) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.films, nil
}

func (s *stubFilmRepo) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	s.countCalls++
	return len(s.films), nil
}

func (s *stubFilmRepo) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return s.films, nil
}

func (s *stubFilmRepo) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	s.lastGenresType = mediaType
	if s.err != nil {
		return nil, s.err
	}
	return s.genres, nil
}

func (s *stubFilmRepo) Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error) {
	s.lastRelatedID = filmID
	s.lastRelatedLimit = limit
	if s.err != nil {
		return nil, s.err
	}
	return s.related, nil
}

func TestCatalogHandler_GetFilm(t *testing.T) {
	sampleFilm := domain.Film{
		ID:          1,
		Slug:        "inception-2010",
		Title:       "Inception",
		Synopsis:    "A thief who steals corporate secrets...",
		ReleaseYear: 2010,
		VoteAverage: 8.8,
		Licensed:    true,
		PublishedAt: time.Now(),
	}

	repo := &stubFilmRepo{films: []domain.Film{sampleFilm}}
	catalogSvc := service.NewCatalogService(repo)
	h := handler.NewCatalogHandler(catalogSvc)

	r := chi.NewRouter()
	h.Routes(r)

	t.Run("found film returns 200 OK", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/inception-2010", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		const wantCC = "public, max-age=60, stale-while-revalidate=300"
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
	})

	t.Run("non-existent film returns 404 Not Found", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/non-existent", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
	})
}

func TestCatalogHandler_ListFilms(t *testing.T) {
	sampleFilms := []domain.Film{
		{
			ID:          1,
			Slug:        "film-1",
			Title:       "Film 1",
			ReleaseYear: 2024,
			Licensed:    true,
			PublishedAt: time.Now(),
		},
		{
			ID:          2,
			Slug:        "film-2",
			Title:       "Film 2",
			ReleaseYear: 2023,
			Licensed:    true,
			PublishedAt: time.Now(),
		},
	}

	repo := &stubFilmRepo{films: sampleFilms}
	catalogSvc := service.NewCatalogService(repo)
	h := handler.NewCatalogHandler(catalogSvc)

	r := chi.NewRouter()
	h.Routes(r)

	req := httptest.NewRequest(http.MethodGet, "/films", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	totalHeader := rec.Header().Get("X-Total-Count")
	if totalHeader != "2" {
		t.Errorf("X-Total-Count = %q, want %q", totalHeader, "2")
	}
}

func TestCatalogHandler_ListFilms_SkipTotal(t *testing.T) {
	sampleFilms := []domain.Film{
		{
			ID:          1,
			Slug:        "film-1",
			Title:       "Film 1",
			ReleaseYear: 2024,
			Licensed:    true,
			PublishedAt: time.Now(),
		},
	}
	const wantCC = "public, max-age=60, stale-while-revalidate=300"

	t.Run("skip_total=1 skips CountFilms and omits X-Total-Count", func(t *testing.T) {
		repo := &stubFilmRepo{films: sampleFilms}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films?skip_total=1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if repo.countCalls != 0 {
			t.Errorf("Count calls = %d, want 0", repo.countCalls)
		}
		if got := rec.Header().Get("X-Total-Count"); got != "" {
			t.Errorf("X-Total-Count = %q, want empty", got)
		}
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
	})

	t.Run("default calls CountFilms, sets X-Total-Count and Cache-Control", func(t *testing.T) {
		repo := &stubFilmRepo{films: sampleFilms}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if repo.countCalls != 1 {
			t.Errorf("Count calls = %d, want 1", repo.countCalls)
		}
		if got := rec.Header().Get("X-Total-Count"); got != "1" {
			t.Errorf("X-Total-Count = %q, want %q", got, "1")
		}
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
	})
}

func TestCatalogHandler_ListGenres(t *testing.T) {
	const wantCC = "public, max-age=300, stale-while-revalidate=600"

	t.Run("GET /genres?type=film returns 200 JSON array and Cache-Control", func(t *testing.T) {
		repo := &stubFilmRepo{
			genres: []domain.GenreWithCount{
				{Slug: "action", Name: "Action", Count: 12},
				{Slug: "drama", Name: "Drama", Count: 8},
			},
		}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/genres?type=film", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
		if repo.lastGenresType != "film" {
			t.Errorf("lastGenresType = %q, want %q", repo.lastGenresType, "film")
		}
		var got []domain.GenreWithCount
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("failed to decode genres: %v", err)
		}
		if len(got) != 2 || got[0].Slug != "action" || got[0].Count != 12 {
			t.Errorf("unexpected genres: %+v", got)
		}
	})

	t.Run("empty genres returns non-nil JSON array []", func(t *testing.T) {
		repo := &stubFilmRepo{genres: nil}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/genres?type=series", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if repo.lastGenresType != "series" {
			t.Errorf("lastGenresType = %q, want %q", repo.lastGenresType, "series")
		}
		if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
			t.Errorf("body = %q, want %q", body, "[]")
		}
	})
}

func TestCatalogHandler_Related_200And404(t *testing.T) {
	const wantCC = "public, max-age=300, stale-while-revalidate=600"

	t.Run("200 returns related films with Cache-Control", func(t *testing.T) {
		repo := &stubFilmRepo{
			films: []domain.Film{
				{ID: 1, Slug: "inception-2010", Title: "Inception", Licensed: true, PublishedAt: time.Now()},
			},
			related: []domain.Film{
				{
					ID:          2,
					Slug:        "interstellar-2014",
					Title:       "Interstellar",
					ReleaseYear: 2014,
					VoteAverage: 8.6,
					Licensed:    true,
					PublishedAt: time.Now(),
					Genres:      []domain.Genre{{ID: 1, Slug: "sci-fi", Name: "Sci-Fi"}},
				},
			},
		}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films/inception-2010/related?limit=6", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
		if repo.lastRelatedLimit != 6 {
			t.Errorf("lastRelatedLimit = %d, want 6", repo.lastRelatedLimit)
		}
		var got []map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if len(got) != 1 || got[0]["slug"] != "interstellar-2014" {
			t.Errorf("unexpected response: %+v", got)
		}
	})

	t.Run("200 returns non-nil [] when no related films", func(t *testing.T) {
		repo := &stubFilmRepo{
			films:   []domain.Film{{ID: 1, Slug: "no-genres", Title: "No Genres", Licensed: true, PublishedAt: time.Now()}},
			related: nil,
		}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films/no-genres/related", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
		}
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
		if body := strings.TrimSpace(rec.Body.String()); body != "[]" {
			t.Errorf("body = %q, want %q", body, "[]")
		}
	})

	t.Run("404 when slug not found and no Cache-Control", func(t *testing.T) {
		repo := &stubFilmRepo{films: nil}
		h := handler.NewCatalogHandler(service.NewCatalogService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/films/unknown/related", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
		}
		if got := rec.Header().Get("Cache-Control"); got != "" {
			t.Errorf("Cache-Control on 404 = %q, want empty", got)
		}
	})
}

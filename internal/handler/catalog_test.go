package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubFilmRepo struct {
	films []domain.Film
	err   error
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
	return len(s.films), nil
}

func (s *stubFilmRepo) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return s.films, nil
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

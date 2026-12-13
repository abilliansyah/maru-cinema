package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubWatchlistRepo struct {
	series        map[string]bool
	seriesCatalog []domain.Series
}

func (s *stubWatchlistRepo) Add(ctx context.Context, userID, filmID int64, at time.Time) error {
	return nil
}
func (s *stubWatchlistRepo) Remove(ctx context.Context, userID, filmID int64) error {
	return nil
}
func (s *stubWatchlistRepo) List(ctx context.Context, userID int64) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubWatchlistRepo) AddSeries(ctx context.Context, userID, seriesID int64, at time.Time) error {
	if s.series == nil {
		s.series = make(map[string]bool)
	}
	for _, ser := range s.seriesCatalog {
		if ser.ID == seriesID {
			if s.series[ser.Slug] {
				return domain.ErrAlreadyInWatchlist
			}
			s.series[ser.Slug] = true
			return nil
		}
	}
	return domain.ErrSeriesNotFound
}
func (s *stubWatchlistRepo) RemoveSeries(ctx context.Context, userID, seriesID int64) error {
	for _, ser := range s.seriesCatalog {
		if ser.ID == seriesID {
			if !s.series[ser.Slug] {
				return domain.ErrNotInWatchlist
			}
			delete(s.series, ser.Slug)
			return nil
		}
	}
	return domain.ErrNotInWatchlist
}
func (s *stubWatchlistRepo) ListSeries(ctx context.Context, userID int64) ([]domain.Series, error) {
	var out []domain.Series
	for _, ser := range s.seriesCatalog {
		if s.series[ser.Slug] {
			out = append(out, ser)
		}
	}
	return out, nil
}

type stubFilmRepoForWLHandler struct{}

func (s *stubFilmRepoForWLHandler) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubFilmRepoForWLHandler) ByID(ctx context.Context, id int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubFilmRepoForWLHandler) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubFilmRepoForWLHandler) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	return 0, nil
}
func (s *stubFilmRepoForWLHandler) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubFilmRepoForWLHandler) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (s *stubFilmRepoForWLHandler) Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error) {
	return nil, nil
}

type stubSeriesRepoForWLHandler struct {
	items map[string]domain.Series
}

func (s *stubSeriesRepoForWLHandler) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	ser, ok := s.items[slug]
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return ser, nil
}
func (s *stubSeriesRepoForWLHandler) ByID(ctx context.Context, id int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (s *stubSeriesRepoForWLHandler) List(ctx context.Context, filter service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWLHandler) Count(ctx context.Context, filter service.SeriesFilter) (int, error) {
	return 0, nil
}
func (s *stubSeriesRepoForWLHandler) GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWLHandler) GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWLHandler) GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWLHandler) GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (s *stubSeriesRepoForWLHandler) SaveSeason(ctx context.Context, seriesID int64, sn domain.Season) (int64, error) {
	return 0, nil
}
func (s *stubSeriesRepoForWLHandler) SaveEpisode(ctx context.Context, seriesID, seasonID int64, e domain.Episode) error {
	return nil
}
func (s *stubSeriesRepoForWLHandler) SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error {
	return nil
}
func (s *stubSeriesRepoForWLHandler) UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error {
	return nil
}
func (s *stubSeriesRepoForWLHandler) Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
	return nil, nil
}

type stubClockForWLHandler struct{}

func (stubClockForWLHandler) Now() time.Time { return time.Unix(1700000000, 0) }

func TestWatchlistHandler_Series(t *testing.T) {
	bb := domain.Series{ID: 10, Slug: "breaking-bad", Title: "Breaking Bad", FirstAirYear: 2008}
	repo := &stubWatchlistRepo{
		seriesCatalog: []domain.Series{bb},
	}
	seriesRepo := &stubSeriesRepoForWLHandler{
		items: map[string]domain.Series{"breaking-bad": bb},
	}
	svc := service.NewWatchlistService(repo, &stubFilmRepoForWLHandler{}, seriesRepo, stubClockForWLHandler{})
	h := NewWatchlistHandler(svc)

	t.Run("GET /watchlist/series requires authentication", func(t *testing.T) {
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/watchlist/series", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	r := chi.NewRouter()
	r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
	h.Routes(r)

	t.Run("POST /watchlist/series/{slug} adds series and returns 204", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/watchlist/series/breaking-bad", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNoContent, rec.Body.String())
		}
	})

	t.Run("POST /watchlist/series/{slug} duplicate returns 409", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/watchlist/series/breaking-bad", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusConflict, rec.Body.String())
		}
	})

	t.Run("POST /watchlist/series/{slug} unknown series returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/watchlist/series/unknown", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})

	t.Run("GET /watchlist/series returns saved series", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/watchlist/series", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		var got []domain.Series
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if len(got) != 1 || got[0].Slug != "breaking-bad" {
			t.Fatalf("got %+v, want 1 series 'breaking-bad'", got)
		}
	})

	t.Run("DELETE /watchlist/series/{slug} removes series and returns 204", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/watchlist/series/breaking-bad", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNoContent, rec.Body.String())
		}
	})

	t.Run("DELETE /watchlist/series/{slug} when not in watchlist returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/watchlist/series/breaking-bad", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
	})
}

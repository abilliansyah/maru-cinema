package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubSeriesRepo struct {
	bySlugFn         func(ctx context.Context, slug string) (domain.Series, error)
	getSeasonsFn     func(ctx context.Context, seriesID int64) ([]domain.Season, error)
	relatedFn        func(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error)
	lastFilter       service.SeriesFilter
	lastRelatedLimit int
}

func (s *stubSeriesRepo) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	if s.bySlugFn != nil {
		return s.bySlugFn(ctx, slug)
	}
	return domain.Series{}, domain.ErrSeriesNotFound
}

func (s *stubSeriesRepo) ByID(ctx context.Context, id int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}

func (s *stubSeriesRepo) List(ctx context.Context, filter service.SeriesFilter) ([]domain.Series, error) {
	s.lastFilter = filter
	return nil, nil
}

func (s *stubSeriesRepo) Count(ctx context.Context, filter service.SeriesFilter) (int, error) {
	return 0, nil
}

func (s *stubSeriesRepo) GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error) {
	if s.getSeasonsFn != nil {
		return s.getSeasonsFn(ctx, seriesID)
	}
	return nil, nil
}

func (s *stubSeriesRepo) GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error) {
	return nil, nil
}

func (s *stubSeriesRepo) GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error) {
	return nil, nil
}

func (s *stubSeriesRepo) GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	return domain.Episode{}, nil
}

func (s *stubSeriesRepo) SaveSeason(ctx context.Context, seriesID int64, season domain.Season) (int64, error) {
	return 0, nil
}

func (s *stubSeriesRepo) SaveEpisode(ctx context.Context, seriesID, seasonID int64, e domain.Episode) error {
	return nil
}

func (s *stubSeriesRepo) SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error {
	return nil
}

func (s *stubSeriesRepo) UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error {
	return nil
}

func (s *stubSeriesRepo) Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
	s.lastRelatedLimit = limit
	if s.relatedFn != nil {
		return s.relatedFn(ctx, seriesID, limit)
	}
	return nil, nil
}

func TestSeriesHandler_SeasonEpisodes_ErrorResponses(t *testing.T) {
	t.Run("returns 404 when series is not found", func(t *testing.T) {
		repo := &stubSeriesRepo{
			bySlugFn: func(ctx context.Context, slug string) (domain.Series, error) {
				return domain.Series{}, domain.ErrSeriesNotFound
			},
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/missing-show/seasons/1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if body["error"] != "season not found" {
			t.Errorf("error = %q, want %q", body["error"], "season not found")
		}
	})

	t.Run("returns 404 when season is not found", func(t *testing.T) {
		repo := &stubSeriesRepo{
			bySlugFn: func(ctx context.Context, slug string) (domain.Series, error) {
				return domain.Series{ID: 10, Slug: slug}, nil
			},
			getSeasonsFn: func(ctx context.Context, seriesID int64) ([]domain.Season, error) {
				return []domain.Season{{ID: 1, SeriesID: seriesID, SeasonNumber: 1}}, nil
			},
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/existing-show/seasons/99", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if body["error"] != "season not found" {
			t.Errorf("error = %q, want %q", body["error"], "season not found")
		}
	})

	t.Run("returns 500 with generic message on unexpected error without leaking internal details", func(t *testing.T) {
		repo := &stubSeriesRepo{
			bySlugFn: func(ctx context.Context, slug string) (domain.Series, error) {
				return domain.Series{}, errors.New("Error 1045 (28000): Access denied for user 'root'@'10.0.0.5'")
			},
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/broken-show/seasons/1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusInternalServerError, rec.Body.String())
		}
		rawBody := rec.Body.String()
		if strings.Contains(rawBody, "1045") || strings.Contains(rawBody, "Access denied") {
			t.Errorf("response body leaked internal error: %s", rawBody)
		}
		var body map[string]string
		if err := json.Unmarshal([]byte(rawBody), &body); err != nil {
			t.Fatalf("failed to decode response body: %v", err)
		}
		if body["error"] != "could not load season episodes" {
			t.Errorf("error = %q, want %q", body["error"], "could not load season episodes")
		}
	})
}

func TestSeriesHandler_List_SortParam(t *testing.T) {
	repo := &stubSeriesRepo{}
	h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
	r := chi.NewRouter()
	h.Routes(r)

	req := httptest.NewRequest(http.MethodGet, "/series?sort=rating", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if repo.lastFilter.Sort != "rating" {
		t.Errorf("filter.Sort = %q, want %q", repo.lastFilter.Sort, "rating")
	}
}

func TestSeriesHandler_Related_200And404(t *testing.T) {
	const wantCC = "public, max-age=300, stale-while-revalidate=600"

	t.Run("200 returns related series with Cache-Control", func(t *testing.T) {
		repo := &stubSeriesRepo{
			bySlugFn: func(ctx context.Context, slug string) (domain.Series, error) {
				if slug == "breaking-bad" {
					return domain.Series{ID: 1, Slug: slug, Title: "Breaking Bad"}, nil
				}
				return domain.Series{}, domain.ErrSeriesNotFound
			},
			relatedFn: func(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
				return []domain.Series{
					{ID: 2, Slug: "better-call-saul", Title: "Better Call Saul", FirstAirYear: 2015},
				}, nil
			},
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/breaking-bad/related?limit=8", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != wantCC {
			t.Errorf("Cache-Control = %q, want %q", got, wantCC)
		}
		if repo.lastRelatedLimit != 8 {
			t.Errorf("lastRelatedLimit = %d, want 8", repo.lastRelatedLimit)
		}
		var got []domain.Series
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if len(got) != 1 || got[0].Slug != "better-call-saul" {
			t.Errorf("unexpected response: %+v", got)
		}
	})

	t.Run("200 returns non-nil [] JSON when empty", func(t *testing.T) {
		repo := &stubSeriesRepo{
			bySlugFn: func(ctx context.Context, slug string) (domain.Series, error) {
				return domain.Series{ID: 5, Slug: slug, Title: "No Genres"}, nil
			},
			relatedFn: func(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
				return nil, nil
			},
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/no-genres/related", nil)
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
		repo := &stubSeriesRepo{}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), nil)
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/missing/related", nil)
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

type stubSeriesPlaybackResolver struct {
	info domain.PlaybackInfo
	err  error
}

func (s *stubSeriesPlaybackResolver) ResolveEpisodeStream(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error) {
	return s.info, s.err
}

func TestSeriesHandler_Playback_ErrorCodesAndCacheControl(t *testing.T) {
	t.Run("wrapped ErrUpstreamSessionExpired returns 502 with code idlix_session_expired", func(t *testing.T) {
		repo := &stubSeriesRepo{}
		resolver := &stubSeriesPlaybackResolver{
			err: errors.Join(domain.ErrUpstreamSessionExpired, errors.New("episode play-info HTTP 401")),
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), resolver)
		r := chi.NewRouter()
		h.PlaybackRoutes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/cycle-of-sin-2026/seasons/1/episodes/1/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status = %d, want 502; body = %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if body["code"] != "idlix_session_expired" {
			t.Errorf("code = %q, want %q", body["code"], "idlix_session_expired")
		}
	})

	t.Run("generic upstream error returns 502 with code upstream_unavailable", func(t *testing.T) {
		repo := &stubSeriesRepo{}
		resolver := &stubSeriesPlaybackResolver{
			err: errors.New("upstream gateway timeout"),
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), resolver)
		r := chi.NewRouter()
		h.PlaybackRoutes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/cycle-of-sin-2026/seasons/1/episodes/1/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadGateway {
			t.Fatalf("status = %d, want 502; body = %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
		}
		var body map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
			t.Fatalf("decode json: %v", err)
		}
		if body["code"] != "upstream_unavailable" {
			t.Errorf("code = %q, want %q", body["code"], "upstream_unavailable")
		}
	})

	t.Run("not found error returns 404", func(t *testing.T) {
		repo := &stubSeriesRepo{}
		resolver := &stubSeriesPlaybackResolver{
			err: errors.New("episode ID not found for show S1E9"),
		}
		h := NewSeriesHandler(service.NewSeriesService(repo, nil), resolver)
		r := chi.NewRouter()
		h.PlaybackRoutes(r)

		req := httptest.NewRequest(http.MethodGet, "/series/show/seasons/1/episodes/9/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
		}
	})
}

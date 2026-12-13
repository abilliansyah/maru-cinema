package handler

import (
	"bytes"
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

type stubHandlerLogRepo struct {
	logs          map[string]*domain.MediaLog
	stats         domain.MediaCommunityStats
	reviews       []domain.ReviewItem
	userLogs      []domain.ReviewItem
	mostLiked     []domain.MostLikedItem
	recentReviews []domain.ReviewItem
	likeCount     int
	likeErr       error
}

func newStubHandlerLogRepo() *stubHandlerLogRepo {
	return &stubHandlerLogRepo{
		logs: make(map[string]*domain.MediaLog),
	}
}

func (s *stubHandlerLogRepo) Upsert(_ context.Context, log domain.MediaLog) (domain.MediaLog, error) {
	log.ID = 101
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	log.CreatedAt = now
	log.UpdatedAt = now
	copyLog := log
	s.logs[log.MediaType+":"+log.MediaSlug] = &copyLog
	return log, nil
}

func (s *stubHandlerLogRepo) Delete(_ context.Context, userID int64, mediaType, mediaSlug string) error {
	delete(s.logs, mediaType+":"+mediaSlug)
	return nil
}

func (s *stubHandlerLogRepo) GetByUserAndMedia(_ context.Context, userID int64, mediaType, mediaSlug string) (*domain.MediaLog, error) {
	return s.logs[mediaType+":"+mediaSlug], nil
}

func (s *stubHandlerLogRepo) GetMediaStats(_ context.Context, mediaType, mediaSlug string) (domain.MediaCommunityStats, error) {
	st := s.stats
	st.MediaType = mediaType
	st.MediaSlug = mediaSlug
	return st, nil
}

func (s *stubHandlerLogRepo) ListMediaReviews(_ context.Context, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	return s.reviews, nil
}

func (s *stubHandlerLogRepo) ListUserLogs(_ context.Context, userID int64, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	return s.userLogs, nil
}

func (s *stubHandlerLogRepo) SetReviewLike(_ context.Context, userID, logID int64, liked bool) (int, error) {
	if s.likeErr != nil {
		return 0, s.likeErr
	}
	return s.likeCount, nil
}

func (s *stubHandlerLogRepo) MostLiked(_ context.Context, limit int) ([]domain.MostLikedItem, error) {
	return s.mostLiked, nil
}

func (s *stubHandlerLogRepo) RecentReviews(_ context.Context, viewerID int64, limit int) ([]domain.ReviewItem, error) {
	return s.recentReviews, nil
}

type stubHandlerFilmRepo struct {
	films map[string]domain.Film
}

func (s *stubHandlerFilmRepo) BySlug(_ context.Context, slug string) (domain.Film, error) {
	f, ok := s.films[slug]
	if !ok {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	return f, nil
}
func (s *stubHandlerFilmRepo) ByID(context.Context, int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubHandlerFilmRepo) List(context.Context, service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubHandlerFilmRepo) Count(context.Context, service.FilmFilter) (int, error) { return 0, nil }
func (s *stubHandlerFilmRepo) Search(context.Context, string, int) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubHandlerFilmRepo) ListGenres(context.Context, string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (s *stubHandlerFilmRepo) Related(context.Context, int64, int) ([]domain.Film, error) {
	return nil, nil
}

type stubHandlerSeriesRepo struct {
	series map[string]domain.Series
}

func (s *stubHandlerSeriesRepo) BySlug(_ context.Context, slug string) (domain.Series, error) {
	ser, ok := s.series[slug]
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return ser, nil
}
func (s *stubHandlerSeriesRepo) ByID(context.Context, int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (s *stubHandlerSeriesRepo) List(context.Context, service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (s *stubHandlerSeriesRepo) Count(context.Context, service.SeriesFilter) (int, error) {
	return 0, nil
}
func (s *stubHandlerSeriesRepo) GetSeasons(context.Context, int64) ([]domain.Season, error) {
	return nil, nil
}
func (s *stubHandlerSeriesRepo) GetEpisodes(context.Context, int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubHandlerSeriesRepo) GetEpisodesBySeriesID(context.Context, int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubHandlerSeriesRepo) GetEpisode(context.Context, string, int, int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (s *stubHandlerSeriesRepo) SaveSeason(context.Context, int64, domain.Season) (int64, error) {
	return 0, nil
}
func (s *stubHandlerSeriesRepo) SaveEpisode(context.Context, int64, int64, domain.Episode) error {
	return nil
}
func (s *stubHandlerSeriesRepo) SaveEpisodesBatch(context.Context, int64, int64, []domain.Episode) error {
	return nil
}
func (s *stubHandlerSeriesRepo) UpdateOverviewAndTrailer(context.Context, int64, string, string) error {
	return nil
}
func (s *stubHandlerSeriesRepo) Related(context.Context, int64, int) ([]domain.Series, error) {
	return nil, nil
}

type stubHandlerUserLookup struct {
	users map[string]domain.User
}

func (s *stubHandlerUserLookup) ByUsername(_ context.Context, username string) (domain.User, error) {
	u, ok := s.users[domain.NormalizeUsername(username)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func TestLogHandler(t *testing.T) {
	repo := newStubHandlerLogRepo()
	repo.stats = domain.MediaCommunityStats{
		WatchedCount:    8,
		LikedCount:      3,
		RatingCount:     5,
		AverageRating:   4.2,
		RatingHistogram: []domain.RatingBucket{{Rating: 4.5, Count: 2}},
	}
	repo.likeCount = 7

	films := &stubHandlerFilmRepo{
		films: map[string]domain.Film{
			"dune-part-two": {ID: 1, Slug: "dune-part-two", Title: "Dune: Part Two", PosterURL: "https://img/dune2.jpg", ReleaseYear: 2024},
		},
	}
	series := &stubHandlerSeriesRepo{series: map[string]domain.Series{}}
	users := &stubHandlerUserLookup{
		users: map[string]domain.User{
			"cinephile": {ID: 42, Username: "cinephile", DisplayName: "Cine Phile"},
		},
	}

	svc := service.NewLogService(repo, films, series, users)
	h := NewLogHandler(svc)

	optRouter := chi.NewRouter()
	optRouter.Use(middleware.OptionalAuth(stubTokenVerifier{userID: 42}, false))
	h.OptionalAuthRoutes(optRouter)

	protRouter := chi.NewRouter()
	protRouter.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
	h.ProtectedRoutes(protRouter)

	t.Run("PUT /logs/{type}/{slug} saves log and returns 200", func(t *testing.T) {
		payload := `{"watched":true,"liked":true,"rating":4.5,"review_text":"Awesome","contains_spoiler":false,"watched_at":"2026-12-07"}`
		req := httptest.NewRequest(http.MethodPut, "/logs/film/dune-part-two", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var saved domain.MediaLog
		if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if saved.Title != "Dune: Part Two" || saved.Rating == nil || *saved.Rating != 4.5 {
			t.Errorf("unexpected saved log: %+v", saved)
		}
	})

	t.Run("PUT /logs/{type}/{slug} ghost row returns 204", func(t *testing.T) {
		payload := `{"watched":false,"liked":false,"rating":null,"review_text":""}`
		req := httptest.NewRequest(http.MethodPut, "/logs/film/dune-part-two", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("PUT /logs/{type}/{slug} unwatched with rating returns 400", func(t *testing.T) {
		payload := `{"watched":false,"liked":false,"rating":4.0}`
		req := httptest.NewRequest(http.MethodPut, "/logs/film/dune-part-two", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("PUT /logs/{type}/{slug} missing media returns 404", func(t *testing.T) {
		payload := `{"watched":true}`
		req := httptest.NewRequest(http.MethodPut, "/logs/film/unknown-slug", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("DELETE /logs/{type}/{slug} returns 204", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/logs/film/dune-part-two", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
	})

	t.Run("GET /media/{type}/{slug}/community returns stats and my_log", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/media/film/dune-part-two/community", nil)
		rec := httptest.NewRecorder()
		optRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var stats domain.MediaCommunityStats
		if err := json.Unmarshal(rec.Body.Bytes(), &stats); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if stats.WatchedCount != 8 || stats.MyLog != nil {
			t.Errorf("unexpected stats: %+v", stats)
		}
	})

	t.Run("GET /media/{type}/{slug}/reviews returns [] never null", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/media/film/dune-part-two/reviews?sort=popular", nil)
		rec := httptest.NewRecorder()
		optRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if got := bytes.TrimSpace(rec.Body.Bytes()); string(got) != "[]" {
			t.Errorf("body = %q, want []", string(got))
		}
	})

	t.Run("GET /users/{username}/logs returns [] for existing user and 404 for unknown", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/cinephile/logs?filter=rated", nil)
		rec := httptest.NewRecorder()
		optRouter.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || string(bytes.TrimSpace(rec.Body.Bytes())) != "[]" {
			t.Fatalf("got status=%d body=%q", rec.Code, rec.Body.String())
		}

		req404 := httptest.NewRequest(http.MethodGet, "/users/nobody/logs", nil)
		rec404 := httptest.NewRecorder()
		optRouter.ServeHTTP(rec404, req404)
		if rec404.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec404.Code)
		}
	})

	t.Run("POST and DELETE /reviews/{logId}/like return liked and like_count", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/reviews/101/like", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protRouter.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if body["liked"] != true || body["like_count"] != float64(7) {
			t.Errorf("unexpected body: %+v", body)
		}

		delReq := httptest.NewRequest(http.MethodDelete, "/reviews/101/like", nil)
		delReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		delRec := httptest.NewRecorder()
		protRouter.ServeHTTP(delRec, delReq)
		if delRec.Code != http.StatusOK {
			t.Fatalf("DELETE status = %d, want 200; body = %s", delRec.Code, delRec.Body.String())
		}
		var delBody map[string]any
		if err := json.Unmarshal(delRec.Body.Bytes(), &delBody); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if delBody["liked"] != false || delBody["like_count"] != float64(7) {
			t.Errorf("unexpected body: %+v", delBody)
		}
	})

	t.Run("GET /community/most-liked and /community/recent-reviews return []", func(t *testing.T) {
		const wantPublicCC = "public, max-age=60, stale-while-revalidate=300"
		const wantPrivateCC = "private, no-store"

		req1 := httptest.NewRequest(http.MethodGet, "/community/most-liked?limit=12", nil)
		rec1 := httptest.NewRecorder()
		optRouter.ServeHTTP(rec1, req1)
		if rec1.Code != http.StatusOK || string(bytes.TrimSpace(rec1.Body.Bytes())) != "[]" {
			t.Fatalf("most-liked status=%d body=%q", rec1.Code, rec1.Body.String())
		}
		if got := rec1.Header().Get("Cache-Control"); got != wantPublicCC {
			t.Errorf("most-liked Cache-Control = %q, want %q", got, wantPublicCC)
		}

		req2 := httptest.NewRequest(http.MethodGet, "/community/recent-reviews?limit=6", nil)
		rec2 := httptest.NewRecorder()
		optRouter.ServeHTTP(rec2, req2)
		if rec2.Code != http.StatusOK || string(bytes.TrimSpace(rec2.Body.Bytes())) != "[]" {
			t.Fatalf("recent-reviews status=%d body=%q", rec2.Code, rec2.Body.String())
		}
		if got := rec2.Header().Get("Cache-Control"); got != wantPublicCC {
			t.Errorf("anonymous recent-reviews Cache-Control = %q, want %q", got, wantPublicCC)
		}

		req3 := httptest.NewRequest(http.MethodGet, "/community/recent-reviews?limit=6", nil)
		req3.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec3 := httptest.NewRecorder()
		optRouter.ServeHTTP(rec3, req3)
		if rec3.Code != http.StatusOK {
			t.Fatalf("auth recent-reviews status=%d body=%q", rec3.Code, rec3.Body.String())
		}
		if got := rec3.Header().Get("Cache-Control"); got != wantPrivateCC {
			t.Errorf("authenticated recent-reviews Cache-Control = %q, want %q", got, wantPrivateCC)
		}
	})
}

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
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type deletedHistoryCall struct {
	userID    int64
	mediaType string
	mediaSlug string
}

type stubHistoryRepo struct {
	items       []domain.WatchHistoryItem
	upserted    []domain.WatchHistoryItem
	deleted     []deletedHistoryCall
	byMediaItem *domain.WatchHistoryItem
	episodeList []domain.EpisodeProgress
	lastLimit   int
	err         error
}

func (s *stubHistoryRepo) Upsert(ctx context.Context, item domain.WatchHistoryItem) error {
	if s.err != nil {
		return s.err
	}
	s.upserted = append(s.upserted, item)
	return nil
}

func (s *stubHistoryRepo) List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error) {
	s.lastLimit = limit
	return s.items, nil
}

func (s *stubHistoryRepo) Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error {
	if s.err != nil {
		return s.err
	}
	s.deleted = append(s.deleted, deletedHistoryCall{
		userID:    userID,
		mediaType: mediaType,
		mediaSlug: mediaSlug,
	})
	return nil
}

func (s *stubHistoryRepo) GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.byMediaItem, nil
}

func (s *stubHistoryRepo) UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error {
	return s.err
}

func (s *stubHistoryRepo) ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.episodeList, nil
}

type stubTokenVerifier struct {
	userID int64
}

func (s stubTokenVerifier) VerifySession(_ context.Context, _ string) (middleware.VerifiedSession, error) {
	return middleware.VerifiedSession{UserID: s.userID, SessionID: 1}, nil
}

func TestHistoryHandler(t *testing.T) {
	t.Run("GET /history requires authentication", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		h := NewHistoryHandler(service.NewHistoryService(repo))
		r := chi.NewRouter()
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/history", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("GET /history returns user items with limit", func(t *testing.T) {
		repo := &stubHistoryRepo{
			items: []domain.WatchHistoryItem{
				{UserID: 42, MediaType: "film", MediaSlug: "inception", Title: "Inception", ProgressSeconds: 90, DurationSeconds: 1800},
			},
		}
		h := NewHistoryHandler(service.NewHistoryService(repo))
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		req := httptest.NewRequest(http.MethodGet, "/history?limit=12", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if gotCC := rec.Header().Get("Cache-Control"); gotCC != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", gotCC, "private, no-store")
		}
		if repo.lastLimit != 12 {
			t.Errorf("limit = %d, want 12", repo.lastLimit)
		}
		var got []domain.WatchHistoryItem
		if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if len(got) != 1 || got[0].MediaSlug != "inception" {
			t.Fatalf("got %+v, want 1 item 'inception'", got)
		}
	})

	t.Run("POST /history records progress for authenticated user", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		h := NewHistoryHandler(service.NewHistoryService(repo))
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		body := `{"media_type":"film","media_slug":"matrix","title":"The Matrix","poster_url":"p.jpg","progress_seconds":300,"duration_seconds":7200}`
		req := httptest.NewRequest(http.MethodPost, "/history", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if gotCC := rec.Header().Get("Cache-Control"); gotCC != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", gotCC, "private, no-store")
		}
		if len(repo.upserted) != 1 || repo.upserted[0].UserID != 42 || repo.upserted[0].MediaSlug != "matrix" {
			t.Fatalf("unexpected upserted: %+v", repo.upserted)
		}
	})

	t.Run("POST /history rejects invalid payload", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		h := NewHistoryHandler(service.NewHistoryService(repo))
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		req := httptest.NewRequest(http.MethodPost, "/history", strings.NewReader(`{"media_type":"invalid","media_slug":""}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
		}
	})

	t.Run("POST /history returns 500 on repository error without leaking details", func(t *testing.T) {
		repo := &stubHistoryRepo{err: errors.New("mysql: connection refused")}
		h := NewHistoryHandler(service.NewHistoryService(repo))
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		body := `{"media_type":"film","media_slug":"matrix","title":"The Matrix","progress_seconds":10,"duration_seconds":100}`
		req := httptest.NewRequest(http.MethodPost, "/history", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
		}
		var resp map[string]string
		if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if resp["error"] != "could not save watch history" {
			t.Errorf("error = %q, want %q", resp["error"], "could not save watch history")
		}
	})

	t.Run("POST /history forwards season_number and episode_number", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		h := NewHistoryHandler(service.NewHistoryService(repo))
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		body := `{"media_type":"series","media_slug":"dark-2017","title":"Dark","progress_seconds":600,"duration_seconds":3000,"season_number":2,"episode_number":3}`
		req := httptest.NewRequest(http.MethodPost, "/history", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusOK, rec.Body.String())
		}
		if gotCC := rec.Header().Get("Cache-Control"); gotCC != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", gotCC, "private, no-store")
		}
		if len(repo.upserted) != 1 || repo.upserted[0].SeasonNumber != 2 || repo.upserted[0].EpisodeNumber != 3 {
			t.Fatalf("unexpected upserted: %+v", repo.upserted)
		}
	})

	t.Run("DELETE /history/{mediaType}/{slug} requires auth, validates input, and returns 204", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		h := NewHistoryHandler(service.NewHistoryService(repo))

		// Unauthenticated
		rUnauth := chi.NewRouter()
		h.Routes(rUnauth)
		reqUnauth := httptest.NewRequest(http.MethodDelete, "/history/series/dark-2017", nil)
		recUnauth := httptest.NewRecorder()
		rUnauth.ServeHTTP(recUnauth, reqUnauth)
		if recUnauth.Code != http.StatusUnauthorized {
			t.Fatalf("unauth status = %d, want %d", recUnauth.Code, http.StatusUnauthorized)
		}

		// Authenticated
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		// Invalid media type -> 400
		reqBad := httptest.NewRequest(http.MethodDelete, "/history/invalid/dark-2017", nil)
		reqBad.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		recBad := httptest.NewRecorder()
		r.ServeHTTP(recBad, reqBad)
		if recBad.Code != http.StatusBadRequest {
			t.Fatalf("invalid type status = %d, want %d", recBad.Code, http.StatusBadRequest)
		}

		// Valid -> 204 + private, no-store
		reqOK := httptest.NewRequest(http.MethodDelete, "/history/series/dark-2017", nil)
		reqOK.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		recOK := httptest.NewRecorder()
		r.ServeHTTP(recOK, reqOK)
		if recOK.Code != http.StatusNoContent {
			t.Fatalf("valid delete status = %d, want %d; body = %s", recOK.Code, http.StatusNoContent, recOK.Body.String())
		}
		if gotCC := recOK.Header().Get("Cache-Control"); gotCC != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", gotCC, "private, no-store")
		}
		if len(repo.deleted) != 1 || repo.deleted[0].mediaType != "series" || repo.deleted[0].mediaSlug != "dark-2017" {
			t.Errorf("unexpected deleted: %+v", repo.deleted)
		}
	})

	t.Run("GET /history/series/{slug} requires auth and returns SeriesWatchProgress", func(t *testing.T) {
		repo := &stubHistoryRepo{
			byMediaItem: &domain.WatchHistoryItem{
				UserID:        42,
				MediaType:     "series",
				MediaSlug:     "dark-2017",
				SeasonNumber:  1,
				EpisodeNumber: 2,
			},
			episodeList: nil,
		}
		h := NewHistoryHandler(service.NewHistoryService(repo))

		// Unauthenticated
		rUnauth := chi.NewRouter()
		h.Routes(rUnauth)
		reqUnauth := httptest.NewRequest(http.MethodGet, "/history/series/dark-2017", nil)
		recUnauth := httptest.NewRecorder()
		rUnauth.ServeHTTP(recUnauth, reqUnauth)
		if recUnauth.Code != http.StatusUnauthorized {
			t.Fatalf("unauth status = %d, want %d", recUnauth.Code, http.StatusUnauthorized)
		}

		// Authenticated
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
		h.Routes(r)

		reqOK := httptest.NewRequest(http.MethodGet, "/history/series/dark-2017", nil)
		reqOK.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-token"})
		recOK := httptest.NewRecorder()
		r.ServeHTTP(recOK, reqOK)
		if recOK.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d; body = %s", recOK.Code, http.StatusOK, recOK.Body.String())
		}
		if gotCC := recOK.Header().Get("Cache-Control"); gotCC != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", gotCC, "private, no-store")
		}

		var got map[string]json.RawMessage
		if err := json.NewDecoder(recOK.Body).Decode(&got); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if _, ok := got["last_watched"]; !ok {
			t.Errorf("missing last_watched field in response: %s", recOK.Body.String())
		}
		if string(got["episodes"]) != "[]" {
			t.Errorf("episodes = %s, want []", string(got["episodes"]))
		}
	})
}

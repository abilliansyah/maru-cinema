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

type stubHistoryRepo struct {
	items     []domain.WatchHistoryItem
	upserted  []domain.WatchHistoryItem
	lastLimit int
	err       error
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
	return s.err
}

func (s *stubHistoryRepo) GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error) {
	return nil, s.err
}

func (s *stubHistoryRepo) UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error {
	return s.err
}

func (s *stubHistoryRepo) ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error) {
	return []domain.EpisodeProgress{}, s.err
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
}

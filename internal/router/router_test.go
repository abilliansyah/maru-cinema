package router_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/router"
	"github.com/abilliansyah/film-api/internal/service"
)

type mockTokenVerifier struct {
	validToken string
	userID     int64
}

func (m *mockTokenVerifier) Verify(token string) (int64, error) {
	if token == m.validToken {
		return m.userID, nil
	}
	return 0, errors.New("invalid token")
}

type mockFilmRepo struct {
	film domain.Film
}

func (m *mockFilmRepo) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	if slug == m.film.Slug {
		return m.film, nil
	}
	return domain.Film{}, domain.ErrFilmNotFound
}

func (m *mockFilmRepo) ByID(ctx context.Context, id int64) (domain.Film, error) {
	return m.film, nil
}

func (m *mockFilmRepo) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	return []domain.Film{m.film}, nil
}

func (m *mockFilmRepo) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	return 1, nil
}

func (m *mockFilmRepo) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return []domain.Film{m.film}, nil
}

type mockSigner struct{}

func (s *mockSigner) Sign(ctx context.Context, film domain.Film, ttl time.Duration) (domain.PlaybackInfo, error) {
	return domain.PlaybackInfo{URL: "https://cdn.example.com/stream.m3u8"}, nil
}

func setupTestRouter() http.Handler {
	testFilm := domain.Film{
		ID:          1,
		Slug:        "test-film",
		Title:       "Test Film",
		Licensed:    true,
		PublishedAt: time.Now(),
	}

	repo := &mockFilmRepo{film: testFilm}
	signer := &mockSigner{}

	catalogSvc := service.NewCatalogService(repo)
	playbackSvc := service.NewPlaybackService(repo, signer)

	catalogHandler := handler.NewCatalogHandler(catalogSvc)
	playbackHandler := handler.NewPlaybackHandler(playbackSvc)

	return router.New(router.Deps{
		Catalog:        catalogHandler,
		Playback:       playbackHandler,
		Tokens:         &mockTokenVerifier{validToken: "valid-jwt-token", userID: 42},
		AllowedOrigins: []string{"*"},
	})
}

func TestRouter_PlaybackAuthProtection(t *testing.T) {
	r := setupTestRouter()

	t.Run("unauthenticated playback request returns 401 Unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/test-film/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("authenticated playback request with valid token succeeds", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/test-film/playback", nil)
		req.Header.Set("Authorization", "Bearer valid-jwt-token")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("public catalog endpoint remains accessible without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/test-film", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("public healthz endpoint remains accessible without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

func TestRouter_CORSAllowsAdminKeyHeader(t *testing.T) {
	r := router.New(router.Deps{
		AllowedOrigins: []string{"http://localhost:3000"},
	})

	req := httptest.NewRequest(http.MethodOptions, "/admin/idlix-mirrors", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Headers", "X-Admin-Key, Content-Type")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	allowHeaders := rec.Header().Get("Access-Control-Allow-Headers")
	if !strings.Contains(allowHeaders, "X-Admin-Key") {
		t.Errorf("Access-Control-Allow-Headers = %q, want it to contain X-Admin-Key", allowHeaders)
	}
}

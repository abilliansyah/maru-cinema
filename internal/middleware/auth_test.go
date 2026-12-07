package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abilliansyah/film-api/internal/middleware"
)

type stubTokenVerifier struct {
	userID int64
	err    error
}

func (s stubTokenVerifier) Verify(token string) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	return s.userID, nil
}

func TestOptionalAuth_NoToken(t *testing.T) {
	verifier := stubTokenVerifier{userID: 42}
	var gotUserID int64
	var gotOK bool

	handler := middleware.OptionalAuth(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, gotOK = middleware.UserID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotUserID != 0 || gotOK {
		t.Errorf("UserID(ctx) = (%d, %v), want (0, false)", gotUserID, gotOK)
	}
}

func TestOptionalAuth_ValidToken(t *testing.T) {
	verifier := stubTokenVerifier{userID: 42}
	var gotUserID int64
	var gotOK bool

	handler := middleware.OptionalAuth(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, gotOK = middleware.UserID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotUserID != 42 || !gotOK {
		t.Errorf("UserID(ctx) = (%d, %v), want (42, true)", gotUserID, gotOK)
	}
}

func TestOptionalAuth_InvalidToken(t *testing.T) {
	verifier := stubTokenVerifier{err: errors.New("invalid token")}
	var gotUserID int64
	var gotOK bool

	handler := middleware.OptionalAuth(verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, gotOK = middleware.UserID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer bad-token")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (must not return 401)", rec.Code, http.StatusOK)
	}
	if gotUserID != 0 || gotOK {
		t.Errorf("UserID(ctx) = (%d, %v), want (0, false)", gotUserID, gotOK)
	}
}

package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abilliansyah/film-api/internal/middleware"
)

type stubVerifier struct {
	userID int64
	err    error
}

func (s *stubVerifier) Verify(token string) (int64, error) {
	if s.err != nil {
		return 0, s.err
	}
	return s.userID, nil
}

func TestRequireAuth(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		cookie     string
		verifier   *stubVerifier
		wantStatus int
		wantUserID int64
	}{
		{
			name:       "missing authorization header",
			header:     "",
			verifier:   &stubVerifier{userID: 1},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid header format (not Bearer)",
			header:     "Basic 12345",
			verifier:   &stubVerifier{userID: 1},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "verifier returns error",
			header:     "Bearer invalid-token",
			verifier:   &stubVerifier{err: errors.New("invalid token")},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "valid token injects user id",
			header:     "Bearer valid-token",
			verifier:   &stubVerifier{userID: 99},
			wantStatus: http.StatusOK,
			wantUserID: 99,
		},
		{
			name:       "valid token in auth_token cookie injects user id",
			cookie:     "valid-cookie-token",
			verifier:   &stubVerifier{userID: 77},
			wantStatus: http.StatusOK,
			wantUserID: 77,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var recordedUserID int64
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				id, ok := middleware.UserID(r.Context())
				if ok {
					recordedUserID = id
				}
				w.WriteHeader(http.StatusOK)
			})

			handler := middleware.RequireAuth(tt.verifier)(next)

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "auth_token", Value: tt.cookie})
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK && recordedUserID != tt.wantUserID {
				t.Errorf("UserID in context = %d, want %d", recordedUserID, tt.wantUserID)
			}
		})
	}
}

func TestOptionalAuth(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		cookie     string
		verifier   *stubVerifier
		wantUserID int64
		wantOK     bool
	}{
		{
			name:       "no token passes through anonymously",
			verifier:   &stubVerifier{userID: 42},
			wantUserID: 0,
			wantOK:     false,
		},
		{
			name:       "valid Bearer token injects user id",
			header:     "Bearer valid-token",
			verifier:   &stubVerifier{userID: 42},
			wantUserID: 42,
			wantOK:     true,
		},
		{
			name:       "valid auth_token cookie injects user id",
			cookie:     "valid-cookie-token",
			verifier:   &stubVerifier{userID: 77},
			wantUserID: 77,
			wantOK:     true,
		},
		{
			name:       "invalid token passes through anonymously without 401",
			header:     "Bearer bad-token",
			verifier:   &stubVerifier{err: errors.New("invalid token")},
			wantUserID: 0,
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotUserID int64
			var gotOK bool

			handler := middleware.OptionalAuth(tt.verifier)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUserID, gotOK = middleware.UserID(r.Context())
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/public", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "auth_token", Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
			}
			if gotUserID != tt.wantUserID || gotOK != tt.wantOK {
				t.Errorf("UserID(ctx) = (%d, %v), want (%d, %v)", gotUserID, gotOK, tt.wantUserID, tt.wantOK)
			}
		})
	}
}

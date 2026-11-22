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

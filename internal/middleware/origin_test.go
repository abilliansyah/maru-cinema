package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/abilliansyah/film-api/internal/middleware"
)

func TestRequireSameOrigin(t *testing.T) {
	allowed := []string{"http://localhost:3000"}

	tests := []struct {
		name       string
		method     string
		origin     string
		referer    string
		wantStatus int
	}{
		{
			name:       "POST with allowed Origin",
			method:     http.MethodPost,
			origin:     "http://localhost:3000",
			wantStatus: http.StatusOK,
		},
		{
			name:       "POST with disallowed Origin",
			method:     http.MethodPost,
			origin:     "http://evil.test",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "POST with no Origin and allowed Referer",
			method:     http.MethodPost,
			referer:    "http://localhost:3000/x",
			wantStatus: http.StatusOK,
		},
		{
			name:       "POST with no Origin and disallowed Referer",
			method:     http.MethodPost,
			referer:    "http://evil.test/attack",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "POST with neither Origin nor Referer",
			method:     http.MethodPost,
			wantStatus: http.StatusOK,
		},
		{
			name:       "GET with evil Origin is allowed",
			method:     http.MethodGet,
			origin:     "http://evil.test",
			wantStatus: http.StatusOK,
		},
		{
			name:       "PUT with evil Origin is rejected",
			method:     http.MethodPut,
			origin:     "http://evil.test",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "PATCH with evil Origin is rejected",
			method:     http.MethodPatch,
			origin:     "http://evil.test",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "DELETE with evil Origin is rejected",
			method:     http.MethodDelete,
			origin:     "http://evil.test",
			wantStatus: http.StatusForbidden,
		},
	}

	handler := middleware.RequireSameOrigin(allowed)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/mutate", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.referer != "" {
				req.Header.Set("Referer", tt.referer)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body=%q)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantStatus == http.StatusForbidden {
				wantBody := `{"error":"cross-origin request rejected"}`
				if strings.TrimSpace(rec.Body.String()) != wantBody {
					t.Errorf("body = %q, want %q", rec.Body.String(), wantBody)
				}
			}
		})
	}
}

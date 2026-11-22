package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/abilliansyah/film-api/internal/middleware"
)

func TestRequireAdminKey(t *testing.T) {
	adminKey := "super-secret-admin-key"
	middlewareFunc := middleware.RequireAdminKey(adminKey)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		headerKey  string
		headerVal  string
		wantStatus int
	}{
		{
			name:       "missing key",
			headerKey:  "",
			headerVal:  "",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "wrong key in X-Admin-Key",
			headerKey:  "X-Admin-Key",
			headerVal:  "wrong-key",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "correct key in X-Admin-Key",
			headerKey:  "X-Admin-Key",
			headerVal:  adminKey,
			wantStatus: http.StatusOK,
		},
		{
			name:       "correct key in Bearer token",
			headerKey:  "Authorization",
			headerVal:  "Bearer " + adminKey,
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/admin/test", nil)
			if tt.headerKey != "" {
				req.Header.Set(tt.headerKey, tt.headerVal)
			}
			rec := httptest.NewRecorder()

			middlewareFunc(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
		})
	}
}

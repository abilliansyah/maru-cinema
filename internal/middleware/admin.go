package middleware

import (
	"crypto/subtle"
	"net/http"
	"strings"
)

// RequireAdminKey protects admin routes by validating an X-Admin-Key or Authorization Bearer header.
func RequireAdminKey(expectedKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-Admin-Key")
			if key == "" {
				authHeader := r.Header.Get("Authorization")
				const prefix = "Bearer "
				if strings.HasPrefix(authHeader, prefix) {
					key = strings.TrimSpace(strings.TrimPrefix(authHeader, prefix))
				}
			}

			if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(expectedKey)) != 1 {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"unauthorized admin access"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

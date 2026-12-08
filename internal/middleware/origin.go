package middleware

import (
	"net/http"
	"net/url"
	"strings"
)

// RequireSameOrigin enforces same-origin checks on state-changing requests
// (POST, PUT, PATCH, DELETE) using Origin with a Referer scheme://host fallback.
// Requests with neither Origin nor Referer are allowed.
func RequireSameOrigin(allowed []string) func(http.Handler) http.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		norm := normalizeOrigin(o)
		if norm != "" {
			allowedSet[norm] = struct{}{}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !isStateChangingMethod(r.Method) {
				next.ServeHTTP(w, r)
				return
			}

			origin := strings.TrimSpace(r.Header.Get("Origin"))
			referer := strings.TrimSpace(r.Header.Get("Referer"))

			if origin == "" && referer == "" {
				next.ServeHTTP(w, r)
				return
			}

			var candidate string
			if origin != "" {
				candidate = normalizeOrigin(origin)
			} else {
				candidate = originFromReferer(referer)
			}

			if _, ok := allowedSet[candidate]; !ok {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				_, _ = w.Write([]byte(`{"error":"cross-origin request rejected"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isStateChangingMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func normalizeOrigin(o string) string {
	return strings.ToLower(strings.TrimRight(strings.TrimSpace(o), "/"))
}

func originFromReferer(referer string) string {
	u, err := url.Parse(referer)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

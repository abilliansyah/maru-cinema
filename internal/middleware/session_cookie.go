package middleware

import (
	"net/http"
	"time"
)

// SessionCookieName is the HttpOnly session cookie carrying the opaque session token.
const SessionCookieName = "maru_session"

// SessionToken extracts the opaque session token from the maru_session cookie.
func SessionToken(r *http.Request) (string, bool) {
	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		return "", false
	}
	return cookie.Value, true
}

// SetSessionCookie writes the maru_session cookie with HttpOnly, SameSite=Lax, Path=/.
// When persistent is true, MaxAge is set to the number of seconds until expiresAt;
// otherwise MaxAge is omitted so the browser treats it as a session cookie.
func SetSessionCookie(w http.ResponseWriter, raw string, expiresAt time.Time, persistent, secure bool) {
	c := &http.Cookie{
		Name:     SessionCookieName,
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
	if persistent {
		maxAge := int(time.Until(expiresAt).Seconds())
		if maxAge < 1 {
			maxAge = 1
		}
		c.MaxAge = maxAge
	}
	http.SetCookie(w, c)
}

// ClearSessionCookie expires the maru_session cookie immediately.
func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

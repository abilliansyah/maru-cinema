// Package middleware holds cross-cutting HTTP concerns: authentication, request context.
package middleware

import (
	"context"
	"net/http"
	"time"
)

type contextKey string

const (
	userIDKey    contextKey = "userID"
	sessionIDKey contextKey = "sessionID"
)

// VerifiedSession is the verified session identity returned by SessionVerifier.
type VerifiedSession struct {
	UserID     int64
	SessionID  int64
	ExpiresAt  time.Time
	Persistent bool
	Extended   bool
}

// SessionVerifier verifies an opaque session token and returns the owning session metadata.
type SessionVerifier interface {
	VerifySession(ctx context.Context, raw string) (VerifiedSession, error)
}

// RequireAuth rejects requests without a valid maru_session cookie,
// refreshes persistent extended sessions, and injects user and session IDs into context.
func RequireAuth(v SessionVerifier, secureCookie bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := SessionToken(r)
			if !ok {
				writeUnauthorized(w)
				return
			}
			sess, err := v.VerifySession(r.Context(), raw)
			if err != nil {
				writeUnauthorized(w)
				return
			}
			if sess.Extended && sess.Persistent {
				SetSessionCookie(w, raw, sess.ExpiresAt, sess.Persistent, secureCookie)
			}
			ctx := withSession(r.Context(), sess)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth extracts and verifies the maru_session cookie when present,
// injecting user and session IDs into the request context. Missing or invalid cookies
// are ignored and the request proceeds anonymously (never returns 401).
func OptionalAuth(v SessionVerifier, secureCookie bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if raw, ok := SessionToken(r); ok {
				if sess, err := v.VerifySession(r.Context(), raw); err == nil {
					if sess.Extended && sess.Persistent {
						SetSessionCookie(w, raw, sess.ExpiresAt, sess.Persistent, secureCookie)
					}
					ctx := withSession(r.Context(), sess)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserID returns the authenticated user's ID from the request context.
func UserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}

// SessionID returns the authenticated session's ID from the request context.
func SessionID(ctx context.Context) (int64, bool) {
	sessionID, ok := ctx.Value(sessionIDKey).(int64)
	return sessionID, ok
}

func withSession(ctx context.Context, sess VerifiedSession) context.Context {
	ctx = context.WithValue(ctx, userIDKey, sess.UserID)
	ctx = context.WithValue(ctx, sessionIDKey, sess.SessionID)
	return ctx
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"authentication required"}`))
}

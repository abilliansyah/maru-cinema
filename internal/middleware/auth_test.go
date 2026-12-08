package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/middleware"
)

type stubSessionVerifier struct {
	session middleware.VerifiedSession
	err     error
	fn      func(ctx context.Context, raw string) (middleware.VerifiedSession, error)
}

func (s *stubSessionVerifier) VerifySession(ctx context.Context, raw string) (middleware.VerifiedSession, error) {
	if s.fn != nil {
		return s.fn(ctx, raw)
	}
	if s.err != nil {
		return middleware.VerifiedSession{}, s.err
	}
	return s.session, nil
}

func TestRequireAuth(t *testing.T) {
	tests := []struct {
		name          string
		cookieName    string
		cookieVal     string
		verifier      *stubSessionVerifier
		wantStatus    int
		wantUserID    int64
		wantSessionID int64
	}{
		{
			name:       "missing session cookie",
			verifier:   &stubSessionVerifier{session: middleware.VerifiedSession{UserID: 1, SessionID: 10}},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "legacy auth_token cookie is rejected",
			cookieName: "auth_token",
			cookieVal:  "legacy-token",
			verifier:   &stubSessionVerifier{session: middleware.VerifiedSession{UserID: 1, SessionID: 10}},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "verifier returns error",
			cookieName: middleware.SessionCookieName,
			cookieVal:  "invalid-session",
			verifier:   &stubSessionVerifier{err: errors.New("invalid session")},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:          "valid maru_session cookie injects user id and session id",
			cookieName:    middleware.SessionCookieName,
			cookieVal:     "valid-session-token",
			verifier:      &stubSessionVerifier{session: middleware.VerifiedSession{UserID: 77, SessionID: 555}},
			wantStatus:    http.StatusOK,
			wantUserID:    77,
			wantSessionID: 555,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var recordedUserID int64
			var recordedSessionID int64
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if id, ok := middleware.UserID(r.Context()); ok {
					recordedUserID = id
				}
				if sid, ok := middleware.SessionID(r.Context()); ok {
					recordedSessionID = sid
				}
				w.WriteHeader(http.StatusOK)
			})

			handler := middleware.RequireAuth(tt.verifier, false)(next)

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.cookieName != "" {
				req.AddCookie(&http.Cookie{Name: tt.cookieName, Value: tt.cookieVal})
			}
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK {
				if recordedUserID != tt.wantUserID {
					t.Errorf("UserID in context = %d, want %d", recordedUserID, tt.wantUserID)
				}
				if recordedSessionID != tt.wantSessionID {
					t.Errorf("SessionID in context = %d, want %d", recordedSessionID, tt.wantSessionID)
				}
			}
		})
	}
}

func TestRequireAuth_RevokedSession(t *testing.T) {
	verifier := &stubSessionVerifier{
		fn: func(_ context.Context, raw string) (middleware.VerifiedSession, error) {
			if raw == "stale" {
				return middleware.VerifiedSession{}, errors.New("session revoked")
			}
			return middleware.VerifiedSession{UserID: 1, SessionID: 2}, nil
		},
	}

	handler := middleware.RequireAuth(verifier, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "stale"})
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestRequireAuth_ExtendedPersistentRefreshesCookie(t *testing.T) {
	verifier := &stubSessionVerifier{
		session: middleware.VerifiedSession{
			UserID:     42,
			SessionID:  99,
			ExpiresAt:  time.Now().Add(24 * time.Hour),
			Persistent: true,
			Extended:   true,
		},
	}

	handler := middleware.RequireAuth(verifier, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "raw-token-123"})
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	setCookie := rec.Header().Get("Set-Cookie")
	if !strings.Contains(setCookie, middleware.SessionCookieName+"=raw-token-123") {
		t.Errorf("Set-Cookie = %q, want to contain %q", setCookie, middleware.SessionCookieName+"=raw-token-123")
	}
	if !strings.Contains(setCookie, "Max-Age=") {
		t.Errorf("Set-Cookie = %q, want to contain Max-Age=", setCookie)
	}
}

func TestRequireAuth_IgnoresBearerHeader(t *testing.T) {
	verifier := &stubSessionVerifier{
		session: middleware.VerifiedSession{UserID: 99, SessionID: 1},
	}

	handler := middleware.RequireAuth(verifier, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer valid-token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestOptionalAuth(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		cookieName string
		cookieVal  string
		verifier   *stubSessionVerifier
		wantUserID int64
		wantOK     bool
	}{
		{
			name:       "no cookie passes through anonymously",
			verifier:   &stubSessionVerifier{session: middleware.VerifiedSession{UserID: 42, SessionID: 1}},
			wantUserID: 0,
			wantOK:     false,
		},
		{
			name:       "Bearer header is ignored and proceeds anonymously",
			header:     "Bearer valid-token",
			verifier:   &stubSessionVerifier{session: middleware.VerifiedSession{UserID: 42, SessionID: 1}},
			wantUserID: 0,
			wantOK:     false,
		},
		{
			name:       "valid maru_session cookie injects user id",
			cookieName: middleware.SessionCookieName,
			cookieVal:  "valid-cookie-token",
			verifier:   &stubSessionVerifier{session: middleware.VerifiedSession{UserID: 77, SessionID: 88}},
			wantUserID: 77,
			wantOK:     true,
		},
		{
			name:       "invalid session cookie passes through anonymously without 401",
			cookieName: middleware.SessionCookieName,
			cookieVal:  "bad-token",
			verifier:   &stubSessionVerifier{err: errors.New("invalid session")},
			wantUserID: 0,
			wantOK:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotUserID int64
			var gotOK bool

			handler := middleware.OptionalAuth(tt.verifier, false)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUserID, gotOK = middleware.UserID(r.Context())
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/public", nil)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			if tt.cookieName != "" {
				req.AddCookie(&http.Cookie{Name: tt.cookieName, Value: tt.cookieVal})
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

func TestOptionalAuth_SetsSessionID(t *testing.T) {
	verifier := &stubSessionVerifier{
		session: middleware.VerifiedSession{
			UserID:     42,
			SessionID:  321,
			ExpiresAt:  time.Now().Add(24 * time.Hour),
			Persistent: true,
			Extended:   true,
		},
	}

	var gotUserID int64
	var gotSessionID int64
	var gotSessionOK bool

	handler := middleware.OptionalAuth(verifier, true)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID, _ = middleware.UserID(r.Context())
		gotSessionID, gotSessionOK = middleware.SessionID(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/public", nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "opt-raw"})
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if gotUserID != 42 {
		t.Errorf("UserID = %d, want 42", gotUserID)
	}
	if !gotSessionOK || gotSessionID != 321 {
		t.Errorf("SessionID = (%d, %v), want (321, true)", gotSessionID, gotSessionOK)
	}
	setCookie := rec.Header().Get("Set-Cookie")
	if !strings.Contains(setCookie, middleware.SessionCookieName+"=opt-raw") || !strings.Contains(setCookie, "Max-Age=") || !strings.Contains(setCookie, "Secure") {
		t.Errorf("Set-Cookie = %q, want refreshed secure persistent cookie", setCookie)
	}
}

func TestSessionCookieHelpers(t *testing.T) {
	t.Run("persistent cookie sets Max-Age, HttpOnly, SameSite=Lax, Path=/", func(t *testing.T) {
		rec := httptest.NewRecorder()
		middleware.SetSessionCookie(rec, "tok-persist", time.Now().Add(time.Hour), true, true)
		sc := rec.Header().Get("Set-Cookie")
		for _, want := range []string{"maru_session=tok-persist", "Path=/", "HttpOnly", "SameSite=Lax", "Secure", "Max-Age="} {
			if !strings.Contains(sc, want) {
				t.Errorf("Set-Cookie = %q, missing %q", sc, want)
			}
		}
	})

	t.Run("non-persistent cookie omits Max-Age", func(t *testing.T) {
		rec := httptest.NewRecorder()
		middleware.SetSessionCookie(rec, "tok-sess", time.Now().Add(time.Hour), false, false)
		sc := rec.Header().Get("Set-Cookie")
		if strings.Contains(sc, "Max-Age=") {
			t.Errorf("Set-Cookie = %q, should omit Max-Age for non-persistent session", sc)
		}
		if strings.Contains(sc, "Secure") {
			t.Errorf("Set-Cookie = %q, should omit Secure when secure=false", sc)
		}
	})

	t.Run("clear session cookie sets Max-Age=0", func(t *testing.T) {
		rec := httptest.NewRecorder()
		middleware.ClearSessionCookie(rec, true)
		sc := rec.Header().Get("Set-Cookie")
		for _, want := range []string{"maru_session=", "Path=/", "HttpOnly", "SameSite=Lax", "Secure", "Max-Age=0"} {
			if !strings.Contains(sc, want) {
				t.Errorf("Set-Cookie = %q, missing %q", sc, want)
			}
		}
	})

	t.Run("SessionToken reads maru_session cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if _, ok := middleware.SessionToken(req); ok {
			t.Fatal("expected ok=false when cookie absent")
		}
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "abc"})
		got, ok := middleware.SessionToken(req)
		if !ok || got != "abc" {
			t.Fatalf("SessionToken = (%q, %v), want (abc, true)", got, ok)
		}
	})
}

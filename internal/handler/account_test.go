package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type accountTestEnv struct {
	clock       *fakeClock
	users       *fakeUserAccountRepo
	sessions    *fakeSessionRepo
	tokens      *fakeEmailTokenRepo
	mailer      *fakeAccountMailer
	sessSvc     *service.SessionService
	acctSvc     *service.AccountService
	authSvc     *service.AuthService
	authHandler *AuthHandler
	acctHandler *AccountHandler
	router      chi.Router
}

func newAccountTestEnv(seed ...domain.User) *accountTestEnv {
	clk := newFakeClock(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	users := newFakeUserAccountRepo(seed...)
	sessions := newFakeSessionRepo()
	tokens := newFakeEmailTokenRepo()
	mailer := &fakeAccountMailer{}
	hasher := fakePasswordHasher{}

	sessSvc := service.NewSessionService(sessions, clk)
	acctSvc := service.NewAccountService(users, tokens, sessSvc, hasher, mailer, "http://localhost:3000", clk)
	authSvc := service.NewAuthService(users, hasher, sessSvc, acctSvc, clk)
	authH := NewAuthHandler(authSvc, acctSvc, false)
	acctH := NewAccountHandler(acctSvc, sessSvc, false)

	r := chi.NewRouter()
	authH.Routes(r)
	r.Group(func(opt chi.Router) {
		opt.Use(middleware.OptionalAuth(sessionServiceVerifier{svc: sessSvc}, false))
		authH.OptionalAuthRoutes(opt)
	})
	r.Group(func(prot chi.Router) {
		prot.Use(middleware.RequireAuth(sessionServiceVerifier{svc: sessSvc}, false))
		authH.ProtectedRoutes(prot)
		acctH.Routes(prot)
	})

	return &accountTestEnv{
		clock:       clk,
		users:       users,
		sessions:    sessions,
		tokens:      tokens,
		mailer:      mailer,
		sessSvc:     sessSvc,
		acctSvc:     acctSvc,
		authSvc:     authSvc,
		authHandler: authH,
		acctHandler: acctH,
		router:      r,
	}
}

func TestAccountHandler_ConfirmEmail_Taken409(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAccountTestEnv(domain.User{
		ID:           1,
		Email:        "alice@maru.tv",
		Username:     "alice",
		DisplayName:  "Alice",
		PasswordHash: "hash:secret123",
		CreatedAt:    now,
	})

	raw, _, err := env.sessSvc.Create(context.Background(), 1, false, "Browser", "127.0.0.1")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	// Alice requests email change to target@maru.tv (currently free).
	reqChange := httptest.NewRequest(http.MethodPost, "/account/email", bytes.NewBufferString(`{"password":"secret123","new_email":"target@maru.tv"}`))
	reqChange.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	recChange := httptest.NewRecorder()
	env.router.ServeHTTP(recChange, reqChange)
	if recChange.Code != http.StatusAccepted {
		t.Fatalf("request email change status = %d, want 202; body = %s", recChange.Code, recChange.Body.String())
	}

	tok := env.mailer.lastToken("change_confirm")
	if tok == "" {
		t.Fatal("expected email change confirmation token")
	}

	// Before Alice confirms, another user registers target@maru.tv.
	if _, err := env.users.Create(context.Background(), domain.User{
		Email:        "target@maru.tv",
		Username:     "bob",
		DisplayName:  "Bob",
		PasswordHash: "hash:bobsecret1",
		CreatedAt:    now,
	}); err != nil {
		t.Fatalf("seed racing user: %v", err)
	}

	// Alice confirms — must return 409 Conflict.
	reqConfirm := httptest.NewRequest(http.MethodPost, "/account/email/confirm", bytes.NewBufferString(`{"token":"`+tok+`"}`))
	reqConfirm.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	recConfirm := httptest.NewRecorder()
	env.router.ServeHTTP(recConfirm, reqConfirm)

	if recConfirm.Code != http.StatusConflict {
		t.Fatalf("confirm email status = %d, want 409; body = %s", recConfirm.Code, recConfirm.Body.String())
	}
}

func TestAccountHandler_RevokeOtherUsersSession404(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAccountTestEnv(
		domain.User{ID: 1, Email: "alice@maru.tv", Username: "alice", PasswordHash: "hash:secret123", CreatedAt: now},
		domain.User{ID: 2, Email: "bob@maru.tv", Username: "bob", PasswordHash: "hash:secret123", CreatedAt: now},
	)

	aliceRaw, _, err := env.sessSvc.Create(context.Background(), 1, false, "AliceBrowser", "127.0.0.1")
	if err != nil {
		t.Fatalf("create alice session: %v", err)
	}
	_, bobSess, err := env.sessSvc.Create(context.Background(), 2, false, "BobBrowser", "127.0.0.2")
	if err != nil {
		t.Fatalf("create bob session: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/account/sessions/"+strconv.FormatInt(bobSess.ID, 10), nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: aliceRaw})
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
	}

	// Bob's session must still exist.
	bobSessions, err := env.sessSvc.List(context.Background(), 2)
	if err != nil || len(bobSessions) != 1 {
		t.Fatalf("bob sessions = %d, err = %v; want 1", len(bobSessions), err)
	}
}

func TestAccountHandler_Sessions_MarksCurrent(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAccountTestEnv(domain.User{
		ID:           1,
		Email:        "alice@maru.tv",
		Username:     "alice",
		PasswordHash: "hash:secret123",
		CreatedAt:    now,
	})

	raw1, sess1, err := env.sessSvc.Create(context.Background(), 1, false, "Chrome/120", "192.0.2.1")
	if err != nil {
		t.Fatalf("create session 1: %v", err)
	}
	if _, _, err := env.sessSvc.Create(context.Background(), 1, true, "Firefox/121", "192.0.2.2"); err != nil {
		t.Fatalf("create session 2: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/account/sessions", nil)
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
	}

	var list []struct {
		ID         int64     `json:"id"`
		UserAgent  string    `json:"user_agent"`
		IP         string    `json:"ip"`
		CreatedAt  time.Time `json:"created_at"`
		LastSeenAt time.Time `json:"last_seen_at"`
		Current    bool      `json:"current"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode sessions: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("len(sessions) = %d, want 2", len(list))
	}

	currentCount := 0
	for _, s := range list {
		if s.Current {
			currentCount++
			if s.ID != sess1.ID {
				t.Errorf("marked current ID = %d, want %d", s.ID, sess1.ID)
			}
		}
	}
	if currentCount != 1 {
		t.Errorf("currentCount = %d, want 1", currentCount)
	}
}

func TestAccountHandler_DeleteAccount_ClearsCookie(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAccountTestEnv(domain.User{
		ID:           1,
		Email:        "alice@maru.tv",
		Username:     "alice",
		PasswordHash: "hash:secret123",
		CreatedAt:    now,
	})

	raw, _, err := env.sessSvc.Create(context.Background(), 1, false, "Browser", "127.0.0.1")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	// Wrong password -> 403
	reqWrong := httptest.NewRequest(http.MethodDelete, "/account", bytes.NewBufferString(`{"password":"wrong","confirm_username":"alice"}`))
	reqWrong.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	recWrong := httptest.NewRecorder()
	env.router.ServeHTTP(recWrong, reqWrong)
	if recWrong.Code != http.StatusForbidden {
		t.Fatalf("wrong password status = %d, want 403", recWrong.Code)
	}

	// Confirmation mismatch -> 400
	reqMismatch := httptest.NewRequest(http.MethodDelete, "/account", bytes.NewBufferString(`{"password":"secret123","confirm_username":"bob"}`))
	reqMismatch.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	recMismatch := httptest.NewRecorder()
	env.router.ServeHTTP(recMismatch, reqMismatch)
	if recMismatch.Code != http.StatusBadRequest {
		t.Fatalf("mismatch status = %d, want 400", recMismatch.Code)
	}

	// Valid delete -> 204 + cookie cleared
	req := httptest.NewRequest(http.MethodDelete, "/account", bytes.NewBufferString(`{"password":"secret123","confirm_username":"alice"}`))
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	rec := httptest.NewRecorder()
	env.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204; body = %s", rec.Code, rec.Body.String())
	}
	c := findCookie(rec.Result().Cookies(), middleware.SessionCookieName)
	if c == nil || c.MaxAge >= 0 {
		t.Fatalf("expected cleared cookie with MaxAge < 0, got %+v", c)
	}
}

func TestAccountHandler_PasswordAndSessionMutations(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAccountTestEnv(domain.User{
		ID:           1,
		Email:        "alice@maru.tv",
		Username:     "alice",
		PasswordHash: "hash:secret123",
		CreatedAt:    now,
	})

	raw1, sess1, _ := env.sessSvc.Create(context.Background(), 1, false, "Browser1", "127.0.0.1")
	_, _, _ = env.sessSvc.Create(context.Background(), 1, false, "Browser2", "127.0.0.2")

	t.Run("PUT /account/password status mapping", func(t *testing.T) {
		// Weak password -> 400
		req := httptest.NewRequest(http.MethodPut, "/account/password", bytes.NewBufferString(`{"current_password":"secret123","new_password":"short"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("weak password status = %d, want 400", rec.Code)
		}

		// Wrong current password -> 403
		req = httptest.NewRequest(http.MethodPut, "/account/password", bytes.NewBufferString(`{"current_password":"wrongpass","new_password":"newpassword123"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec = httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("wrong password status = %d, want 403", rec.Code)
		}

		// Same password -> 400
		req = httptest.NewRequest(http.MethodPut, "/account/password", bytes.NewBufferString(`{"current_password":"secret123","new_password":"secret123"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec = httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("same password status = %d, want 400", rec.Code)
		}

		// Valid change -> 204
		req = httptest.NewRequest(http.MethodPut, "/account/password", bytes.NewBufferString(`{"current_password":"secret123","new_password":"newpassword123"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec = httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("valid change status = %d, want 204", rec.Code)
		}
	})

	t.Run("DELETE /account/sessions/{id} non-numeric returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/account/sessions/abc", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("non-numeric id status = %d, want 400", rec.Code)
		}
	})

	t.Run("DELETE /account/sessions revokes others and returns 204", func(t *testing.T) {
		_, _, _ = env.sessSvc.Create(context.Background(), 1, false, "Browser3", "127.0.0.3")
		req := httptest.NewRequest(http.MethodDelete, "/account/sessions", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
		remaining, _ := env.sessSvc.List(context.Background(), 1)
		if len(remaining) != 1 || remaining[0].ID != sess1.ID {
			t.Fatalf("remaining = %+v, want only sess1 (%d)", remaining, sess1.ID)
		}
	})

	t.Run("DELETE /account/sessions/{current} clears cookie", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/account/sessions/"+strconv.FormatInt(sess1.ID, 10), nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw1})
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204", rec.Code)
		}
		c := findCookie(rec.Result().Cookies(), middleware.SessionCookieName)
		if c == nil || c.MaxAge >= 0 {
			t.Fatalf("expected cleared cookie when revoking current session, got %+v", c)
		}
	})
}

package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type authTestEnv struct {
	clock    *fakeClock
	users    *fakeUserAccountRepo
	sessions *fakeSessionRepo
	tokens   *fakeEmailTokenRepo
	mailer   *fakeAccountMailer
	sessSvc  *service.SessionService
	acctSvc  *service.AccountService
	authSvc  *service.AuthService
	handler  *AuthHandler
	router   chi.Router
}

func newAuthTestEnv(seed ...domain.User) *authTestEnv {
	clk := newFakeClock(time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC))
	users := newFakeUserAccountRepo(seed...)
	sessions := newFakeSessionRepo()
	tokens := newFakeEmailTokenRepo()
	mailer := &fakeAccountMailer{}
	hasher := fakePasswordHasher{}

	sessSvc := service.NewSessionService(sessions, clk)
	acctSvc := service.NewAccountService(users, tokens, sessSvc, hasher, mailer, "http://localhost:3000", clk)
	authSvc := service.NewAuthService(users, hasher, sessSvc, acctSvc, clk)
	h := NewAuthHandler(authSvc, acctSvc, false)

	r := chi.NewRouter()
	h.Routes(r)
	r.Group(func(opt chi.Router) {
		opt.Use(middleware.OptionalAuth(sessionServiceVerifier{svc: sessSvc}, false))
		h.OptionalAuthRoutes(opt)
	})
	r.Group(func(prot chi.Router) {
		prot.Use(middleware.RequireAuth(sessionServiceVerifier{svc: sessSvc}, false))
		h.ProtectedRoutes(prot)
	})

	return &authTestEnv{
		clock:    clk,
		users:    users,
		sessions: sessions,
		tokens:   tokens,
		mailer:   mailer,
		sessSvc:  sessSvc,
		acctSvc:  acctSvc,
		authSvc:  authSvc,
		handler:  h,
		router:   r,
	}
}

func TestAuthHandler_Login_SetsCookie(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAuthTestEnv(domain.User{
		ID:           1,
		Email:        "alice@maru.tv",
		Username:     "alice",
		DisplayName:  "Alice",
		PasswordHash: "hash:secret123",
		CreatedAt:    now,
	})

	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBufferString(`{"email":"alice@maru.tv","password":"secret123","remember":true}`))
	req.RemoteAddr = "203.0.113.10:54321"
	req.Header.Set("User-Agent", "Mozilla/5.0")
	rec := httptest.NewRecorder()

	env.router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body["status"] != "ok" {
		t.Errorf("status field = %v, want ok", body["status"])
	}
	if _, hasToken := body["token"]; hasToken {
		t.Errorf("response body must not contain token field, got: %s", rec.Body.String())
	}

	cookie := findCookie(rec.Result().Cookies(), middleware.SessionCookieName)
	if cookie == nil {
		t.Fatalf("expected %s cookie to be set", middleware.SessionCookieName)
	}
	if cookie.Value == "" {
		t.Errorf("session cookie value is empty")
	}
	if !cookie.HttpOnly {
		t.Errorf("session cookie must be HttpOnly")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("session cookie SameSite = %v, want SameSiteLaxMode", cookie.SameSite)
	}

	// Verify IP was stripped of port in persisted session.
	sessList, err := env.sessSvc.List(context.Background(), 1)
	if err != nil || len(sessList) != 1 {
		t.Fatalf("sessions = %d, err = %v; want 1", len(sessList), err)
	}
	if sessList[0].IP != "203.0.113.10" {
		t.Errorf("session IP = %q, want %q", sessList[0].IP, "203.0.113.10")
	}
}

func TestAuthHandler_ForgotPassword_UnknownEmail202(t *testing.T) {
	verifiedAt := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	env := newAuthTestEnv(domain.User{
		ID:              1,
		Email:           "known@maru.tv",
		Username:        "known",
		DisplayName:     "Known",
		PasswordHash:    "hash:secret123",
		EmailVerifiedAt: &verifiedAt,
	})

	reqKnown := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewBufferString(`{"email":"known@maru.tv"}`))
	recKnown := httptest.NewRecorder()
	env.router.ServeHTTP(recKnown, reqKnown)

	reqUnknown := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewBufferString(`{"email":"nobody@maru.tv"}`))
	recUnknown := httptest.NewRecorder()
	env.router.ServeHTTP(recUnknown, reqUnknown)

	if recKnown.Code != http.StatusAccepted {
		t.Fatalf("known email status = %d, want 202", recKnown.Code)
	}
	if recUnknown.Code != http.StatusAccepted {
		t.Fatalf("unknown email status = %d, want 202", recUnknown.Code)
	}
	if recKnown.Body.String() != recUnknown.Body.String() {
		t.Errorf("bodies differ: known=%q unknown=%q", recKnown.Body.String(), recUnknown.Body.String())
	}

	var body map[string]string
	if err := json.Unmarshal(recUnknown.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	wantMsg := "if the email is registered, a reset link has been sent"
	if body["message"] != wantMsg {
		t.Errorf("message = %q, want %q", body["message"], wantMsg)
	}
}

func TestAuthHandler_Register_Logout_Verify_Reset(t *testing.T) {
	env := newAuthTestEnv()

	t.Run("register 201 sets cookie and 409 on duplicate", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"email":"new@maru.tv","password":"password123","display_name":"New User"}`))
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
		}
		if findCookie(rec.Result().Cookies(), middleware.SessionCookieName) == nil {
			t.Fatal("expected session cookie on register")
		}

		// Duplicate email returns 409
		reqDup := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewBufferString(`{"email":"new@maru.tv","password":"password123","display_name":"Dup"}`))
		recDup := httptest.NewRecorder()
		env.router.ServeHTTP(recDup, reqDup)
		if recDup.Code != http.StatusConflict {
			t.Fatalf("dup status = %d, want 409", recDup.Code)
		}
	})

	t.Run("logout clears cookie even without session", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
		rec := httptest.NewRecorder()
		env.router.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		c := findCookie(rec.Result().Cookies(), middleware.SessionCookieName)
		if c == nil || c.MaxAge >= 0 {
			t.Fatalf("expected cleared cookie with MaxAge < 0, got %+v", c)
		}
	})

	t.Run("verify-email invalid token returns 400 and valid token returns 200", func(t *testing.T) {
		reqBad := httptest.NewRequest(http.MethodPost, "/auth/verify-email", bytes.NewBufferString(`{"token":"bad"}`))
		recBad := httptest.NewRecorder()
		env.router.ServeHTTP(recBad, reqBad)
		if recBad.Code != http.StatusBadRequest {
			t.Fatalf("bad token status = %d, want 400", recBad.Code)
		}

		tok := env.mailer.lastToken("verify")
		if tok == "" {
			t.Fatal("expected verification email token from register")
		}
		reqGood := httptest.NewRequest(http.MethodPost, "/auth/verify-email", bytes.NewBufferString(`{"token":"`+tok+`"}`))
		recGood := httptest.NewRecorder()
		env.router.ServeHTTP(recGood, reqGood)
		if recGood.Code != http.StatusOK {
			t.Fatalf("good token status = %d, want 200; body = %s", recGood.Code, recGood.Body.String())
		}
	})

	t.Run("reset-password clears cookie on 200 and returns 400 on weak password", func(t *testing.T) {
		reqForgot := httptest.NewRequest(http.MethodPost, "/auth/forgot-password", bytes.NewBufferString(`{"email":"new@maru.tv"}`))
		recForgot := httptest.NewRecorder()
		env.router.ServeHTTP(recForgot, reqForgot)

		resetTok := env.mailer.lastToken("reset")
		if resetTok == "" {
			t.Fatal("expected reset token")
		}

		reqWeak := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewBufferString(`{"token":"`+resetTok+`","new_password":"short"}`))
		recWeak := httptest.NewRecorder()
		env.router.ServeHTTP(recWeak, reqWeak)
		if recWeak.Code != http.StatusBadRequest {
			t.Fatalf("weak password status = %d, want 400", recWeak.Code)
		}

		reqReset := httptest.NewRequest(http.MethodPost, "/auth/reset-password", bytes.NewBufferString(`{"token":"`+resetTok+`","new_password":"newpassword123"}`))
		recReset := httptest.NewRecorder()
		env.router.ServeHTTP(recReset, reqReset)
		if recReset.Code != http.StatusOK {
			t.Fatalf("reset status = %d, want 200; body = %s", recReset.Code, recReset.Body.String())
		}
		c := findCookie(recReset.Result().Cookies(), middleware.SessionCookieName)
		if c == nil || c.MaxAge >= 0 {
			t.Fatalf("expected cleared cookie after reset-password, got %+v", c)
		}
	})
}

func TestAuthHandler_VerifyEmailResend_Cooldown429(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	env := newAuthTestEnv(domain.User{
		ID:           1,
		Email:        "unverified@maru.tv",
		Username:     "unverified",
		DisplayName:  "Unverified",
		PasswordHash: "hash:secret123",
		CreatedAt:    now,
	})
	raw, _, err := env.sessSvc.Create(context.Background(), 1, false, "UA", "127.0.0.1")
	if err != nil {
		t.Fatalf("create session: %v", err)
	}

	req1 := httptest.NewRequest(http.MethodPost, "/auth/verify-email/resend", nil)
	req1.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	rec1 := httptest.NewRecorder()
	env.router.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusAccepted {
		t.Fatalf("first resend status = %d, want 202; body = %s", rec1.Code, rec1.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodPost, "/auth/verify-email/resend", nil)
	req2.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: raw})
	rec2 := httptest.NewRecorder()
	env.router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("second resend status = %d, want 429; body = %s", rec2.Code, rec2.Body.String())
	}
}

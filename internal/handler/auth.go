package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

const maxRequestBodyBytes = 1 << 20 // 1 MiB

// AuthHandler serves authentication, email verification, password reset, and email confirmation endpoints.
type AuthHandler struct {
	auth         *service.AuthService
	account      *service.AccountService
	secureCookie bool
}

// NewAuthHandler constructs an AuthHandler.
func NewAuthHandler(auth *service.AuthService, account *service.AccountService, secureCookie bool) *AuthHandler {
	return &AuthHandler{
		auth:         auth,
		account:      account,
		secureCookie: secureCookie,
	}
}

// Routes registers the public auth endpoints on r.
func (h *AuthHandler) Routes(r chi.Router) {
	r.Post("/auth/register", h.register)
	r.Post("/auth/login", h.login)
	r.Post("/auth/verify-email", h.verifyEmail)
	r.Post("/auth/forgot-password", h.forgotPassword)
	r.Post("/auth/reset-password", h.resetPassword)
}

// OptionalAuthRoutes registers endpoints that optionally inspect the current session.
func (h *AuthHandler) OptionalAuthRoutes(r chi.Router) {
	r.Post("/auth/logout", h.logout)
	r.Post("/account/email/confirm", h.confirmEmail)
}

// ProtectedRoutes registers auth endpoints that require an active session.
func (h *AuthHandler) ProtectedRoutes(r chi.Router) {
	r.Post("/auth/verify-email/resend", h.resendVerification)
}

type registerRequest struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Remember    bool   `json:"remember"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

type tokenRequest struct {
	Token string `json:"token"`
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

type resetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

func (h *AuthHandler) register(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := domain.ValidateEmail(req.Email); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	raw, sess, err := h.auth.Register(r.Context(), req.Email, req.Password, req.DisplayName, req.Remember, clientInfoFromRequest(r))
	switch {
	case errors.Is(err, domain.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email already registered")
	case errors.Is(err, domain.ErrWeakPassword):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		slog.Warn("registration failed", "error", err)
		writeError(w, http.StatusInternalServerError, "registration failed")
	default:
		middleware.SetSessionCookie(w, raw, sess.ExpiresAt, sess.Persistent, h.secureCookie)
		writeJSON(w, http.StatusCreated, map[string]string{"status": "ok"})
	}
}

func (h *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	raw, sess, err := h.auth.Login(r.Context(), req.Email, req.Password, req.Remember, clientInfoFromRequest(r))
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid credentials")
	case err != nil:
		slog.Warn("login failed", "error", err)
		writeError(w, http.StatusInternalServerError, "login failed")
	default:
		middleware.SetSessionCookie(w, raw, sess.ExpiresAt, sess.Persistent, h.secureCookie)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (h *AuthHandler) logout(w http.ResponseWriter, r *http.Request) {
	if userID, ok := middleware.UserID(r.Context()); ok {
		if sessionID, ok2 := middleware.SessionID(r.Context()); ok2 {
			if err := h.auth.Logout(r.Context(), userID, sessionID); err != nil && !errors.Is(err, domain.ErrSessionNotFound) {
				slog.Warn("logout revoke failed", "user_id", userID, "session_id", sessionID, "error", err)
			}
		}
	}
	middleware.ClearSessionCookie(w, h.secureCookie)
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AuthHandler) verifyEmail(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req tokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.account.VerifyEmail(r.Context(), req.Token)
	switch {
	case errors.Is(err, domain.ErrTokenInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		slog.Warn("verify email failed", "error", err)
		writeError(w, http.StatusInternalServerError, "could not verify email")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (h *AuthHandler) resendVerification(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	err := h.account.SendVerification(r.Context(), userID)
	switch {
	case errors.Is(err, domain.ErrTooSoon):
		writeError(w, http.StatusTooManyRequests, err.Error())
	case err != nil:
		slog.Warn("resend verification failed", "user_id", userID, "error", err)
		writeError(w, http.StatusInternalServerError, "could not send verification email")
	default:
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "ok"})
	}
}

func (h *AuthHandler) forgotPassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req forgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.account.ForgotPassword(r.Context(), req.Email); err != nil {
		slog.Warn("forgot password failed", "error", err)
	}
	writeJSON(w, http.StatusAccepted, map[string]string{
		"message": "if the email is registered, a reset link has been sent",
	})
}

func (h *AuthHandler) resetPassword(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req resetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.account.ResetPassword(r.Context(), req.Token, req.NewPassword)
	switch {
	case errors.Is(err, domain.ErrTokenInvalid), errors.Is(err, domain.ErrWeakPassword):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		slog.Warn("reset password failed", "error", err)
		writeError(w, http.StatusInternalServerError, "could not reset password")
	default:
		middleware.ClearSessionCookie(w, h.secureCookie)
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func (h *AuthHandler) confirmEmail(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req tokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	currentSessionID, _ := middleware.SessionID(r.Context())
	err := h.account.ConfirmEmailChange(r.Context(), req.Token, currentSessionID)
	switch {
	case errors.Is(err, domain.ErrTokenInvalid):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email already registered")
	case err != nil:
		slog.Warn("confirm email change failed", "error", err)
		writeError(w, http.StatusInternalServerError, "could not confirm email change")
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func clientInfoFromRequest(r *http.Request) service.ClientInfo {
	ip := strings.TrimSpace(r.RemoteAddr)
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	return service.ClientInfo{
		UserAgent: r.UserAgent(),
		IP:        ip,
	}
}

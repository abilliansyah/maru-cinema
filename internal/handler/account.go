package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

// AccountHandler serves authenticated account security and session management endpoints.
type AccountHandler struct {
	account      *service.AccountService
	sessions     *service.SessionService
	secureCookie bool
}

// NewAccountHandler constructs an AccountHandler.
func NewAccountHandler(account *service.AccountService, sessions *service.SessionService, secureCookie bool) *AccountHandler {
	return &AccountHandler{
		account:      account,
		sessions:     sessions,
		secureCookie: secureCookie,
	}
}

// Routes registers authenticated account endpoints on r. The caller must apply auth middleware.
func (h *AccountHandler) Routes(r chi.Router) {
	r.Put("/account/password", h.changePassword)
	r.Post("/account/email", h.requestEmailChange)
	r.Get("/account/sessions", h.listSessions)
	r.Delete("/account/sessions", h.revokeOtherSessions)
	r.Delete("/account/sessions/{id}", h.revokeSession)
	r.Delete("/account", h.deleteAccount)
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type requestEmailChangeRequest struct {
	Password string `json:"password"`
	NewEmail string `json:"new_email"`
}

type deleteAccountRequest struct {
	Password        string `json:"password"`
	ConfirmUsername string `json:"confirm_username"`
}

type sessionResponse struct {
	ID         int64     `json:"id"`
	UserAgent  string    `json:"user_agent"`
	IP         string    `json:"ip"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
	Current    bool      `json:"current"`
}

func (h *AccountHandler) changePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	currentSessionID, _ := middleware.SessionID(r.Context())

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req changePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.account.ChangePassword(r.Context(), userID, currentSessionID, req.CurrentPassword, req.NewPassword)
	switch {
	case errors.Is(err, domain.ErrWrongPassword):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrWeakPassword), errors.Is(err, domain.ErrSamePassword):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		slog.Warn("change password failed", "user_id", userID, "error", err)
		writeError(w, http.StatusInternalServerError, "could not change password")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *AccountHandler) requestEmailChange(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req requestEmailChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := domain.ValidateEmail(req.NewEmail); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	err := h.account.RequestEmailChange(r.Context(), userID, req.Password, req.NewEmail)
	switch {
	case errors.Is(err, domain.ErrWrongPassword):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email already registered")
	case err != nil:
		slog.Warn("request email change failed", "user_id", userID, "error", err)
		writeError(w, http.StatusInternalServerError, "could not request email change")
	default:
		writeJSON(w, http.StatusAccepted, map[string]string{"status": "ok"})
	}
}

func (h *AccountHandler) listSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	currentSessionID, _ := middleware.SessionID(r.Context())

	w.Header().Set("Cache-Control", "private, no-store")

	sessions, err := h.sessions.List(r.Context(), userID)
	if err != nil {
		slog.Warn("list sessions failed", "user_id", userID, "error", err)
		writeError(w, http.StatusInternalServerError, "could not list sessions")
		return
	}

	out := make([]sessionResponse, len(sessions))
	for i, s := range sessions {
		out[i] = sessionResponse{
			ID:         s.ID,
			UserAgent:  s.UserAgent,
			IP:         s.IP,
			CreatedAt:  s.CreatedAt,
			LastSeenAt: s.LastSeenAt,
			Current:    s.ID == currentSessionID,
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *AccountHandler) revokeSession(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid session id")
		return
	}

	if err := h.sessions.Revoke(r.Context(), userID, id); err != nil {
		if errors.Is(err, domain.ErrSessionNotFound) {
			writeError(w, http.StatusNotFound, "session not found")
			return
		}
		slog.Warn("revoke session failed", "user_id", userID, "session_id", id, "error", err)
		writeError(w, http.StatusInternalServerError, "could not revoke session")
		return
	}

	if currentSessionID, ok := middleware.SessionID(r.Context()); ok && id == currentSessionID {
		middleware.ClearSessionCookie(w, h.secureCookie)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AccountHandler) revokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	currentSessionID, _ := middleware.SessionID(r.Context())

	if err := h.sessions.RevokeOthers(r.Context(), userID, currentSessionID); err != nil {
		slog.Warn("revoke other sessions failed", "user_id", userID, "error", err)
		writeError(w, http.StatusInternalServerError, "could not revoke sessions")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AccountHandler) deleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)
	var req deleteAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	err := h.account.DeleteAccount(r.Context(), userID, req.Password, req.ConfirmUsername)
	switch {
	case errors.Is(err, domain.ErrWrongPassword):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrConfirmationMismatch):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		slog.Warn("delete account failed", "user_id", userID, "error", err)
		writeError(w, http.StatusInternalServerError, "could not delete account")
	default:
		middleware.ClearSessionCookie(w, h.secureCookie)
		w.WriteHeader(http.StatusNoContent)
	}
}

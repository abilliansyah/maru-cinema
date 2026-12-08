package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

// ProfileHandler serves public user profiles and authenticated profile management endpoints.
type ProfileHandler struct {
	svc *service.ProfileService
}

// NewProfileHandler constructs a ProfileHandler.
func NewProfileHandler(svc *service.ProfileService) *ProfileHandler {
	return &ProfileHandler{svc: svc}
}

// PublicRoutes registers unauthenticated profile routes on r.
func (h *ProfileHandler) PublicRoutes(r chi.Router) {
	r.Get("/users/{username}", h.publicProfile)
}

// ProtectedRoutes registers authenticated profile routes on r. The caller must apply auth middleware.
func (h *ProfileHandler) ProtectedRoutes(r chi.Router) {
	r.Get("/auth/me", h.me)
	r.Patch("/profile/me", h.updateMe)
}

type meResponse struct {
	ID            int64     `json:"id"`
	Email         string    `json:"email"`
	EmailVerified bool      `json:"email_verified"`
	Username      string    `json:"username"`
	DisplayName   string    `json:"display_name"`
	Bio           string    `json:"bio"`
	CreatedAt     time.Time `json:"created_at"`
}

func toMeResponse(u domain.User) meResponse {
	return meResponse{
		ID:            u.ID,
		Email:         u.Email,
		EmailVerified: u.EmailVerifiedAt != nil,
		Username:      u.Username,
		DisplayName:   u.DisplayName,
		Bio:           u.Bio,
		CreatedAt:     u.CreatedAt,
	}
}

type updateProfileRequest struct {
	DisplayName string `json:"display_name"`
	Username    string `json:"username"`
	Bio         string `json:"bio"`
}

func (h *ProfileHandler) publicProfile(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	profile, err := h.svc.PublicProfile(r.Context(), username)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load user profile")
	default:
		writeJSON(w, http.StatusOK, profile)
	}
}

func (h *ProfileHandler) me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	u, err := h.svc.Me(r.Context(), userID)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load profile")
	default:
		writeJSON(w, http.StatusOK, toMeResponse(u))
	}
}

func (h *ProfileHandler) updateMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req updateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	u, err := h.svc.UpdateMe(r.Context(), userID, req.DisplayName, req.Username, req.Bio)
	switch {
	case errors.Is(err, domain.ErrInvalidUsername), errors.Is(err, service.ErrInvalidProfile):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username already taken")
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not update profile")
	default:
		writeJSON(w, http.StatusOK, toMeResponse(u))
	}
}

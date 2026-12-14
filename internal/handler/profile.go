package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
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
	r.Get("/users/{username}/diary", h.diary)
	r.Get("/users/{username}/stats", h.detailedStats)
}

// ProtectedRoutes registers authenticated profile routes on r. The caller must apply auth middleware.
func (h *ProfileHandler) ProtectedRoutes(r chi.Router) {
	r.Get("/auth/me", h.me)
	r.Patch("/profile/me", h.updateMe)
	r.Put("/profile/me/favorites", h.setFavorites)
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

type setFavoritesRequest struct {
	Items []domain.FavoriteInput `json:"items"`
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

func (h *ProfileHandler) setFavorites(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req setFavoritesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	items, err := h.svc.SetFavorites(r.Context(), userID, req.Items)
	switch {
	case errors.Is(err, service.ErrInvalidProfile), errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrMediaNotFound), errors.Is(err, domain.ErrFilmNotFound), errors.Is(err, domain.ErrSeriesNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not update favorites")
	default:
		w.Header().Set("Cache-Control", "private, no-store")
		writeJSON(w, http.StatusOK, items)
	}
}

func (h *ProfileHandler) diary(w http.ResponseWriter, r *http.Request) {
	year, ok := parseOptionalYearQuery(w, r)
	if !ok {
		return
	}
	username := chi.URLParam(r, "username")
	resp, err := h.svc.Diary(r.Context(), username, year)
	switch {
	case errors.Is(err, service.ErrInvalidProfile):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load diary")
	default:
		w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=60")
		writeJSON(w, http.StatusOK, resp)
	}
}

func (h *ProfileHandler) detailedStats(w http.ResponseWriter, r *http.Request) {
	year, ok := parseOptionalYearQuery(w, r)
	if !ok {
		return
	}
	username := chi.URLParam(r, "username")
	stats, err := h.svc.DetailedStats(r.Context(), username, year)
	switch {
	case errors.Is(err, service.ErrInvalidProfile):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load profile stats")
	default:
		w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=120")
		writeJSON(w, http.StatusOK, stats)
	}
}

func parseOptionalYearQuery(w http.ResponseWriter, r *http.Request) (int, bool) {
	rawYear := strings.TrimSpace(r.URL.Query().Get("year"))
	if rawYear == "" {
		return 0, true
	}
	y, err := strconv.Atoi(rawYear)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid year")
		return 0, false
	}
	return y, true
}

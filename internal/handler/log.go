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

// LogHandler serves media log, review, review-like, and community aggregation endpoints.
type LogHandler struct {
	svc *service.LogService
}

// NewLogHandler constructs a LogHandler.
func NewLogHandler(svc *service.LogService) *LogHandler {
	return &LogHandler{svc: svc}
}

// OptionalAuthRoutes registers public routes that optionally personalize responses for logged-in viewers.
func (h *LogHandler) OptionalAuthRoutes(r chi.Router) {
	r.Get("/media/{type}/{slug}/community", h.mediaCommunity)
	r.Get("/media/{type}/{slug}/reviews", h.mediaReviews)
	r.Get("/users/{username}/logs", h.userLogs)
	r.Get("/community/most-liked", h.mostLiked)
	r.Get("/community/recent-reviews", h.recentReviews)
}

// ProtectedRoutes registers authenticated write routes. The caller must apply auth middleware.
func (h *LogHandler) ProtectedRoutes(r chi.Router) {
	r.Put("/logs/{type}/{slug}", h.upsertLog)
	r.Delete("/logs/{type}/{slug}", h.deleteLog)
	r.Post("/reviews/{logId}/like", h.likeReview)
	r.Delete("/reviews/{logId}/like", h.unlikeReview)
}

type upsertLogRequest struct {
	Watched         bool     `json:"watched"`
	Liked           bool     `json:"liked"`
	Rating          *float64 `json:"rating"`
	ReviewText      string   `json:"review_text"`
	ContainsSpoiler bool     `json:"contains_spoiler"`
	WatchedAt       *string  `json:"watched_at"`
}

func parseWatchedAt(raw *string) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if t, err := time.Parse("2006-01-02", trimmed); err == nil {
		return &t, nil
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return &t, nil
	}
	return nil, errors.New("watched_at must be YYYY-MM-DD or RFC3339")
}

func (h *LogHandler) upsertLog(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req upsertLogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	watchedAt, err := parseWatchedAt(req.WatchedAt)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	mediaType := chi.URLParam(r, "type")
	mediaSlug := chi.URLParam(r, "slug")

	saved, deleted, err := h.svc.UpsertLog(r.Context(), userID, mediaType, mediaSlug, service.LogUpsertInput{
		Watched:         req.Watched,
		Liked:           req.Liked,
		Rating:          req.Rating,
		ReviewText:      req.ReviewText,
		ContainsSpoiler: req.ContainsSpoiler,
		WatchedAt:       watchedAt,
	})
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType),
		errors.Is(err, domain.ErrInvalidRating),
		errors.Is(err, domain.ErrCannotUnwatchRated):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrMediaNotFound):
		writeError(w, http.StatusNotFound, "media not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not save media log")
	case deleted:
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, http.StatusOK, saved)
	}
}

func (h *LogHandler) deleteLog(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	mediaType := chi.URLParam(r, "type")
	mediaSlug := chi.URLParam(r, "slug")

	err := h.svc.DeleteLog(r.Context(), userID, mediaType, mediaSlug)
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not delete media log")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *LogHandler) mediaCommunity(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	mediaType := chi.URLParam(r, "type")
	mediaSlug := chi.URLParam(r, "slug")

	stats, _, err := h.svc.GetMediaCommunity(r.Context(), mediaType, mediaSlug, viewerID)
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load media community stats")
	default:
		writeJSON(w, http.StatusOK, stats)
	}
}

func (h *LogHandler) mediaReviews(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	mediaType := chi.URLParam(r, "type")
	mediaSlug := chi.URLParam(r, "slug")
	q := r.URL.Query()

	items, err := h.svc.ListMediaReviews(
		r.Context(),
		mediaType,
		mediaSlug,
		q.Get("sort"),
		viewerID,
		atoiDefault(q.Get("limit"), 10),
		atoiDefault(q.Get("offset"), 0),
	)
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load media reviews")
	default:
		writeJSON(w, http.StatusOK, items)
	}
}

func (h *LogHandler) userLogs(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	username := chi.URLParam(r, "username")
	q := r.URL.Query()

	items, err := h.svc.ListUserLogsByUsername(
		r.Context(),
		username,
		q.Get("filter"),
		q.Get("media_type"),
		q.Get("sort"),
		viewerID,
		atoiDefault(q.Get("limit"), 24),
		atoiDefault(q.Get("offset"), 0),
	)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load user logs")
	default:
		writeJSON(w, http.StatusOK, items)
	}
}

func (h *LogHandler) likeReview(w http.ResponseWriter, r *http.Request) {
	h.setReviewLike(w, r, true)
}

func (h *LogHandler) unlikeReview(w http.ResponseWriter, r *http.Request) {
	h.setReviewLike(w, r, false)
}

func (h *LogHandler) setReviewLike(w http.ResponseWriter, r *http.Request, liked bool) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	logID, err := strconv.ParseInt(chi.URLParam(r, "logId"), 10, 64)
	if err != nil || logID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid log id")
		return
	}

	count, err := h.svc.ToggleReviewLike(r.Context(), userID, logID, liked)
	switch {
	case errors.Is(err, domain.ErrMediaNotFound):
		writeError(w, http.StatusNotFound, "review not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not update review like")
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"liked":      liked,
			"like_count": count,
		})
	}
}

func (h *LogHandler) mostLiked(w http.ResponseWriter, r *http.Request) {
	limit := atoiDefault(r.URL.Query().Get("limit"), 16)
	items, err := h.svc.MostLiked(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load most liked media")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	writeJSON(w, http.StatusOK, items)
}

func (h *LogHandler) recentReviews(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	limit := atoiDefault(r.URL.Query().Get("limit"), 6)
	items, err := h.svc.RecentReviews(r.Context(), viewerID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load recent reviews")
		return
	}
	if viewerID == 0 {
		w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	} else {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	writeJSON(w, http.StatusOK, items)
}

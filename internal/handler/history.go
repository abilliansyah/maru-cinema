package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

// HistoryHandler serves per-user watch history endpoints. All routes require authentication.
type HistoryHandler struct {
	history *service.HistoryService
}

// NewHistoryHandler constructs a HistoryHandler.
func NewHistoryHandler(history *service.HistoryService) *HistoryHandler {
	return &HistoryHandler{history: history}
}

// Routes registers the watch history endpoints on r. The caller must apply auth middleware.
func (h *HistoryHandler) Routes(r chi.Router) {
	r.Get("/history", h.list)
	r.Post("/history", h.record)
	r.Delete("/history/{mediaType}/{slug}", h.delete)
	r.Get("/history/series/{slug}", h.seriesProgress)
}

type recordHistoryRequest struct {
	MediaType       string `json:"media_type"`
	MediaSlug       string `json:"media_slug"`
	Title           string `json:"title"`
	PosterURL       string `json:"poster_url"`
	ProgressSeconds int    `json:"progress_seconds"`
	DurationSeconds int    `json:"duration_seconds"`
	SeasonNumber    int    `json:"season_number"`
	EpisodeNumber   int    `json:"episode_number"`
}

func (h *HistoryHandler) list(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	items, err := h.history.List(r.Context(), userID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load watch history")
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *HistoryHandler) record(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB maximum body limit
	var req recordHistoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	err := h.history.RecordProgress(r.Context(), domain.WatchHistoryItem{
		UserID:          userID,
		MediaType:       req.MediaType,
		MediaSlug:       req.MediaSlug,
		Title:           req.Title,
		PosterURL:       req.PosterURL,
		ProgressSeconds: req.ProgressSeconds,
		DurationSeconds: req.DurationSeconds,
		SeasonNumber:    req.SeasonNumber,
		EpisodeNumber:   req.EpisodeNumber,
	})
	if err != nil {
		if errors.Is(err, service.ErrInvalidHistoryInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to save watch history", "error", err)
		writeError(w, http.StatusInternalServerError, "could not save watch history")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HistoryHandler) delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	mediaType := chi.URLParam(r, "mediaType")
	slug := chi.URLParam(r, "slug")
	if err := h.history.DeleteHistory(r.Context(), userID, mediaType, slug); err != nil {
		if errors.Is(err, service.ErrInvalidHistoryInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to delete watch history", "error", err)
		writeError(w, http.StatusInternalServerError, "could not delete watch history")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *HistoryHandler) seriesProgress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	slug := chi.URLParam(r, "slug")
	progress, err := h.history.GetSeriesProgress(r.Context(), userID, slug)
	if err != nil {
		if errors.Is(err, service.ErrInvalidHistoryInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		slog.Error("failed to load series watch progress", "error", err)
		writeError(w, http.StatusInternalServerError, "could not load series watch progress")
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

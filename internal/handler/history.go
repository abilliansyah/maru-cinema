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
}

type recordHistoryRequest struct {
	MediaType       string `json:"media_type"`
	MediaSlug       string `json:"media_slug"`
	Title           string `json:"title"`
	PosterURL       string `json:"poster_url"`
	ProgressSeconds int    `json:"progress_seconds"`
	DurationSeconds int    `json:"duration_seconds"`
}

func (h *HistoryHandler) list(w http.ResponseWriter, r *http.Request) {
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

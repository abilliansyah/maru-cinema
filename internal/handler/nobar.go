package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

const nobarKeepAliveInterval = 20 * time.Second

// NobarHandler serves Nobar watch-party room, playback control, chat, and SSE endpoints.
type NobarHandler struct {
	nobar *service.NobarService
}

// NewNobarHandler constructs a NobarHandler.
func NewNobarHandler(nobar *service.NobarService) *NobarHandler {
	return &NobarHandler{nobar: nobar}
}

// Routes registers the Nobar endpoints on r. The caller must apply auth middleware.
func (h *NobarHandler) Routes(r chi.Router) {
	r.Post("/nobar/rooms", h.createRoom)
	r.Get("/nobar/rooms/{code}", h.getRoom)
	r.Get("/nobar/rooms/{code}/events", h.events)
	r.Post("/nobar/rooms/{code}/control", h.control)
	r.Post("/nobar/rooms/{code}/chat", h.chat)
}

type createNobarRoomRequest struct {
	MediaType     string `json:"media_type"`
	MediaSlug     string `json:"media_slug"`
	SeasonNumber  int    `json:"season_number"`
	EpisodeNumber int    `json:"episode_number"`
}

type nobarControlRequest struct {
	Action        string  `json:"action"`
	PositionSec   float64 `json:"position_sec"`
	SeasonNumber  int     `json:"season_number"`
	EpisodeNumber int     `json:"episode_number"`
}

type nobarChatRequest struct {
	Text string `json:"text"`
}

func (h *NobarHandler) createRoom(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req createNobarRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	snap, err := h.nobar.CreateRoom(r.Context(), userID, service.CreateNobarRoomInput{
		MediaType:     req.MediaType,
		MediaSlug:     req.MediaSlug,
		SeasonNumber:  req.SeasonNumber,
		EpisodeNumber: req.EpisodeNumber,
	})
	if err != nil {
		writeNobarError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, snap)
}

func (h *NobarHandler) getRoom(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if _, ok := middleware.UserID(r.Context()); !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	code := chi.URLParam(r, "code")
	snap, err := h.nobar.GetRoom(r.Context(), code)
	if err != nil {
		writeNobarError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (h *NobarHandler) control(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req nobarControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	code := chi.URLParam(r, "code")
	state, err := h.nobar.ControlRoom(r.Context(), userID, code, service.NobarControlInput{
		Action:        req.Action,
		PositionSec:   req.PositionSec,
		SeasonNumber:  req.SeasonNumber,
		EpisodeNumber: req.EpisodeNumber,
	})
	if err != nil {
		writeNobarError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, state)
}

func (h *NobarHandler) chat(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req nobarChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	code := chi.URLParam(r, "code")
	msg, err := h.nobar.SendChat(r.Context(), userID, code, req.Text)
	if err != nil {
		writeNobarError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, msg)
}

func (h *NobarHandler) events(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	code := chi.URLParam(r, "code")
	snap, eventsCh, unsubscribe, err := h.nobar.Subscribe(r.Context(), userID, code)
	if err != nil {
		writeNobarError(w, err)
		return
	}
	defer unsubscribe()

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	if err := writeSSEEvent(w, rc, domain.NobarEventSync, snap); err != nil {
		return
	}

	ticker := time.NewTicker(nobarKeepAliveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, ok := <-eventsCh:
			if !ok {
				return
			}
			if err := writeSSEEvent(w, rc, ev.Type, ev); err != nil {
				return
			}
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
	}
}

func writeSSEEvent(w http.ResponseWriter, rc *http.ResponseController, eventName string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, raw); err != nil {
		return err
	}
	return rc.Flush()
}

func writeNobarError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNobarRoomNotFound),
		errors.Is(err, domain.ErrFilmNotFound),
		errors.Is(err, domain.ErrSeriesNotFound),
		errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domain.ErrNobarForbidden):
		writeError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, domain.ErrNobarInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("nobar handler error", "error", err)
		writeError(w, http.StatusInternalServerError, "nobar request failed")
	}
}

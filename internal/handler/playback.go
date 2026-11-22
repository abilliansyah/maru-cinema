package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// PlaybackHandler issues signed playback URLs.
type PlaybackHandler struct {
	playback *service.PlaybackService
}

// NewPlaybackHandler constructs a PlaybackHandler.
func NewPlaybackHandler(playback *service.PlaybackService) *PlaybackHandler {
	return &PlaybackHandler{playback: playback}
}

// Routes registers the playback endpoint on r.
func (h *PlaybackHandler) Routes(r chi.Router) {
	r.Get("/films/{slug}/playback", h.url)
}

type playbackResponse struct {
	URL       string            `json:"url"`
	Subtitles []domain.Subtitle `json:"subtitles"`
}

func (h *PlaybackHandler) url(w http.ResponseWriter, r *http.Request) {
	info, err := h.playback.Playback(r.Context(), chi.URLParam(r, "slug"))
	if errors.Is(err, domain.ErrFilmNotFound) {
		writeError(w, http.StatusNotFound, "film not found")
		return
	}
	if err != nil {
		// Distinguish policy errors from upstream failures
		msg := err.Error()
		if strings.Contains(msg, "not available for playback") {
			writeError(w, http.StatusForbidden, msg)
			return
		}
		// Upstream resolution failures (IDLIX 404, timeout, rate limit)
		writeError(w, http.StatusBadGateway, msg)
		return
	}
	writeJSON(w, http.StatusOK, playbackResponse{URL: info.URL, Subtitles: info.Subtitles})
}

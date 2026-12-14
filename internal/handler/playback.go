package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

const (
	errCodeIDLIXSessionExpired = "idlix_session_expired"
	errCodeUpstreamUnavailable = "upstream_unavailable"
	msgIDLIXSessionExpired     = "Sesi sumber video IDLIX telah kedaluwarsa atau memerlukan verifikasi."
	msgUpstreamUnavailable     = "Server sumber video sedang sibuk atau tidak dapat dijangkau."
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
	w.Header().Set("Cache-Control", "private, no-store")
	slug := chi.URLParam(r, "slug")

	info, err := h.playback.Playback(r.Context(), slug)
	if errors.Is(err, domain.ErrFilmNotFound) {
		writeError(w, http.StatusNotFound, "film not found")
		return
	}
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not available for playback") {
			writeError(w, http.StatusForbidden, msg)
			return
		}
		if errors.Is(err, domain.ErrUpstreamSessionExpired) {
			slog.Warn("film playback upstream session expired", "slug", slug, "code", errCodeIDLIXSessionExpired, "error", err)
			writeErrorCode(w, http.StatusBadGateway, errCodeIDLIXSessionExpired, msgIDLIXSessionExpired)
			return
		}
		slog.Warn("film playback upstream failure", "slug", slug, "code", errCodeUpstreamUnavailable, "error", err)
		writeErrorCode(w, http.StatusBadGateway, errCodeUpstreamUnavailable, msgUpstreamUnavailable)
		return
	}
	writeJSON(w, http.StatusOK, playbackResponse{URL: info.URL, Subtitles: info.Subtitles})
}

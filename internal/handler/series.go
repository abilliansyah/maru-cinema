package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// SeriesPlaybackResolver resolves direct stream URL for a series episode.
type SeriesPlaybackResolver interface {
	ResolveEpisodeStream(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error)
}

// SeriesHandler serves TV series endpoints.
type SeriesHandler struct {
	series   *service.SeriesService
	resolver SeriesPlaybackResolver
}

// NewSeriesHandler constructs a SeriesHandler.
func NewSeriesHandler(series *service.SeriesService, resolver SeriesPlaybackResolver) *SeriesHandler {
	return &SeriesHandler{series: series, resolver: resolver}
}

// Routes registers public series catalog endpoints on r.
func (h *SeriesHandler) Routes(r chi.Router) {
	r.Get("/series", h.list)
	r.Get("/series/{slug}", h.get)
	r.Get("/series/{slug}/related", h.related)
	r.Get("/series/{slug}/seasons/{season}", h.seasonEpisodes)
}

// PlaybackRoutes registers authenticated playback endpoints on r.
func (h *SeriesHandler) PlaybackRoutes(r chi.Router) {
	r.Get("/series/{slug}/seasons/{season}/episodes/{episode}/playback", h.playback)
}

func (h *SeriesHandler) seasonEpisodes(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	seasonNum := atoiDefault(chi.URLParam(r, "season"), 1)
	eps, err := h.series.SeasonEpisodes(r.Context(), slug, seasonNum)
	if errors.Is(err, domain.ErrSeriesNotFound) || errors.Is(err, domain.ErrSeasonNotFound) {
		writeError(w, http.StatusNotFound, "season not found")
		return
	}
	if err != nil {
		slog.Error("failed to load season episodes", "slug", slug, "season", seasonNum, "error", err)
		writeError(w, http.StatusInternalServerError, "could not load season episodes")
		return
	}
	writeJSON(w, http.StatusOK, eps)
}

func (h *SeriesHandler) list(w http.ResponseWriter, r *http.Request) {
	limit := atoiDefault(r.URL.Query().Get("limit"), 24)
	page := atoiDefault(r.URL.Query().Get("page"), 1)
	offset := atoiDefault(r.URL.Query().Get("offset"), -1)
	if offset < 0 {
		if page < 1 {
			page = 1
		}
		offset = (page - 1) * limit
	}

	year := atoiDefault(r.URL.Query().Get("year"), 0)
	yearFrom := atoiDefault(r.URL.Query().Get("year_from"), year)
	yearTo := atoiDefault(r.URL.Query().Get("year_to"), year)

	filter := service.SeriesFilter{
		GenreSlug: r.URL.Query().Get("genre"),
		Query:     r.URL.Query().Get("q"),
		Sort:      strings.TrimSpace(r.URL.Query().Get("sort")),
		YearFrom:  yearFrom,
		YearTo:    yearTo,
		Limit:     limit,
		Offset:    offset,
	}

	total, err := h.series.Count(r.Context(), filter)
	if err != nil {
		slog.Warn("failed to count series", "error", err)
	} else {
		w.Header().Set("X-Total-Count", strconv.Itoa(total))
	}

	list, err := h.series.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list series")
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (h *SeriesHandler) get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	ser, err := h.series.BySlug(r.Context(), slug)
	if errors.Is(err, domain.ErrSeriesNotFound) {
		writeError(w, http.StatusNotFound, "series not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load series")
		return
	}
	writeJSON(w, http.StatusOK, ser)
}

func (h *SeriesHandler) related(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	limit := atoiDefault(r.URL.Query().Get("limit"), 12)
	list, err := h.series.RelatedSeries(r.Context(), slug, limit)
	if errors.Is(err, domain.ErrSeriesNotFound) {
		writeError(w, http.StatusNotFound, "series not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load related series")
		return
	}
	if list == nil {
		list = []domain.Series{}
	}
	w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=600")
	writeJSON(w, http.StatusOK, list)
}

func (h *SeriesHandler) playback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	slug := chi.URLParam(r, "slug")
	seasonNum := atoiDefault(chi.URLParam(r, "season"), 1)
	episodeNum := atoiDefault(chi.URLParam(r, "episode"), 1)

	ep, err := h.series.Episode(r.Context(), slug, seasonNum, episodeNum)
	var epID string
	if err == nil {
		epID = ep.IDLIXEpisodeID
		if ep.StreamURL != "" && !strings.Contains(ep.StreamURL, "idlix") && !strings.Contains(ep.StreamURL, "api/watch") && !strings.Contains(ep.StreamURL, "asia9sports") {
			writeJSON(w, http.StatusOK, domain.PlaybackInfo{URL: ep.StreamURL})
			return
		}
	}

	if h.resolver == nil {
		writeError(w, http.StatusNotImplemented, "playback resolver not configured")
		return
	}

	info, err := h.resolver.ResolveEpisodeStream(r.Context(), slug, seasonNum, episodeNum, epID)
	if err != nil {
		if errors.Is(err, domain.ErrUpstreamSessionExpired) {
			slog.Warn("series playback upstream session expired", "slug", slug, "season", seasonNum, "episode", episodeNum, "code", errCodeIDLIXSessionExpired, "error", err)
			writeErrorCode(w, http.StatusBadGateway, errCodeIDLIXSessionExpired, msgIDLIXSessionExpired)
			return
		}
		msg := err.Error()
		if strings.Contains(msg, "not found") || strings.Contains(msg, "tidak ditemukan") {
			writeError(w, http.StatusNotFound, msg)
			return
		}
		slog.Warn("series playback upstream failure", "slug", slug, "season", seasonNum, "episode", episodeNum, "code", errCodeUpstreamUnavailable, "error", err)
		writeErrorCode(w, http.StatusBadGateway, errCodeUpstreamUnavailable, msgUpstreamUnavailable)
		return
	}

	writeJSON(w, http.StatusOK, info)
}


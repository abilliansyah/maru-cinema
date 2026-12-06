package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

// WatchlistHandler serves a user's saved films. All routes require authentication.
type WatchlistHandler struct {
	watchlist *service.WatchlistService
}

// NewWatchlistHandler constructs a WatchlistHandler.
func NewWatchlistHandler(watchlist *service.WatchlistService) *WatchlistHandler {
	return &WatchlistHandler{watchlist: watchlist}
}

// Routes registers the watchlist endpoints on r. The caller must apply auth middleware.
func (h *WatchlistHandler) Routes(r chi.Router) {
	r.Get("/watchlist", h.list)
	r.Post("/watchlist/{slug}", h.add)
	r.Delete("/watchlist/{slug}", h.remove)
	r.Get("/watchlist/series", h.listSeries)
	r.Post("/watchlist/series/{slug}", h.addSeries)
	r.Delete("/watchlist/series/{slug}", h.removeSeries)
}

func (h *WatchlistHandler) list(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	films, err := h.watchlist.List(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load watchlist")
		return
	}
	writeJSON(w, http.StatusOK, toFilmResponses(films))
}

func (h *WatchlistHandler) add(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.watchlist.Add(r.Context(), userID, chi.URLParam(r, "slug"))
	switch {
	case errors.Is(err, domain.ErrAlreadyInWatchlist):
		writeError(w, http.StatusConflict, "film already in watchlist")
	case errors.Is(err, domain.ErrFilmNotFound):
		writeError(w, http.StatusNotFound, "film not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not add to watchlist")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *WatchlistHandler) remove(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.watchlist.Remove(r.Context(), userID, chi.URLParam(r, "slug"))
	switch {
	case errors.Is(err, domain.ErrNotInWatchlist):
		writeError(w, http.StatusNotFound, "film not in watchlist")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not remove from watchlist")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *WatchlistHandler) listSeries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	items, err := h.watchlist.ListSeries(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load series watchlist")
		return
	}
	if items == nil {
		items = []domain.Series{}
	}
	writeJSON(w, http.StatusOK, items)
}

func (h *WatchlistHandler) addSeries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.watchlist.AddSeries(r.Context(), userID, chi.URLParam(r, "slug"))
	switch {
	case errors.Is(err, domain.ErrAlreadyInWatchlist):
		writeError(w, http.StatusConflict, "series already in watchlist")
	case errors.Is(err, domain.ErrSeriesNotFound):
		writeError(w, http.StatusNotFound, "series not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not add series to watchlist")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *WatchlistHandler) removeSeries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	err := h.watchlist.RemoveSeries(r.Context(), userID, chi.URLParam(r, "slug"))
	switch {
	case errors.Is(err, domain.ErrSeriesNotFound), errors.Is(err, domain.ErrNotInWatchlist):
		writeError(w, http.StatusNotFound, "series not in watchlist")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not remove series from watchlist")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

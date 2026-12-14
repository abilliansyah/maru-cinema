// Package handler adapts HTTP requests to application use cases.
// Framework and HTTP types (http.ResponseWriter, *http.Request) stop here.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// CatalogHandler serves catalog read endpoints.
type CatalogHandler struct {
	catalog *service.CatalogService
}

// NewCatalogHandler constructs a CatalogHandler.
func NewCatalogHandler(catalog *service.CatalogService) *CatalogHandler {
	return &CatalogHandler{catalog: catalog}
}

// Routes registers the catalog endpoints on r.
func (h *CatalogHandler) Routes(r chi.Router) {
	r.Get("/films", h.list)
	r.Get("/films/{slug}", h.get)
	r.Get("/films/{slug}/related", h.related)
	r.Get("/search", h.search)
	r.Get("/genres", h.genres)
}

func (h *CatalogHandler) list(w http.ResponseWriter, r *http.Request) {
	year := atoiDefault(r.URL.Query().Get("year"), 0)
	yearFrom := atoiDefault(r.URL.Query().Get("year_from"), year)
	yearTo := atoiDefault(r.URL.Query().Get("year_to"), year)

	filter := service.FilmFilter{
		GenreSlug: r.URL.Query().Get("genre"),
		YearFrom:  yearFrom,
		YearTo:    yearTo,
		Sort:      strings.TrimSpace(r.URL.Query().Get("sort")),
		Limit:     atoiDefault(r.URL.Query().Get("limit"), 20),
		Offset:    atoiDefault(r.URL.Query().Get("offset"), 0),
	}
	if r.URL.Query().Get("skip_total") != "1" {
		total, err := h.catalog.CountFilms(r.Context(), filter)
		if err != nil {
			slog.Warn("failed to count films", "error", err)
		} else {
			w.Header().Set("X-Total-Count", strconv.Itoa(total))
		}
	}
	films, err := h.catalog.BrowseFilms(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list films")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	writeJSON(w, http.StatusOK, toFilmResponses(films))
}

func (h *CatalogHandler) get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	film, err := h.catalog.GetFilm(r.Context(), slug)

	if errors.Is(err, domain.ErrFilmNotFound) {
		writeError(w, http.StatusNotFound, "film not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load film")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	writeJSON(w, http.StatusOK, toFilmResponse(film))
}

func (h *CatalogHandler) related(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	limit := atoiDefault(r.URL.Query().Get("limit"), 12)
	films, err := h.catalog.RelatedFilms(r.Context(), slug, limit)
	if errors.Is(err, domain.ErrFilmNotFound) {
		writeError(w, http.StatusNotFound, "film not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load related films")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=600")
	writeJSON(w, http.StatusOK, toFilmResponses(films))
}

func (h *CatalogHandler) search(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	if len(query) > 100 {
		query = query[:100]
	}
	if query == "" {
		writeJSON(w, http.StatusOK, []filmResponse{})
		return
	}

	films, err := h.catalog.SearchFilms(r.Context(), query, atoiDefault(r.URL.Query().Get("limit"), 20))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	writeJSON(w, http.StatusOK, toFilmResponses(films))
}

func (h *CatalogHandler) genres(w http.ResponseWriter, r *http.Request) {
	mediaType := strings.TrimSpace(r.URL.Query().Get("type"))
	genres, err := h.catalog.ListGenres(r.Context(), mediaType)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list genres")
		return
	}
	if genres == nil {
		genres = []domain.GenreWithCount{}
	}
	w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=600")
	writeJSON(w, http.StatusOK, genres)
}

func atoiDefault(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func writeErrorCode(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{
		"error": msg,
		"code":  code,
	})
}

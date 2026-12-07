package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

// ListHandler serves custom user list CRUD, item management, reordering, and likes.
type ListHandler struct {
	svc *service.ListService
}

// NewListHandler constructs a ListHandler.
func NewListHandler(svc *service.ListService) *ListHandler {
	return &ListHandler{svc: svc}
}

// OptionalAuthRoutes registers public list routes that optionally personalize responses for logged-in viewers.
func (h *ListHandler) OptionalAuthRoutes(r chi.Router) {
	r.Get("/lists", h.browsePublic)
	r.Get("/lists/{id}", h.getDetail)
	r.Get("/users/{username}/lists", h.userLists)
	r.Get("/community/popular-lists", h.popularLists)
}

// ProtectedRoutes registers authenticated list routes. The caller must apply auth middleware.
func (h *ListHandler) ProtectedRoutes(r chi.Router) {
	r.Get("/lists/me", h.myLists)
	r.Post("/lists", h.createList)
	r.Patch("/lists/{id}", h.updateList)
	r.Delete("/lists/{id}", h.deleteList)
	r.Post("/lists/{id}/items", h.addItem)
	r.Delete("/lists/{id}/items/{type}/{slug}", h.removeItem)
	r.Put("/lists/{id}/reorder", h.reorderItems)
	r.Post("/lists/{id}/like", h.likeList)
	r.Delete("/lists/{id}/like", h.unlikeList)
}

type createListRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	IsPublic    *bool  `json:"is_public"`
	IsRanked    bool   `json:"is_ranked"`
}

type updateListRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	IsPublic    *bool   `json:"is_public"`
	IsRanked    *bool   `json:"is_ranked"`
}

type addListItemRequest struct {
	MediaType string `json:"media_type"`
	MediaSlug string `json:"media_slug"`
	Note      string `json:"note"`
}

type reorderListRequest struct {
	Items []domain.ListItemKey `json:"items"`
}

func parseListID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func (h *ListHandler) browsePublic(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	q := r.URL.Query()
	lists, err := h.svc.BrowsePublic(
		r.Context(),
		q.Get("sort"),
		q.Get("q"),
		viewerID,
		atoiDefault(q.Get("limit"), 20),
		atoiDefault(q.Get("offset"), 0),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load lists")
		return
	}
	writeJSON(w, http.StatusOK, lists)
}

func (h *ListHandler) getDetail(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}
	detail, err := h.svc.GetDetail(r.Context(), listID, viewerID)
	switch {
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load list")
	default:
		writeJSON(w, http.StatusOK, detail)
	}
}

func (h *ListHandler) userLists(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	username := chi.URLParam(r, "username")
	q := r.URL.Query()
	lists, err := h.svc.ListByUsername(
		r.Context(),
		username,
		viewerID,
		atoiDefault(q.Get("limit"), 20),
		atoiDefault(q.Get("offset"), 0),
	)
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not load user lists")
	default:
		writeJSON(w, http.StatusOK, lists)
	}
}

func (h *ListHandler) popularLists(w http.ResponseWriter, r *http.Request) {
	viewerID, _ := middleware.UserID(r.Context())
	limit := atoiDefault(r.URL.Query().Get("limit"), 6)
	lists, err := h.svc.PopularLists(r.Context(), viewerID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load popular lists")
		return
	}
	if viewerID == 0 {
		w.Header().Set("Cache-Control", "public, max-age=60, stale-while-revalidate=300")
	} else {
		w.Header().Set("Cache-Control", "private, no-store")
	}
	writeJSON(w, http.StatusOK, lists)
}

func (h *ListHandler) myLists(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	q := r.URL.Query()
	lists, err := h.svc.ListMine(
		r.Context(),
		userID,
		atoiDefault(q.Get("limit"), 50),
		atoiDefault(q.Get("offset"), 0),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load your lists")
		return
	}
	writeJSON(w, http.StatusOK, lists)
}

func (h *ListHandler) createList(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req createListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	isPublic := true
	if req.IsPublic != nil {
		isPublic = *req.IsPublic
	}

	created, err := h.svc.Create(r.Context(), userID, service.ListInput{
		Title:       req.Title,
		Description: req.Description,
		IsPublic:    isPublic,
		IsRanked:    req.IsRanked,
	})
	switch {
	case errors.Is(err, service.ErrInvalidList):
		writeError(w, http.StatusBadRequest, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not create list")
	default:
		writeJSON(w, http.StatusCreated, created)
	}
}

func (h *ListHandler) updateList(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req updateListRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	updated, err := h.svc.Update(r.Context(), userID, listID, service.ListPatchInput{
		Title:       req.Title,
		Description: req.Description,
		IsPublic:    req.IsPublic,
		IsRanked:    req.IsRanked,
	})
	switch {
	case errors.Is(err, service.ErrInvalidList):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not update list")
	default:
		writeJSON(w, http.StatusOK, updated)
	}
}

func (h *ListHandler) deleteList(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}

	err := h.svc.Delete(r.Context(), userID, listID)
	switch {
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not delete list")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *ListHandler) addItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req addListItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	item, err := h.svc.AddItem(r.Context(), userID, listID, req.MediaType, req.MediaSlug, req.Note)
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType), errors.Is(err, service.ErrInvalidList):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case errors.Is(err, domain.ErrMediaNotFound):
		writeError(w, http.StatusNotFound, "media not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not add item to list")
	default:
		writeJSON(w, http.StatusCreated, item)
	}
}

func (h *ListHandler) removeItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}
	mediaType := chi.URLParam(r, "type")
	mediaSlug := chi.URLParam(r, "slug")

	err := h.svc.RemoveItem(r.Context(), userID, listID, mediaType, mediaSlug)
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not remove item from list")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *ListHandler) reorderItems(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	trimmed := bytes.TrimSpace(raw)
	var items []domain.ListItemKey
	if len(trimmed) > 0 && trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &items); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
	} else {
		var req reorderListRequest
		if err := json.Unmarshal(trimmed, &req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		items = req.Items
	}

	err = h.svc.ReorderItems(r.Context(), userID, listID, items)
	switch {
	case errors.Is(err, domain.ErrInvalidMediaType):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrForbidden):
		writeError(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case errors.Is(err, domain.ErrMediaNotFound):
		writeError(w, http.StatusNotFound, "media not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not reorder list items")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *ListHandler) likeList(w http.ResponseWriter, r *http.Request) {
	h.setListLike(w, r, true)
}

func (h *ListHandler) unlikeList(w http.ResponseWriter, r *http.Request) {
	h.setListLike(w, r, false)
}

func (h *ListHandler) setListLike(w http.ResponseWriter, r *http.Request, liked bool) {
	userID, ok := middleware.UserID(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	listID, ok := parseListID(r)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid list id")
		return
	}

	count, err := h.svc.ToggleLike(r.Context(), userID, listID, liked)
	switch {
	case errors.Is(err, domain.ErrListNotFound):
		writeError(w, http.StatusNotFound, "list not found")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not update list like")
	default:
		writeJSON(w, http.StatusOK, map[string]any{
			"liked":      liked,
			"like_count": count,
		})
	}
}

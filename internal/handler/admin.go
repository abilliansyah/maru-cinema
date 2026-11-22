package handler

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/idlix"
)

// AdminHandler handles administrative operations like mirror and cookie management.
type AdminHandler struct {
	resolver *idlix.Resolver
	mirrors  *idlix.MirrorManager
}

// NewAdminHandler constructs an AdminHandler with injected dependencies.
func NewAdminHandler(resolver *idlix.Resolver, mirrors *idlix.MirrorManager) *AdminHandler {
	return &AdminHandler{
		resolver: resolver,
		mirrors:  mirrors,
	}
}

// Routes registers the admin endpoints on r.
func (h *AdminHandler) Routes(r chi.Router) {
	r.Post("/idlix-cookies", h.HandleSetPremiumCookies)
	r.Get("/idlix-mirrors", h.HandleGetMirrors)
	r.Post("/idlix-mirrors/discover", h.HandleDiscoverMirrors)
	r.Post("/idlix-mirrors/set", h.HandleSetMirror)
}

// SetPremiumCookiesRequest is the request body for setting IDLIX Premium cookies.
type SetPremiumCookiesRequest struct {
	Cookies string `json:"cookies"` // Format: "cookie1=value1; cookie2=value2"
}

// HandleSetPremiumCookies sets IDLIX Premium authentication cookies for 1080p access.
func (h *AdminHandler) HandleSetPremiumCookies(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req SetPremiumCookiesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.Cookies == "" {
		writeError(w, http.StatusBadRequest, "Cookies field is required")
		return
	}

	h.resolver.SetPremiumCookies(req.Cookies)
	log.Printf("[Admin] Premium cookies updated successfully")

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "IDLIX Premium cookies configured. 1080p streams will now be available.",
	})
}

// HandleGetMirrors returns current active mirror and health check results.
func (h *AdminHandler) HandleGetMirrors(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.mirrors.GetAllHealthStatus())
}

// HandleDiscoverMirrors forces an immediate auto-discovery cycle.
func (h *AdminHandler) HandleDiscoverMirrors(w http.ResponseWriter, r *http.Request) {
	active := h.mirrors.DiscoverActiveMirror(r.Context())
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"active_mirror": active,
		"details":       h.mirrors.GetAllHealthStatus(),
	})
}

// HandleSetMirror sets the active mirror manually.
func (h *AdminHandler) HandleSetMirror(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		Mirror string `json:"mirror"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Mirror == "" {
		writeError(w, http.StatusBadRequest, "Invalid mirror parameter")
		return
	}

	h.mirrors.SetActiveMirror(req.Mirror)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"active_mirror": req.Mirror,
		"message":       "Active mirror updated successfully",
	})
}

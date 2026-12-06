package handler

import (
	"encoding/json"
	"log/slog"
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
	r.Get("/idlix-cookies", h.HandleGetCookiesStatus)
	r.Post("/idlix-cookies", h.HandleSetPremiumCookies)
	r.Delete("/idlix-cookies", h.HandleClearCookies)
	r.Get("/idlix-mirrors", h.HandleGetMirrors)
	r.Post("/idlix-mirrors/discover", h.HandleDiscoverMirrors)
	r.Post("/idlix-mirrors/set", h.HandleSetMirror)
	r.Post("/idlix-mirrors/add", h.HandleAddMirror)
	r.Delete("/idlix-mirrors", h.HandleDeleteMirror)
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
	slog.Info("premium cookies updated successfully")

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "IDLIX Premium cookies configured. 1080p streams will now be available.",
	})
}

// HandleGetCookiesStatus returns whether IDLIX session/premium cookies are configured.
func (h *AdminHandler) HandleGetCookiesStatus(w http.ResponseWriter, r *http.Request) {
	configured, length := h.resolver.GetCookiesStatus()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"configured": configured,
		"length":     length,
	})
}

// HandleClearCookies removes stored IDLIX session/premium cookies.
func (h *AdminHandler) HandleClearCookies(w http.ResponseWriter, r *http.Request) {
	h.resolver.ClearPremiumCookies()
	slog.Info("premium cookies cleared")
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":    true,
		"configured": false,
		"message":    "IDLIX cookies cleared",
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

// HandleAddMirror validates, health-checks, and registers a new IDLIX mirror.
func (h *AdminHandler) HandleAddMirror(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		Mirror   string `json:"mirror"`
		Activate bool   `json:"activate"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	health, err := h.mirrors.AddMirror(r.Context(), req.Mirror, req.Activate)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"mirror":  health,
		"details": h.mirrors.GetAllHealthStatus(),
	})
}

// HandleDeleteMirror removes a non-active IDLIX mirror by query param or JSON body.
func (h *AdminHandler) HandleDeleteMirror(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("mirror")
	if target == "" && r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		var req struct {
			Mirror string `json:"mirror"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err == nil {
			target = req.Mirror
		}
	}

	if target == "" {
		writeError(w, http.StatusBadRequest, "mirror parameter is required")
		return
	}

	if err := h.mirrors.RemoveMirror(r.Context(), target); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"details": h.mirrors.GetAllHealthStatus(),
	})
}

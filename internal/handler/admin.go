package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/idlix"
)

// SyncManager abstracts catalog synchronization and IDLIX search/import operations.
type SyncManager interface {
	GetStatus(ctx context.Context) idlix.SyncStatus
	TriggerSync(ctx context.Context, opts idlix.SyncOptions) error
	SearchIDLIX(ctx context.Context, query string) ([]idlix.IDLIXSearchResult, error)
	ImportItem(ctx context.Context, mediaType, slugOrURL string) (idlix.ImportResult, error)
}

var _ SyncManager = (*idlix.CatalogSyncer)(nil)

// AdminHandler handles administrative operations like mirror and cookie management.
type AdminHandler struct {
	resolver *idlix.Resolver
	mirrors  *idlix.MirrorManager
	syncer   SyncManager
}

// NewAdminHandler constructs an AdminHandler with injected dependencies.
func NewAdminHandler(resolver *idlix.Resolver, mirrors *idlix.MirrorManager) *AdminHandler {
	return &AdminHandler{
		resolver: resolver,
		mirrors:  mirrors,
	}
}

// SetSyncer configures the catalog syncer used by sync and IDLIX search/import endpoints.
func (h *AdminHandler) SetSyncer(syncer SyncManager) {
	h.syncer = syncer
}

// Routes registers the admin endpoints on r.
func (h *AdminHandler) Routes(r chi.Router) {
	r.Get("/idlix-cookies", h.HandleGetCookiesStatus)
	r.Post("/idlix-cookies", h.HandleSetPremiumCookies)
	r.Post("/idlix-cookies/test", h.HandleTestCookies)
	r.Post("/idlix-cookies/refresh", h.HandleRefreshCookies)
	r.Delete("/idlix-cookies", h.HandleClearCookies)
	r.Get("/idlix-mirrors", h.HandleGetMirrors)
	r.Post("/idlix-mirrors/discover", h.HandleDiscoverMirrors)
	r.Post("/idlix-mirrors/set", h.HandleSetMirror)
	r.Post("/idlix-mirrors/add", h.HandleAddMirror)
	r.Delete("/idlix-mirrors", h.HandleDeleteMirror)
	r.Get("/sync/status", h.HandleGetSyncStatus)
	r.Post("/sync/run", h.HandleRunSync)
	r.Get("/idlix/search", h.HandleSearchIDLIX)
	r.Post("/idlix/import", h.HandleImportIDLIX)
}

// SetPremiumCookiesRequest is the request body for setting IDLIX Premium cookies.
type SetPremiumCookiesRequest struct {
	Cookies string `json:"cookies"` // Format: "cookie1=value1; cookie2=value2"
}

// HandleSetPremiumCookies sets IDLIX Premium authentication cookies for 1080p access.
func (h *AdminHandler) HandleSetPremiumCookies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.resolver == nil {
		writeError(w, http.StatusServiceUnavailable, "IDLIX resolver is not configured")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req SetPremiumCookiesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if strings.TrimSpace(req.Cookies) == "" {
		writeError(w, http.StatusBadRequest, "Cookies field is required")
		return
	}

	h.resolver.SetPremiumCookies(req.Cookies)
	details := h.resolver.GetCookieDetails()
	slog.Info("premium cookies updated successfully", "length", details.Length)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"configured":    details.Configured,
		"length":        details.Length,
		"health_status": details.HealthStatus,
		"message":       "IDLIX Premium cookies configured. 1080p streams will now be available.",
	})
}

// HandleGetCookiesStatus returns whether IDLIX session/premium cookies are configured and their runtime health.
func (h *AdminHandler) HandleGetCookiesStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.resolver == nil {
		writeError(w, http.StatusServiceUnavailable, "IDLIX resolver is not configured")
		return
	}
	writeJSON(w, http.StatusOK, h.resolver.GetCookieDetails())
}

// HandleTestCookies performs a fast read-only check of current IDLIX session cookies against the active mirror.
func (h *AdminHandler) HandleTestCookies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.resolver == nil {
		writeError(w, http.StatusServiceUnavailable, "IDLIX resolver is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	res := h.resolver.TestCookies(ctx)
	slog.Info("idlix cookie probe completed", "ok", res.OK, "health_status", res.HealthStatus, "http_status", res.HTTPStatus, "active_mirror", res.ActiveMirror)
	writeJSON(w, http.StatusOK, res)
}

// HandleRefreshCookies triggers session-solver to obtain a fresh IDLIX cookie + User-Agent pair.
func (h *AdminHandler) HandleRefreshCookies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.resolver == nil {
		writeError(w, http.StatusServiceUnavailable, "IDLIX resolver is not configured")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	details, err := h.resolver.RefreshCookiesFromSolver(ctx)
	if err != nil {
		slog.Warn("idlix cookie refresh failed", "error", err)
		status := http.StatusBadGateway
		if strings.Contains(err.Error(), "belum dikonfigurasi") {
			status = http.StatusServiceUnavailable
		}
		writeError(w, status, err.Error())
		return
	}

	slog.Info("idlix cookies refreshed via session-solver", "length", details.Length, "health_status", details.HealthStatus)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"configured":    details.Configured,
		"length":        details.Length,
		"health_status": details.HealthStatus,
		"message":       "IDLIX session cookies refreshed via session-solver.",
	})
}

// HandleClearCookies removes stored IDLIX session/premium cookies.
func (h *AdminHandler) HandleClearCookies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	if h.resolver == nil {
		writeError(w, http.StatusServiceUnavailable, "IDLIX resolver is not configured")
		return
	}

	h.resolver.ClearPremiumCookies()
	details := h.resolver.GetCookieDetails()
	slog.Info("premium cookies cleared")
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success":       true,
		"configured":    details.Configured,
		"length":        details.Length,
		"health_status": details.HealthStatus,
		"message":       "IDLIX cookies cleared",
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

// HandleGetSyncStatus returns the current catalog syncer status and catalog counts.
func (h *AdminHandler) HandleGetSyncStatus(w http.ResponseWriter, r *http.Request) {
	if h.syncer == nil {
		writeError(w, http.StatusServiceUnavailable, "Catalog syncer is not configured")
		return
	}

	writeJSON(w, http.StatusOK, h.syncer.GetStatus(r.Context()))
}

// HandleRunSync validates sync parameters and triggers an asynchronous catalog sync.
func (h *AdminHandler) HandleRunSync(w http.ResponseWriter, r *http.Request) {
	if h.syncer == nil {
		writeError(w, http.StatusServiceUnavailable, "Catalog syncer is not configured")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		Target    string `json:"target"`
		Mode      string `json:"mode"`
		StartPage *int   `json:"start_page"`
		Pages     *int   `json:"pages"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	target := strings.ToLower(strings.TrimSpace(req.Target))
	if target == "" {
		target = "all"
	}
	switch target {
	case "all", "movies", "series":
	default:
		writeError(w, http.StatusBadRequest, "Invalid target: must be all, movies, or series")
		return
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "incremental"
	}
	switch mode {
	case "incremental", "backfill":
	default:
		writeError(w, http.StatusBadRequest, "Invalid mode: must be incremental or backfill")
		return
	}

	startPage := 1
	if req.StartPage != nil {
		startPage = *req.StartPage
	}
	if startPage < 1 {
		writeError(w, http.StatusBadRequest, "start_page must be >= 1")
		return
	}

	pages := 5
	if req.Pages != nil {
		pages = *req.Pages
	}
	if pages < 1 || pages > 50 {
		writeError(w, http.StatusBadRequest, "pages must be between 1 and 50")
		return
	}

	opts := idlix.SyncOptions{
		Target:    target,
		Mode:      mode,
		StartPage: startPage,
		Pages:     pages,
	}

	if err := h.syncer.TriggerSync(r.Context(), opts); err != nil {
		if errors.Is(err, idlix.ErrSyncAlreadyRunning) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]interface{}{
		"success": true,
		"message": "Sinkronisasi dimulai",
		"status":  h.syncer.GetStatus(r.Context()),
	})
}

// HandleSearchIDLIX queries the active IDLIX mirror for movies and series matching q.
func (h *AdminHandler) HandleSearchIDLIX(w http.ResponseWriter, r *http.Request) {
	if h.syncer == nil {
		writeError(w, http.StatusServiceUnavailable, "Catalog syncer is not configured")
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeError(w, http.StatusBadRequest, "Query parameter q is required")
		return
	}

	results, err := h.syncer.SearchIDLIX(r.Context(), q)
	if err != nil {
		if errors.Is(err, idlix.ErrInvalidImportInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	if results == nil {
		results = []idlix.IDLIXSearchResult{}
	}

	writeJSON(w, http.StatusOK, results)
}

// HandleImportIDLIX imports a single movie or series from IDLIX by URL or slug.
func (h *AdminHandler) HandleImportIDLIX(w http.ResponseWriter, r *http.Request) {
	if h.syncer == nil {
		writeError(w, http.StatusServiceUnavailable, "Catalog syncer is not configured")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req struct {
		MediaType string `json:"media_type"`
		Slug      string `json:"slug"`
		URL       string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	target := strings.TrimSpace(req.URL)
	if target == "" {
		target = strings.TrimSpace(req.Slug)
	}
	if target == "" {
		writeError(w, http.StatusBadRequest, "slug or url is required")
		return
	}

	res, err := h.syncer.ImportItem(r.Context(), req.MediaType, target)
	if err != nil {
		if errors.Is(err, idlix.ErrInvalidImportInput) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"item":    res,
	})
}

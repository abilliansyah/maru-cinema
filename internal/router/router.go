// Package router wires HTTP routes to handlers. It is an adapter: it holds routing
// and middleware composition, no business rules.
package router

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/middleware"
)

// DBPinger verifies database connectivity.
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// Deps are the handlers and cross-cutting dependencies the router composes.
type Deps struct {
	Catalog        *handler.CatalogHandler
	Series         *handler.SeriesHandler
	Auth           *handler.AuthHandler
	Account        *handler.AccountHandler
	Watchlist      *handler.WatchlistHandler
	History        *handler.HistoryHandler
	Playback       *handler.PlaybackHandler
	Profile        *handler.ProfileHandler
	Log            *handler.LogHandler
	List           *handler.ListHandler
	Nobar          *handler.NobarHandler
	Admin          *handler.AdminHandler
	AdminKey       string
	DB             DBPinger
	Sessions       middleware.SessionVerifier
	SecureCookie   bool
	AllowedOrigins []string
}

// New builds the application's HTTP handler: middleware, public routes, and
// authenticated routes.
func New(deps Deps) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(middleware.SecurityHeaders)
	r.Use(cors(deps.AllowedOrigins))
	r.Use(middleware.RequireSameOrigin(deps.AllowedOrigins))
	compress := chimiddleware.Compress(5)
	r.Use(func(next http.Handler) http.Handler {
		compressed := compress(next)
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if strings.HasSuffix(req.URL.Path, "/events") || strings.Contains(req.Header.Get("Accept"), "text/event-stream") {
				next.ServeHTTP(w, req)
				return
			}
			compressed.ServeHTTP(w, req)
		})
	})

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if deps.DB != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := deps.DB.PingContext(ctx); err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"status":"degraded","database":"unreachable"}`))
				return
			}
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"healthy","database":"connected"}`))
	})

	// Auth routes with strict rate limiting (15 requests per minute per IP to prevent brute force)
	r.Group(func(authRouter chi.Router) {
		authRouter.Use(middleware.RateLimit(15, 1*time.Minute))
		if deps.Auth != nil {
			deps.Auth.Routes(authRouter)
		}
	})

	// Optional-auth account/auth routes with strict rate limiting (15 requests per minute)
	r.Group(func(authOptRouter chi.Router) {
		authOptRouter.Use(middleware.RateLimit(15, 1*time.Minute))
		authOptRouter.Use(middleware.OptionalAuth(deps.Sessions, deps.SecureCookie))
		if deps.Auth != nil {
			deps.Auth.OptionalAuthRoutes(authOptRouter)
		}
	})

	// Public catalog & profile routes with generous rate limit (120 requests per minute)
	r.Group(func(catalogRouter chi.Router) {
		catalogRouter.Use(middleware.RateLimit(120, 1*time.Minute))
		if deps.Catalog != nil {
			deps.Catalog.Routes(catalogRouter)
		}
		if deps.Series != nil {
			deps.Series.Routes(catalogRouter)
		}
		if deps.Profile != nil {
			deps.Profile.PublicRoutes(catalogRouter)
		}
	})

	// Optional-auth community routes (120 requests per minute)
	r.Group(func(optRouter chi.Router) {
		optRouter.Use(middleware.RateLimit(120, 1*time.Minute))
		optRouter.Use(middleware.OptionalAuth(deps.Sessions, deps.SecureCookie))
		if deps.Log != nil {
			deps.Log.OptionalAuthRoutes(optRouter)
		}
		if deps.List != nil {
			deps.List.OptionalAuthRoutes(optRouter)
		}
	})

	if deps.Admin != nil {
		r.Route("/admin", func(admin chi.Router) {
			if deps.AdminKey != "" {
				admin.Use(middleware.RequireAdminKey(deps.AdminKey))
			}
			deps.Admin.Routes(admin)
		})
	}

	// Protected routes (requires valid session cookie)
	r.Group(func(protected chi.Router) {
		protected.Use(middleware.RequireAuth(deps.Sessions, deps.SecureCookie))
		if deps.Auth != nil {
			deps.Auth.ProtectedRoutes(protected)
		}
		if deps.Account != nil {
			deps.Account.Routes(protected)
		}
		if deps.Watchlist != nil {
			deps.Watchlist.Routes(protected)
		}
		if deps.History != nil {
			deps.History.Routes(protected)
		}
		if deps.Playback != nil {
			deps.Playback.Routes(protected)
		}
		if deps.Series != nil {
			deps.Series.PlaybackRoutes(protected)
		}
		if deps.Profile != nil {
			deps.Profile.ProtectedRoutes(protected)
		}
		if deps.Log != nil {
			deps.Log.ProtectedRoutes(protected)
		}
		if deps.List != nil {
			deps.List.ProtectedRoutes(protected)
		}
		if deps.Nobar != nil {
			deps.Nobar.Routes(protected)
		}
	})

	return r
}

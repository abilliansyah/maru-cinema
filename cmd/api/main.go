package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/abilliansyah/film-api/internal/auth"
	"github.com/abilliansyah/film-api/internal/config"
	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/idlix"
	"github.com/abilliansyah/film-api/internal/mail"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/repository"
	"github.com/abilliansyah/film-api/internal/router"
	"github.com/abilliansyah/film-api/internal/service"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// 0. Initialize structured logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	// 1. Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	// 2. Open database
	db, err := repository.OpenMySQL(cfg.MySQLDSN)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()
	slog.Info("connected to MySQL")

	// 3. Build IDLIX & Mirror infrastructure adapters
	mirrorStore := repository.NewMirrorStore(db)
	mirrorMgr := idlix.NewMirrorManagerWithStore(nil, &mirrorStoreAdapter{store: mirrorStore})
	defer mirrorMgr.Close()

	settingsStore := repository.NewSettingsStore(db)
	idlixResolver := idlix.NewResolverWithStore(mirrorMgr, settingsStore)
	if cfg.SolverURL != "" {
		idlixResolver.SetSolverURL(cfg.SolverURL)
		slog.Info("idlix session-solver configured", "url", cfg.SolverURL)
	}
	if cfg.DisableAutoSolver {
		idlixResolver.SetDisableAutoSolver(true)
		slog.Info("idlix automatic session-solver refresh disabled")
	}
	signer := newProductionSigner(idlixResolver)
	epResolver := newSeriesEpisodeResolver(idlixResolver)
	seriesFetcher := idlix.NewSeriesFetcher(mirrorMgr)

	// 4. Build repository adapters
	users := repository.NewUserStore(db)
	films := repository.NewFilmStore(db)
	seriesRepo := repository.NewSeriesStore(db)
	watchlists := repository.NewWatchlistStore(db)
	historyRepo := repository.NewHistoryStore(db)
	logStore := repository.NewLogStore(db)
	listStore := repository.NewListStore(db)

	hasher := auth.NewBcryptHasher(bcrypt.DefaultCost)
	clock := &realClock{}

	// 5. Build application services
	sessionSvc := service.NewSessionService(repository.NewSessionStore(db), clock)
	mailer := mail.NewSMTPMailer(mail.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		Username: cfg.SMTPUser,
		Password: cfg.SMTPPass,
		From:     cfg.MailFrom,
	})
	accountSvc := service.NewAccountService(users, repository.NewEmailTokenStore(db), sessionSvc, hasher, mailer, cfg.AppBaseURL, clock)
	authSvc := service.NewAuthService(users, hasher, sessionSvc, accountSvc, clock)
	catalogSvc := service.NewCatalogService(films)
	seriesSvc := service.NewSeriesService(seriesRepo, seriesFetcher)
	playbackSvc := service.NewPlaybackService(films, signer)
	watchlistSvc := service.NewWatchlistService(watchlists, films, seriesRepo, clock)
	historySvc := service.NewHistoryService(historyRepo)
	profileSvc := service.NewProfileService(users, films, seriesRepo)
	logSvc := service.NewLogService(logStore, films, seriesRepo, users)
	listSvc := service.NewListService(listStore, films, seriesRepo, users)
	nobarSvc := service.NewNobarService(films, seriesRepo, users, clock)

	// 6. Build HTTP handlers
	authHandler := handler.NewAuthHandler(authSvc, accountSvc, cfg.CookieSecure)
	accountHandler := handler.NewAccountHandler(accountSvc, sessionSvc, cfg.CookieSecure)
	catalogHandler := handler.NewCatalogHandler(catalogSvc)
	seriesHandler := handler.NewSeriesHandler(seriesSvc, epResolver)
	playbackHandler := handler.NewPlaybackHandler(playbackSvc)
	watchlistHandler := handler.NewWatchlistHandler(watchlistSvc)
	historyHandler := handler.NewHistoryHandler(historySvc)
	profileHandler := handler.NewProfileHandler(profileSvc)
	logHandler := handler.NewLogHandler(logSvc)
	listHandler := handler.NewListHandler(listSvc)
	nobarHandler := handler.NewNobarHandler(nobarSvc)
	adminHandler := handler.NewAdminHandler(idlixResolver, mirrorMgr)

	syncCtx, syncCancel := context.WithCancel(context.Background())
	defer syncCancel()
	startAuthCleanupLoop(syncCtx, sessionSvc, accountSvc)
	startNobarCleanupLoop(syncCtx, nobarSvc)
	catalogSyncer := idlix.NewCatalogSyncer(db, mirrorMgr, time.Duration(cfg.SyncIntervalHours)*time.Hour)
	catalogSyncer.SetResolver(idlixResolver)
	if cfg.SyncAutoSolver && !cfg.DisableAutoSolver {
		catalogSyncer.SetAllowAutoSolver(true)
	}
	if cfg.SyncIntervalHours > 0 {
		catalogSyncer.Start(syncCtx)
		slog.Info("catalog auto-sync started", "interval_hours", cfg.SyncIntervalHours)
	}
	adminHandler.SetSyncer(catalogSyncer)
	if cfg.IDLIXUserAgent != "" {
		idlixResolver.SetUserAgent(cfg.IDLIXUserAgent)
		slog.Info("IDLIX user-agent configured from env")
	}
	if curlClient, err := idlix.NewCurlHTTPClient(cfg.IDLIXProxyURL); err == nil {
		idlixResolver.SetHTTPClient(curlClient)
		catalogSyncer.SetHTTPClient(curlClient)
		slog.Info("IDLIX curl HTTP client configured", "proxy_enabled", cfg.IDLIXProxyURL != "")
	} else if cfg.IDLIXProxyURL != "" {
		slog.Warn("IDLIX curl client unavailable, falling back to Go net/http proxy client", "error", err)
		proxyClient, pErr := idlix.NewProxiedHTTPClient(cfg.IDLIXProxyURL)
		if pErr != nil {
			slog.Error("invalid IDLIX_PROXY_URL", "error", pErr)
		} else {
			idlixResolver.SetHTTPClient(proxyClient)
			catalogSyncer.SetHTTPClient(proxyClient)
			slog.Info("IDLIX proxy configured")
		}
	} else {
		slog.Warn("IDLIX curl client unavailable, using default Go net/http client", "error", err)
	}
	// 7. Wire routes
	handlerHTTP := router.New(router.Deps{
		Catalog:        catalogHandler,
		Series:         seriesHandler,
		Auth:           authHandler,
		Account:        accountHandler,
		Watchlist:      watchlistHandler,
		History:        historyHandler,
		Playback:       playbackHandler,
		Profile:        profileHandler,
		Log:            logHandler,
		List:           listHandler,
		Nobar:          nobarHandler,
		Admin:          adminHandler,
		AdminKey:       cfg.AdminKey,
		DB:             db,
		Sessions:       &sessionVerifierAdapter{sessions: sessionSvc},
		SecureCookie:   cfg.CookieSecure,
		AllowedOrigins: cfg.AllowedOrigins,
	})

	// 8. Start server with graceful shutdown
	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      handlerHTTP,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	case <-shutdownCtx.Done():
		slog.Info("shutdown signal received, shutting down gracefully")
		syncCancel()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			return fmt.Errorf("graceful shutdown failed: %w", err)
		}
		slog.Info("server exited cleanly")
		return nil
	}
}

// seriesEpisodeResolver implements handler.SeriesPlaybackResolver using idlix.Resolver.
type seriesEpisodeResolver struct {
	resolver *idlix.Resolver
}

func newSeriesEpisodeResolver(r *idlix.Resolver) *seriesEpisodeResolver {
	return &seriesEpisodeResolver{resolver: r}
}

func (s *seriesEpisodeResolver) ResolveEpisodeStream(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	return s.resolver.ResolveIDLIXEpisodeStream(ctx, seriesSlug, seasonNum, episodeNum, episodeID)
}

// realClock implements service.Clock using time.Now.
type realClock struct{}

func (realClock) Now() time.Time { return time.Now() }

// productionSigner implements service.PlaybackSigner for IDLIX and direct media streams.
type productionSigner struct {
	resolver *idlix.Resolver
}

func newProductionSigner(r *idlix.Resolver) *productionSigner {
	return &productionSigner{resolver: r}
}

func (s *productionSigner) Sign(ctx context.Context, film domain.Film, ttl time.Duration) (domain.PlaybackInfo, error) {
	streamURL := film.StreamURL

	// 1. If the film is IDLIX content (contains "idlix" or "api/watch"), resolve genuine direct HLS master playlist
	if strings.Contains(streamURL, "idlix") || strings.Contains(streamURL, "api/watch") {
		targetSlug := film.Slug
		if u, err := url.Parse(streamURL); err == nil {
			if qSlug := u.Query().Get("slug"); qSlug != "" {
				targetSlug = qSlug
			}
		}
		playbackInfo, err := s.resolver.ResolveIDLIXStream(ctx, targetSlug)
		if err != nil && film.ReleaseYear > 0 && strings.Contains(err.Error(), "not found on IDLIX") {
			yearSuffix := fmt.Sprintf("-%d", film.ReleaseYear)
			if !strings.HasSuffix(targetSlug, yearSuffix) {
				slugWithYear := targetSlug + yearSuffix
				if infoWithYear, err2 := s.resolver.ResolveIDLIXStream(ctx, slugWithYear); err2 == nil && infoWithYear.URL != "" {
					return infoWithYear, nil
				} else if err2 != nil {
					err = err2
				}
			}
		}
		if err == nil && playbackInfo.URL != "" {
			return playbackInfo, nil
		}
		slog.Warn("IDLIX Pentos stream resolution failed", "slug", film.Slug, "target_slug", targetSlug, "error", err)
		return domain.PlaybackInfo{}, fmt.Errorf("video stream not ready or upstream server busy: %w", err)
	}

	// 2. Direct valid stream URL (not ad XML or gambling redirects)
	if streamURL != "" && !strings.Contains(streamURL, "api/watch/session/media") && !strings.Contains(streamURL, "asia9sports") {
		return domain.PlaybackInfo{URL: streamURL}, nil
	}

	// No valid stream URL -> return explicit error (never fallback to trailers)
	return domain.PlaybackInfo{}, fmt.Errorf("stream URL is not available for this film")
}

// mirrorStoreAdapter adapts repository.MirrorStore to idlix.MirrorPersistence.
type mirrorStoreAdapter struct {
	store *repository.MirrorStore
}

func (a *mirrorStoreAdapter) ListMirrors(ctx context.Context) ([]idlix.MirrorHealth, string, error) {
	records, err := a.store.List(ctx)
	if err != nil {
		return nil, "", err
	}
	mirrors := make([]idlix.MirrorHealth, 0, len(records))
	var active string
	for _, rec := range records {
		mirrors = append(mirrors, idlix.MirrorHealth{
			URL:        rec.URL,
			Status:     rec.Status,
			StatusCode: rec.StatusCode,
			LatencyMs:  rec.LatencyMs,
			LastCheck:  rec.LastCheck,
			LastError:  rec.LastError,
		})
		if rec.IsActive && active == "" {
			active = rec.URL
		}
	}
	return mirrors, active, nil
}

func (a *mirrorStoreAdapter) SaveMirror(ctx context.Context, h idlix.MirrorHealth, isActive bool) error {
	return a.store.Upsert(ctx, repository.MirrorRecord{
		URL:        h.URL,
		IsActive:   isActive,
		Status:     h.Status,
		StatusCode: h.StatusCode,
		LatencyMs:  h.LatencyMs,
		LastCheck:  h.LastCheck,
		LastError:  h.LastError,
	})
}

func (a *mirrorStoreAdapter) SetActiveMirrorDB(ctx context.Context, url string) error {
	return a.store.SetActive(ctx, url)
}

func (a *mirrorStoreAdapter) DeleteMirrorDB(ctx context.Context, url string) error {
	return a.store.Delete(ctx, url)
}

// sessionVerifierAdapter adapts service.SessionService to middleware.SessionVerifier.
type sessionVerifierAdapter struct {
	sessions *service.SessionService
}

func (a *sessionVerifierAdapter) VerifySession(ctx context.Context, raw string) (middleware.VerifiedSession, error) {
	sess, extended, err := a.sessions.Verify(ctx, raw)
	if err != nil {
		return middleware.VerifiedSession{}, err
	}
	return middleware.VerifiedSession{
		UserID:     sess.UserID,
		SessionID:  sess.ID,
		ExpiresAt:  sess.ExpiresAt,
		Persistent: sess.Persistent,
		Extended:   extended,
	}, nil
}

// startAuthCleanupLoop deletes expired sessions and email tokens at startup and every 6 hours.
func startAuthCleanupLoop(ctx context.Context, sessions *service.SessionService, account *service.AccountService) {
	runCleanup := func() {
		cleanCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()

		sessionsDeleted, err := sessions.Cleanup(cleanCtx)
		if err != nil {
			slog.Warn("expired sessions cleanup failed", "error", err)
		}
		tokensDeleted, err := account.CleanupTokens(cleanCtx)
		if err != nil {
			slog.Warn("expired email tokens cleanup failed", "error", err)
		}
		slog.Info("auth cleanup completed", "sessions_deleted", sessionsDeleted, "tokens_deleted", tokensDeleted)
	}

	go func() {
		runCleanup()
		ticker := time.NewTicker(6 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				runCleanup()
			}
		}
	}()
}

// startNobarCleanupLoop prunes empty Nobar rooms idle for more than 6 hours every 30 minutes.
func startNobarCleanupLoop(ctx context.Context, nobar *service.NobarService) {
	go func() {
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				if pruned := nobar.PruneExpired(now, 6*time.Hour); pruned > 0 {
					slog.Info("nobar room cleanup completed", "rooms_pruned", pruned)
				}
			}
		}
	}()
	
}

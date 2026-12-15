package router_test

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/handler"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/router"
	"github.com/abilliansyah/film-api/internal/service"
)

type mockSessionVerifier struct {
	validToken string
	userID     int64
	sessionID  int64
}

func (m *mockSessionVerifier) VerifySession(_ context.Context, raw string) (middleware.VerifiedSession, error) {
	if raw == m.validToken {
		return middleware.VerifiedSession{
			UserID:    m.userID,
			SessionID: m.sessionID,
		}, nil
	}
	return middleware.VerifiedSession{}, errors.New("invalid session")
}

type mockFilmRepo struct {
	film domain.Film
}

func (m *mockFilmRepo) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	if slug == m.film.Slug {
		return m.film, nil
	}
	return domain.Film{}, domain.ErrFilmNotFound
}

func (m *mockFilmRepo) ByID(ctx context.Context, id int64) (domain.Film, error) {
	return m.film, nil
}

func (m *mockFilmRepo) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	return []domain.Film{m.film}, nil
}

func (m *mockFilmRepo) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	return 1, nil
}

func (m *mockFilmRepo) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return []domain.Film{m.film}, nil
}

func (m *mockFilmRepo) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	return nil, nil
}

func (m *mockFilmRepo) Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error) {
	return nil, nil
}

type mockSigner struct{}

func (s *mockSigner) Sign(ctx context.Context, film domain.Film, ttl time.Duration) (domain.PlaybackInfo, error) {
	return domain.PlaybackInfo{URL: "https://cdn.example.com/stream.m3u8"}, nil
}

func setupTestRouter() http.Handler {
	testFilm := domain.Film{
		ID:          1,
		Slug:        "test-film",
		Title:       "Test Film",
		Licensed:    true,
		PublishedAt: time.Now(),
	}

	repo := &mockFilmRepo{film: testFilm}
	signer := &mockSigner{}

	catalogSvc := service.NewCatalogService(repo)
	playbackSvc := service.NewPlaybackService(repo, signer)

	catalogHandler := handler.NewCatalogHandler(catalogSvc)
	playbackHandler := handler.NewPlaybackHandler(playbackSvc)

	return router.New(router.Deps{
		Catalog:        catalogHandler,
		Playback:       playbackHandler,
		Sessions:       &mockSessionVerifier{validToken: "valid-session-token", userID: 42, sessionID: 10},
		AllowedOrigins: []string{"http://localhost:3000"},
	})
}

func TestRouter_PlaybackAuthProtection(t *testing.T) {
	r := setupTestRouter()

	t.Run("unauthenticated playback request returns 401 Unauthorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/test-film/playback", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
		}
	})

	t.Run("authenticated playback request with valid session cookie succeeds", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/test-film/playback", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-session-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("public catalog endpoint remains accessible without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/films/test-film", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})

	t.Run("public healthz endpoint remains accessible without auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
		}
	})
}

func TestRouter_CORSAllowsAdminKeyHeader(t *testing.T) {
	r := router.New(router.Deps{
		AllowedOrigins: []string{"http://localhost:3000"},
	})

	req := httptest.NewRequest(http.MethodOptions, "/admin/idlix-mirrors", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Headers", "X-Admin-Key, Content-Type")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}

	allowHeaders := rec.Header().Get("Access-Control-Allow-Headers")
	if !strings.Contains(allowHeaders, "X-Admin-Key") {
		t.Errorf("Access-Control-Allow-Headers = %q, want it to contain X-Admin-Key", allowHeaders)
	}
	if strings.Contains(allowHeaders, "Authorization") {
		t.Errorf("Access-Control-Allow-Headers = %q, must not contain Authorization", allowHeaders)
	}
	allowMethods := rec.Header().Get("Access-Control-Allow-Methods")
	for _, m := range []string{"PUT", "PATCH"} {
		if !strings.Contains(allowMethods, m) {
			t.Errorf("Access-Control-Allow-Methods = %q, want it to contain %s", allowMethods, m)
		}
	}
}

type mockProfileRepo struct {
	user domain.User
}

func (m *mockProfileRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	if id == m.user.ID {
		return m.user, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (m *mockProfileRepo) ByUsername(_ context.Context, username string) (domain.User, error) {
	if username == m.user.Username {
		return m.user, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (m *mockProfileRepo) UpdateProfile(_ context.Context, userID int64, displayName, username, bio string) (domain.User, error) {
	return m.user, nil
}
func (m *mockProfileRepo) ProfileStats(_ context.Context, userID int64) (domain.ProfileStats, error) {
	return domain.ProfileStats{RatingHistogram: []domain.RatingBucket{}}, nil
}
func (m *mockProfileRepo) ListFavorites(_ context.Context, _ int64) ([]domain.FavoriteItem, error) {
	return []domain.FavoriteItem{}, nil
}
func (m *mockProfileRepo) ReplaceFavorites(_ context.Context, _ int64, _ []domain.FavoriteItem) error {
	return nil
}
func (m *mockProfileRepo) Diary(_ context.Context, _ int64, year int) (domain.DiaryResponse, error) {
	return domain.DiaryResponse{
		Year:           year,
		AvailableYears: []int{},
		Entries:        []domain.DiaryEntry{},
	}, nil
}
func (m *mockProfileRepo) DetailedStats(_ context.Context, _ int64, year int, currentYear int) (domain.DetailedProfileStats, error) {
	return domain.DetailedProfileStats{
		Year:            year,
		ActivityYear:    currentYear,
		AvailableYears:  []int{},
		TopGenres:       []domain.GenreStat{},
		Decades:         []domain.DecadeStat{},
		MonthlyActivity: []domain.MonthlyStat{},
	}, nil
}

type mockRouterLogRepo struct{}

func (mockRouterLogRepo) Upsert(_ context.Context, log domain.MediaLog) (domain.MediaLog, error) {
	return log, nil
}
func (mockRouterLogRepo) Delete(_ context.Context, userID int64, mediaType, mediaSlug string) error {
	return nil
}
func (mockRouterLogRepo) GetByUserAndMedia(_ context.Context, userID int64, mediaType, mediaSlug string) (*domain.MediaLog, error) {
	return nil, nil
}
func (mockRouterLogRepo) GetMediaStats(_ context.Context, mediaType, mediaSlug string) (domain.MediaCommunityStats, error) {
	return domain.MediaCommunityStats{MediaType: mediaType, MediaSlug: mediaSlug}, nil
}
func (mockRouterLogRepo) ListMediaReviews(_ context.Context, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	return []domain.ReviewItem{}, nil
}
func (mockRouterLogRepo) ListUserLogs(_ context.Context, userID int64, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	return []domain.ReviewItem{}, nil
}
func (mockRouterLogRepo) SetReviewLike(_ context.Context, userID, logID int64, liked bool) (int, error) {
	return 1, nil
}
func (mockRouterLogRepo) MostLiked(_ context.Context, limit int) ([]domain.MostLikedItem, error) {
	return []domain.MostLikedItem{}, nil
}
func (mockRouterLogRepo) RecentReviews(_ context.Context, viewerID int64, limit int) ([]domain.ReviewItem, error) {
	return []domain.ReviewItem{}, nil
}

type mockRouterListRepo struct {
	list domain.UserList
}

func (m *mockRouterListRepo) Create(_ context.Context, list domain.UserList) (domain.UserList, error) {
	return list, nil
}
func (m *mockRouterListRepo) Update(_ context.Context, list domain.UserList) (domain.UserList, error) {
	return list, nil
}
func (m *mockRouterListRepo) Delete(_ context.Context, listID int64) error { return nil }
func (m *mockRouterListRepo) GetByID(_ context.Context, listID int64, viewerID int64) (domain.UserList, error) {
	if listID == m.list.ID {
		return m.list, nil
	}
	return domain.UserList{}, domain.ErrListNotFound
}
func (m *mockRouterListRepo) ListItems(_ context.Context, listID int64, ownerUserID int64) ([]domain.ListItem, error) {
	return []domain.ListItem{}, nil
}
func (m *mockRouterListRepo) BrowsePublic(_ context.Context, sort, query string, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	return []domain.UserList{m.list}, nil
}
func (m *mockRouterListRepo) ListByUser(_ context.Context, ownerUserID int64, includePrivate bool, viewerID int64, limit, offset int) ([]domain.UserList, error) {
	return []domain.UserList{m.list}, nil
}
func (m *mockRouterListRepo) PopularLists(_ context.Context, viewerID int64, limit int) ([]domain.UserList, error) {
	return []domain.UserList{m.list}, nil
}
func (m *mockRouterListRepo) AddItem(_ context.Context, item domain.ListItem) (domain.ListItem, error) {
	return item, nil
}
func (m *mockRouterListRepo) RemoveItem(_ context.Context, listID int64, mediaType, mediaSlug string) error {
	return nil
}
func (m *mockRouterListRepo) ReorderItems(_ context.Context, listID int64, items []domain.ListItemKey) error {
	return nil
}
func (m *mockRouterListRepo) SetListLike(_ context.Context, userID, listID int64, liked bool) (int, error) {
	return 1, nil
}

func TestRouter_CommunityAndListsRoutes(t *testing.T) {
	profileRepo := &mockProfileRepo{
		user: domain.User{ID: 42, Username: "alice", DisplayName: "Alice", Email: "alice@example.com"},
	}
	filmRepo := &mockFilmRepo{film: domain.Film{ID: 1, Slug: "test-film", Title: "Test Film", Licensed: true}}
	listRepo := &mockRouterListRepo{
		list: domain.UserList{ID: 1, UserID: 42, Title: "Favorites", IsPublic: true, PosterURLs: []string{}},
	}

	profileHandler := handler.NewProfileHandler(service.NewProfileService(profileRepo, filmRepo, nil))
	logHandler := handler.NewLogHandler(service.NewLogService(mockRouterLogRepo{}, filmRepo, nil, profileRepo))
	listHandler := handler.NewListHandler(service.NewListService(listRepo, filmRepo, nil, profileRepo))

	r := router.New(router.Deps{
		Profile:        profileHandler,
		Log:            logHandler,
		List:           listHandler,
		Sessions:       &mockSessionVerifier{validToken: "valid-session-token", userID: 42, sessionID: 10},
		AllowedOrigins: []string{"http://localhost:3000"},
	})

	t.Run("GET /lists/me requires auth and does not collide with /lists/{id}", func(t *testing.T) {
		reqUnauth := httptest.NewRequest(http.MethodGet, "/lists/me", nil)
		recUnauth := httptest.NewRecorder()
		r.ServeHTTP(recUnauth, reqUnauth)
		if recUnauth.Code != http.StatusUnauthorized {
			t.Fatalf("unauth /lists/me status = %d, want 401; body = %s", recUnauth.Code, recUnauth.Body.String())
		}

		reqAuth := httptest.NewRequest(http.MethodGet, "/lists/me", nil)
		reqAuth.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-session-token"})
		recAuth := httptest.NewRecorder()
		r.ServeHTTP(recAuth, reqAuth)
		if recAuth.Code != http.StatusOK {
			t.Fatalf("auth /lists/me status = %d, want 200; body = %s", recAuth.Code, recAuth.Body.String())
		}
	})

	t.Run("GET /lists/1 works publicly via OptionalAuth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/lists/1", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /lists/1 status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("profile and community routes are wired", func(t *testing.T) {
		for _, path := range []string{"/users/alice", "/users/alice/diary", "/users/alice/stats", "/community/most-liked", "/community/popular-lists"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Errorf("GET %s status = %d, want 200", path, rec.Code)
			}
		}

		reqMe := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		recMe := httptest.NewRecorder()
		r.ServeHTTP(recMe, reqMe)
		if recMe.Code != http.StatusUnauthorized {
			t.Errorf("unauth GET /auth/me status = %d, want 401", recMe.Code)
		}

		reqFav := httptest.NewRequest(http.MethodPut, "/profile/me/favorites", strings.NewReader(`{"items":[]}`))
		recFav := httptest.NewRecorder()
		r.ServeHTTP(recFav, reqFav)
		if recFav.Code != http.StatusUnauthorized {
			t.Errorf("unauth PUT /profile/me/favorites status = %d, want 401", recFav.Code)
		}

		reqLog := httptest.NewRequest(http.MethodPut, "/logs/film/test-film", strings.NewReader(`{"watched":true}`))
		recLog := httptest.NewRecorder()
		r.ServeHTTP(recLog, reqLog)
		if recLog.Code != http.StatusUnauthorized {
			t.Errorf("unauth PUT /logs/film/test-film status = %d, want 401", recLog.Code)
		}
	})
}

func TestRouter_GzipCompression(t *testing.T) {
	r := setupTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, want %q", got, "gzip")
	}

	gz, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("gzip.NewReader error: %v", err)
	}
	defer gz.Close()

	raw, err := io.ReadAll(gz)
	if err != nil {
		t.Fatalf("read gzip body error: %v", err)
	}

	var payload map[string]string
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("json.Unmarshal error: %v (body=%q)", err, string(raw))
	}
	if payload["status"] != "healthy" {
		t.Errorf("status = %q, want %q", payload["status"], "healthy")
	}
}

func TestRouter_CrossOriginPostRejected(t *testing.T) {
	r := router.New(router.Deps{
		AllowedOrigins: []string{"http://localhost:3000"},
	})

	req := httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader(`{"email":"a@b.c","password":"secret123"}`))
	req.Header.Set("Origin", "http://evil.test")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
	}
}

type mockNobarUserRepo struct {
	user domain.User
}

func (m *mockNobarUserRepo) Create(context.Context, domain.User) (domain.User, error) {
	return domain.User{}, nil
}
func (m *mockNobarUserRepo) ByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, domain.ErrUserNotFound
}
func (m *mockNobarUserRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	if id == m.user.ID {
		return m.user, nil
	}
	return domain.User{}, domain.ErrUserNotFound
}
func (m *mockNobarUserRepo) MarkEmailVerified(context.Context, int64) error          { return nil }
func (m *mockNobarUserRepo) UpdatePasswordHash(context.Context, int64, string) error { return nil }
func (m *mockNobarUserRepo) UpdateEmail(context.Context, int64, string) error        { return nil }
func (m *mockNobarUserRepo) DeleteByID(context.Context, int64) error                 { return nil }

type mockNobarClock struct{}

func (mockNobarClock) Now() time.Time { return time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC) }

func TestRouter_NobarSSEBypassAndAuth(t *testing.T) {
	testFilm := domain.Film{
		ID:       1,
		Slug:     "test-film",
		Title:    "Test Film",
		Licensed: true,
	}
	films := &mockFilmRepo{film: testFilm}
	users := &mockNobarUserRepo{user: domain.User{ID: 42, Username: "host", DisplayName: "Host"}}
	nobarSvc := service.NewNobarService(films, nil, users, mockNobarClock{})
	nobarHandler := handler.NewNobarHandler(nobarSvc)

	r := router.New(router.Deps{
		Nobar:          nobarHandler,
		Sessions:       &mockSessionVerifier{validToken: "valid-session-token", userID: 42, sessionID: 10},
		AllowedOrigins: []string{"http://localhost:3000"},
	})

	t.Run("unauthenticated SSE request returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/nobar/rooms/ABC123/events", nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("authenticated SSE stream bypasses gzip compression", func(t *testing.T) {
		snap, err := nobarSvc.CreateRoom(context.Background(), 42, service.CreateNobarRoomInput{
			MediaType: "film",
			MediaSlug: "test-film",
		})
		if err != nil {
			t.Fatalf("CreateRoom error: %v", err)
		}

		srv := httptest.NewServer(r)
		defer srv.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/nobar/rooms/"+snap.State.Code+"/events", nil)
		if err != nil {
			t.Fatalf("NewRequestWithContext error: %v", err)
		}
		req.Header.Set("Accept-Encoding", "gzip")
		req.Header.Set("Accept", "text/event-stream")
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid-session-token"})

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Do error: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if ce := resp.Header.Get("Content-Encoding"); ce != "" {
			t.Errorf("Content-Encoding = %q, want empty (no gzip on SSE)", ce)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
			t.Errorf("Content-Type = %q, want text/event-stream", ct)
		}
	})
}

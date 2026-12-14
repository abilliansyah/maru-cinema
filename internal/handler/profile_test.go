package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubProfileRepo struct {
	usersByID       map[int64]domain.User
	usersByUsername map[string]domain.User
	statsByID       map[int64]domain.ProfileStats
	favoritesByID   map[int64][]domain.FavoriteItem
}

func newStubProfileRepo() *stubProfileRepo {
	return &stubProfileRepo{
		usersByID:       make(map[int64]domain.User),
		usersByUsername: make(map[string]domain.User),
		statsByID:       make(map[int64]domain.ProfileStats),
		favoritesByID:   make(map[int64][]domain.FavoriteItem),
	}
}

func (s *stubProfileRepo) seed(u domain.User, stats domain.ProfileStats) {
	s.usersByID[u.ID] = u
	s.usersByUsername[u.Username] = u
	s.statsByID[u.ID] = stats
}

func (s *stubProfileRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := s.usersByID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (s *stubProfileRepo) ByUsername(_ context.Context, username string) (domain.User, error) {
	u, ok := s.usersByUsername[domain.NormalizeUsername(username)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (s *stubProfileRepo) UpdateProfile(_ context.Context, userID int64, displayName, username, bio string) (domain.User, error) {
	u, ok := s.usersByID[userID]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	if other, exists := s.usersByUsername[username]; exists && other.ID != userID {
		return domain.User{}, domain.ErrUsernameTaken
	}
	delete(s.usersByUsername, u.Username)
	u.DisplayName = displayName
	u.Username = username
	u.Bio = bio
	s.usersByID[userID] = u
	s.usersByUsername[username] = u
	return u, nil
}

func (s *stubProfileRepo) ProfileStats(_ context.Context, userID int64) (domain.ProfileStats, error) {
	return s.statsByID[userID], nil
}

func (s *stubProfileRepo) ListFavorites(_ context.Context, userID int64) ([]domain.FavoriteItem, error) {
	items, ok := s.favoritesByID[userID]
	if !ok {
		return []domain.FavoriteItem{}, nil
	}
	return items, nil
}

func (s *stubProfileRepo) ReplaceFavorites(_ context.Context, userID int64, items []domain.FavoriteItem) error {
	cp := make([]domain.FavoriteItem, len(items))
	copy(cp, items)
	s.favoritesByID[userID] = cp
	return nil
}

type stubProfileFilmRepo struct {
	films map[string]domain.Film
}

func (s *stubProfileFilmRepo) BySlug(_ context.Context, slug string) (domain.Film, error) {
	f, ok := s.films[slug]
	if !ok {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	return f, nil
}
func (s *stubProfileFilmRepo) ByID(_ context.Context, _ int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubProfileFilmRepo) List(_ context.Context, _ service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubProfileFilmRepo) Count(_ context.Context, _ service.FilmFilter) (int, error) {
	return 0, nil
}
func (s *stubProfileFilmRepo) Search(_ context.Context, _ string, _ int) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubProfileFilmRepo) ListGenres(_ context.Context, _ string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (s *stubProfileFilmRepo) Related(_ context.Context, _ int64, _ int) ([]domain.Film, error) {
	return nil, nil
}

type stubProfileSeriesRepo struct {
	series map[string]domain.Series
}

func (s *stubProfileSeriesRepo) BySlug(_ context.Context, slug string) (domain.Series, error) {
	ser, ok := s.series[slug]
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return ser, nil
}
func (s *stubProfileSeriesRepo) ByID(_ context.Context, _ int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (s *stubProfileSeriesRepo) List(_ context.Context, _ service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (s *stubProfileSeriesRepo) Count(_ context.Context, _ service.SeriesFilter) (int, error) {
	return 0, nil
}
func (s *stubProfileSeriesRepo) GetSeasons(_ context.Context, _ int64) ([]domain.Season, error) {
	return nil, nil
}
func (s *stubProfileSeriesRepo) GetEpisodes(_ context.Context, _ int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubProfileSeriesRepo) GetEpisodesBySeriesID(_ context.Context, _ int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubProfileSeriesRepo) GetEpisode(_ context.Context, _ string, _, _ int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (s *stubProfileSeriesRepo) SaveSeason(_ context.Context, _ int64, _ domain.Season) (int64, error) {
	return 0, nil
}
func (s *stubProfileSeriesRepo) SaveEpisode(_ context.Context, _, _ int64, _ domain.Episode) error {
	return nil
}
func (s *stubProfileSeriesRepo) SaveEpisodesBatch(_ context.Context, _, _ int64, _ []domain.Episode) error {
	return nil
}
func (s *stubProfileSeriesRepo) UpdateOverviewAndTrailer(_ context.Context, _ int64, _, _ string) error {
	return nil
}
func (s *stubProfileSeriesRepo) Related(_ context.Context, _ int64, _ int) ([]domain.Series, error) {
	return nil, nil
}

func (s *stubProfileRepo) Diary(_ context.Context, _ int64, year int) (domain.DiaryResponse, error) {
	return domain.DiaryResponse{
		Year:           year,
		AvailableYears: []int{},
		Entries:        []domain.DiaryEntry{},
	}, nil
}

func (s *stubProfileRepo) DetailedStats(_ context.Context, _ int64, year int, currentYear int) (domain.DetailedProfileStats, error) {
	return domain.DetailedProfileStats{
		Year:            year,
		ActivityYear:    currentYear,
		AvailableYears:  []int{},
		TopGenres:       []domain.GenreStat{},
		Decades:         []domain.DecadeStat{},
		MonthlyActivity: []domain.MonthlyStat{},
	}, nil
}

func TestProfileHandler(t *testing.T) {
	repo := newStubProfileRepo()
	now := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	repo.seed(domain.User{
		ID:           42,
		Email:        "cine@maru.tv",
		Username:     "cinephile",
		DisplayName:  "Cine Phile",
		Bio:          "Film diary",
		PasswordHash: "secret-bcrypt-hash",
		CreatedAt:    now,
	}, domain.ProfileStats{
		WatchedCount:  10,
		LikedCount:    4,
		ReviewCount:   2,
		ListCount:     1,
		AverageRating: 4.5,
		RatingHistogram: []domain.RatingBucket{
			{Rating: 4.5, Count: 2},
		},
	})
	repo.seed(domain.User{
		ID:          99,
		Email:       "other@maru.tv",
		Username:    "taken_user",
		DisplayName: "Other",
		CreatedAt:   now,
	}, domain.ProfileStats{})

	films := &stubProfileFilmRepo{
		films: map[string]domain.Film{
			"chungking-express": {Slug: "chungking-express", Title: "Chungking Express", PosterURL: "/ce.jpg", ReleaseYear: 1994},
			"parasite":          {Slug: "parasite", Title: "Parasite", PosterURL: "/p.jpg", ReleaseYear: 2019},
		},
	}
	series := &stubProfileSeriesRepo{
		series: map[string]domain.Series{
			"dark": {Slug: "dark", Title: "Dark", PosterPath: "/dark.jpg", FirstAirYear: 2017},
		},
	}
	svc := service.NewProfileService(repo, films, series)
	h := NewProfileHandler(svc)

	publicRouter := chi.NewRouter()
	h.PublicRoutes(publicRouter)

	protectedRouter := chi.NewRouter()
	protectedRouter.Use(middleware.RequireAuth(stubTokenVerifier{userID: 42}, false))
	h.ProtectedRoutes(protectedRouter)

	t.Run("GET /users/{username} returns 200 without email or password_hash", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/cinephile", nil)
		rec := httptest.NewRecorder()
		publicRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		raw := rec.Body.String()
		if strings.Contains(raw, "cine@maru.tv") || strings.Contains(raw, "secret-bcrypt-hash") || strings.Contains(raw, `"email"`) {
			t.Fatalf("public profile leaked private fields: %s", raw)
		}
		var profile domain.UserProfile
		if err := json.Unmarshal(rec.Body.Bytes(), &profile); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if profile.Username != "cinephile" || profile.Stats.WatchedCount != 10 {
			t.Errorf("unexpected profile: %+v", profile)
		}
		if profile.Favorites == nil {
			t.Errorf("expected non-nil favorites in public profile")
		}
	})

	t.Run("GET /users/{username} unknown returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/users/nobody", nil)
		rec := httptest.NewRecorder()
		publicRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", rec.Code)
		}
	})

	t.Run("GET /auth/me requires auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("GET /auth/me returns current user without password_hash", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		raw := rec.Body.String()
		if strings.Contains(raw, "password_hash") || strings.Contains(raw, "secret-bcrypt-hash") {
			t.Fatalf("me response leaked password_hash: %s", raw)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if body["email"] != "cine@maru.tv" || body["username"] != "cinephile" || body["display_name"] != "Cine Phile" || body["bio"] != "Film diary" {
			t.Errorf("unexpected body: %+v", body)
		}
	})

	t.Run("PATCH /profile/me updates profile and returns 200", func(t *testing.T) {
		payload := `{"display_name":"New Cine","username":"new_cine","bio":"Updated bio"}`
		req := httptest.NewRequest(http.MethodPatch, "/profile/me", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if body["username"] != "new_cine" || body["display_name"] != "New Cine" || body["bio"] != "Updated bio" {
			t.Errorf("unexpected body: %+v", body)
		}
	})

	t.Run("PATCH /profile/me invalid username returns 400", func(t *testing.T) {
		payload := `{"display_name":"Cine","username":"x","bio":"ok"}`
		req := httptest.NewRequest(http.MethodPatch, "/profile/me", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("PATCH /profile/me bio too long returns 400", func(t *testing.T) {
		payload := `{"display_name":"Cine","username":"new_cine","bio":"` + strings.Repeat("z", 301) + `"}`
		req := httptest.NewRequest(http.MethodPatch, "/profile/me", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("PATCH /profile/me taken username returns 409", func(t *testing.T) {
		payload := `{"display_name":"Cine","username":"taken_user","bio":"ok"}`
		req := httptest.NewRequest(http.MethodPatch, "/profile/me", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusConflict {
			t.Fatalf("status = %d, want 409; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("PUT /profile/me/favorites requires auth", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/profile/me/favorites", bytes.NewBufferString(`{"items":[]}`))
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d, want 401", rec.Code)
		}
	})

	t.Run("PUT /profile/me/favorites rejects >4 items, duplicates, invalid media_type with 400", func(t *testing.T) {
		cases := []string{
			`{"items":[{"media_type":"film","media_slug":"a"},{"media_type":"film","media_slug":"b"},{"media_type":"film","media_slug":"c"},{"media_type":"film","media_slug":"d"},{"media_type":"film","media_slug":"e"}]}`,
			`{"items":[{"media_type":"film","media_slug":"parasite"},{"media_type":"film","media_slug":"parasite"}]}`,
			`{"items":[{"media_type":"podcast","media_slug":"parasite"}]}`,
			`{"items":[{"media_type":"film","media_slug":""}]}`,
			`{not-json`,
		}
		for _, payload := range cases {
			req := httptest.NewRequest(http.MethodPut, "/profile/me/favorites", bytes.NewBufferString(payload))
			req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
			rec := httptest.NewRecorder()
			protectedRouter.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Errorf("payload %s: status = %d, want 400; body = %s", payload, rec.Code, rec.Body.String())
			}
		}
	})

	t.Run("PUT /profile/me/favorites returns 404 on unknown media", func(t *testing.T) {
		payload := `{"items":[{"media_type":"film","media_slug":"unknown-slug"}]}`
		req := httptest.NewRequest(http.MethodPut, "/profile/me/favorites", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("PUT /profile/me/favorites returns 200 with Cache-Control private, no-store and hydrated array", func(t *testing.T) {
		payload := `{"items":[{"media_type":"film","media_slug":"chungking-express"},{"media_type":"series","media_slug":"dark"}]}`
		req := httptest.NewRequest(http.MethodPut, "/profile/me/favorites", bytes.NewBufferString(payload))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		protectedRouter.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", cc, "private, no-store")
		}
		var items []domain.FavoriteItem
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			t.Fatalf("decode error: %v", err)
		}
		if len(items) != 2 || items[0].Position != 1 || items[0].Title != "Chungking Express" || items[1].Position != 2 || items[1].Title != "Dark" {
			t.Errorf("unexpected items: %+v", items)
		}
	})

	t.Run("GET /users/{username}/diary validates year, handles 404, and sets Cache-Control on 200", func(t *testing.T) {
		reqBad := httptest.NewRequest(http.MethodGet, "/users/new_cine/diary?year=abc", nil)
		recBad := httptest.NewRecorder()
		publicRouter.ServeHTTP(recBad, reqBad)
		if recBad.Code != http.StatusBadRequest {
			t.Errorf("invalid year status = %d, want 400", recBad.Code)
		}
		if cc := recBad.Header().Get("Cache-Control"); cc != "" {
			t.Errorf("error response should not set Cache-Control, got %q", cc)
		}

		reqNotFound := httptest.NewRequest(http.MethodGet, "/users/nobody/diary", nil)
		recNotFound := httptest.NewRecorder()
		publicRouter.ServeHTTP(recNotFound, reqNotFound)
		if recNotFound.Code != http.StatusNotFound {
			t.Errorf("unknown user status = %d, want 404", recNotFound.Code)
		}
		if cc := recNotFound.Header().Get("Cache-Control"); cc != "" {
			t.Errorf("404 response should not set Cache-Control, got %q", cc)
		}

		reqOK := httptest.NewRequest(http.MethodGet, "/users/new_cine/diary?year=2025", nil)
		recOK := httptest.NewRecorder()
		publicRouter.ServeHTTP(recOK, reqOK)
		if recOK.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", recOK.Code, recOK.Body.String())
		}
		if cc := recOK.Header().Get("Cache-Control"); cc != "public, max-age=30, stale-while-revalidate=60" {
			t.Errorf("Cache-Control = %q, want %q", cc, "public, max-age=30, stale-while-revalidate=60")
		}
	})

	t.Run("GET /users/{username}/stats validates year, handles 404, and sets Cache-Control on 200", func(t *testing.T) {
		reqBad := httptest.NewRequest(http.MethodGet, "/users/new_cine/stats?year=1800", nil)
		recBad := httptest.NewRecorder()
		publicRouter.ServeHTTP(recBad, reqBad)
		if recBad.Code != http.StatusBadRequest {
			t.Errorf("invalid year status = %d, want 400", recBad.Code)
		}
		if cc := recBad.Header().Get("Cache-Control"); cc != "" {
			t.Errorf("error response should not set Cache-Control, got %q", cc)
		}

		reqNotFound := httptest.NewRequest(http.MethodGet, "/users/nobody/stats", nil)
		recNotFound := httptest.NewRecorder()
		publicRouter.ServeHTTP(recNotFound, reqNotFound)
		if recNotFound.Code != http.StatusNotFound {
			t.Errorf("unknown user status = %d, want 404", recNotFound.Code)
		}
		if cc := recNotFound.Header().Get("Cache-Control"); cc != "" {
			t.Errorf("404 response should not set Cache-Control, got %q", cc)
		}

		reqOK := httptest.NewRequest(http.MethodGet, "/users/new_cine/stats?year=2025", nil)
		recOK := httptest.NewRecorder()
		publicRouter.ServeHTTP(recOK, reqOK)
		if recOK.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", recOK.Code, recOK.Body.String())
		}
		if cc := recOK.Header().Get("Cache-Control"); cc != "public, max-age=60, stale-while-revalidate=120" {
			t.Errorf("Cache-Control = %q, want %q", cc, "public, max-age=60, stale-while-revalidate=120")
		}
	})
}

func TestProfileHandler_Me_EmailVerified(t *testing.T) {
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	verifiedAt := now.Add(-time.Hour)

	repo := newStubProfileRepo()
	repo.seed(domain.User{
		ID:              1,
		Email:           "unverified@maru.tv",
		Username:        "unverified",
		DisplayName:     "Unverified",
		EmailVerifiedAt: nil,
		CreatedAt:       now,
	}, domain.ProfileStats{})
	repo.seed(domain.User{
		ID:              2,
		Email:           "verified@maru.tv",
		Username:        "verified",
		DisplayName:     "Verified",
		EmailVerifiedAt: &verifiedAt,
		CreatedAt:       now,
	}, domain.ProfileStats{})

	films := &stubProfileFilmRepo{
		films: map[string]domain.Film{
			"chungking-express": {Slug: "chungking-express", Title: "Chungking Express", PosterURL: "/ce.jpg", ReleaseYear: 1994},
			"parasite":          {Slug: "parasite", Title: "Parasite", PosterURL: "/p.jpg", ReleaseYear: 2019},
		},
	}
	series := &stubProfileSeriesRepo{
		series: map[string]domain.Series{
			"dark": {Slug: "dark", Title: "Dark", PosterPath: "/dark.jpg", FirstAirYear: 2017},
		},
	}
	svc := service.NewProfileService(repo, films, series)
	h := NewProfileHandler(svc)

	t.Run("unverified user returns email_verified false", func(t *testing.T) {
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 1}, false))
		h.ProtectedRoutes(r)

		req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		v, ok := body["email_verified"].(bool)
		if !ok || v {
			t.Errorf("email_verified = %#v, want false", body["email_verified"])
		}
	})

	t.Run("verified user returns email_verified true", func(t *testing.T) {
		r := chi.NewRouter()
		r.Use(middleware.RequireAuth(stubTokenVerifier{userID: 2}, false))
		h.ProtectedRoutes(r)

		req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "valid"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		v, ok := body["email_verified"].(bool)
		if !ok || !v {
			t.Errorf("email_verified = %#v, want true", body["email_verified"])
		}
	})
}

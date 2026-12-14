package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type mockProfileRepo struct {
	usersByID         map[int64]domain.User
	usersByUsername   map[string]domain.User
	statsByID         map[int64]domain.ProfileStats
	favoritesByID     map[int64][]domain.FavoriteItem
	diaryByID         map[int64]domain.DiaryResponse
	detailedStatsByID     map[int64]domain.DetailedProfileStats
	lastCurrentYear       int
	replaceFavoritesCalls int
}

func newMockProfileRepo() *mockProfileRepo {
	return &mockProfileRepo{
		usersByID:         make(map[int64]domain.User),
		usersByUsername:   make(map[string]domain.User),
		statsByID:         make(map[int64]domain.ProfileStats),
		favoritesByID:     make(map[int64][]domain.FavoriteItem),
		diaryByID:         make(map[int64]domain.DiaryResponse),
		detailedStatsByID: make(map[int64]domain.DetailedProfileStats),
	}
}

func (m *mockProfileRepo) seed(u domain.User, stats domain.ProfileStats) {
	m.usersByID[u.ID] = u
	m.usersByUsername[u.Username] = u
	m.statsByID[u.ID] = stats
}

func (m *mockProfileRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *mockProfileRepo) ByUsername(_ context.Context, username string) (domain.User, error) {
	u, ok := m.usersByUsername[domain.NormalizeUsername(username)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *mockProfileRepo) UpdateProfile(_ context.Context, userID int64, displayName, username, bio string) (domain.User, error) {
	u, ok := m.usersByID[userID]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	if other, exists := m.usersByUsername[username]; exists && other.ID != userID {
		return domain.User{}, domain.ErrUsernameTaken
	}
	delete(m.usersByUsername, u.Username)
	u.DisplayName = displayName
	u.Username = username
	u.Bio = bio
	m.usersByID[userID] = u
	m.usersByUsername[username] = u
	return u, nil
}

func (m *mockProfileRepo) ProfileStats(_ context.Context, userID int64) (domain.ProfileStats, error) {
	return m.statsByID[userID], nil
}

func (m *mockProfileRepo) ListFavorites(_ context.Context, userID int64) ([]domain.FavoriteItem, error) {
	items, ok := m.favoritesByID[userID]
	if !ok {
		return nil, nil
	}
	return items, nil
}

func (m *mockProfileRepo) ReplaceFavorites(_ context.Context, userID int64, items []domain.FavoriteItem) error {
	m.replaceFavoritesCalls++
	cp := make([]domain.FavoriteItem, len(items))
	copy(cp, items)
	m.favoritesByID[userID] = cp
	return nil
}

func (m *mockProfileRepo) Diary(_ context.Context, userID int64, year int) (domain.DiaryResponse, error) {
	if resp, ok := m.diaryByID[userID]; ok {
		resp.Year = year
		return resp, nil
	}
	return domain.DiaryResponse{
		Year: year,
	}, nil
}

func (m *mockProfileRepo) DetailedStats(_ context.Context, userID int64, year int, currentYear int) (domain.DetailedProfileStats, error) {
	m.lastCurrentYear = currentYear
	if resp, ok := m.detailedStatsByID[userID]; ok {
		resp.Year = year
		resp.ActivityYear = currentYear
		return resp, nil
	}
	return domain.DetailedProfileStats{
		Year:         year,
		ActivityYear: currentYear,
	}, nil
}

type mockProfileFilmRepo struct {
	films map[string]domain.Film
}

func (m *mockProfileFilmRepo) BySlug(_ context.Context, slug string) (domain.Film, error) {
	f, ok := m.films[slug]
	if !ok {
		f, ok = m.films[strings.ToLower(slug)]
	}
	if !ok {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	return f, nil
}
func (m *mockProfileFilmRepo) ByID(_ context.Context, _ int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (m *mockProfileFilmRepo) List(_ context.Context, _ service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (m *mockProfileFilmRepo) Count(_ context.Context, _ service.FilmFilter) (int, error) {
	return 0, nil
}
func (m *mockProfileFilmRepo) Search(_ context.Context, _ string, _ int) ([]domain.Film, error) {
	return nil, nil
}
func (m *mockProfileFilmRepo) ListGenres(_ context.Context, _ string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (m *mockProfileFilmRepo) Related(_ context.Context, _ int64, _ int) ([]domain.Film, error) {
	return nil, nil
}

type mockProfileSeriesRepo struct {
	series map[string]domain.Series
}

func (m *mockProfileSeriesRepo) BySlug(_ context.Context, slug string) (domain.Series, error) {
	s, ok := m.series[slug]
	if !ok {
		s, ok = m.series[strings.ToLower(slug)]
	}
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return s, nil
}
func (m *mockProfileSeriesRepo) ByID(_ context.Context, _ int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (m *mockProfileSeriesRepo) List(_ context.Context, _ service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (m *mockProfileSeriesRepo) Count(_ context.Context, _ service.SeriesFilter) (int, error) {
	return 0, nil
}
func (m *mockProfileSeriesRepo) GetSeasons(_ context.Context, _ int64) ([]domain.Season, error) {
	return nil, nil
}
func (m *mockProfileSeriesRepo) GetEpisodes(_ context.Context, _ int64) ([]domain.Episode, error) {
	return nil, nil
}
func (m *mockProfileSeriesRepo) GetEpisodesBySeriesID(_ context.Context, _ int64) ([]domain.Episode, error) {
	return nil, nil
}
func (m *mockProfileSeriesRepo) GetEpisode(_ context.Context, _ string, _, _ int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (m *mockProfileSeriesRepo) SaveSeason(_ context.Context, _ int64, _ domain.Season) (int64, error) {
	return 0, nil
}
func (m *mockProfileSeriesRepo) SaveEpisode(_ context.Context, _, _ int64, _ domain.Episode) error {
	return nil
}
func (m *mockProfileSeriesRepo) SaveEpisodesBatch(_ context.Context, _, _ int64, _ []domain.Episode) error {
	return nil
}
func (m *mockProfileSeriesRepo) UpdateOverviewAndTrailer(_ context.Context, _ int64, _, _ string) error {
	return nil
}
func (m *mockProfileSeriesRepo) Related(_ context.Context, _ int64, _ int) ([]domain.Series, error) {
	return nil, nil
}

func TestProfileService_Me(t *testing.T) {
	repo := newMockProfileRepo()
	now := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	repo.seed(domain.User{
		ID:          1,
		Email:       "alice@maru.tv",
		Username:    "alice",
		DisplayName: "Alice",
		Bio:         "Classic cinema fan",
		CreatedAt:   now,
	}, domain.ProfileStats{})

	svc := service.NewProfileService(repo, nil, nil)

	t.Run("returns current user", func(t *testing.T) {
		u, err := svc.Me(context.Background(), 1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID != 1 || u.Username != "alice" || u.Email != "alice@maru.tv" {
			t.Errorf("unexpected user: %+v", u)
		}
	})

	t.Run("unknown user returns ErrUserNotFound", func(t *testing.T) {
		_, err := svc.Me(context.Background(), 999)
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got %v, want ErrUserNotFound", err)
		}
	})
}

func TestProfileService_UpdateMe(t *testing.T) {
	repo := newMockProfileRepo()
	repo.seed(domain.User{ID: 1, Email: "a@maru.tv", Username: "alice", DisplayName: "Alice"}, domain.ProfileStats{})
	repo.seed(domain.User{ID: 2, Email: "b@maru.tv", Username: "bob", DisplayName: "Bob"}, domain.ProfileStats{})

	svc := service.NewProfileService(repo, nil, nil)

	t.Run("trims and normalizes valid profile update", func(t *testing.T) {
		u, err := svc.UpdateMe(context.Background(), 1, "  Alice W.  ", "  Alice_W  ", "  Loves Wong Kar-wai  ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.DisplayName != "Alice W." || u.Username != "alice_w" || u.Bio != "Loves Wong Kar-wai" {
			t.Errorf("got user %+v", u)
		}
	})

	t.Run("rejects invalid username", func(t *testing.T) {
		_, err := svc.UpdateMe(context.Background(), 1, "Alice", "ab", "bio")
		if !errors.Is(err, domain.ErrInvalidUsername) {
			t.Errorf("got %v, want ErrInvalidUsername", err)
		}
	})

	t.Run("rejects bio longer than 300 runes", func(t *testing.T) {
		longBio := strings.Repeat("a", 301)
		_, err := svc.UpdateMe(context.Background(), 1, "Alice", "alice_w", longBio)
		if !errors.Is(err, service.ErrInvalidProfile) {
			t.Errorf("got %v, want ErrInvalidProfile", err)
		}
	})

	t.Run("rejects display name longer than 80 runes", func(t *testing.T) {
		longName := strings.Repeat("b", 81)
		_, err := svc.UpdateMe(context.Background(), 1, longName, "alice_w", "bio")
		if !errors.Is(err, service.ErrInvalidProfile) {
			t.Errorf("got %v, want ErrInvalidProfile", err)
		}
	})

	t.Run("returns ErrUsernameTaken on collision", func(t *testing.T) {
		_, err := svc.UpdateMe(context.Background(), 1, "Alice", "bob", "bio")
		if !errors.Is(err, domain.ErrUsernameTaken) {
			t.Errorf("got %v, want ErrUsernameTaken", err)
		}
	})
}

func TestProfileService_PublicProfile(t *testing.T) {
	repo := newMockProfileRepo()
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	repo.seed(domain.User{
		ID:           1,
		Email:        "secret@maru.tv",
		PasswordHash: "supersecret",
		Username:     "cinephile",
		DisplayName:  "Cine Phile",
		Bio:          "Watching films daily",
		CreatedAt:    now,
	}, domain.ProfileStats{
		WatchedCount:  42,
		LikedCount:    15,
		ReviewCount:   7,
		ListCount:     3,
		AverageRating: 4.1,
		RatingHistogram: []domain.RatingBucket{
			{Rating: 0.5, Count: 0},
			{Rating: 5.0, Count: 5},
		},
	})

	svc := service.NewProfileService(repo, nil, nil)

	t.Run("returns public profile and stats", func(t *testing.T) {
		p, err := svc.PublicProfile(context.Background(), "  CINEPHILE ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.Username != "cinephile" || p.DisplayName != "Cine Phile" || p.Bio != "Watching films daily" {
			t.Errorf("unexpected profile: %+v", p)
		}
		if p.Stats.WatchedCount != 42 || p.Stats.ListCount != 3 || p.Stats.AverageRating != 4.1 {
			t.Errorf("unexpected stats: %+v", p.Stats)
		}
		if p.Favorites == nil {
			t.Errorf("expected non-nil Favorites slice")
		}
	})

	t.Run("hydrates favorites when present", func(t *testing.T) {
		repo.favoritesByID[1] = []domain.FavoriteItem{
			{Position: 1, MediaType: "film", MediaSlug: "chungking-express", Title: "Chungking Express", PosterURL: "/p.jpg", ReleaseYear: 1994},
		}
		p, err := svc.PublicProfile(context.Background(), "cinephile")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(p.Favorites) != 1 || p.Favorites[0].MediaSlug != "chungking-express" {
			t.Errorf("unexpected favorites: %+v", p.Favorites)
		}
	})

	t.Run("unknown username returns ErrUserNotFound", func(t *testing.T) {
		_, err := svc.PublicProfile(context.Background(), "doesnotexist")
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got %v, want ErrUserNotFound", err)
		}
	})
}

func TestProfileService_SetFavorites(t *testing.T) {
	repo := newMockProfileRepo()
	repo.seed(domain.User{ID: 1, Username: "alice", Email: "a@maru.tv"}, domain.ProfileStats{})

	films := &mockProfileFilmRepo{
		films: map[string]domain.Film{
			"chungking-express": {Slug: "chungking-express", Title: "Chungking Express", PosterURL: "/ce.jpg", ReleaseYear: 1994},
			"parasite":          {Slug: "parasite", Title: "Parasite", PosterURL: "/p.jpg", ReleaseYear: 2019},
			"dune":              {Slug: "dune", Title: "Dune", PosterURL: "/d.jpg", ReleaseYear: 2021},
		},
	}
	series := &mockProfileSeriesRepo{
		series: map[string]domain.Series{
			"dark": {Slug: "dark", Title: "Dark", PosterPath: "/dark.jpg", FirstAirYear: 2017},
			"dune": {Slug: "dune", Title: "Dune: Prophecy", PosterPath: "/dp.jpg", FirstAirYear: 2024},
		},
	}

	svc := service.NewProfileService(repo, films, series)

	t.Run("rejects more than 4 items", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "a"},
			{MediaType: "film", MediaSlug: "b"},
			{MediaType: "film", MediaSlug: "c"},
			{MediaType: "film", MediaSlug: "d"},
			{MediaType: "film", MediaSlug: "e"},
		}
		_, err := svc.SetFavorites(context.Background(), 1, items)
		if !errors.Is(err, service.ErrInvalidProfile) {
			t.Errorf("got %v, want ErrInvalidProfile", err)
		}
	})

	t.Run("rejects duplicate media_type and media_slug", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "parasite"},
			{MediaType: " film ", MediaSlug: " parasite "},
		}
		_, err := svc.SetFavorites(context.Background(), 1, items)
		if !errors.Is(err, service.ErrInvalidProfile) {
			t.Errorf("got %v, want ErrInvalidProfile", err)
		}
	})

	t.Run("rejects case-variant duplicate slugs without calling ReplaceFavorites", func(t *testing.T) {
		callsBefore := repo.replaceFavoritesCalls
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "Parasite"},
			{MediaType: "film", MediaSlug: "parasite"},
		}
		_, err := svc.SetFavorites(context.Background(), 1, items)
		if !errors.Is(err, service.ErrInvalidProfile) {
			t.Errorf("got %v, want ErrInvalidProfile", err)
		}
		if repo.replaceFavoritesCalls != callsBefore {
			t.Errorf("ReplaceFavorites called %d times, want %d", repo.replaceFavoritesCalls, callsBefore)
		}
	})

	t.Run("persists canonical slug for mixed-case input", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "Parasite"},
		}
		got, err := svc.SetFavorites(context.Background(), 1, items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].MediaSlug != "parasite" {
			t.Errorf("got %+v, want canonical MediaSlug 'parasite'", got)
		}
		if len(repo.favoritesByID[1]) != 1 || repo.favoritesByID[1][0].MediaSlug != "parasite" {
			t.Errorf("persisted %+v, want canonical MediaSlug 'parasite'", repo.favoritesByID[1])
		}
	})

	t.Run("rejects invalid media_type", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "anime", MediaSlug: "parasite"},
		}
		_, err := svc.SetFavorites(context.Background(), 1, items)
		if !errors.Is(err, domain.ErrInvalidMediaType) {
			t.Errorf("got %v, want ErrInvalidMediaType", err)
		}
	})

	t.Run("rejects empty slug", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "   "},
		}
		_, err := svc.SetFavorites(context.Background(), 1, items)
		if !errors.Is(err, service.ErrInvalidProfile) {
			t.Errorf("got %v, want ErrInvalidProfile", err)
		}
	})

	t.Run("rejects unknown catalog slug with ErrMediaNotFound", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "does-not-exist"},
		}
		_, err := svc.SetFavorites(context.Background(), 1, items)
		if !errors.Is(err, domain.ErrMediaNotFound) {
			t.Errorf("got %v, want ErrMediaNotFound", err)
		}

		items2 := []domain.FavoriteInput{
			{MediaType: "series", MediaSlug: "does-not-exist"},
		}
		_, err = svc.SetFavorites(context.Background(), 1, items2)
		if !errors.Is(err, domain.ErrMediaNotFound) {
			t.Errorf("got %v, want ErrMediaNotFound", err)
		}
	})

	t.Run("resolves canonical metadata for mixed film and series list", func(t *testing.T) {
		items := []domain.FavoriteInput{
			{MediaType: "film", MediaSlug: "chungking-express"},
			{MediaType: "series", MediaSlug: "dark"},
			{MediaType: "film", MediaSlug: "dune"},
			{MediaType: "series", MediaSlug: "dune"},
		}
		got, err := svc.SetFavorites(context.Background(), 1, items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 4 {
			t.Fatalf("len = %d, want 4", len(got))
		}
		if got[0].Position != 1 || got[0].Title != "Chungking Express" || got[0].PosterURL != "/ce.jpg" || got[0].ReleaseYear != 1994 {
			t.Errorf("slot 1 mismatch: %+v", got[0])
		}
		if got[1].Position != 2 || got[1].Title != "Dark" || got[1].PosterURL != "/dark.jpg" || got[1].ReleaseYear != 2017 {
			t.Errorf("slot 2 mismatch: %+v", got[1])
		}
		if got[2].Position != 3 || got[2].MediaType != "film" || got[2].Title != "Dune" {
			t.Errorf("slot 3 mismatch: %+v", got[2])
		}
		if got[3].Position != 4 || got[3].MediaType != "series" || got[3].Title != "Dune: Prophecy" {
			t.Errorf("slot 4 mismatch: %+v", got[3])
		}
	})

	t.Run("empty list clears cleanly and returns non-nil empty slice", func(t *testing.T) {
		got, err := svc.SetFavorites(context.Background(), 1, nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got == nil || len(got) != 0 {
			t.Errorf("got %#v, want non-nil empty slice", got)
		}
		if len(repo.favoritesByID[1]) != 0 {
			t.Errorf("expected stored favorites to be cleared, got %+v", repo.favoritesByID[1])
		}
	})
}

func TestProfileService_Diary(t *testing.T) {
	repo := newMockProfileRepo()
	repo.seed(domain.User{ID: 1, Username: "alice"}, domain.ProfileStats{})
	svc := service.NewProfileService(repo, nil, nil)

	t.Run("rejects invalid year", func(t *testing.T) {
		for _, y := range []int{-1, 1899, 2101} {
			_, err := svc.Diary(context.Background(), "alice", y)
			if !errors.Is(err, service.ErrInvalidProfile) {
				t.Errorf("year %d: got %v, want ErrInvalidProfile", y, err)
			}
		}
	})

	t.Run("unknown user returns ErrUserNotFound", func(t *testing.T) {
		_, err := svc.Diary(context.Background(), "nobody", 2026)
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got %v, want ErrUserNotFound", err)
		}
	})

	t.Run("guarantees non-nil slices", func(t *testing.T) {
		resp, err := svc.Diary(context.Background(), "  ALICE ", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.AvailableYears == nil || resp.Entries == nil {
			t.Errorf("expected non-nil slices, got %+v", resp)
		}
	})
}

func TestProfileService_DetailedStats(t *testing.T) {
	repo := newMockProfileRepo()
	repo.seed(domain.User{ID: 1, Username: "alice"}, domain.ProfileStats{})
	svc := service.NewProfileService(repo, nil, nil)

	t.Run("rejects invalid year", func(t *testing.T) {
		for _, y := range []int{-5, 1800, 2200} {
			_, err := svc.DetailedStats(context.Background(), "alice", y)
			if !errors.Is(err, service.ErrInvalidProfile) {
				t.Errorf("year %d: got %v, want ErrInvalidProfile", y, err)
			}
		}
	})

	t.Run("unknown user returns ErrUserNotFound", func(t *testing.T) {
		_, err := svc.DetailedStats(context.Background(), "nobody", 0)
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got %v, want ErrUserNotFound", err)
		}
	})

	t.Run("passes current UTC year and guarantees non-nil slices", func(t *testing.T) {
		stats, err := svc.DetailedStats(context.Background(), "alice", 2025)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastCurrentYear != time.Now().UTC().Year() {
			t.Errorf("currentYear = %d, want %d", repo.lastCurrentYear, time.Now().UTC().Year())
		}
		if stats.AvailableYears == nil || stats.TopGenres == nil || stats.Decades == nil || stats.MonthlyActivity == nil {
			t.Errorf("expected non-nil slices, got %+v", stats)
		}
	})
}

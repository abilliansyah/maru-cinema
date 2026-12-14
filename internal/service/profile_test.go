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
	usersByID       map[int64]domain.User
	usersByUsername map[string]domain.User
	statsByID       map[int64]domain.ProfileStats
}

func newMockProfileRepo() *mockProfileRepo {
	return &mockProfileRepo{
		usersByID:       make(map[int64]domain.User),
		usersByUsername: make(map[string]domain.User),
		statsByID:       make(map[int64]domain.ProfileStats),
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

	svc := service.NewProfileService(repo)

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

	svc := service.NewProfileService(repo)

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

	svc := service.NewProfileService(repo)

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
	})

	t.Run("unknown username returns ErrUserNotFound", func(t *testing.T) {
		_, err := svc.PublicProfile(context.Background(), "doesnotexist")
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got %v, want ErrUserNotFound", err)
		}
	})
}

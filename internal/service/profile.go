package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

// ErrInvalidProfile indicates a profile field failed validation (e.g., bio or display_name length).
var ErrInvalidProfile = errors.New("invalid profile")

// ProfileService manages authenticated user profiles and public profile views.
type ProfileService struct {
	users  ProfileRepository
	films  FilmRepository
	series SeriesRepository
}

// NewProfileService constructs a ProfileService.
func NewProfileService(users ProfileRepository, films FilmRepository, series SeriesRepository) *ProfileService {
	return &ProfileService{
		users:  users,
		films:  films,
		series: series,
	}
}

// Me returns the authenticated user's account details.
func (s *ProfileService) Me(ctx context.Context, userID int64) (domain.User, error) {
	return s.users.ByID(ctx, userID)
}

// UpdateMe validates and updates the authenticated user's display name, username, and bio.
func (s *ProfileService) UpdateMe(ctx context.Context, userID int64, displayName, username, bio string) (domain.User, error) {
	displayName = strings.TrimSpace(displayName)
	bio = strings.TrimSpace(bio)

	if len([]rune(displayName)) > 80 {
		return domain.User{}, fmt.Errorf("%w: display_name must be at most 80 characters", ErrInvalidProfile)
	}
	if len([]rune(bio)) > 300 {
		return domain.User{}, fmt.Errorf("%w: bio must be at most 300 characters", ErrInvalidProfile)
	}

	normalizedUsername := domain.NormalizeUsername(username)
	if err := domain.ValidateUsername(normalizedUsername); err != nil {
		return domain.User{}, err
	}

	return s.users.UpdateProfile(ctx, userID, displayName, normalizedUsername, bio)
}

// PublicProfile loads a user's public profile and aggregated activity stats without exposing private fields.
func (s *ProfileService) PublicProfile(ctx context.Context, username string) (domain.UserProfile, error) {
	u, err := s.users.ByUsername(ctx, domain.NormalizeUsername(username))
	if err != nil {
		return domain.UserProfile{}, err
	}
	stats, err := s.users.ProfileStats(ctx, u.ID)
	if err != nil {
		return domain.UserProfile{}, err
	}
	favorites, err := s.users.ListFavorites(ctx, u.ID)
	if err != nil {
		return domain.UserProfile{}, err
	}
	if favorites == nil {
		favorites = []domain.FavoriteItem{}
	}
	return domain.UserProfile{
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Bio:         u.Bio,
		CreatedAt:   u.CreatedAt,
		Stats:       stats,
		Favorites:   favorites,
	}, nil
}

// SetFavorites validates and replaces the authenticated user's Top 4 favorite slots.
func (s *ProfileService) SetFavorites(ctx context.Context, userID int64, items []domain.FavoriteInput) ([]domain.FavoriteItem, error) {
	if len(items) > 4 {
		return nil, fmt.Errorf("%w: at most 4 favorites are allowed", ErrInvalidProfile)
	}

	resolved := make([]domain.FavoriteItem, 0, len(items))
	seen := make(map[string]struct{}, len(items))

	for i, item := range items {
		mediaType := strings.TrimSpace(item.MediaType)
		if err := domain.ValidateMediaType(mediaType); err != nil {
			return nil, err
		}
		mediaSlug := strings.TrimSpace(item.MediaSlug)
		if mediaSlug == "" {
			return nil, fmt.Errorf("%w: media_slug is required", ErrInvalidProfile)
		}
		key := mediaType + ":" + strings.ToLower(mediaSlug)
		if _, dup := seen[key]; dup {
			return nil, fmt.Errorf("%w: duplicate favorite item", ErrInvalidProfile)
		}
		seen[key] = struct{}{}

		canonicalSlug, title, posterURL, releaseYear, err := s.resolveFavoriteMetadata(ctx, mediaType, mediaSlug)
		if err != nil {
			return nil, err
		}
		canonicalKey := mediaType + ":" + strings.ToLower(canonicalSlug)
		if canonicalKey != key {
			if _, dup := seen[canonicalKey]; dup {
				return nil, fmt.Errorf("%w: duplicate favorite item", ErrInvalidProfile)
			}
			seen[canonicalKey] = struct{}{}
		}
		resolved = append(resolved, domain.FavoriteItem{
			Position:    i + 1,
			MediaType:   mediaType,
			MediaSlug:   canonicalSlug,
			Title:       title,
			PosterURL:   posterURL,
			ReleaseYear: releaseYear,
		})
	}

	if err := s.users.ReplaceFavorites(ctx, userID, resolved); err != nil {
		return nil, err
	}
	return resolved, nil
}

func (s *ProfileService) resolveFavoriteMetadata(ctx context.Context, mediaType, mediaSlug string) (canonicalSlug, title, posterURL string, releaseYear int, err error) {
	switch mediaType {
	case "film":
		if s.films == nil {
			return "", "", "", 0, domain.ErrMediaNotFound
		}
		f, err := s.films.BySlug(ctx, mediaSlug)
		if errors.Is(err, domain.ErrFilmNotFound) {
			return "", "", "", 0, domain.ErrMediaNotFound
		}
		if err != nil {
			return "", "", "", 0, err
		}
		canonicalSlug = f.Slug
		if canonicalSlug == "" {
			canonicalSlug = mediaSlug
		}
		return canonicalSlug, f.Title, f.PosterURL, f.ReleaseYear, nil
	case "series":
		if s.series == nil {
			return "", "", "", 0, domain.ErrMediaNotFound
		}
		ser, err := s.series.BySlug(ctx, mediaSlug)
		if errors.Is(err, domain.ErrSeriesNotFound) {
			return "", "", "", 0, domain.ErrMediaNotFound
		}
		if err != nil {
			return "", "", "", 0, err
		}
		canonicalSlug = ser.Slug
		if canonicalSlug == "" {
			canonicalSlug = mediaSlug
		}
		return canonicalSlug, ser.Title, ser.PosterPath, ser.FirstAirYear, nil
	default:
		return "", "", "", 0, domain.ErrInvalidMediaType
	}
}

// Diary returns a user's chronological watch diary, optionally filtered by year (0 = all years).
func (s *ProfileService) Diary(ctx context.Context, username string, year int) (domain.DiaryResponse, error) {
	if err := validateProfileYear(year); err != nil {
		return domain.DiaryResponse{}, err
	}
	u, err := s.users.ByUsername(ctx, domain.NormalizeUsername(username))
	if err != nil {
		return domain.DiaryResponse{}, err
	}
	resp, err := s.users.Diary(ctx, u.ID, year)
	if err != nil {
		return domain.DiaryResponse{}, err
	}
	if resp.AvailableYears == nil {
		resp.AvailableYears = []int{}
	}
	if resp.Entries == nil {
		resp.Entries = []domain.DiaryEntry{}
	}
	return resp, nil
}

// DetailedStats returns a user's deep watch statistics, optionally filtered by year (0 = all years).
func (s *ProfileService) DetailedStats(ctx context.Context, username string, year int) (domain.DetailedProfileStats, error) {
	if err := validateProfileYear(year); err != nil {
		return domain.DetailedProfileStats{}, err
	}
	u, err := s.users.ByUsername(ctx, domain.NormalizeUsername(username))
	if err != nil {
		return domain.DetailedProfileStats{}, err
	}
	stats, err := s.users.DetailedStats(ctx, u.ID, year, time.Now().UTC().Year())
	if err != nil {
		return domain.DetailedProfileStats{}, err
	}
	if stats.AvailableYears == nil {
		stats.AvailableYears = []int{}
	}
	if stats.TopGenres == nil {
		stats.TopGenres = []domain.GenreStat{}
	}
	if stats.Decades == nil {
		stats.Decades = []domain.DecadeStat{}
	}
	if stats.MonthlyActivity == nil {
		stats.MonthlyActivity = []domain.MonthlyStat{}
	}
	return stats, nil
}

func validateProfileYear(year int) error {
	if year < 0 || (year > 0 && (year < 1900 || year > 2100)) {
		return fmt.Errorf("%w: year must be between 1900 and 2100", ErrInvalidProfile)
	}
	return nil
}

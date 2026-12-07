package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
)

// ErrInvalidProfile indicates a profile field failed validation (e.g., bio or display_name length).
var ErrInvalidProfile = errors.New("invalid profile")

// ProfileService manages authenticated user profiles and public profile views.
type ProfileService struct {
	users ProfileRepository
}

// NewProfileService constructs a ProfileService.
func NewProfileService(users ProfileRepository) *ProfileService {
	return &ProfileService{users: users}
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
	return domain.UserProfile{
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Bio:         u.Bio,
		CreatedAt:   u.CreatedAt,
		Stats:       stats,
	}, nil
}

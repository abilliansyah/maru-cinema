package domain_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/abilliansyah/film-api/internal/domain"
)

func TestNormalizeUsername(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"  Budi_99  ", "budi_99"},
		{"ADMIN", "admin"},
		{"already_lower", "already_lower"},
	}

	for _, tt := range tests {
		if got := domain.NormalizeUsername(tt.in); got != tt.want {
			t.Errorf("NormalizeUsername(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestValidateUsername(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"valid with underscore and digits", "budi_99", nil},
		{"valid min length 3", "abc", nil},
		{"valid max length 30", strings.Repeat("a", 30), nil},
		{"too short", "ab", domain.ErrInvalidUsername},
		{"too long 31 chars", strings.Repeat("a", 31), domain.ErrInvalidUsername},
		{"uppercase and hyphen rejected", "Bad-Name", domain.ErrInvalidUsername},
		{"spaces rejected", "has space", domain.ErrInvalidUsername},
		{"empty rejected", "", domain.ErrInvalidUsername},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := domain.ValidateUsername(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateUsername(%q) = %v, want %v", tt.input, err, tt.wantErr)
			}
		})
	}
}

func TestGenerateUsernameBase(t *testing.T) {
	tests := []struct {
		name        string
		displayName string
		email       string
		want        string
	}{
		{"from display name", "Abil Liansyah", "a@b.com", "abil_liansyah"},
		{"fallback to email local part", "", "Test.User+1@mail.com", "test_user_1"},
		{"fallback to user when both too short", "", "a@b.com", "user"},
		{"short display name falls back to email", "ab", "cinema_fan@mail.com", "cinema_fan"},
		{"collapses and trims underscores", "  ___Abil---Liansyah___  ", "x@y.com", "abil_liansyah"},
		{"truncates to max 24 chars", "abcdefghijklmnopqrstuvwxyz123456", "a@b.com", "abcdefghijklmnopqrstuvwx"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.GenerateUsernameBase(tt.displayName, tt.email)
			if got != tt.want {
				t.Errorf("GenerateUsernameBase(%q, %q) = %q, want %q", tt.displayName, tt.email, got, tt.want)
			}
			if len(got) > 24 {
				t.Errorf("GenerateUsernameBase(%q, %q) len = %d, want <= 24", tt.displayName, tt.email, len(got))
			}
		})
	}
}

func TestValidateMediaType(t *testing.T) {
	if err := domain.ValidateMediaType("film"); err != nil {
		t.Errorf("ValidateMediaType(film) = %v, want nil", err)
	}
	if err := domain.ValidateMediaType("series"); err != nil {
		t.Errorf("ValidateMediaType(series) = %v, want nil", err)
	}
	for _, invalid := range []string{"", "movie", "anime", "FILM"} {
		if err := domain.ValidateMediaType(invalid); !errors.Is(err, domain.ErrInvalidMediaType) {
			t.Errorf("ValidateMediaType(%q) = %v, want ErrInvalidMediaType", invalid, err)
		}
	}
}

func floatPtr(v float64) *float64 { return &v }
func uint8Ptr(v uint8) *uint8     { return &v }

func TestRatingHalfSteps(t *testing.T) {
	t.Run("nil rating returns nil", func(t *testing.T) {
		got, err := domain.RatingToHalfSteps(nil)
		if err != nil || got != nil {
			t.Fatalf("RatingToHalfSteps(nil) = (%v, %v), want (nil, nil)", got, err)
		}
		if back := domain.HalfStepsToRating(nil); back != nil {
			t.Fatalf("HalfStepsToRating(nil) = %v, want nil", back)
		}
	})

	validCases := []struct {
		rating float64
		steps  uint8
	}{
		{0.5, 1},
		{1.0, 2},
		{3.5, 7},
		{5.0, 10},
	}

	for _, tc := range validCases {
		got, err := domain.RatingToHalfSteps(floatPtr(tc.rating))
		if err != nil {
			t.Errorf("RatingToHalfSteps(%.1f) unexpected error: %v", tc.rating, err)
			continue
		}
		if got == nil || *got != tc.steps {
			t.Errorf("RatingToHalfSteps(%.1f) = %v, want %d", tc.rating, got, tc.steps)
			continue
		}
		back := domain.HalfStepsToRating(uint8Ptr(tc.steps))
		if back == nil || math.Abs(*back-tc.rating) > 1e-9 {
			t.Errorf("HalfStepsToRating(%d) = %v, want %.1f", tc.steps, back, tc.rating)
		}
	}

	invalidRatings := []float64{0.0, 3.3, 5.5, -1.0, 0.25, math.NaN(), math.Inf(1)}
	for _, r := range invalidRatings {
		got, err := domain.RatingToHalfSteps(floatPtr(r))
		if !errors.Is(err, domain.ErrInvalidRating) {
			t.Errorf("RatingToHalfSteps(%v) = (%v, %v), want ErrInvalidRating", r, got, err)
		}
	}
}

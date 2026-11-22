package domain_test

import (
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

func TestFilm_IsPlayable(t *testing.T) {
	tests := []struct {
		name     string
		film     domain.Film
		expected bool
	}{
		{
			name: "licensed and published film is playable",
			film: domain.Film{
				Licensed:    true,
				PublishedAt: time.Now(),
			},
			expected: true,
		},
		{
			name: "unlicensed film is not playable",
			film: domain.Film{
				Licensed:    false,
				PublishedAt: time.Now(),
			},
			expected: false,
		},
		{
			name: "unpublished film is not playable",
			film: domain.Film{
				Licensed:    true,
				PublishedAt: time.Time{},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.film.IsPlayable()
			if got != tt.expected {
				t.Errorf("IsPlayable() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestFilm_Validate(t *testing.T) {
	tests := []struct {
		name      string
		film      domain.Film
		wantError bool
	}{
		{
			name: "valid film passes",
			film: domain.Film{
				Slug:        "inception-2010",
				Title:       "Inception",
				ReleaseYear: 2010,
			},
			wantError: false,
		},
		{
			name: "empty slug fails",
			film: domain.Film{
				Slug:        "   ",
				Title:       "Inception",
				ReleaseYear: 2010,
			},
			wantError: true,
		},
		{
			name: "empty title fails",
			film: domain.Film{
				Slug:        "inception-2010",
				Title:       "",
				ReleaseYear: 2010,
			},
			wantError: true,
		},
		{
			name: "year before 1888 fails",
			film: domain.Film{
				Slug:        "old-movie",
				Title:       "Old Movie",
				ReleaseYear: 1800,
			},
			wantError: true,
		},
		{
			name: "far future year fails",
			film: domain.Film{
				Slug:        "future-movie",
				Title:       "Future Movie",
				ReleaseYear: time.Now().Year() + 10,
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.film.Validate()
			if (err != nil) != tt.wantError {
				t.Errorf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

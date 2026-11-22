package domain_test

import (
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

func TestSeries_IsPlayable(t *testing.T) {
	tests := []struct {
		name     string
		series   domain.Series
		expected bool
	}{
		{
			name: "licensed and published series is playable",
			series: domain.Series{
				Licensed:    true,
				PublishedAt: time.Now(),
			},
			expected: true,
		},
		{
			name: "unlicensed series is not playable",
			series: domain.Series{
				Licensed:    false,
				PublishedAt: time.Now(),
			},
			expected: false,
		},
		{
			name: "unpublished series is not playable",
			series: domain.Series{
				Licensed:    true,
				PublishedAt: time.Time{},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.series.IsPlayable()
			if got != tt.expected {
				t.Errorf("IsPlayable() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestSeries_Validate(t *testing.T) {
	tests := []struct {
		name      string
		series    domain.Series
		wantError bool
	}{
		{
			name: "valid series passes",
			series: domain.Series{
				Slug:  "breaking-bad",
				Title: "Breaking Bad",
			},
			wantError: false,
		},
		{
			name: "empty slug fails",
			series: domain.Series{
				Slug:  "  ",
				Title: "Breaking Bad",
			},
			wantError: true,
		},
		{
			name: "empty title fails",
			series: domain.Series{
				Slug:  "breaking-bad",
				Title: "",
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.series.Validate()
			if (err != nil) != tt.wantError {
				t.Errorf("Validate() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

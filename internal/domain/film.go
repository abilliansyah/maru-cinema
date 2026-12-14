// Package domain holds the critical business rules and data of the film streaming system.
// It depends on no other layer: no HTTP, no SQL, no framework types.
package domain

import (
	"errors"
	"strings"
	"time"
)

// ErrFilmNotFound is returned when no film matches the requested identifier.
var ErrFilmNotFound = errors.New("film not found")

// ErrUpstreamSessionExpired is returned when the upstream streaming provider
// rejects playback due to expired/missing session cookies or verification gates.
var ErrUpstreamSessionExpired = errors.New("upstream session expired or verification required")

// Film is a catalog entry. Its critical data and rules would exist even on paper.
type Film struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"` // URL-stable identifier, unique and immutable once published.
	Title       string    `json:"title"`
	Synopsis    string    `json:"synopsis"`
	PosterURL   string    `json:"poster_url"`
	TrailerURL  string    `json:"trailer_url"`
	StreamURL   string    `json:"stream_url,omitempty"` // External direct video URL (.mp4, .m3u8) or embed/iframe URL.
	ReleaseYear int       `json:"release_year"`
	RuntimeMin  int       `json:"runtime_min"`
	VoteAverage float64   `json:"vote_average"`
	Genres      []Genre   `json:"genres"`
	Licensed    bool      `json:"licensed"` // Only licensed / public-domain / self-produced films may be published.
	PublishedAt time.Time `json:"published_at"`
}

// Subtitle represents a timed text track (e.g. WebVTT) for video playback.
type Subtitle struct {
	Label   string `json:"label"`
	Lang    string `json:"lang"`
	Src     string `json:"src"`
	Default bool   `json:"default,omitempty"`
}

// PlaybackInfo holds the streaming URL and all available subtitle tracks.
type PlaybackInfo struct {
	URL       string     `json:"url"`
	Subtitles []Subtitle `json:"subtitles"`
}

// IsPlayable reports whether the film may be streamed to a viewer.
// A film is playable only when published and properly licensed.
func (f Film) IsPlayable() bool {
	return f.Licensed && !f.PublishedAt.IsZero()
}

// Validate checks the film's invariants.
func (f Film) Validate() error {
	if strings.TrimSpace(f.Slug) == "" {
		return errors.New("film slug is required")
	}
	if strings.TrimSpace(f.Title) == "" {
		return errors.New("film title is required")
	}
	if f.ReleaseYear < 1888 || f.ReleaseYear > time.Now().Year()+2 {
		return errors.New("film release year is out of range")
	}
	return nil
}

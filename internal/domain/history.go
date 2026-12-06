package domain

import "time"

// WatchHistoryItem represents a user's playback progress for a film or series.
type WatchHistoryItem struct {
	UserID          int64     `json:"user_id"`
	MediaType       string    `json:"media_type"`
	MediaSlug       string    `json:"media_slug"`
	Title           string    `json:"title"`
	PosterURL       string    `json:"poster_url"`
	ProgressSeconds int       `json:"progress_seconds"`
	DurationSeconds int       `json:"duration_seconds"`
	UpdatedAt       time.Time `json:"updated_at"`
}

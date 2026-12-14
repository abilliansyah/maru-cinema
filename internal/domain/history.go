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
	SeasonNumber    int       `json:"season_number"`
	EpisodeNumber   int       `json:"episode_number"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// EpisodeProgress represents a user's playback progress for a single series episode.
type EpisodeProgress struct {
	SeriesSlug      string    `json:"series_slug"`
	SeasonNumber    int       `json:"season_number"`
	EpisodeNumber   int       `json:"episode_number"`
	ProgressSeconds int       `json:"progress_seconds"`
	DurationSeconds int       `json:"duration_seconds"`
	Completed       bool      `json:"completed"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SeriesWatchProgress aggregates the most recently watched episode and per-episode progress for a series.
type SeriesWatchProgress struct {
	LastWatched *WatchHistoryItem `json:"last_watched"`
	Episodes    []EpisodeProgress `json:"episodes"`
}

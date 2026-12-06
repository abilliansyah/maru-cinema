// Package domain holds the critical business rules and data of the film streaming system.
// It depends on no other layer: no HTTP, no SQL, no framework types.
package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	// ErrSeriesNotFound is returned when no series matches the requested identifier.
	ErrSeriesNotFound = errors.New("series not found")
	// ErrSeasonNotFound is returned when no season matches the requested number.
	ErrSeasonNotFound = errors.New("season not found")
	// ErrEpisodeNotFound is returned when no episode matches the requested criteria.
	ErrEpisodeNotFound = errors.New("episode not found")
)

// Series represents a television show or serialized production in the catalog.
type Series struct {
	ID               int64     `json:"id"`
	IDLIXID          string    `json:"idlix_id,omitempty"`
	Slug             string    `json:"slug"` // URL-stable unique identifier.
	Title            string    `json:"title"`
	OriginalTitle    string    `json:"original_title,omitempty"`
	Overview         string    `json:"overview"`
	PosterPath       string    `json:"poster_path"`
	BackdropPath     string    `json:"backdrop_path"`
	FirstAirDate     string    `json:"first_air_date"`
	FirstAirYear     int       `json:"first_air_year"`
	NumberOfSeasons  int       `json:"number_of_seasons"`
	NumberOfEpisodes int       `json:"number_of_episodes"`
	VoteAverage      float64   `json:"vote_average"`
	TrailerURL       string    `json:"trailer_url"`
	StreamURL        string    `json:"stream_url"`
	Genres           []Genre   `json:"genres"`
	Seasons          []Season  `json:"seasons,omitempty"`
	Licensed         bool      `json:"licensed"` // Only licensed or approved series are streamable.
	PublishedAt      time.Time `json:"published_at"`
}

// Season represents a numbered season of a television series.
type Season struct {
	ID            int64     `json:"id"`
	SeriesID      int64     `json:"series_id"`
	IDLIXSeasonID string    `json:"idlix_season_id,omitempty"`
	SeasonNumber  int       `json:"season_number"`
	Name          string    `json:"name"`
	Overview      string    `json:"overview"`
	PosterPath    string    `json:"poster_path"`
	AirDate       string    `json:"air_date"`
	EpisodeCount  int       `json:"episode_count"`
	Episodes      []Episode `json:"episodes,omitempty"`
}

// Episode represents an individual playable installment in a season.
type Episode struct {
	ID             int64  `json:"id"`
	SeriesID       int64  `json:"series_id"`
	SeasonID       int64  `json:"season_id"`
	IDLIXEpisodeID string `json:"idlix_episode_id,omitempty"`
	EpisodeNumber  int    `json:"episode_number"`
	Name           string `json:"name"`
	Overview       string `json:"overview"`
	StillPath      string `json:"still_path"`
	AirDate        string `json:"air_date"`
	RuntimeMin     int    `json:"runtime_min"`
	StreamURL      string `json:"stream_url"`
}

// IsPlayable reports whether the series may be streamed to a viewer.
func (s Series) IsPlayable() bool {
	return s.Licensed && !s.PublishedAt.IsZero()
}

// Validate checks the series domain invariants.
func (s Series) Validate() error {
	if strings.TrimSpace(s.Slug) == "" {
		return errors.New("series slug is required")
	}
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("series title is required")
	}
	return nil
}


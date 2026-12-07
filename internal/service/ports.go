// Package service holds the application use cases.
// It orchestrates the domain and declares the ports (interfaces) it needs
// from the outside world. Infrastructure implements those ports.
package service

import (
	"context"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

// FilmRepository reads and writes films. Declared here because this package consumes it.
type FilmRepository interface {
	BySlug(ctx context.Context, slug string) (domain.Film, error)
	ByID(ctx context.Context, id int64) (domain.Film, error)
	List(ctx context.Context, filter FilmFilter) ([]domain.Film, error)
	Count(ctx context.Context, filter FilmFilter) (int, error)
	Search(ctx context.Context, query string, limit int) ([]domain.Film, error)
}

// FilmFilter narrows a catalog listing. It is a plain value shaped for the application layer.
type FilmFilter struct {
	GenreSlug string
	YearFrom  int
	YearTo    int
	Sort      string
	Limit     int
	Offset    int
}

// SeriesRepository reads and writes TV series, seasons, and episodes.
type SeriesRepository interface {
	BySlug(ctx context.Context, slug string) (domain.Series, error)
	ByID(ctx context.Context, id int64) (domain.Series, error)
	List(ctx context.Context, filter SeriesFilter) ([]domain.Series, error)
	Count(ctx context.Context, filter SeriesFilter) (int, error)
	GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error)
	GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error)
	GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error)
	GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error)
	SaveSeason(ctx context.Context, seriesID int64, s domain.Season) (int64, error)
	SaveEpisode(ctx context.Context, seriesID, seasonID int64, e domain.Episode) error
	SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error
	UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error
}

// SeriesFilter narrows a series catalog listing.
type SeriesFilter struct {
	GenreSlug string
	YearFrom  int
	YearTo    int
	Query     string
	Limit     int
	Offset    int
}

// SeriesDataFetcher fetches external series season and episode metadata from an upstream provider.
type SeriesDataFetcher interface {
	FetchSeasons(ctx context.Context, seriesSlug string) (overview string, trailerURL string, seasons []domain.Season, err error)
	FetchEpisodes(ctx context.Context, seriesSlug string, seasonNum int, seriesID, seasonID int64) ([]domain.Episode, error)
}

// UserRepository persists accounts.
type UserRepository interface {
	ByEmail(ctx context.Context, email string) (domain.User, error)
	ByID(ctx context.Context, id int64) (domain.User, error)
	Create(ctx context.Context, u domain.User) (domain.User, error)
}

// ProfileRepository reads and updates user profiles and aggregates public profile stats.
type ProfileRepository interface {
	ByID(ctx context.Context, id int64) (domain.User, error)
	ByUsername(ctx context.Context, username string) (domain.User, error)
	UpdateProfile(ctx context.Context, userID int64, displayName, username, bio string) (domain.User, error)
	ProfileStats(ctx context.Context, userID int64) (domain.ProfileStats, error)
}

// WatchlistRepository persists per-user watchlists.
type WatchlistRepository interface {
	Add(ctx context.Context, userID, filmID int64, at time.Time) error
	Remove(ctx context.Context, userID, filmID int64) error
	List(ctx context.Context, userID int64) ([]domain.Film, error)
	AddSeries(ctx context.Context, userID, seriesID int64, at time.Time) error
	RemoveSeries(ctx context.Context, userID, seriesID int64) error
	ListSeries(ctx context.Context, userID int64) ([]domain.Series, error)
}

// HistoryRepository persists per-user playback watch history.
type HistoryRepository interface {
	Upsert(ctx context.Context, item domain.WatchHistoryItem) error
	List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error)
}

// PasswordHasher hides the hashing algorithm from the use cases.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(plain, hash string) bool
}

// TokenIssuer creates an auth token for a user. It is a port: the JWT detail lives outside.
type TokenIssuer interface {
	Issue(userID int64) (string, error)
}

// PlaybackSigner produces a time-limited, signed playback URL for a film.
// The CDN/provider detail lives outside the application layer.
type PlaybackSigner interface {
	Sign(ctx context.Context, film domain.Film, ttl time.Duration) (domain.PlaybackInfo, error)
}

// Clock lets use cases read time without calling time.Now directly, keeping them testable.
type Clock interface {
	Now() time.Time
}

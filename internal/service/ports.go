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
	ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error)
	Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error)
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
	Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error)
}

// SeriesFilter narrows a series catalog listing.
type SeriesFilter struct {
	GenreSlug string
	YearFrom  int
	YearTo    int
	Query     string
	Sort      string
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
	ListFavorites(ctx context.Context, userID int64) ([]domain.FavoriteItem, error)
	ReplaceFavorites(ctx context.Context, userID int64, items []domain.FavoriteItem) error
	Diary(ctx context.Context, userID int64, year int) (domain.DiaryResponse, error)
	DetailedStats(ctx context.Context, userID int64, year int, currentYear int) (domain.DetailedProfileStats, error)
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

// HistoryRepository persists per-user playback watch history and per-episode series progress.
type HistoryRepository interface {
	Upsert(ctx context.Context, item domain.WatchHistoryItem) error
	List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error)
	Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error
	GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error)
	UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error
	ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error)
}

// PasswordHasher hides the hashing algorithm from the use cases.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Verify(plain, hash string) bool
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

// SessionRepository persists authenticated user sessions.
type SessionRepository interface {
	Create(ctx context.Context, s domain.Session) (domain.Session, error)
	ByTokenHash(ctx context.Context, hash []byte) (domain.Session, error) // ErrSessionNotFound
	Touch(ctx context.Context, id int64, lastSeen, expires time.Time) error
	ListByUser(ctx context.Context, userID int64, now time.Time) ([]domain.Session, error) // expires_at > now, ORDER BY last_seen_at DESC
	Delete(ctx context.Context, userID, id int64) error                                    // WHERE id=? AND user_id=?; 0 rows → ErrSessionNotFound
	DeleteAllForUser(ctx context.Context, userID, exceptID int64) error                    // exceptID 0 = delete all
	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
}

// EmailTokenRepository persists single-use hashed tokens for email verification, password reset, and email change.
type EmailTokenRepository interface {
	Create(ctx context.Context, t domain.EmailToken) error // in one tx: UPDATE used_at=t.CreatedAt for unused rows of same user+purpose, then INSERT
	Consume(ctx context.Context, hash []byte, purpose domain.EmailTokenPurpose, now time.Time) (domain.EmailToken, error) // atomic UPDATE ... WHERE used_at IS NULL AND expires_at > now; 0 rows → ErrTokenInvalid; then SELECT
	LatestCreatedAt(ctx context.Context, userID int64, purpose domain.EmailTokenPurpose) (time.Time, bool, error)
	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
}

// AccountRepository persists account security and lifecycle mutations.
type AccountRepository interface {
	ByID(ctx context.Context, id int64) (domain.User, error)
	ByEmail(ctx context.Context, email string) (domain.User, error)
	MarkEmailVerified(ctx context.Context, userID int64, at time.Time) error
	UpdatePassword(ctx context.Context, userID int64, hash string, at time.Time) error
	UpdateEmail(ctx context.Context, userID int64, email string, verifiedAt time.Time) error // duplicate → domain.ErrEmailTaken
	Delete(ctx context.Context, userID int64) error
}

// AccountMailer sends transactional account and security emails.
type AccountMailer interface {
	SendVerifyEmail(ctx context.Context, to, name, link string) error
	SendPasswordReset(ctx context.Context, to, name, link string) error
	SendEmailChangeConfirm(ctx context.Context, to, name, link string) error
	SendEmailChangedNotice(ctx context.Context, oldEmail, name, newEmail string) error
	SendPasswordChangedNotice(ctx context.Context, to, name string) error
}

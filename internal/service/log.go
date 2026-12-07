package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

// LogRepository persists user media logs, review likes, and community aggregations.
type LogRepository interface {
	Upsert(ctx context.Context, log domain.MediaLog) (domain.MediaLog, error)
	Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error
	GetByUserAndMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.MediaLog, error)
	GetMediaStats(ctx context.Context, mediaType, mediaSlug string) (domain.MediaCommunityStats, error)
	ListMediaReviews(ctx context.Context, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error)
	ListUserLogs(ctx context.Context, userID int64, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error)
	SetReviewLike(ctx context.Context, userID, logID int64, liked bool) (int, error)
	MostLiked(ctx context.Context, limit int) ([]domain.MostLikedItem, error)
	RecentReviews(ctx context.Context, viewerID int64, limit int) ([]domain.ReviewItem, error)
}

// UserLookup resolves a public user by username. Satisfied by repository.UserStore and ProfileRepository.
type UserLookup interface {
	ByUsername(ctx context.Context, username string) (domain.User, error)
}

// LogUpsertInput carries the user-supplied fields for creating or updating a media log.
type LogUpsertInput struct {
	Watched         bool
	Liked           bool
	Rating          *float64
	ReviewText      string
	ContainsSpoiler bool
	WatchedAt       *time.Time
}

// LogService manages media logs, half-star ratings, reviews, review likes, and community aggregations.
type LogService struct {
	logs   LogRepository
	films  FilmRepository
	series SeriesRepository
	users  UserLookup
}

// NewLogService constructs a LogService.
func NewLogService(logs LogRepository, films FilmRepository, series SeriesRepository, users UserLookup) *LogService {
	return &LogService{
		logs:   logs,
		films:  films,
		series: series,
		users:  users,
	}
}

// UpsertLog validates and upserts a user's media log, or auto-deletes empty ghost rows.
// Returns (savedLog, deleted, err).
func (s *LogService) UpsertLog(ctx context.Context, userID int64, mediaType, mediaSlug string, input LogUpsertInput) (*domain.MediaLog, bool, error) {
	if err := domain.ValidateMediaType(mediaType); err != nil {
		return nil, false, err
	}
	mediaSlug = strings.TrimSpace(mediaSlug)
	if mediaSlug == "" {
		return nil, false, domain.ErrMediaNotFound
	}

	steps, err := domain.RatingToHalfSteps(input.Rating)
	if err != nil {
		return nil, false, err
	}
	normalizedRating := domain.HalfStepsToRating(steps)
	reviewText := strings.TrimSpace(input.ReviewText)

	// Rule 1: cannot unwatch while rating or review exists.
	if !input.Watched && (normalizedRating != nil || reviewText != "") {
		return nil, false, domain.ErrCannotUnwatchRated
	}

	// Rule 2: auto-delete ghost row when all fields are empty/false.
	if !input.Watched && !input.Liked && normalizedRating == nil && reviewText == "" {
		if err := s.logs.Delete(ctx, userID, mediaType, mediaSlug); err != nil {
			return nil, false, err
		}
		return nil, true, nil
	}

	// Rule 3: liked=true with watched=false (no rating/review) is allowed.
	title, posterURL, releaseYear, err := s.resolveMediaSnapshot(ctx, mediaType, mediaSlug)
	if err != nil {
		return nil, false, err
	}

	saved, err := s.logs.Upsert(ctx, domain.MediaLog{
		UserID:          userID,
		MediaType:       mediaType,
		MediaSlug:       mediaSlug,
		Title:           title,
		PosterURL:       posterURL,
		ReleaseYear:     releaseYear,
		Watched:         input.Watched,
		Liked:           input.Liked,
		Rating:          normalizedRating,
		ReviewText:      reviewText,
		ContainsSpoiler: input.ContainsSpoiler,
		WatchedAt:       input.WatchedAt,
	})
	if err != nil {
		return nil, false, err
	}
	return &saved, false, nil
}

func (s *LogService) resolveMediaSnapshot(ctx context.Context, mediaType, mediaSlug string) (title, posterURL string, releaseYear int, err error) {
	switch mediaType {
	case "film":
		film, err := s.films.BySlug(ctx, mediaSlug)
		if errors.Is(err, domain.ErrFilmNotFound) {
			return "", "", 0, domain.ErrMediaNotFound
		}
		if err != nil {
			return "", "", 0, err
		}
		return film.Title, film.PosterURL, film.ReleaseYear, nil
	case "series":
		ser, err := s.series.BySlug(ctx, mediaSlug)
		if errors.Is(err, domain.ErrSeriesNotFound) {
			return "", "", 0, domain.ErrMediaNotFound
		}
		if err != nil {
			return "", "", 0, err
		}
		return ser.Title, ser.PosterPath, ser.FirstAirYear, nil
	default:
		return "", "", 0, domain.ErrInvalidMediaType
	}
}

// DeleteLog removes a user's log for a media item.
func (s *LogService) DeleteLog(ctx context.Context, userID int64, mediaType, mediaSlug string) error {
	if err := domain.ValidateMediaType(mediaType); err != nil {
		return err
	}
	return s.logs.Delete(ctx, userID, mediaType, strings.TrimSpace(mediaSlug))
}

// GetMediaCommunity returns aggregated stats for a media item and the viewer's own log when authenticated.
func (s *LogService) GetMediaCommunity(ctx context.Context, mediaType, mediaSlug string, viewerID int64) (domain.MediaCommunityStats, *domain.MediaLog, error) {
	if err := domain.ValidateMediaType(mediaType); err != nil {
		return domain.MediaCommunityStats{}, nil, err
	}
	mediaSlug = strings.TrimSpace(mediaSlug)
	stats, err := s.logs.GetMediaStats(ctx, mediaType, mediaSlug)
	if err != nil {
		return domain.MediaCommunityStats{}, nil, err
	}
	var myLog *domain.MediaLog
	if viewerID > 0 {
		myLog, err = s.logs.GetByUserAndMedia(ctx, viewerID, mediaType, mediaSlug)
		if err != nil {
			return domain.MediaCommunityStats{}, nil, err
		}
	}
	stats.MyLog = myLog
	return stats, myLog, nil
}

// ListMediaReviews returns public reviews for a media item.
func (s *LogService) ListMediaReviews(ctx context.Context, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	if err := domain.ValidateMediaType(mediaType); err != nil {
		return nil, err
	}
	if sort != "popular" {
		sort = "recent"
	}
	limit = clampLogLimit(limit, 10, 50)
	if offset < 0 {
		offset = 0
	}
	items, err := s.logs.ListMediaReviews(ctx, mediaType, strings.TrimSpace(mediaSlug), sort, viewerID, limit, offset)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.ReviewItem{}, nil
	}
	return items, nil
}

// ListUserLogsByUsername returns paginated public logs for a user looked up by username.
func (s *LogService) ListUserLogsByUsername(ctx context.Context, username, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	u, err := s.users.ByUsername(ctx, domain.NormalizeUsername(username))
	if err != nil {
		return nil, err
	}
	switch filter {
	case "all", "rated", "liked", "reviews":
	default:
		filter = "all"
	}
	switch mediaType {
	case "", "all", "film", "series":
	default:
		return nil, domain.ErrInvalidMediaType
	}
	if sort != "rating_desc" {
		sort = "recent"
	}
	limit = clampLogLimit(limit, 24, 100)
	if offset < 0 {
		offset = 0
	}
	items, err := s.logs.ListUserLogs(ctx, u.ID, filter, mediaType, sort, viewerID, limit, offset)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.ReviewItem{}, nil
	}
	return items, nil
}

// ToggleReviewLike likes or unlikes a review and returns the updated like count.
func (s *LogService) ToggleReviewLike(ctx context.Context, userID, logID int64, liked bool) (int, error) {
	if logID <= 0 {
		return 0, domain.ErrMediaNotFound
	}
	return s.logs.SetReviewLike(ctx, userID, logID, liked)
}

// MostLiked returns the most-liked community titles with catalog fallback.
func (s *LogService) MostLiked(ctx context.Context, limit int) ([]domain.MostLikedItem, error) {
	limit = clampLogLimit(limit, 16, 50)
	items, err := s.logs.MostLiked(ctx, limit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.MostLikedItem{}, nil
	}
	return items, nil
}

// RecentReviews returns the latest public community reviews.
func (s *LogService) RecentReviews(ctx context.Context, viewerID int64, limit int) ([]domain.ReviewItem, error) {
	limit = clampLogLimit(limit, 6, 50)
	items, err := s.logs.RecentReviews(ctx, viewerID, limit)
	if err != nil {
		return nil, err
	}
	if items == nil {
		return []domain.ReviewItem{}, nil
	}
	return items, nil
}

func clampLogLimit(limit, fallback, maxVal int) int {
	if limit <= 0 {
		return fallback
	}
	if limit > maxVal {
		return maxVal
	}
	return limit
}

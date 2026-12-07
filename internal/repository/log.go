package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// LogStore is a MySQL-backed service.LogRepository.
type LogStore struct {
	db *sql.DB
}

// NewLogStore constructs a LogStore.
func NewLogStore(db *sql.DB) *LogStore {
	return &LogStore{db: db}
}

var _ service.LogRepository = (*LogStore)(nil)

// Upsert inserts or updates a user's media log and returns the persisted record.
func (s *LogStore) Upsert(ctx context.Context, log domain.MediaLog) (domain.MediaLog, error) {
	steps, err := domain.RatingToHalfSteps(log.Rating)
	if err != nil {
		return domain.MediaLog{}, err
	}
	var ratingArg sql.NullInt64
	if steps != nil {
		ratingArg = sql.NullInt64{Int64: int64(*steps), Valid: true}
	}
	var reviewArg sql.NullString
	if log.ReviewText != "" {
		reviewArg = sql.NullString{String: log.ReviewText, Valid: true}
	}
	var watchedAtArg sql.NullTime
	if log.WatchedAt != nil {
		watchedAtArg = sql.NullTime{Time: *log.WatchedAt, Valid: true}
	}

	const query = `
		INSERT INTO user_media_logs
			(user_id, media_type, media_slug, title, poster_url, release_year, watched, liked, rating, review_text, contains_spoiler, watched_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			poster_url = VALUES(poster_url),
			release_year = VALUES(release_year),
			watched = VALUES(watched),
			liked = VALUES(liked),
			rating = VALUES(rating),
			review_text = VALUES(review_text),
			contains_spoiler = VALUES(contains_spoiler),
			watched_at = VALUES(watched_at),
			updated_at = CURRENT_TIMESTAMP`

	_, err = s.db.ExecContext(ctx, query,
		log.UserID, log.MediaType, log.MediaSlug,
		log.Title, log.PosterURL, log.ReleaseYear,
		log.Watched, log.Liked, ratingArg, reviewArg,
		log.ContainsSpoiler, watchedAtArg,
	)
	if err != nil {
		return domain.MediaLog{}, fmt.Errorf("upserting media log: %w", err)
	}

	saved, err := s.GetByUserAndMedia(ctx, log.UserID, log.MediaType, log.MediaSlug)
	if err != nil {
		return domain.MediaLog{}, err
	}
	if saved == nil {
		return domain.MediaLog{}, domain.ErrMediaNotFound
	}
	return *saved, nil
}

// Delete removes a user's log for a media item.
func (s *LogStore) Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error {
	const query = `DELETE FROM user_media_logs WHERE user_id = ? AND media_type = ? AND media_slug = ?`
	if _, err := s.db.ExecContext(ctx, query, userID, mediaType, mediaSlug); err != nil {
		return fmt.Errorf("deleting media log: %w", err)
	}
	return nil
}

// GetByUserAndMedia returns the user's log for a media item, or (nil, nil) if none exists.
func (s *LogStore) GetByUserAndMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.MediaLog, error) {
	const query = `
		SELECT id, user_id, media_type, media_slug, title, COALESCE(poster_url, ''), release_year,
		       watched, liked, rating, COALESCE(review_text, ''), contains_spoiler, watched_at, created_at, updated_at
		FROM user_media_logs
		WHERE user_id = ? AND media_type = ? AND media_slug = ?`

	var m domain.MediaLog
	var ratingNull sql.NullInt64
	var watchedAtNull sql.NullTime

	err := s.db.QueryRowContext(ctx, query, userID, mediaType, mediaSlug).Scan(
		&m.ID, &m.UserID, &m.MediaType, &m.MediaSlug, &m.Title, &m.PosterURL, &m.ReleaseYear,
		&m.Watched, &m.Liked, &ratingNull, &m.ReviewText, &m.ContainsSpoiler, &watchedAtNull,
		&m.CreatedAt, &m.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("loading media log: %w", err)
	}
	if ratingNull.Valid {
		step := uint8(ratingNull.Int64)
		m.Rating = domain.HalfStepsToRating(&step)
	}
	if watchedAtNull.Valid {
		t := watchedAtNull.Time
		m.WatchedAt = &t
	}
	return &m, nil
}

// GetMediaStats aggregates watched/liked/rating counts, average rating, and 10-bucket rating histogram for a title.
func (s *LogStore) GetMediaStats(ctx context.Context, mediaType, mediaSlug string) (domain.MediaCommunityStats, error) {
	const statsQuery = `
		SELECT
			COALESCE(SUM(watched = 1), 0) AS watched_count,
			COALESCE(SUM(liked = 1), 0) AS liked_count,
			COUNT(rating) AS rating_count,
			COALESCE(AVG(rating) / 2.0, 0) AS average_rating
		FROM user_media_logs
		WHERE media_type = ? AND media_slug = ?`

	stats := domain.MediaCommunityStats{
		MediaType: mediaType,
		MediaSlug: mediaSlug,
	}
	if err := s.db.QueryRowContext(ctx, statsQuery, mediaType, mediaSlug).Scan(
		&stats.WatchedCount,
		&stats.LikedCount,
		&stats.RatingCount,
		&stats.AverageRating,
	); err != nil {
		return domain.MediaCommunityStats{}, fmt.Errorf("loading media community stats: %w", err)
	}

	const histQuery = `
		SELECT rating, COUNT(*)
		FROM user_media_logs
		WHERE media_type = ? AND media_slug = ? AND rating IS NOT NULL
		GROUP BY rating`

	rows, err := s.db.QueryContext(ctx, histQuery, mediaType, mediaSlug)
	if err != nil {
		return domain.MediaCommunityStats{}, fmt.Errorf("loading media rating histogram: %w", err)
	}
	defer rows.Close()

	countsByStep := make(map[uint8]int, 10)
	for rows.Next() {
		var step uint8
		var cnt int
		if err := rows.Scan(&step, &cnt); err != nil {
			return domain.MediaCommunityStats{}, fmt.Errorf("scanning media rating histogram: %w", err)
		}
		countsByStep[step] = cnt
	}
	if err := rows.Err(); err != nil {
		return domain.MediaCommunityStats{}, fmt.Errorf("iterating media rating histogram: %w", err)
	}

	histogram := make([]domain.RatingBucket, 10)
	for i := 0; i < 10; i++ {
		step := uint8(i + 1)
		rPtr := domain.HalfStepsToRating(&step)
		histogram[i] = domain.RatingBucket{
			Rating: *rPtr,
			Count:  countsByStep[step],
		}
	}
	stats.RatingHistogram = histogram
	return stats, nil
}

const reviewSelectCols = `
	SELECT l.id, l.media_type, l.media_slug, l.title, COALESCE(l.poster_url, ''), l.release_year,
	       l.watched, l.liked, l.rating, COALESCE(l.review_text, ''), l.contains_spoiler, l.watched_at,
	       l.created_at, l.updated_at, u.username, u.display_name,
	       (SELECT COUNT(*) FROM review_likes rl WHERE rl.log_id = l.id) AS like_count,
	       EXISTS(SELECT 1 FROM review_likes rl2 WHERE rl2.log_id = l.id AND rl2.user_id = ?) AS liked_by_me
	FROM user_media_logs l
	JOIN users u ON u.id = l.user_id`

// ListMediaReviews returns public reviews for a media item ordered by popularity or recency.
func (s *LogStore) ListMediaReviews(ctx context.Context, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	orderBy := "ORDER BY l.created_at DESC"
	if sort == "popular" {
		orderBy = "ORDER BY like_count DESC, l.created_at DESC"
	}

	query := reviewSelectCols + `
		WHERE l.media_type = ? AND l.media_slug = ? AND l.review_text IS NOT NULL AND TRIM(l.review_text) <> ''
		` + orderBy + ` LIMIT ? OFFSET ?`

	rows, err := s.db.QueryContext(ctx, query, viewerID, mediaType, mediaSlug, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing media reviews: %w", err)
	}
	defer rows.Close()
	return collectReviewItems(rows)
}

// ListUserLogs returns filtered, sorted logs for a user.
func (s *LogStore) ListUserLogs(ctx context.Context, userID int64, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	wheres := []string{"l.user_id = ?"}
	args := []any{viewerID, userID}

	switch filter {
	case "rated":
		wheres = append(wheres, "l.rating IS NOT NULL")
	case "liked":
		wheres = append(wheres, "l.liked = 1")
	case "reviews":
		wheres = append(wheres, "l.review_text IS NOT NULL AND TRIM(l.review_text) <> ''")
	default:
		wheres = append(wheres, "l.watched = 1")
	}

	if mediaType == "film" || mediaType == "series" {
		wheres = append(wheres, "l.media_type = ?")
		args = append(args, mediaType)
	}

	orderBy := "ORDER BY l.updated_at DESC"
	if sort == "rating_desc" {
		orderBy = "ORDER BY l.rating DESC, l.updated_at DESC"
	}

	args = append(args, limit, offset)
	query := reviewSelectCols + " WHERE " + strings.Join(wheres, " AND ") + " " + orderBy + " LIMIT ? OFFSET ?"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing user logs: %w", err)
	}
	defer rows.Close()
	return collectReviewItems(rows)
}

// SetReviewLike likes or unlikes a review log and returns the updated like count.
func (s *LogStore) SetReviewLike(ctx context.Context, userID, logID int64, liked bool) (int, error) {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM user_media_logs WHERE id = ?`, logID).Scan(&exists); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrMediaNotFound
		}
		return 0, fmt.Errorf("checking log existence: %w", err)
	}

	if liked {
		if _, err := s.db.ExecContext(ctx, `INSERT IGNORE INTO review_likes (user_id, log_id) VALUES (?, ?)`, userID, logID); err != nil {
			return 0, fmt.Errorf("liking review: %w", err)
		}
	} else {
		if _, err := s.db.ExecContext(ctx, `DELETE FROM review_likes WHERE user_id = ? AND log_id = ?`, userID, logID); err != nil {
			return 0, fmt.Errorf("unliking review: %w", err)
		}
	}

	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM review_likes WHERE log_id = ?`, logID).Scan(&count); err != nil {
		return 0, fmt.Errorf("counting review likes: %w", err)
	}
	return count, nil
}

// MostLiked ranks media from community logs and backfills with top-rated licensed films on cold start.
func (s *LogStore) MostLiked(ctx context.Context, limit int) ([]domain.MostLikedItem, error) {
	const communityQuery = `
		SELECT
			media_type,
			media_slug,
			MAX(title) AS title,
			MAX(COALESCE(poster_url, '')) AS poster_url,
			MAX(release_year) AS release_year,
			COALESCE(SUM(liked = 1), 0) AS liked_count,
			COALESCE(SUM(watched = 1), 0) AS watched_count,
			COALESCE(AVG(rating) / 2.0, 0) AS average_rating
		FROM user_media_logs
		WHERE liked = 1 OR rating IS NOT NULL
		GROUP BY media_type, media_slug
		ORDER BY liked_count DESC, average_rating DESC, watched_count DESC
		LIMIT ?`

	rows, err := s.db.QueryContext(ctx, communityQuery, limit)
	if err != nil {
		return nil, fmt.Errorf("loading community most liked: %w", err)
	}
	defer rows.Close()

	items := make([]domain.MostLikedItem, 0, limit)
	var excludedFilmSlugs []string

	for rows.Next() {
		var item domain.MostLikedItem
		if err := rows.Scan(
			&item.MediaType, &item.MediaSlug, &item.Title, &item.PosterURL, &item.ReleaseYear,
			&item.LikedCount, &item.WatchedCount, &item.AverageRating,
		); err != nil {
			return nil, fmt.Errorf("scanning community most liked: %w", err)
		}
		item.Source = "community"
		items = append(items, item)
		if item.MediaType == "film" {
			excludedFilmSlugs = append(excludedFilmSlugs, item.MediaSlug)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating community most liked: %w", err)
	}

	if len(items) >= limit {
		return items, nil
	}

	remaining := limit - len(items)
	fallbackArgs := make([]any, 0, len(excludedFilmSlugs)+1)
	var fallbackQuery strings.Builder
	fallbackQuery.WriteString(`SELECT slug, title, COALESCE(poster_url, ''), release_year, COALESCE(vote_average, 7.5) FROM films WHERE licensed = 1`)
	if len(excludedFilmSlugs) > 0 {
		placeholders := strings.Repeat("?,", len(excludedFilmSlugs))
		placeholders = placeholders[:len(placeholders)-1]
		fallbackQuery.WriteString(" AND slug NOT IN (" + placeholders + ")")
		for _, slug := range excludedFilmSlugs {
			fallbackArgs = append(fallbackArgs, slug)
		}
	}
	fallbackQuery.WriteString(` ORDER BY vote_average DESC, release_year DESC LIMIT ?`)
	fallbackArgs = append(fallbackArgs, remaining)

	fbRows, err := s.db.QueryContext(ctx, fallbackQuery.String(), fallbackArgs...)
	if err != nil {
		return nil, fmt.Errorf("loading catalog fallback for most liked: %w", err)
	}
	defer fbRows.Close()

	for fbRows.Next() {
		var slug, title, posterURL string
		var releaseYear int
		var voteAvg float64
		if err := fbRows.Scan(&slug, &title, &posterURL, &releaseYear, &voteAvg); err != nil {
			return nil, fmt.Errorf("scanning catalog fallback: %w", err)
		}
		items = append(items, domain.MostLikedItem{
			MediaType:     "film",
			MediaSlug:     slug,
			Title:         title,
			PosterURL:     posterURL,
			ReleaseYear:   releaseYear,
			AverageRating: voteAvg / 2.0,
			CatalogRating: voteAvg,
			Source:        "catalog",
		})
	}
	if err := fbRows.Err(); err != nil {
		return nil, fmt.Errorf("iterating catalog fallback: %w", err)
	}

	return items, nil
}

// RecentReviews returns the latest public reviews across all titles.
func (s *LogStore) RecentReviews(ctx context.Context, viewerID int64, limit int) ([]domain.ReviewItem, error) {
	query := reviewSelectCols + `
		WHERE l.review_text IS NOT NULL AND TRIM(l.review_text) <> ''
		ORDER BY l.created_at DESC
		LIMIT ?`

	rows, err := s.db.QueryContext(ctx, query, viewerID, limit)
	if err != nil {
		return nil, fmt.Errorf("loading recent reviews: %w", err)
	}
	defer rows.Close()
	return collectReviewItems(rows)
}

func collectReviewItems(rows *sql.Rows) ([]domain.ReviewItem, error) {
	items := make([]domain.ReviewItem, 0)
	for rows.Next() {
		var item domain.ReviewItem
		var ratingNull sql.NullInt64
		var watchedAtNull sql.NullTime
		if err := rows.Scan(
			&item.ID, &item.MediaType, &item.MediaSlug, &item.Title, &item.PosterURL, &item.ReleaseYear,
			&item.Watched, &item.Liked, &ratingNull, &item.ReviewText, &item.ContainsSpoiler, &watchedAtNull,
			&item.CreatedAt, &item.UpdatedAt, &item.Author.Username, &item.Author.DisplayName,
			&item.LikeCount, &item.LikedByMe,
		); err != nil {
			return nil, fmt.Errorf("scanning review item: %w", err)
		}
		if ratingNull.Valid {
			step := uint8(ratingNull.Int64)
			item.Rating = domain.HalfStepsToRating(&step)
		}
		if watchedAtNull.Valid {
			t := watchedAtNull.Time
			item.WatchedAt = &t
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating review items: %w", err)
	}
	return items, nil
}

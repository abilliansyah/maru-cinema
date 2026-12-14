package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// HistoryStore is a MySQL-backed service.HistoryRepository.
type HistoryStore struct {
	db *sql.DB
}

// NewHistoryStore constructs a HistoryStore.
func NewHistoryStore(db *sql.DB) *HistoryStore {
	return &HistoryStore{db: db}
}

var _ service.HistoryRepository = (*HistoryStore)(nil)

// Upsert inserts or updates a user's watch history item.
func (s *HistoryStore) Upsert(ctx context.Context, item domain.WatchHistoryItem) error {
	const query = `
		INSERT INTO watch_history (user_id, media_type, media_slug, title, poster_url, progress_seconds, duration_seconds, season_number, episode_number)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			poster_url = VALUES(poster_url),
			progress_seconds = VALUES(progress_seconds),
			duration_seconds = VALUES(duration_seconds),
			season_number = VALUES(season_number),
			episode_number = VALUES(episode_number),
			updated_at = CURRENT_TIMESTAMP`

	if _, err := s.db.ExecContext(ctx, query,
		item.UserID,
		item.MediaType,
		item.MediaSlug,
		item.Title,
		item.PosterURL,
		item.ProgressSeconds,
		item.DurationSeconds,
		item.SeasonNumber,
		item.EpisodeNumber,
	); err != nil {
		return fmt.Errorf("upserting watch history for user %d (%s/%s): %w", item.UserID, item.MediaType, item.MediaSlug, err)
	}
	return nil
}

// List returns the user's most recently watched items, ordered by updated_at descending.
func (s *HistoryStore) List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error) {
	const query = `
		SELECT user_id, media_type, media_slug, title, COALESCE(poster_url, ''), progress_seconds, duration_seconds, season_number, episode_number, updated_at
		FROM watch_history
		WHERE user_id = ?
		ORDER BY updated_at DESC
		LIMIT ?`

	rows, err := s.db.QueryContext(ctx, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("listing watch history for user %d: %w", userID, err)
	}
	defer rows.Close()

	var items []domain.WatchHistoryItem
	for rows.Next() {
		var item domain.WatchHistoryItem
		if err := rows.Scan(
			&item.UserID,
			&item.MediaType,
			&item.MediaSlug,
			&item.Title,
			&item.PosterURL,
			&item.ProgressSeconds,
			&item.DurationSeconds,
			&item.SeasonNumber,
			&item.EpisodeNumber,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning watch history item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating watch history rows: %w", err)
	}
	if items == nil {
		items = []domain.WatchHistoryItem{}
	}
	return items, nil
}

// Delete removes a watch history item for a user. It is idempotent when no row matches.
func (s *HistoryStore) Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error {
	const query = `
		DELETE FROM watch_history
		WHERE user_id = ? AND media_type = ? AND media_slug = ?`

	if _, err := s.db.ExecContext(ctx, query, userID, mediaType, mediaSlug); err != nil {
		return fmt.Errorf("deleting watch history for user %d (%s/%s): %w", userID, mediaType, mediaSlug, err)
	}
	return nil
}

// GetByMedia returns the watch history item for a specific media, or (nil, nil) when none exists.
func (s *HistoryStore) GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error) {
	const query = `
		SELECT user_id, media_type, media_slug, title, COALESCE(poster_url, ''), progress_seconds, duration_seconds, season_number, episode_number, updated_at
		FROM watch_history
		WHERE user_id = ? AND media_type = ? AND media_slug = ?`

	var item domain.WatchHistoryItem
	err := s.db.QueryRowContext(ctx, query, userID, mediaType, mediaSlug).Scan(
		&item.UserID,
		&item.MediaType,
		&item.MediaSlug,
		&item.Title,
		&item.PosterURL,
		&item.ProgressSeconds,
		&item.DurationSeconds,
		&item.SeasonNumber,
		&item.EpisodeNumber,
		&item.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("getting watch history for user %d (%s/%s): %w", userID, mediaType, mediaSlug, err)
	}
	return &item, nil
}

// UpsertEpisodeProgress inserts or updates a user's progress for a single episode.
// Once completed is true, subsequent partial rewatches preserve completed = true via GREATEST.
func (s *HistoryStore) UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error {
	const query = `
		INSERT INTO series_episode_progress (user_id, series_slug, season_number, episode_number, progress_seconds, duration_seconds, completed)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			progress_seconds = VALUES(progress_seconds),
			duration_seconds = VALUES(duration_seconds),
			completed = GREATEST(completed, VALUES(completed)),
			updated_at = CURRENT_TIMESTAMP`

	if _, err := s.db.ExecContext(ctx, query,
		userID,
		ep.SeriesSlug,
		ep.SeasonNumber,
		ep.EpisodeNumber,
		ep.ProgressSeconds,
		ep.DurationSeconds,
		ep.Completed,
	); err != nil {
		return fmt.Errorf("upserting episode progress for user %d (%s S%02dE%02d): %w", userID, ep.SeriesSlug, ep.SeasonNumber, ep.EpisodeNumber, err)
	}
	return nil
}

// ListEpisodeProgress returns all episode progress rows for a user and series, ordered by season and episode.
func (s *HistoryStore) ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error) {
	const query = `
		SELECT series_slug, season_number, episode_number, progress_seconds, duration_seconds, completed, updated_at
		FROM series_episode_progress
		WHERE user_id = ? AND series_slug = ?
		ORDER BY season_number ASC, episode_number ASC`

	rows, err := s.db.QueryContext(ctx, query, userID, seriesSlug)
	if err != nil {
		return nil, fmt.Errorf("listing episode progress for user %d (%s): %w", userID, seriesSlug, err)
	}
	defer rows.Close()

	var eps []domain.EpisodeProgress
	for rows.Next() {
		var ep domain.EpisodeProgress
		if err := rows.Scan(
			&ep.SeriesSlug,
			&ep.SeasonNumber,
			&ep.EpisodeNumber,
			&ep.ProgressSeconds,
			&ep.DurationSeconds,
			&ep.Completed,
			&ep.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning episode progress: %w", err)
		}
		eps = append(eps, ep)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating episode progress rows: %w", err)
	}
	if eps == nil {
		eps = []domain.EpisodeProgress{}
	}
	return eps, nil
}

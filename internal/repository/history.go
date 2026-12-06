package repository

import (
	"context"
	"database/sql"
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
		INSERT INTO watch_history (user_id, media_type, media_slug, title, poster_url, progress_seconds, duration_seconds)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			title = VALUES(title),
			poster_url = VALUES(poster_url),
			progress_seconds = VALUES(progress_seconds),
			duration_seconds = VALUES(duration_seconds),
			updated_at = CURRENT_TIMESTAMP`

	if _, err := s.db.ExecContext(ctx, query,
		item.UserID,
		item.MediaType,
		item.MediaSlug,
		item.Title,
		item.PosterURL,
		item.ProgressSeconds,
		item.DurationSeconds,
	); err != nil {
		return fmt.Errorf("upserting watch history for user %d (%s/%s): %w", item.UserID, item.MediaType, item.MediaSlug, err)
	}
	return nil
}

// List returns the user's most recently watched items, ordered by updated_at descending.
func (s *HistoryStore) List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error) {
	const query = `
		SELECT user_id, media_type, media_slug, title, COALESCE(poster_url, ''), progress_seconds, duration_seconds, updated_at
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

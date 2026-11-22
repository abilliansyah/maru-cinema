package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// WatchlistStore is a MySQL-backed service.WatchlistRepository.
type WatchlistStore struct {
	db *sql.DB
}

// NewWatchlistStore constructs a WatchlistStore.
func NewWatchlistStore(db *sql.DB) *WatchlistStore {
	return &WatchlistStore{db: db}
}

var _ service.WatchlistRepository = (*WatchlistStore)(nil)

// Add saves a film to a user's watchlist, rejecting duplicates.
func (s *WatchlistStore) Add(ctx context.Context, userID, filmID int64, at time.Time) error {
	const query = `INSERT INTO watchlist_items (user_id, film_id, added_at) VALUES (?, ?, ?)`

	_, err := s.db.ExecContext(ctx, query, userID, filmID, at)
	if isDuplicate(err) {
		return domain.ErrAlreadyInWatchlist
	}
	if err != nil {
		return fmt.Errorf("adding film %d to watchlist of user %d: %w", filmID, userID, err)
	}
	return nil
}

// Remove deletes a film from a user's watchlist.
func (s *WatchlistStore) Remove(ctx context.Context, userID, filmID int64) error {
	const query = `DELETE FROM watchlist_items WHERE user_id = ? AND film_id = ?`

	res, err := s.db.ExecContext(ctx, query, userID, filmID)
	if err != nil {
		return fmt.Errorf("removing film %d from watchlist of user %d: %w", filmID, userID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotInWatchlist
	}
	return nil
}

// List returns the films saved by a user, most recently added first.
func (s *WatchlistStore) List(ctx context.Context, userID int64) ([]domain.Film, error) {
	const query = `
		SELECT f.id, f.slug, f.title, f.synopsis, f.poster_url, f.trailer_url, f.stream_url, f.release_year, f.runtime_min, COALESCE(f.vote_average, 7.5), f.licensed, f.published_at
		FROM watchlist_items wi
		JOIN films f ON f.id = wi.film_id
		WHERE wi.user_id = ?
		ORDER BY wi.added_at DESC`

	rows, err := s.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("listing watchlist of user %d: %w", userID, err)
	}
	defer rows.Close()

	return collectFilms(rows)
}

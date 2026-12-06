package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// MirrorRecord represents a persisted IDLIX mirror entry and its latest health check state.
type MirrorRecord struct {
	URL        string
	IsActive   bool
	Status     string
	StatusCode int
	LatencyMs  int64
	LastCheck  time.Time
	LastError  string
}

// MirrorStore is a MySQL-backed repository for IDLIX mirrors.
type MirrorStore struct {
	db *sql.DB
}

// NewMirrorStore constructs a MirrorStore.
func NewMirrorStore(db *sql.DB) *MirrorStore {
	return &MirrorStore{db: db}
}

// List returns all persisted mirrors ordered by active status first, then insertion order.
func (s *MirrorStore) List(ctx context.Context) ([]MirrorRecord, error) {
	const query = `
		SELECT url, is_active, status, status_code, latency_ms, last_check, last_error
		FROM idlix_mirrors
		ORDER BY is_active DESC, id ASC`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("listing idlix mirrors: %w", err)
	}
	defer rows.Close()

	var mirrors []MirrorRecord
	for rows.Next() {
		var (
			m         MirrorRecord
			lastCheck sql.NullTime
			lastError sql.NullString
		)
		if err := rows.Scan(
			&m.URL,
			&m.IsActive,
			&m.Status,
			&m.StatusCode,
			&m.LatencyMs,
			&lastCheck,
			&lastError,
		); err != nil {
			return nil, fmt.Errorf("scanning idlix mirror: %w", err)
		}
		if lastCheck.Valid {
			m.LastCheck = lastCheck.Time
		}
		if lastError.Valid {
			m.LastError = lastError.String
		}
		mirrors = append(mirrors, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating idlix mirrors: %w", err)
	}
	return mirrors, nil
}

// Upsert inserts a mirror record or updates its active flag and health metadata on URL conflict.
func (s *MirrorStore) Upsert(ctx context.Context, m MirrorRecord) error {
	const query = `
		INSERT INTO idlix_mirrors (url, is_active, status, status_code, latency_ms, last_check, last_error)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			is_active = VALUES(is_active),
			status = VALUES(status),
			status_code = VALUES(status_code),
			latency_ms = VALUES(latency_ms),
			last_check = VALUES(last_check),
			last_error = VALUES(last_error)`

	lastCheck := sql.NullTime{Time: m.LastCheck, Valid: !m.LastCheck.IsZero()}
	lastError := sql.NullString{String: m.LastError, Valid: m.LastError != ""}

	if _, err := s.db.ExecContext(ctx, query, m.URL, m.IsActive, m.Status, m.StatusCode, m.LatencyMs, lastCheck, lastError); err != nil {
		return fmt.Errorf("upserting idlix mirror %q: %w", m.URL, err)
	}
	return nil
}

// SetActive clears any previously active mirror and marks the target URL active in a single transaction.
func (s *MirrorStore) SetActive(ctx context.Context, url string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning set-active transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `UPDATE idlix_mirrors SET is_active = FALSE WHERE is_active = TRUE`); err != nil {
		return fmt.Errorf("clearing active idlix mirror: %w", err)
	}

	const upsertActive = `
		INSERT INTO idlix_mirrors (url, is_active)
		VALUES (?, TRUE)
		ON DUPLICATE KEY UPDATE is_active = TRUE`
	if _, err := tx.ExecContext(ctx, upsertActive, url); err != nil {
		return fmt.Errorf("setting active idlix mirror %q: %w", url, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing set-active transaction: %w", err)
	}
	return nil
}

// Delete removes the mirror with the given URL.
func (s *MirrorStore) Delete(ctx context.Context, url string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM idlix_mirrors WHERE url = ?`, url); err != nil {
		return fmt.Errorf("deleting idlix mirror %q: %w", url, err)
	}
	return nil
}

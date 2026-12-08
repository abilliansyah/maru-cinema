package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

// SessionStore is a MySQL-backed service.SessionRepository.
type SessionStore struct {
	db *sql.DB
}

// NewSessionStore constructs a SessionStore.
func NewSessionStore(db *sql.DB) *SessionStore {
	return &SessionStore{db: db}
}

var _ service.SessionRepository = (*SessionStore)(nil)

// Create inserts a new session and returns it with its assigned ID.
func (s *SessionStore) Create(ctx context.Context, sess domain.Session) (domain.Session, error) {
	const query = `INSERT INTO sessions (user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := s.db.ExecContext(ctx, query,
		sess.UserID, sess.TokenHash, sess.UserAgent, sess.IP,
		sess.CreatedAt, sess.LastSeenAt, sess.ExpiresAt, sess.Persistent,
	)
	if err != nil {
		return domain.Session{}, fmt.Errorf("creating session: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return domain.Session{}, fmt.Errorf("reading new session id: %w", err)
	}
	sess.ID = id
	return sess, nil
}

// ByTokenHash returns the session matching the given SHA-256 token hash.
func (s *SessionStore) ByTokenHash(ctx context.Context, hash []byte) (domain.Session, error) {
	const query = `SELECT id, user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent FROM sessions WHERE token_hash = ?`

	var sess domain.Session
	err := s.db.QueryRowContext(ctx, query, hash).Scan(
		&sess.ID, &sess.UserID, &sess.TokenHash, &sess.UserAgent, &sess.IP,
		&sess.CreatedAt, &sess.LastSeenAt, &sess.ExpiresAt, &sess.Persistent,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, fmt.Errorf("loading session by token hash: %w", err)
	}
	return sess, nil
}

// Touch updates a session's last_seen_at and expires_at timestamps.
func (s *SessionStore) Touch(ctx context.Context, id int64, lastSeen, expires time.Time) error {
	const query = `UPDATE sessions SET last_seen_at = ?, expires_at = ? WHERE id = ?`

	if _, err := s.db.ExecContext(ctx, query, lastSeen, expires, id); err != nil {
		return fmt.Errorf("touching session %d: %w", id, err)
	}
	return nil
}

// ListByUser returns all non-expired sessions for userID ordered by last_seen_at DESC.
func (s *SessionStore) ListByUser(ctx context.Context, userID int64, now time.Time) ([]domain.Session, error) {
	const query = `SELECT id, user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent FROM sessions WHERE user_id = ? AND expires_at > ? ORDER BY last_seen_at DESC`

	rows, err := s.db.QueryContext(ctx, query, userID, now)
	if err != nil {
		return nil, fmt.Errorf("listing sessions for user %d: %w", userID, err)
	}
	defer rows.Close()

	sessions := make([]domain.Session, 0)
	for rows.Next() {
		var sess domain.Session
		if err := rows.Scan(
			&sess.ID, &sess.UserID, &sess.TokenHash, &sess.UserAgent, &sess.IP,
			&sess.CreatedAt, &sess.LastSeenAt, &sess.ExpiresAt, &sess.Persistent,
		); err != nil {
			return nil, fmt.Errorf("scanning session for user %d: %w", userID, err)
		}
		sessions = append(sessions, sess)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating sessions for user %d: %w", userID, err)
	}
	return sessions, nil
}

// Delete removes a session owned by userID. Returns domain.ErrSessionNotFound if no matching row exists.
func (s *SessionStore) Delete(ctx context.Context, userID, id int64) error {
	const query = `DELETE FROM sessions WHERE id = ? AND user_id = ?`

	res, err := s.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("deleting session %d for user %d: %w", id, userID, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("checking deleted session rows: %w", err)
	}
	if affected == 0 {
		return domain.ErrSessionNotFound
	}
	return nil
}

// DeleteAllForUser removes all sessions for userID, optionally keeping exceptID when exceptID != 0.
func (s *SessionStore) DeleteAllForUser(ctx context.Context, userID, exceptID int64) error {
	if exceptID != 0 {
		const query = `DELETE FROM sessions WHERE user_id = ? AND id <> ?`
		if _, err := s.db.ExecContext(ctx, query, userID, exceptID); err != nil {
			return fmt.Errorf("deleting other sessions for user %d: %w", userID, err)
		}
		return nil
	}

	const query = `DELETE FROM sessions WHERE user_id = ?`
	if _, err := s.db.ExecContext(ctx, query, userID); err != nil {
		return fmt.Errorf("deleting all sessions for user %d: %w", userID, err)
	}
	return nil
}

// DeleteExpired removes sessions whose expires_at is at or before now and returns the deleted row count.
func (s *SessionStore) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	const query = `DELETE FROM sessions WHERE expires_at <= ?`

	res, err := s.db.ExecContext(ctx, query, now)
	if err != nil {
		return 0, fmt.Errorf("deleting expired sessions: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("counting expired sessions deleted: %w", err)
	}
	return n, nil
}

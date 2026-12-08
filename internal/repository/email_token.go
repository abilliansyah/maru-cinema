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

// EmailTokenStore is a MySQL-backed service.EmailTokenRepository.
type EmailTokenStore struct {
	db *sql.DB
}

// NewEmailTokenStore constructs an EmailTokenStore.
func NewEmailTokenStore(db *sql.DB) *EmailTokenStore {
	return &EmailTokenStore{db: db}
}

var _ service.EmailTokenRepository = (*EmailTokenStore)(nil)

// Create invalidates any existing unused tokens for the same user and purpose, then inserts the new token in one transaction.
func (s *EmailTokenStore) Create(ctx context.Context, t domain.EmailToken) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("beginning email token tx: %w", err)
	}
	defer tx.Rollback()

	const invalidateQuery = `UPDATE email_tokens SET used_at = ? WHERE user_id = ? AND purpose = ? AND used_at IS NULL`
	if _, err := tx.ExecContext(ctx, invalidateQuery, t.CreatedAt, t.UserID, t.Purpose); err != nil {
		return fmt.Errorf("invalidating prior email tokens: %w", err)
	}

	const insertQuery = `INSERT INTO email_tokens (user_id, purpose, token_hash, new_email, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?)`
	newEmail := sql.NullString{String: t.NewEmail, Valid: t.NewEmail != ""}
	if _, err := tx.ExecContext(ctx, insertQuery, t.UserID, t.Purpose, t.TokenHash, newEmail, t.CreatedAt, t.ExpiresAt); err != nil {
		return fmt.Errorf("inserting email token: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("committing email token tx: %w", err)
	}
	return nil
}

// Consume atomically marks an unused, unexpired token as used and returns it.
func (s *EmailTokenStore) Consume(ctx context.Context, hash []byte, purpose domain.EmailTokenPurpose, now time.Time) (domain.EmailToken, error) {
	const updateQuery = `UPDATE email_tokens SET used_at = ? WHERE token_hash = ? AND purpose = ? AND used_at IS NULL AND expires_at > ?`

	res, err := s.db.ExecContext(ctx, updateQuery, now, hash, purpose, now)
	if err != nil {
		return domain.EmailToken{}, fmt.Errorf("consuming email token: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return domain.EmailToken{}, fmt.Errorf("checking consumed email token rows: %w", err)
	}
	if affected == 0 {
		return domain.EmailToken{}, domain.ErrTokenInvalid
	}

	const selectQuery = `SELECT id, user_id, purpose, token_hash, new_email, created_at, expires_at, used_at FROM email_tokens WHERE token_hash = ?`
	var tok domain.EmailToken
	var purposeStr string
	var newEmail sql.NullString
	var usedAt sql.NullTime

	err = s.db.QueryRowContext(ctx, selectQuery, hash).Scan(
		&tok.ID, &tok.UserID, &purposeStr, &tok.TokenHash, &newEmail,
		&tok.CreatedAt, &tok.ExpiresAt, &usedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.EmailToken{}, domain.ErrTokenInvalid
	}
	if err != nil {
		return domain.EmailToken{}, fmt.Errorf("loading consumed email token: %w", err)
	}
	tok.Purpose = domain.EmailTokenPurpose(purposeStr)
	if newEmail.Valid {
		tok.NewEmail = newEmail.String
	}
	if usedAt.Valid {
		ts := usedAt.Time
		tok.UsedAt = &ts
	}
	return tok, nil
}

// LatestCreatedAt returns the most recent created_at timestamp for a user's token of the given purpose.
func (s *EmailTokenStore) LatestCreatedAt(ctx context.Context, userID int64, purpose domain.EmailTokenPurpose) (time.Time, bool, error) {
	const query = `SELECT created_at FROM email_tokens WHERE user_id = ? AND purpose = ? ORDER BY created_at DESC LIMIT 1`

	var createdAt time.Time
	err := s.db.QueryRowContext(ctx, query, userID, purpose).Scan(&createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, fmt.Errorf("loading latest email token timestamp: %w", err)
	}
	return createdAt, true, nil
}

// DeleteExpired removes email tokens whose expires_at is at or before now and returns the deleted row count.
func (s *EmailTokenStore) DeleteExpired(ctx context.Context, now time.Time) (int64, error) {
	const query = `DELETE FROM email_tokens WHERE expires_at <= ?`

	res, err := s.db.ExecContext(ctx, query, now)
	if err != nil {
		return 0, fmt.Errorf("deleting expired email tokens: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("counting expired email tokens deleted: %w", err)
	}
	return n, nil
}

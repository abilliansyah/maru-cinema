package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/repository"
)

func TestEmailTokenStore_Create_InvalidatesPrevious(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewEmailTokenStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(time.Hour)
	hash := []byte("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")

	tok := domain.EmailToken{
		UserID:    11,
		Purpose:   domain.PurposeVerifyEmail,
		TokenHash: hash,
		NewEmail:  "",
		CreatedAt: now,
		ExpiresAt: exp,
	}

	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE email_tokens SET used_at = \? WHERE user_id = \? AND purpose = \? AND used_at IS NULL`).
		WithArgs(now, int64(11), domain.PurposeVerifyEmail).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO email_tokens \(user_id, purpose, token_hash, new_email, created_at, expires_at\) VALUES \(\?, \?, \?, \?, \?, \?\)`).
		WithArgs(int64(11), domain.PurposeVerifyEmail, hash, sql.NullString{}, now, exp).
		WillReturnResult(sqlmock.NewResult(5, 1))
	mock.ExpectCommit()

	if err := store.Create(ctx, tok); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmailTokenStore_Consume_AlreadyUsed(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewEmailTokenStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	hash := []byte("bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb")

	mock.ExpectExec(`UPDATE email_tokens SET used_at = \? WHERE token_hash = \? AND purpose = \? AND used_at IS NULL AND expires_at > \?`).
		WithArgs(now, hash, domain.PurposeResetPassword, now).
		WillReturnResult(sqlmock.NewResult(0, 0))

	_, err = store.Consume(ctx, hash, domain.PurposeResetPassword, now)
	if !errors.Is(err, domain.ErrTokenInvalid) {
		t.Errorf("got error %v, want ErrTokenInvalid", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmailTokenStore_Consume_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewEmailTokenStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	created := now.Add(-5 * time.Minute)
	exp := now.Add(55 * time.Minute)
	hash := []byte("cccccccccccccccccccccccccccccccc")

	mock.ExpectExec(`UPDATE email_tokens SET used_at = \? WHERE token_hash = \? AND purpose = \? AND used_at IS NULL AND expires_at > \?`).
		WithArgs(now, hash, domain.PurposeChangeEmail, now).
		WillReturnResult(sqlmock.NewResult(0, 1))

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "purpose", "token_hash", "new_email", "created_at", "expires_at", "used_at",
	}).AddRow(9, 11, string(domain.PurposeChangeEmail), hash, "new@maru.tv", created, exp, now)

	mock.ExpectQuery(`SELECT id, user_id, purpose, token_hash, new_email, created_at, expires_at, used_at FROM email_tokens WHERE token_hash = \?`).
		WithArgs(hash).
		WillReturnRows(rows)

	got, err := store.Consume(ctx, hash, domain.PurposeChangeEmail, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 9 || got.UserID != 11 || got.Purpose != domain.PurposeChangeEmail || got.NewEmail != "new@maru.tv" {
		t.Errorf("unexpected token: %+v", got)
	}
	if got.UsedAt == nil || !got.UsedAt.Equal(now) {
		t.Errorf("UsedAt = %v, want %v", got.UsedAt, now)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmailTokenStore_LatestCreatedAt(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewEmailTokenStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	t.Run("found", func(t *testing.T) {
		mock.ExpectQuery(`SELECT created_at FROM email_tokens WHERE user_id = \? AND purpose = \? ORDER BY created_at DESC LIMIT 1`).
			WithArgs(int64(11), domain.PurposeVerifyEmail).
			WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(now))

		ts, ok, err := store.LatestCreatedAt(ctx, 11, domain.PurposeVerifyEmail)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !ok || !ts.Equal(now) {
			t.Errorf("got (%v, %v), want (%v, true)", ts, ok, now)
		}
	})

	t.Run("none", func(t *testing.T) {
		mock.ExpectQuery(`SELECT created_at FROM email_tokens WHERE user_id = \? AND purpose = \? ORDER BY created_at DESC LIMIT 1`).
			WithArgs(int64(11), domain.PurposeVerifyEmail).
			WillReturnRows(sqlmock.NewRows([]string{"created_at"}))

		_, ok, err := store.LatestCreatedAt(ctx, 11, domain.PurposeVerifyEmail)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ok {
			t.Errorf("got ok=true, want false")
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestEmailTokenStore_DeleteExpired(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewEmailTokenStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	mock.ExpectExec(`DELETE FROM email_tokens WHERE expires_at <= \?`).
		WithArgs(now).
		WillReturnResult(sqlmock.NewResult(0, 3))

	n, err := store.DeleteExpired(ctx, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 3 {
		t.Errorf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

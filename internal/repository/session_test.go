package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/repository"
)

func TestSessionStore_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(24 * time.Hour)
	hash := []byte("0123456789abcdef0123456789abcdef")

	s := domain.Session{
		UserID:     42,
		TokenHash:  hash,
		UserAgent:  "Mozilla/5.0",
		IP:         "127.0.0.1",
		CreatedAt:  now,
		LastSeenAt: now,
		ExpiresAt:  exp,
		Persistent: true,
	}

	mock.ExpectExec(`INSERT INTO sessions \(user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent\) VALUES \(\?, \?, \?, \?, \?, \?, \?, \?\)`).
		WithArgs(int64(42), hash, "Mozilla/5.0", "127.0.0.1", now, now, exp, true).
		WillReturnResult(sqlmock.NewResult(17, 1))

	created, err := store.Create(ctx, s)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID != 17 {
		t.Errorf("got ID %d, want 17", created.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_ByTokenHash(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(24 * time.Hour)
	hash := []byte("0123456789abcdef0123456789abcdef")

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "token_hash", "user_agent", "ip", "created_at", "last_seen_at", "expires_at", "persistent",
	}).AddRow(17, 42, hash, "Mozilla/5.0", "127.0.0.1", now, now, exp, true)

	mock.ExpectQuery(`SELECT id, user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent FROM sessions WHERE token_hash = \?`).
		WithArgs(hash).
		WillReturnRows(rows)

	got, err := store.ByTokenHash(ctx, hash)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID != 17 || got.UserID != 42 || !got.Persistent {
		t.Errorf("got session %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_ByTokenHash_NotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()
	hash := []byte("missing0000000000000000000000000")

	mock.ExpectQuery(`SELECT id, user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent FROM sessions WHERE token_hash = \?`).
		WithArgs(hash).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "user_id", "token_hash", "user_agent", "ip", "created_at", "last_seen_at", "expires_at", "persistent",
		}))

	_, err = store.ByTokenHash(ctx, hash)
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("got error %v, want ErrSessionNotFound", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_Touch(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(7 * 24 * time.Hour)

	mock.ExpectExec(`UPDATE sessions SET last_seen_at = \?, expires_at = \? WHERE id = \?`).
		WithArgs(now, exp, int64(17)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := store.Touch(ctx, 17, now, exp); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_ListByUser(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(24 * time.Hour)
	h1 := []byte("11111111111111111111111111111111")
	h2 := []byte("22222222222222222222222222222222")

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "token_hash", "user_agent", "ip", "created_at", "last_seen_at", "expires_at", "persistent",
	}).
		AddRow(2, 5, h2, "Chrome", "10.0.0.2", now.Add(-time.Hour), now, exp, true).
		AddRow(1, 5, h1, "Firefox", "10.0.0.1", now.Add(-2*time.Hour), now.Add(-time.Hour), exp, false)

	mock.ExpectQuery(`SELECT id, user_id, token_hash, user_agent, ip, created_at, last_seen_at, expires_at, persistent FROM sessions WHERE user_id = \? AND expires_at > \? ORDER BY last_seen_at DESC`).
		WithArgs(int64(5), now).
		WillReturnRows(rows)

	sessions, err := store.ListByUser(ctx, 5, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sessions) != 2 || sessions[0].ID != 2 || sessions[1].ID != 1 {
		t.Errorf("unexpected sessions: %+v", sessions)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_Delete_OtherUsersSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()

	mock.ExpectExec(`DELETE FROM sessions WHERE id = \? AND user_id = \?`).
		WithArgs(int64(7), int64(99)).
		WillReturnResult(sqlmock.NewResult(0, 0))

	err = store.Delete(ctx, 99, 7)
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("got error %v, want ErrSessionNotFound", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_Delete_Success(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()

	mock.ExpectExec(`DELETE FROM sessions WHERE id = \? AND user_id = \?`).
		WithArgs(int64(7), int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := store.Delete(ctx, 5, 7); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_DeleteAllForUser_KeepsCurrent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()

	mock.ExpectExec(`DELETE FROM sessions WHERE user_id = \? AND id <> \?`).
		WithArgs(int64(5), int64(12)).
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := store.DeleteAllForUser(ctx, 5, 12); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_DeleteAllForUser_All(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()

	mock.ExpectExec(`DELETE FROM sessions WHERE user_id = \?`).
		WithArgs(int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 4))

	if err := store.DeleteAllForUser(ctx, 5, 0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestSessionStore_DeleteExpired(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSessionStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	mock.ExpectExec(`DELETE FROM sessions WHERE expires_at <= \?`).
		WithArgs(now).
		WillReturnResult(sqlmock.NewResult(0, 6))

	n, err := store.DeleteExpired(ctx, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != 6 {
		t.Errorf("got %d deleted, want 6", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

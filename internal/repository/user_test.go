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

func TestUserStore_ByEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("found user returns domain user", func(t *testing.T) {
		now := time.Now()
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "display_name", "created_at"}).
			AddRow(1, "test@example.com", "hashedpass", "Test User", now)

		mock.ExpectQuery(`SELECT id, email, password_hash, display_name, created_at FROM users WHERE email = \?`).
			WithArgs("test@example.com").
			WillReturnRows(rows)

		u, err := store.ByEmail(ctx, "test@example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID != 1 || u.Email != "test@example.com" {
			t.Errorf("got user %+v, want ID 1", u)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, email, password_hash, display_name, created_at FROM users WHERE email = \?`).
			WithArgs("unknown@example.com").
			WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password_hash", "display_name", "created_at"}))

		_, err := store.ByEmail(ctx, "unknown@example.com")
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got error %v, want ErrUserNotFound", err)
		}
	})
}

func TestUserStore_ByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("found user returns domain user", func(t *testing.T) {
		now := time.Now()
		rows := sqlmock.NewRows([]string{"id", "email", "password_hash", "display_name", "created_at"}).
			AddRow(2, "alice@example.com", "hashedpass", "Alice", now)

		mock.ExpectQuery(`SELECT id, email, password_hash, display_name, created_at FROM users WHERE id = \?`).
			WithArgs(int64(2)).
			WillReturnRows(rows)

		u, err := store.ByID(ctx, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID != 2 || u.Email != "alice@example.com" {
			t.Errorf("got user %+v, want ID 2", u)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, email, password_hash, display_name, created_at FROM users WHERE id = \?`).
			WithArgs(int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "email", "password_hash", "display_name", "created_at"}))

		_, err := store.ByID(ctx, 99)
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got error %v, want ErrUserNotFound", err)
		}
	})
}

func TestUserStore_Create(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	now := time.Now()
	newUser := domain.User{
		Email:        "bob@example.com",
		PasswordHash: "secret_hash",
		DisplayName:  "Bob",
		CreatedAt:    now,
	}

	mock.ExpectExec(`INSERT INTO users \(email, password_hash, display_name, created_at\) VALUES \(\?, \?, \?, \?\)`).
		WithArgs("bob@example.com", "secret_hash", "Bob", now).
		WillReturnResult(sqlmock.NewResult(10, 1))

	created, err := store.Create(ctx, newUser)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if created.ID != 10 {
		t.Errorf("got user ID %d, want 10", created.ID)
	}
}

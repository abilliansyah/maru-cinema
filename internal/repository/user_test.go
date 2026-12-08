package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"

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
		rows := sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}).
			AddRow(1, "test@example.com", "test_user", "Film lover", "hashedpass", "Test User", now, nil, nil)

		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE email = \?`).
			WithArgs("test@example.com").
			WillReturnRows(rows)

		u, err := store.ByEmail(ctx, "test@example.com")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID != 1 || u.Email != "test@example.com" || u.Username != "test_user" || u.Bio != "Film lover" {
			t.Errorf("got user %+v, want ID 1 with username and bio", u)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE email = \?`).
			WithArgs("unknown@example.com").
			WillReturnRows(sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}))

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
		rows := sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}).
			AddRow(2, "alice@example.com", "alice", "Sci-fi fan", "hashedpass", "Alice", now, nil, nil)

		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE id = \?`).
			WithArgs(int64(2)).
			WillReturnRows(rows)

		u, err := store.ByID(ctx, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID != 2 || u.Email != "alice@example.com" || u.Username != "alice" || u.Bio != "Sci-fi fan" {
			t.Errorf("got user %+v, want ID 2 with username and bio", u)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE id = \?`).
			WithArgs(int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}))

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

	t.Run("inserts user with username and bio", func(t *testing.T) {
		now := time.Now()
		newUser := domain.User{
			Email:        "bob@example.com",
			Username:     "bob",
			Bio:          "Cinema buff",
			PasswordHash: "secret_hash",
			DisplayName:  "Bob",
			CreatedAt:    now,
		}

		mock.ExpectExec(`INSERT INTO users \(email, username, bio, password_hash, display_name, created_at\) VALUES \(\?, \?, \?, \?, \?, \?\)`).
			WithArgs("bob@example.com", "bob", "Cinema buff", "secret_hash", "Bob", now).
			WillReturnResult(sqlmock.NewResult(10, 1))

		created, err := store.Create(ctx, newUser)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if created.ID != 10 {
			t.Errorf("got user ID %d, want 10", created.ID)
		}
	})

	t.Run("duplicate username returns ErrUsernameTaken", func(t *testing.T) {
		now := time.Now()
		mock.ExpectExec(`INSERT INTO users`).
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'bob' for key 'users.uq_users_username'"})

		_, err := store.Create(ctx, domain.User{
			Email: "bob2@example.com", Username: "bob", PasswordHash: "h", DisplayName: "Bob", CreatedAt: now,
		})
		if !errors.Is(err, domain.ErrUsernameTaken) {
			t.Errorf("got error %v, want ErrUsernameTaken", err)
		}
	})

	t.Run("duplicate email returns ErrEmailTaken", func(t *testing.T) {
		now := time.Now()
		mock.ExpectExec(`INSERT INTO users`).
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'bob@example.com' for key 'users.email'"})

		_, err := store.Create(ctx, domain.User{
			Email: "bob@example.com", Username: "bob2", PasswordHash: "h", DisplayName: "Bob", CreatedAt: now,
		})
		if !errors.Is(err, domain.ErrEmailTaken) {
			t.Errorf("got error %v, want ErrEmailTaken", err)
		}
	})
}

func TestUserStore_ByUsername(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("found user by normalized username", func(t *testing.T) {
		now := time.Now()
		rows := sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}).
			AddRow(5, "cine@maru.tv", "cinephile", "Love indie films", "hash", "Cine Phile", now, nil, nil)

		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE username = \?`).
			WithArgs("cinephile").
			WillReturnRows(rows)

		u, err := store.ByUsername(ctx, "  CinePhile ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.ID != 5 || u.Username != "cinephile" || u.Bio != "Love indie films" {
			t.Errorf("got user %+v, want ID 5 cinephile", u)
		}
	})

	t.Run("not found returns ErrUserNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE username = \?`).
			WithArgs("ghost").
			WillReturnRows(sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}))

		_, err := store.ByUsername(ctx, "ghost")
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got error %v, want ErrUserNotFound", err)
		}
	})
}

func TestUserStore_UpdateProfile(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("updates profile and returns updated user", func(t *testing.T) {
		now := time.Now()
		mock.ExpectExec(`UPDATE users SET display_name = \?, username = \?, bio = \? WHERE id = \?`).
			WithArgs("New Name", "new_handle", "Updated bio", int64(3)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		rows := sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}).
			AddRow(3, "u3@maru.tv", "new_handle", "Updated bio", "hash", "New Name", now, nil, nil)
		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE id = \?`).
			WithArgs(int64(3)).
			WillReturnRows(rows)

		u, err := store.UpdateProfile(ctx, 3, "New Name", "new_handle", "Updated bio")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.Username != "new_handle" || u.DisplayName != "New Name" || u.Bio != "Updated bio" {
			t.Errorf("got user %+v", u)
		}
	})

	t.Run("duplicate username returns ErrUsernameTaken", func(t *testing.T) {
		mock.ExpectExec(`UPDATE users SET display_name = \?, username = \?, bio = \? WHERE id = \?`).
			WithArgs("Name", "taken", "bio", int64(3)).
			WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry 'taken' for key 'users.uq_users_username'"})

		_, err := store.UpdateProfile(ctx, 3, "Name", "taken", "bio")
		if !errors.Is(err, domain.ErrUsernameTaken) {
			t.Errorf("got error %v, want ErrUsernameTaken", err)
		}
	})

	t.Run("nonexistent user returns ErrUserNotFound", func(t *testing.T) {
		mock.ExpectExec(`UPDATE users SET display_name = \?, username = \?, bio = \? WHERE id = \?`).
			WithArgs("Name", "handle", "bio", int64(999)).
			WillReturnResult(sqlmock.NewResult(0, 0))

		mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE id = \?`).
			WithArgs(int64(999)).
			WillReturnRows(sqlmock.NewRows([]string{"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at"}))

		_, err := store.UpdateProfile(ctx, 999, "Name", "handle", "bio")
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Errorf("got error %v, want ErrUserNotFound", err)
		}
	})
}

func TestUserStore_ProfileStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	mock.ExpectQuery(`FROM user_media_logs`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"watched_count", "liked_count", "review_count", "rating_count", "average_rating"}).
			AddRow(12, 5, 4, 8, 4.25))

	mock.ExpectQuery(`FROM user_media_logs`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"rating", "cnt"}).
			AddRow(8, 3).
			AddRow(10, 5))

	mock.ExpectQuery(`FROM user_lists`).
		WithArgs(int64(7)).
		WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(2))

	stats, err := store.ProfileStats(ctx, 7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.WatchedCount != 12 || stats.LikedCount != 5 || stats.ReviewCount != 4 || stats.ListCount != 2 {
		t.Errorf("unexpected counts: %+v", stats)
	}
	if stats.AverageRating != 4.25 {
		t.Errorf("AverageRating = %v, want 4.25", stats.AverageRating)
	}
	if len(stats.RatingHistogram) != 10 {
		t.Fatalf("len(RatingHistogram) = %d, want 10", len(stats.RatingHistogram))
	}
	if stats.RatingHistogram[0].Rating != 0.5 || stats.RatingHistogram[0].Count != 0 {
		t.Errorf("bucket 0 = %+v, want {0.5 0}", stats.RatingHistogram[0])
	}
	if stats.RatingHistogram[7].Rating != 4.0 || stats.RatingHistogram[7].Count != 3 {
		t.Errorf("bucket 7 = %+v, want {4.0 3}", stats.RatingHistogram[7])
	}
	if stats.RatingHistogram[9].Rating != 5.0 || stats.RatingHistogram[9].Count != 5 {
		t.Errorf("bucket 9 = %+v, want {5.0 5}", stats.RatingHistogram[9])
	}
}

func TestUserStore_ByID_ScansVerification(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)
	verifiedAt := now.Add(-time.Hour)
	pwChangedAt := now.Add(-30 * time.Minute)

	rows := sqlmock.NewRows([]string{
		"id", "email", "username", "bio", "password_hash", "display_name", "created_at", "email_verified_at", "password_changed_at",
	}).AddRow(2, "alice@example.com", "alice", "Sci-fi fan", "hashedpass", "Alice", now, verifiedAt, pwChangedAt)

	mock.ExpectQuery(`SELECT id, email, username, bio, password_hash, display_name, created_at, email_verified_at, password_changed_at FROM users WHERE id = \?`).
		WithArgs(int64(2)).
		WillReturnRows(rows)

	u, err := store.ByID(ctx, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if u.EmailVerifiedAt == nil || !u.EmailVerifiedAt.Equal(verifiedAt) {
		t.Errorf("EmailVerifiedAt = %v, want %v", u.EmailVerifiedAt, verifiedAt)
	}
	if u.PasswordChangedAt == nil || !u.PasswordChangedAt.Equal(pwChangedAt) {
		t.Errorf("PasswordChangedAt = %v, want %v", u.PasswordChangedAt, pwChangedAt)
	}
}

func TestUserStore_UpdateEmail_Duplicate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	mock.ExpectExec(`UPDATE users SET email = \?, email_verified_at = \? WHERE id = \?`).
		WithArgs("taken@example.com", now, int64(3)).
		WillReturnError(&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email'"})

	err = store.UpdateEmail(ctx, 3, "taken@example.com", now)
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("got error %v, want ErrEmailTaken", err)
	}
}

func TestUserStore_AccountMethods(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()
	now := time.Now().UTC().Truncate(time.Second)

	t.Run("MarkEmailVerified", func(t *testing.T) {
		mock.ExpectExec(`UPDATE users SET email_verified_at = \? WHERE id = \?`).
			WithArgs(now, int64(3)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := store.MarkEmailVerified(ctx, 3, now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("UpdatePassword", func(t *testing.T) {
		mock.ExpectExec(`UPDATE users SET password_hash = \?, password_changed_at = \? WHERE id = \?`).
			WithArgs("newhash", now, int64(3)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := store.UpdatePassword(ctx, 3, "newhash", now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("UpdateEmail success", func(t *testing.T) {
		mock.ExpectExec(`UPDATE users SET email = \?, email_verified_at = \? WHERE id = \?`).
			WithArgs("new@maru.tv", now, int64(3)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := store.UpdateEmail(ctx, 3, "new@maru.tv", now); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("Delete", func(t *testing.T) {
		mock.ExpectExec(`DELETE FROM users WHERE id = \?`).
			WithArgs(int64(3)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		if err := store.Delete(ctx, 3); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

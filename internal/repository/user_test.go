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

func TestUserStore_ListFavorites(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("returns ordered favorites", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"position", "media_type", "media_slug", "title", "poster_url", "release_year"}).
			AddRow(1, "film", "inception-2010", "Inception", "https://img/inc.jpg", 2010).
			AddRow(2, "series", "dark-2017", "Dark", "https://img/dark.jpg", 2017)

		mock.ExpectQuery(`SELECT position, media_type, media_slug, title, COALESCE\(poster_url, ''\), release_year FROM user_favorites WHERE user_id = \? ORDER BY position ASC`).
			WithArgs(int64(7)).
			WillReturnRows(rows)

		items, err := store.ListFavorites(ctx, 7)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(items) != 2 {
			t.Fatalf("len(items) = %d, want 2", len(items))
		}
		if items[0].Position != 1 || items[0].MediaType != "film" || items[0].MediaSlug != "inception-2010" || items[0].ReleaseYear != 2010 {
			t.Errorf("items[0] = %+v", items[0])
		}
		if items[1].Position != 2 || items[1].MediaType != "series" || items[1].MediaSlug != "dark-2017" {
			t.Errorf("items[1] = %+v", items[1])
		}
	})

	t.Run("empty favorites returns non-nil empty slice", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"position", "media_type", "media_slug", "title", "poster_url", "release_year"})
		mock.ExpectQuery(`SELECT position, media_type, media_slug, title, COALESCE\(poster_url, ''\), release_year FROM user_favorites WHERE user_id = \? ORDER BY position ASC`).
			WithArgs(int64(8)).
			WillReturnRows(rows)

		items, err := store.ListFavorites(ctx, 8)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if items == nil || len(items) != 0 {
			t.Errorf("expected non-nil empty slice, got %#v", items)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUserStore_ReplaceFavorites(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("replaces favorites in transaction", func(t *testing.T) {
		items := []domain.FavoriteItem{
			{Position: 1, MediaType: "film", MediaSlug: "dune-2021", Title: "Dune", PosterURL: "https://img/dune.jpg", ReleaseYear: 2021},
			{Position: 2, MediaType: "series", MediaSlug: "severance-2022", Title: "Severance", PosterURL: "https://img/sev.jpg", ReleaseYear: 2022},
		}

		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM user_favorites WHERE user_id = \?`).
			WithArgs(int64(7)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`INSERT INTO user_favorites \(user_id, position, media_type, media_slug, title, poster_url, release_year\) VALUES \(\?, \?, \?, \?, \?, \?, \?\)`).
			WithArgs(int64(7), 1, "film", "dune-2021", "Dune", "https://img/dune.jpg", 2021).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`INSERT INTO user_favorites \(user_id, position, media_type, media_slug, title, poster_url, release_year\) VALUES \(\?, \?, \?, \?, \?, \?, \?\)`).
			WithArgs(int64(7), 2, "series", "severance-2022", "Severance", "https://img/sev.jpg", 2022).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()

		if err := store.ReplaceFavorites(ctx, 7, items); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("clearing favorites deletes and commits without insert", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM user_favorites WHERE user_id = \?`).
			WithArgs(int64(7)).
			WillReturnResult(sqlmock.NewResult(0, 2))
		mock.ExpectCommit()

		if err := store.ReplaceFavorites(ctx, 7, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUserStore_Diary(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("returns available years and entries for specific year", func(t *testing.T) {
		mock.ExpectQuery(`SELECT DISTINCT YEAR\(COALESCE\(watched_at, DATE\(created_at\)\)\) AS y FROM user_media_logs WHERE user_id = \? AND watched = 1 ORDER BY y DESC`).
			WithArgs(int64(7)).
			WillReturnRows(sqlmock.NewRows([]string{"y"}).AddRow(2026).AddRow(2025))

		entryRows := sqlmock.NewRows([]string{
			"id", "media_type", "media_slug", "title", "poster_url", "release_year",
			"watched_date", "rating", "liked", "has_review", "contains_spoiler", "review_text",
		}).
			AddRow(101, "film", "past-lives-2023", "Past Lives", "https://img/pl.jpg", 2023, "2026-12-01", 9, true, true, false, "Indah sekali").
			AddRow(102, "series", "the-bear-2022", "The Bear", "", 2022, "2026-11-15", nil, false, false, false, "")

		mock.ExpectQuery(`FROM user_media_logs WHERE user_id = \? AND watched = 1 AND YEAR\(COALESCE\(watched_at, DATE\(created_at\)\)\) = \? ORDER BY COALESCE\(watched_at, DATE\(created_at\)\) DESC, id DESC LIMIT 500`).
			WithArgs(int64(7), 2026).
			WillReturnRows(entryRows)

		res, err := store.Diary(ctx, 7, 2026)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Year != 2026 {
			t.Errorf("Year = %d, want 2026", res.Year)
		}
		if len(res.AvailableYears) != 2 || res.AvailableYears[0] != 2026 || res.AvailableYears[1] != 2025 {
			t.Errorf("AvailableYears = %v, want [2026 2025]", res.AvailableYears)
		}
		if len(res.Entries) != 2 {
			t.Fatalf("len(Entries) = %d, want 2", len(res.Entries))
		}
		if res.Entries[0].Rating == nil || *res.Entries[0].Rating != 4.5 || !res.Entries[0].Liked || !res.Entries[0].HasReview {
			t.Errorf("Entries[0] = %+v", res.Entries[0])
		}
		if res.Entries[1].Rating != nil || res.Entries[1].HasReview {
			t.Errorf("Entries[1] = %+v", res.Entries[1])
		}
	})

	t.Run("empty diary returns non-nil slices", func(t *testing.T) {
		mock.ExpectQuery(`SELECT DISTINCT YEAR\(COALESCE\(watched_at, DATE\(created_at\)\)\) AS y FROM user_media_logs WHERE user_id = \? AND watched = 1 ORDER BY y DESC`).
			WithArgs(int64(9)).
			WillReturnRows(sqlmock.NewRows([]string{"y"}))

		mock.ExpectQuery(`FROM user_media_logs WHERE user_id = \? AND watched = 1 ORDER BY COALESCE\(watched_at, DATE\(created_at\)\) DESC, id DESC LIMIT 500`).
			WithArgs(int64(9)).
			WillReturnRows(sqlmock.NewRows([]string{
				"id", "media_type", "media_slug", "title", "poster_url", "release_year",
				"watched_date", "rating", "liked", "has_review", "contains_spoiler", "review_text",
			}))

		res, err := store.Diary(ctx, 9, 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.AvailableYears == nil || len(res.AvailableYears) != 0 {
			t.Errorf("expected non-nil empty AvailableYears, got %#v", res.AvailableYears)
		}
		if res.Entries == nil || len(res.Entries) != 0 {
			t.Errorf("expected non-nil empty Entries, got %#v", res.Entries)
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestUserStore_DetailedStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewUserStore(db)
	ctx := context.Background()

	t.Run("all-time stats pick latest available year for activity and map decades", func(t *testing.T) {
		mock.ExpectQuery(`SELECT DISTINCT YEAR\(COALESCE\(watched_at, DATE\(created_at\)\)\) AS y FROM user_media_logs WHERE user_id = \? AND watched = 1 ORDER BY y DESC`).
			WithArgs(int64(7)).
			WillReturnRows(sqlmock.NewRows([]string{"y"}).AddRow(2025).AddRow(2024))

		mock.ExpectQuery(`FROM user_media_logs uml\s+LEFT JOIN films f`).
			WithArgs(int64(7)).
			WillReturnRows(sqlmock.NewRows([]string{"total_watched", "film_count", "series_count", "total_film_minutes", "average_rating"}).
				AddRow(10, 7, 3, 840, 4.1))

		mock.ExpectQuery(`UNION ALL`).
			WithArgs(int64(7), int64(7)).
			WillReturnRows(sqlmock.NewRows([]string{"slug", "name", "cnt", "avg_rating"}).
				AddRow("drama", "Drama", 6, 4.3).
				AddRow("sci-fi", "Sci-Fi", 4, 4.0))

		mock.ExpectQuery(`CASE WHEN uml\.release_year < 1980 THEN 1970 ELSE FLOOR\(uml\.release_year / 10\) \* 10 END AS decade`).
			WithArgs(int64(7)).
			WillReturnRows(sqlmock.NewRows([]string{"decade", "cnt"}).
				AddRow(2020, 5).
				AddRow(1970, 2))

		mock.ExpectQuery(`MONTH\(COALESCE\(watched_at, DATE\(created_at\)\)\) AS m`).
			WithArgs(int64(7), 2025).
			WillReturnRows(sqlmock.NewRows([]string{"m", "cnt"}).
				AddRow(1, 2).
				AddRow(12, 4))

		stats, err := store.DetailedStats(ctx, 7, 0, 2026)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stats.Year != 0 || stats.ActivityYear != 2025 {
			t.Errorf("Year=%d ActivityYear=%d, want 0 and 2025", stats.Year, stats.ActivityYear)
		}
		if stats.TotalWatched != 10 || stats.FilmCount != 7 || stats.SeriesCount != 3 || stats.TotalFilmMinutes != 840 || stats.AverageRating != 4.1 {
			t.Errorf("unexpected summary: %+v", stats)
		}
		if len(stats.TopGenres) != 2 || stats.TopGenres[0].Slug != "drama" {
			t.Errorf("TopGenres = %+v", stats.TopGenres)
		}
		if len(stats.Decades) != 2 || stats.Decades[0].Label != "2020-an" || stats.Decades[1].Decade != 1970 || stats.Decades[1].Label != "< 1980" {
			t.Errorf("Decades = %+v", stats.Decades)
		}
		if len(stats.MonthlyActivity) != 12 {
			t.Fatalf("len(MonthlyActivity) = %d, want 12", len(stats.MonthlyActivity))
		}
		if stats.MonthlyActivity[0].Month != 1 || stats.MonthlyActivity[0].Count != 2 || stats.MonthlyActivity[11].Month != 12 || stats.MonthlyActivity[11].Count != 4 || stats.MonthlyActivity[5].Count != 0 {
			t.Errorf("MonthlyActivity = %+v", stats.MonthlyActivity)
		}
	})

	t.Run("zero logs returns non-nil slices and 12 zeroed monthly buckets with currentYear", func(t *testing.T) {
		mock.ExpectQuery(`SELECT DISTINCT YEAR`).
			WithArgs(int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"y"}))

		mock.ExpectQuery(`FROM user_media_logs uml\s+LEFT JOIN films f`).
			WithArgs(int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"total_watched", "film_count", "series_count", "total_film_minutes", "average_rating"}).
				AddRow(0, 0, 0, 0, 0.0))

		mock.ExpectQuery(`UNION ALL`).
			WithArgs(int64(99), int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"slug", "name", "cnt", "avg_rating"}))

		mock.ExpectQuery(`CASE WHEN uml\.release_year < 1980`).
			WithArgs(int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"decade", "cnt"}))

		mock.ExpectQuery(`MONTH\(COALESCE\(watched_at, DATE\(created_at\)\)\) AS m`).
			WithArgs(int64(99), 2026).
			WillReturnRows(sqlmock.NewRows([]string{"m", "cnt"}))

		stats, err := store.DetailedStats(ctx, 99, 0, 2026)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stats.ActivityYear != 2026 {
			t.Errorf("ActivityYear = %d, want 2026", stats.ActivityYear)
		}
		if stats.AvailableYears == nil || stats.TopGenres == nil || stats.Decades == nil || stats.MonthlyActivity == nil {
			t.Errorf("expected all slices non-nil: %+v", stats)
		}
		if len(stats.MonthlyActivity) != 12 {
			t.Fatalf("len(MonthlyActivity) = %d, want 12", len(stats.MonthlyActivity))
		}
	})

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

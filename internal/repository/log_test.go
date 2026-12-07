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

func TestLogStore_UpsertAndGet(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	ctx := context.Background()
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)
	watchedAt := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	rating := 4.5

	mock.ExpectExec(`INSERT INTO user_media_logs`).
		WithArgs(
			int64(42), "film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024,
			true, true, sql.NullInt64{Int64: 9, Valid: true}, sql.NullString{String: "Epic!", Valid: true},
			false, sql.NullTime{Time: watchedAt, Valid: true},
		).
		WillReturnResult(sqlmock.NewResult(11, 1))

	rows := sqlmock.NewRows([]string{
		"id", "user_id", "media_type", "media_slug", "title", "poster_url", "release_year",
		"watched", "liked", "rating", "review_text", "contains_spoiler", "watched_at", "created_at", "updated_at",
	}).AddRow(
		11, 42, "film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024,
		true, true, int64(9), "Epic!", false, watchedAt, now, now,
	)
	mock.ExpectQuery(`SELECT .* FROM user_media_logs WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
		WithArgs(int64(42), "film", "dune-part-two").
		WillReturnRows(rows)

	saved, err := store.Upsert(ctx, domain.MediaLog{
		UserID:      42,
		MediaType:   "film",
		MediaSlug:   "dune-part-two",
		Title:       "Dune: Part Two",
		PosterURL:   "https://img/dune2.jpg",
		ReleaseYear: 2024,
		Watched:     true,
		Liked:       true,
		Rating:      &rating,
		ReviewText:  "Epic!",
		WatchedAt:   &watchedAt,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if saved.ID != 11 || saved.Rating == nil || *saved.Rating != 4.5 || saved.ReviewText != "Epic!" {
		t.Errorf("unexpected saved log: %+v", saved)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestLogStore_GetByUserAndMedia_NotFoundReturnsNil(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	mock.ExpectQuery(`SELECT .* FROM user_media_logs WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
		WithArgs(int64(42), "film", "missing").
		WillReturnRows(sqlmock.NewRows([]string{"id"}))

	got, err := store.GetByUserAndMedia(context.Background(), 42, "film", "missing")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("got %+v, want nil", got)
	}
}

func TestLogStore_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	mock.ExpectExec(`DELETE FROM user_media_logs WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
		WithArgs(int64(42), "film", "dune-part-two").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := store.Delete(context.Background(), 42, "film", "dune-part-two"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLogStore_GetMediaStats(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	mock.ExpectQuery(`FROM user_media_logs`).
		WithArgs("film", "dune-part-two").
		WillReturnRows(sqlmock.NewRows([]string{"watched_count", "liked_count", "rating_count", "average_rating"}).
			AddRow(20, 12, 15, 4.35))

	mock.ExpectQuery(`FROM user_media_logs`).
		WithArgs("film", "dune-part-two").
		WillReturnRows(sqlmock.NewRows([]string{"rating", "cnt"}).
			AddRow(9, 6).
			AddRow(10, 9))

	stats, err := store.GetMediaStats(context.Background(), "film", "dune-part-two")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if stats.WatchedCount != 20 || stats.LikedCount != 12 || stats.RatingCount != 15 || stats.AverageRating != 4.35 {
		t.Errorf("unexpected stats: %+v", stats)
	}
	if len(stats.RatingHistogram) != 10 {
		t.Fatalf("len(RatingHistogram) = %d, want 10", len(stats.RatingHistogram))
	}
	if stats.RatingHistogram[8].Rating != 4.5 || stats.RatingHistogram[8].Count != 6 {
		t.Errorf("bucket 8 = %+v, want {4.5 6}", stats.RatingHistogram[8])
	}
	if stats.RatingHistogram[9].Rating != 5.0 || stats.RatingHistogram[9].Count != 9 {
		t.Errorf("bucket 9 = %+v, want {5.0 9}", stats.RatingHistogram[9])
	}
}

func TestLogStore_ListMediaReviews(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

	rows := sqlmock.NewRows([]string{
		"id", "media_type", "media_slug", "title", "poster_url", "release_year",
		"watched", "liked", "rating", "review_text", "contains_spoiler", "watched_at",
		"created_at", "updated_at", "username", "display_name", "like_count", "liked_by_me",
	}).AddRow(
		11, "film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024,
		true, true, int64(10), "Breathtaking.", false, nil,
		now, now, "cinephile", "Cine Phile", 5, true,
	)

	mock.ExpectQuery(`ORDER BY like_count DESC, l\.created_at DESC LIMIT \? OFFSET \?`).
		WithArgs(int64(42), "film", "dune-part-two", 10, 0).
		WillReturnRows(rows)

	items, err := store.ListMediaReviews(context.Background(), "film", "dune-part-two", "popular", 42, 10, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].Author.Username != "cinephile" || items[0].LikeCount != 5 || !items[0].LikedByMe {
		t.Errorf("unexpected items: %+v", items)
	}
	if items[0].Rating == nil || *items[0].Rating != 5.0 {
		t.Errorf("Rating = %v, want 5.0", items[0].Rating)
	}
}

func TestLogStore_SetReviewLike(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	ctx := context.Background()

	t.Run("missing log returns ErrMediaNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT 1 FROM user_media_logs WHERE id = \?`).
			WithArgs(int64(999)).
			WillReturnRows(sqlmock.NewRows([]string{"1"}))

		_, err := store.SetReviewLike(ctx, 42, 999, true)
		if !errors.Is(err, domain.ErrMediaNotFound) {
			t.Fatalf("err = %v, want ErrMediaNotFound", err)
		}
	})

	t.Run("like inserts ignore and returns count", func(t *testing.T) {
		mock.ExpectQuery(`SELECT 1 FROM user_media_logs WHERE id = \?`).
			WithArgs(int64(11)).
			WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
		mock.ExpectExec(`INSERT IGNORE INTO review_likes`).
			WithArgs(int64(42), int64(11)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM review_likes WHERE log_id = \?`).
			WithArgs(int64(11)).
			WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(4))

		cnt, err := store.SetReviewLike(ctx, 42, 11, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cnt != 4 {
			t.Errorf("cnt = %d, want 4", cnt)
		}
	})

	t.Run("unlike deletes and returns count", func(t *testing.T) {
		mock.ExpectQuery(`SELECT 1 FROM user_media_logs WHERE id = \?`).
			WithArgs(int64(11)).
			WillReturnRows(sqlmock.NewRows([]string{"1"}).AddRow(1))
		mock.ExpectExec(`DELETE FROM review_likes WHERE user_id = \? AND log_id = \?`).
			WithArgs(int64(42), int64(11)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectQuery(`SELECT COUNT\(\*\) FROM review_likes WHERE log_id = \?`).
			WithArgs(int64(11)).
			WillReturnRows(sqlmock.NewRows([]string{"cnt"}).AddRow(3))

		cnt, err := store.SetReviewLike(ctx, 42, 11, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cnt != 3 {
			t.Errorf("cnt = %d, want 3", cnt)
		}
	})
}

func TestLogStore_MostLiked_ColdStartFallback(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewLogStore(db)
	ctx := context.Background()

	// Community returns 1 item, limit is 3 -> fallback queries 2 licensed films excluding dune-part-two.
	communityRows := sqlmock.NewRows([]string{
		"media_type", "media_slug", "title", "poster_url", "release_year",
		"liked_count", "watched_count", "average_rating",
	}).AddRow("film", "dune-part-two", "Dune: Part Two", "https://img/dune2.jpg", 2024, 15, 25, 4.6)

	mock.ExpectQuery(`FROM user_media_logs`).
		WithArgs(3).
		WillReturnRows(communityRows)

	fallbackRows := sqlmock.NewRows([]string{
		"slug", "title", "poster_url", "release_year", "vote_average",
	}).
		AddRow("interstellar", "Interstellar", "https://img/inter.jpg", 2014, 8.6).
		AddRow("parasite", "Parasite", "https://img/para.jpg", 2019, 8.5)

	mock.ExpectQuery(`FROM films`).
		WithArgs("dune-part-two", 2).
		WillReturnRows(fallbackRows)

	items, err := store.MostLiked(ctx, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("len(items) = %d, want 3", len(items))
	}
	if items[0].Source != "community" || items[0].MediaSlug != "dune-part-two" || items[0].LikedCount != 15 {
		t.Errorf("item[0] = %+v", items[0])
	}
	if items[1].Source != "catalog" || items[1].MediaSlug != "interstellar" || items[1].CatalogRating != 8.6 || items[1].AverageRating != 4.3 {
		t.Errorf("item[1] = %+v", items[1])
	}
	if items[2].Source != "catalog" || items[2].MediaSlug != "parasite" {
		t.Errorf("item[2] = %+v", items[2])
	}
}

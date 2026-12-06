package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/repository"
)

func TestHistoryStore_Upsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewHistoryStore(db)
	ctx := context.Background()

	mock.ExpectExec(`INSERT INTO watch_history`).
		WithArgs(int64(1), "film", "inception", "Inception", "https://example.com/poster.jpg", 120, 8880).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = store.Upsert(ctx, domain.WatchHistoryItem{
		UserID:          1,
		MediaType:       "film",
		MediaSlug:       "inception",
		Title:           "Inception",
		PosterURL:       "https://example.com/poster.jpg",
		ProgressSeconds: 120,
		DurationSeconds: 8880,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHistoryStore_List(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewHistoryStore(db)
	ctx := context.Background()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"user_id", "media_type", "media_slug", "title", "poster_url",
		"progress_seconds", "duration_seconds", "updated_at",
	}).AddRow(int64(1), "film", "inception", "Inception", "https://example.com/poster.jpg", 120, 8880, now)

	mock.ExpectQuery(`SELECT user_id, media_type, media_slug, title, COALESCE\(poster_url, ''\), progress_seconds, duration_seconds, updated_at FROM watch_history WHERE user_id = \? ORDER BY updated_at DESC LIMIT \?`).
		WithArgs(int64(1), 20).
		WillReturnRows(rows)

	items, err := store.List(ctx, 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].MediaSlug != "inception" || items[0].ProgressSeconds != 120 {
		t.Fatalf("got items %+v, want 1 item 'inception' with progress 120", items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

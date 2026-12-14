package repository_test

import (
	"context"
	"database/sql"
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

	mock.ExpectExec(`INSERT INTO watch_history.*season_number, episode_number`).
		WithArgs(int64(1), "series", "dark", "Dark", "https://example.com/poster.jpg", 120, 3600, 2, 5).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = store.Upsert(ctx, domain.WatchHistoryItem{
		UserID:          1,
		MediaType:       "series",
		MediaSlug:       "dark",
		Title:           "Dark",
		PosterURL:       "https://example.com/poster.jpg",
		ProgressSeconds: 120,
		DurationSeconds: 3600,
		SeasonNumber:    2,
		EpisodeNumber:   5,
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
		"progress_seconds", "duration_seconds", "season_number", "episode_number", "updated_at",
	}).AddRow(int64(1), "series", "dark", "Dark", "https://example.com/poster.jpg", 120, 3600, 2, 5, now)

	mock.ExpectQuery(`SELECT user_id, media_type, media_slug, title, COALESCE\(poster_url, ''\), progress_seconds, duration_seconds, season_number, episode_number, updated_at FROM watch_history WHERE user_id = \? ORDER BY updated_at DESC LIMIT \?`).
		WithArgs(int64(1), 20).
		WillReturnRows(rows)

	items, err := store.List(ctx, 1, 20)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(items) != 1 || items[0].MediaSlug != "dark" || items[0].ProgressSeconds != 120 || items[0].SeasonNumber != 2 || items[0].EpisodeNumber != 5 {
		t.Fatalf("got items %+v, want 1 item 'dark' S02E05 with progress 120", items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHistoryStore_Delete(t *testing.T) {
	ctx := context.Background()

	t.Run("deletes matching row", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()

		store := repository.NewHistoryStore(db)
		mock.ExpectExec(`DELETE FROM watch_history WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(int64(1), "film", "inception").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := store.Delete(ctx, 1, "film", "inception"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("idempotent when 0 rows affected", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()

		store := repository.NewHistoryStore(db)
		mock.ExpectExec(`DELETE FROM watch_history WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(int64(1), "film", "missing").
			WillReturnResult(sqlmock.NewResult(0, 0))

		if err := store.Delete(ctx, 1, "film", "missing"); err != nil {
			t.Fatalf("expected nil error on 0 rows affected, got: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}

func TestHistoryStore_GetByMedia(t *testing.T) {
	ctx := context.Background()

	t.Run("returns item when found", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()

		store := repository.NewHistoryStore(db)
		now := time.Now()
		rows := sqlmock.NewRows([]string{
			"user_id", "media_type", "media_slug", "title", "poster_url",
			"progress_seconds", "duration_seconds", "season_number", "episode_number", "updated_at",
		}).AddRow(int64(7), "series", "dark", "Dark", "https://example.com/dark.jpg", 450, 3200, 1, 3, now)

		mock.ExpectQuery(`SELECT user_id, media_type, media_slug, title, COALESCE\(poster_url, ''\), progress_seconds, duration_seconds, season_number, episode_number, updated_at FROM watch_history WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(int64(7), "series", "dark").
			WillReturnRows(rows)

		item, err := store.GetByMedia(ctx, 7, "series", "dark")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if item == nil || item.MediaSlug != "dark" || item.SeasonNumber != 1 || item.EpisodeNumber != 3 || item.ProgressSeconds != 450 {
			t.Fatalf("got %+v, want dark S01E03 progress 450", item)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("returns nil, nil on sql.ErrNoRows", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()

		store := repository.NewHistoryStore(db)
		mock.ExpectQuery(`SELECT user_id, media_type, media_slug, title, COALESCE\(poster_url, ''\), progress_seconds, duration_seconds, season_number, episode_number, updated_at FROM watch_history WHERE user_id = \? AND media_type = \? AND media_slug = \?`).
			WithArgs(int64(7), "series", "unknown").
			WillReturnError(sql.ErrNoRows)

		item, err := store.GetByMedia(ctx, 7, "series", "unknown")
		if err != nil {
			t.Fatalf("expected nil error on ErrNoRows, got: %v", err)
		}
		if item != nil {
			t.Fatalf("expected nil item on ErrNoRows, got: %+v", item)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}

func TestHistoryStore_UpsertEpisodeProgress(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewHistoryStore(db)
	ctx := context.Background()

	mock.ExpectExec(`INSERT INTO series_episode_progress .* ON DUPLICATE KEY UPDATE .* completed = GREATEST\(completed, VALUES\(completed\)\)`).
		WithArgs(int64(7), "dark", 1, 2, 1800, 3000, true).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = store.UpsertEpisodeProgress(ctx, 7, domain.EpisodeProgress{
		SeriesSlug:      "dark",
		SeasonNumber:    1,
		EpisodeNumber:   2,
		ProgressSeconds: 1800,
		DurationSeconds: 3000,
		Completed:       true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet expectations: %v", err)
	}
}

func TestHistoryStore_ListEpisodeProgress(t *testing.T) {
	ctx := context.Background()

	t.Run("returns ordered episodes", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()

		store := repository.NewHistoryStore(db)
		now := time.Now()
		rows := sqlmock.NewRows([]string{
			"series_slug", "season_number", "episode_number",
			"progress_seconds", "duration_seconds", "completed", "updated_at",
		}).
			AddRow("dark", 1, 1, 2900, 3000, true, now).
			AddRow("dark", 1, 2, 600, 3100, false, now)

		mock.ExpectQuery(`SELECT series_slug, season_number, episode_number, progress_seconds, duration_seconds, completed, updated_at FROM series_episode_progress WHERE user_id = \? AND series_slug = \? ORDER BY season_number ASC, episode_number ASC`).
			WithArgs(int64(7), "dark").
			WillReturnRows(rows)

		eps, err := store.ListEpisodeProgress(ctx, 7, "dark")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(eps) != 2 || !eps[0].Completed || eps[1].Completed || eps[1].EpisodeNumber != 2 {
			t.Fatalf("unexpected episodes: %+v", eps)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})

	t.Run("returns empty non-nil slice when 0 rows", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()

		store := repository.NewHistoryStore(db)
		rows := sqlmock.NewRows([]string{
			"series_slug", "season_number", "episode_number",
			"progress_seconds", "duration_seconds", "completed", "updated_at",
		})

		mock.ExpectQuery(`SELECT series_slug, season_number, episode_number, progress_seconds, duration_seconds, completed, updated_at FROM series_episode_progress WHERE user_id = \? AND series_slug = \? ORDER BY season_number ASC, episode_number ASC`).
			WithArgs(int64(7), "none").
			WillReturnRows(rows)

		eps, err := store.ListEpisodeProgress(ctx, 7, "none")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if eps == nil || len(eps) != 0 {
			t.Fatalf("expected empty non-nil slice, got: %#v", eps)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatalf("unmet expectations: %v", err)
		}
	})
}

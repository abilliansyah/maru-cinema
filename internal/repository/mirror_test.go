package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/repository"
)

func TestMirrorStore_List(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewMirrorStore(db)
	ctx := context.Background()
	now := time.Now().Truncate(time.Second)

	t.Run("lists mirrors ordered by is_active DESC, id ASC", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{
			"url", "is_active", "status", "status_code", "latency_ms", "last_check", "last_error",
		}).
			AddRow("https://z4.idlixku.com", true, "online", 200, int64(42), now, nil).
			AddRow("https://z3.idlixku.com", false, "offline", 503, int64(150), nil, "connection timeout")

		mock.ExpectQuery(`SELECT url, is_active, status, status_code, latency_ms, last_check, last_error FROM idlix_mirrors ORDER BY is_active DESC, id ASC`).
			WillReturnRows(rows)

		mirrors, err := store.List(ctx)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(mirrors) != 2 {
			t.Fatalf("got %d mirrors, want 2", len(mirrors))
		}
		if mirrors[0].URL != "https://z4.idlixku.com" || !mirrors[0].IsActive || mirrors[0].Status != "online" || mirrors[0].StatusCode != 200 || mirrors[0].LatencyMs != 42 {
			t.Errorf("unexpected first mirror: %+v", mirrors[0])
		}
		if !mirrors[0].LastCheck.Equal(now) || mirrors[0].LastError != "" {
			t.Errorf("unexpected first mirror nullable fields: %+v", mirrors[0])
		}
		if mirrors[1].URL != "https://z3.idlixku.com" || mirrors[1].IsActive || mirrors[1].LastError != "connection timeout" || !mirrors[1].LastCheck.IsZero() {
			t.Errorf("unexpected second mirror: %+v", mirrors[1])
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestMirrorStore_Upsert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewMirrorStore(db)
	ctx := context.Background()
	now := time.Now().Truncate(time.Second)

	t.Run("inserts or updates mirror health", func(t *testing.T) {
		mock.ExpectExec(`INSERT INTO idlix_mirrors`).
			WithArgs(
				"https://z4.idlixku.com",
				true,
				"online",
				200,
				int64(35),
				sql.NullTime{Time: now, Valid: true},
				sql.NullString{Valid: false},
			).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := store.Upsert(ctx, repository.MirrorRecord{
			URL:        "https://z4.idlixku.com",
			IsActive:   true,
			Status:     "online",
			StatusCode: 200,
			LatencyMs:  35,
			LastCheck:  now,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestMirrorStore_SetActive(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewMirrorStore(db)
	ctx := context.Background()

	t.Run("clears previous active and sets target active in transaction", func(t *testing.T) {
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE idlix_mirrors SET is_active = FALSE WHERE is_active = TRUE`).
			WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`INSERT INTO idlix_mirrors \(url, is_active\) VALUES \(\?, TRUE\) ON DUPLICATE KEY UPDATE is_active = TRUE`).
			WithArgs("https://z5.idlixku.com").
			WillReturnResult(sqlmock.NewResult(2, 1))
		mock.ExpectCommit()

		if err := store.SetActive(ctx, "https://z5.idlixku.com"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("rolls back on failure", func(t *testing.T) {
		dbErr := errors.New("update failed")
		mock.ExpectBegin()
		mock.ExpectExec(`UPDATE idlix_mirrors SET is_active = FALSE WHERE is_active = TRUE`).
			WillReturnError(dbErr)
		mock.ExpectRollback()

		err := store.SetActive(ctx, "https://z5.idlixku.com")
		if !errors.Is(err, dbErr) {
			t.Fatalf("got error %v, want %v", err, dbErr)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestMirrorStore_Delete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewMirrorStore(db)
	ctx := context.Background()

	t.Run("deletes mirror by url", func(t *testing.T) {
		mock.ExpectExec(`DELETE FROM idlix_mirrors WHERE url = \?`).
			WithArgs("https://z3.idlixku.com").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := store.Delete(ctx, "https://z3.idlixku.com"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

package repository_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/repository"
)

func TestSettingsStore_GetSetting(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSettingsStore(db)
	ctx := context.Background()

	t.Run("returns setting value when key exists", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"setting_value"}).AddRow("session=abc123")
		mock.ExpectQuery(`SELECT setting_value FROM app_settings WHERE setting_key = \?`).
			WithArgs("idlix_cookies").
			WillReturnRows(rows)

		val, err := store.GetSetting(ctx, "idlix_cookies")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if val != "session=abc123" {
			t.Errorf("got %q, want %q", val, "session=abc123")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns empty string and nil error on sql.ErrNoRows", func(t *testing.T) {
		mock.ExpectQuery(`SELECT setting_value FROM app_settings WHERE setting_key = \?`).
			WithArgs("missing_key").
			WillReturnError(sql.ErrNoRows)

		val, err := store.GetSetting(ctx, "missing_key")
		if err != nil {
			t.Fatalf("expected nil error on ErrNoRows, got: %v", err)
		}
		if val != "" {
			t.Errorf("got %q, want empty string", val)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns error on query failure", func(t *testing.T) {
		dbErr := errors.New("connection lost")
		mock.ExpectQuery(`SELECT setting_value FROM app_settings WHERE setting_key = \?`).
			WithArgs("idlix_cookies").
			WillReturnError(dbErr)

		_, err := store.GetSetting(ctx, "idlix_cookies")
		if !errors.Is(err, dbErr) {
			t.Fatalf("got error %v, want %v", err, dbErr)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestSettingsStore_SetSetting(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSettingsStore(db)
	ctx := context.Background()

	t.Run("upserts setting value", func(t *testing.T) {
		mock.ExpectExec(`INSERT INTO app_settings \(setting_key, setting_value\) VALUES \(\?, \?\) ON DUPLICATE KEY UPDATE setting_value = VALUES\(setting_value\)`).
			WithArgs("idlix_cookies", "a=1; b=2").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := store.SetSetting(ctx, "idlix_cookies", "a=1; b=2"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns error on exec failure", func(t *testing.T) {
		dbErr := errors.New("write failed")
		mock.ExpectExec(`INSERT INTO app_settings \(setting_key, setting_value\) VALUES \(\?, \?\) ON DUPLICATE KEY UPDATE setting_value = VALUES\(setting_value\)`).
			WithArgs("idlix_cookies", "a=1").
			WillReturnError(dbErr)

		err := store.SetSetting(ctx, "idlix_cookies", "a=1")
		if !errors.Is(err, dbErr) {
			t.Fatalf("got error %v, want %v", err, dbErr)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestSettingsStore_DeleteSetting(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSettingsStore(db)
	ctx := context.Background()

	t.Run("deletes setting by key", func(t *testing.T) {
		mock.ExpectExec(`DELETE FROM app_settings WHERE setting_key = \?`).
			WithArgs("idlix_cookies").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := store.DeleteSetting(ctx, "idlix_cookies"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("returns error on exec failure", func(t *testing.T) {
		dbErr := errors.New("delete failed")
		mock.ExpectExec(`DELETE FROM app_settings WHERE setting_key = \?`).
			WithArgs("idlix_cookies").
			WillReturnError(dbErr)

		err := store.DeleteSetting(ctx, "idlix_cookies")
		if !errors.Is(err, dbErr) {
			t.Fatalf("got error %v, want %v", err, dbErr)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

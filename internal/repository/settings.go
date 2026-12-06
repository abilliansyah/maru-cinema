package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// SettingsStore is a MySQL-backed repository for key-value application settings.
type SettingsStore struct {
	db *sql.DB
}

// NewSettingsStore constructs a SettingsStore.
func NewSettingsStore(db *sql.DB) *SettingsStore {
	return &SettingsStore{db: db}
}

// GetSetting retrieves the setting value for key, returning "" and nil if not found.
func (s *SettingsStore) GetSetting(ctx context.Context, key string) (string, error) {
	const query = `SELECT setting_value FROM app_settings WHERE setting_key = ?`

	var val string
	err := s.db.QueryRowContext(ctx, query, key).Scan(&val)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("getting setting %q: %w", key, err)
	}
	return val, nil
}

// SetSetting inserts or updates the setting value for key.
func (s *SettingsStore) SetSetting(ctx context.Context, key, val string) error {
	const query = `
		INSERT INTO app_settings (setting_key, setting_value)
		VALUES (?, ?)
		ON DUPLICATE KEY UPDATE setting_value = VALUES(setting_value)`

	if _, err := s.db.ExecContext(ctx, query, key, val); err != nil {
		return fmt.Errorf("setting %q: %w", key, err)
	}
	return nil
}

// DeleteSetting removes the setting for key.
func (s *SettingsStore) DeleteSetting(ctx context.Context, key string) error {
	const query = `DELETE FROM app_settings WHERE setting_key = ?`

	if _, err := s.db.ExecContext(ctx, query, key); err != nil {
		return fmt.Errorf("deleting setting %q: %w", key, err)
	}
	return nil
}

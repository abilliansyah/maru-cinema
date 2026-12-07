package config_test

import (
	"os"
	"testing"

	"github.com/abilliansyah/film-api/internal/config"
)

func TestLoadFromEnv_RequiresMandatoryFields(t *testing.T) {
	// Clear relevant env vars
	os.Unsetenv("MYSQL_DSN")
	os.Unsetenv("JWT_SECRET")
	os.Unsetenv("ADMIN_KEY")

	// Missing MYSQL_DSN
	_, err := config.LoadFromEnv()
	if err == nil {
		t.Fatal("expected error when MYSQL_DSN is missing, got nil")
	}

	// Missing JWT_SECRET
	os.Setenv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/db")
	defer os.Unsetenv("MYSQL_DSN")

	_, err = config.LoadFromEnv()
	if err == nil {
		t.Fatal("expected error when JWT_SECRET is missing, got nil")
	}

	// Missing ADMIN_KEY
	os.Setenv("JWT_SECRET", "super-secret-jwt-key")
	defer os.Unsetenv("JWT_SECRET")

	_, err = config.LoadFromEnv()
	if err == nil {
		t.Fatal("expected error when ADMIN_KEY is missing, got nil")
	}

	// All provided
	os.Setenv("ADMIN_KEY", "super-secret-admin-key")
	defer os.Unsetenv("ADMIN_KEY")

	cfg, err := config.LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error when all required vars provided: %v", err)
	}

	if cfg.AdminKey != "super-secret-admin-key" {
		t.Errorf("expected AdminKey %q, got %q", "super-secret-admin-key", cfg.AdminKey)
	}
}

func TestLoad_ReadsDotEnv(t *testing.T) {
	// Clear in-memory env vars so Load() picks up .env file
	os.Unsetenv("MYSQL_DSN")
	os.Unsetenv("JWT_SECRET")
	os.Unsetenv("ADMIN_KEY")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected Load() to succeed reading .env file, got error: %v", err)
	}

	if cfg.AdminKey == "" {
		t.Error("expected AdminKey to be populated from .env file")
	}
}

func TestLoadFromEnv_SyncIntervalHours(t *testing.T) {
	t.Setenv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/db")
	t.Setenv("JWT_SECRET", "super-secret-jwt-key")
	t.Setenv("ADMIN_KEY", "super-secret-admin-key")

	tests := []struct {
		name  string
		value string
		set   bool
		want  int
	}{
		{name: "unset defaults to 6", set: false, want: 6},
		{name: "empty defaults to 6", set: true, value: "", want: 6},
		{name: "zero disables auto sync", set: true, value: "0", want: 0},
		{name: "positive integer parsed", set: true, value: "12", want: 12},
		{name: "negative falls back to 6", set: true, value: "-3", want: 6},
		{name: "invalid falls back to 6", set: true, value: "abc", want: 6},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.set {
				t.Setenv("SYNC_INTERVAL_HOURS", tc.value)
			} else {
				os.Unsetenv("SYNC_INTERVAL_HOURS")
			}

			cfg, err := config.LoadFromEnv()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if cfg.SyncIntervalHours != tc.want {
				t.Errorf("SyncIntervalHours = %d, want %d", cfg.SyncIntervalHours, tc.want)
			}
		})
	}
}

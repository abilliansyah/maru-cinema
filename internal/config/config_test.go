package config_test

import (
	"os"
	"testing"

	"github.com/abilliansyah/film-api/internal/config"
)

func TestLoadFromEnv_RequiresMandatoryFields(t *testing.T) {
	os.Unsetenv("MYSQL_DSN")
	os.Unsetenv("ADMIN_KEY")

	// Missing MYSQL_DSN
	if _, err := config.LoadFromEnv(); err == nil {
		t.Fatal("expected error when MYSQL_DSN is missing, got nil")
	}

	// Missing ADMIN_KEY
	t.Setenv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/db")
	if _, err := config.LoadFromEnv(); err == nil {
		t.Fatal("expected error when ADMIN_KEY is missing, got nil")
	}

	// All provided
	t.Setenv("ADMIN_KEY", "super-secret-admin-key")
	cfg, err := config.LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error when all required vars provided: %v", err)
	}
	if cfg.AdminKey != "super-secret-admin-key" {
		t.Errorf("expected AdminKey %q, got %q", "super-secret-admin-key", cfg.AdminKey)
	}
}

func TestLoadFromEnv_NoJWTRequired(t *testing.T) {
	os.Unsetenv("JWT_SECRET")
	t.Setenv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/db")
	t.Setenv("ADMIN_KEY", "super-secret-admin-key")

	if _, err := config.LoadFromEnv(); err != nil {
		t.Fatalf("expected no error when only MYSQL_DSN and ADMIN_KEY are set, got: %v", err)
	}
}

func TestLoadFromEnv_MailDefaults(t *testing.T) {
	t.Setenv("MYSQL_DSN", "user:pass@tcp(localhost:3306)/db")
	t.Setenv("ADMIN_KEY", "super-secret-admin-key")
	os.Unsetenv("SMTP_HOST")
	os.Unsetenv("SMTP_PORT")
	os.Unsetenv("SMTP_USER")
	os.Unsetenv("SMTP_PASS")
	os.Unsetenv("MAIL_FROM")
	os.Unsetenv("APP_BASE_URL")
	os.Unsetenv("COOKIE_SECURE")

	cfg, err := config.LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.SMTPHost != "localhost" {
		t.Errorf("SMTPHost = %q, want %q", cfg.SMTPHost, "localhost")
	}
	if cfg.SMTPPort != 1025 {
		t.Errorf("SMTPPort = %d, want %d", cfg.SMTPPort, 1025)
	}
	if cfg.SMTPUser != "" {
		t.Errorf("SMTPUser = %q, want empty", cfg.SMTPUser)
	}
	if cfg.SMTPPass != "" {
		t.Errorf("SMTPPass = %q, want empty", cfg.SMTPPass)
	}
	if cfg.MailFrom != "MARU Cinema <no-reply@maru.local>" {
		t.Errorf("MailFrom = %q, want %q", cfg.MailFrom, "MARU Cinema <no-reply@maru.local>")
	}
	if cfg.AppBaseURL != "http://localhost:3000" {
		t.Errorf("AppBaseURL = %q, want %q", cfg.AppBaseURL, "http://localhost:3000")
	}
	if cfg.CookieSecure {
		t.Errorf("CookieSecure = true, want false")
	}

	// Custom values including COOKIE_SECURE=true
	t.Setenv("SMTP_HOST", "smtp.mailtrap.io")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USER", "user1")
	t.Setenv("SMTP_PASS", "pass1")
	t.Setenv("MAIL_FROM", "MARU <noreply@maru.id>")
	t.Setenv("APP_BASE_URL", "https://maru.id")
	t.Setenv("COOKIE_SECURE", "true")

	cfg, err = config.LoadFromEnv()
	if err != nil {
		t.Fatalf("unexpected error with custom mail config: %v", err)
	}
	if cfg.SMTPHost != "smtp.mailtrap.io" || cfg.SMTPPort != 587 || cfg.SMTPUser != "user1" || cfg.SMTPPass != "pass1" {
		t.Errorf("unexpected SMTP fields: %+v", cfg)
	}
	if cfg.MailFrom != "MARU <noreply@maru.id>" || cfg.AppBaseURL != "https://maru.id" || !cfg.CookieSecure {
		t.Errorf("unexpected mail/cookie fields: %+v", cfg)
	}
}

func TestLoad_ReadsDotEnv(t *testing.T) {
	// Clear in-memory env vars so Load() picks up .env file
	os.Unsetenv("MYSQL_DSN")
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

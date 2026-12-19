// Package config reads runtime configuration from the environment.
// It is infrastructure: nothing inner depends on it, and it knows no business rules.
package config

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"
)

// Config holds all runtime settings.
type Config struct {
    Addr              string
    MySQLDSN          string
    AdminKey          string
    AllowedOrigins    []string
    SyncIntervalHours int
    SMTPHost          string
    SMTPPort          int
    SMTPUser          string
    SMTPPass          string
    MailFrom          string
    AppBaseURL        string
    CookieSecure      bool
    SolverURL         string
    DisableAutoSolver bool
    SyncAutoSolver    bool
    IDLIXProxyURL     string
    IDLIXUserAgent    string
}

// Load reads configuration by first attempting to load .env files if present,
// then parsing environment variables via LoadFromEnv.
func Load() (Config, error) {
    loadDotEnv(".env", "../.env", "../../.env")
    return LoadFromEnv()
}

// LoadFromEnv reads configuration directly from environment variables,
// enforcing required fields and applying safe defaults without disk side-effects.
func LoadFromEnv() (Config, error) {
    cfg := Config{
        Addr:              env("ADDR", ":8080"),
        MySQLDSN:          os.Getenv("MYSQL_DSN"),
        AdminKey:          os.Getenv("ADMIN_KEY"),
        AllowedOrigins:    splitAndTrim(env("ALLOWED_ORIGINS", "http://localhost:3000")),
        SyncIntervalHours: parseNonNegativeIntEnv("SYNC_INTERVAL_HOURS", 6),
        SMTPHost:          env("SMTP_HOST", "localhost"),
        SMTPPort:          parsePositiveIntEnv("SMTP_PORT", 1025),
        SMTPUser:          strings.TrimSpace(os.Getenv("SMTP_USER")),
        SMTPPass:          os.Getenv("SMTP_PASS"),
        MailFrom:          env("MAIL_FROM", "MARU Cinema <no-reply@maru.local>"),
        AppBaseURL:        env("APP_BASE_URL", "http://localhost:3000"),
        CookieSecure:      strings.TrimSpace(os.Getenv("COOKIE_SECURE")) == "true",
        SolverURL:         strings.TrimSpace(os.Getenv("SOLVER_URL")),
        DisableAutoSolver: strings.TrimSpace(os.Getenv("IDLIX_DISABLE_AUTO_SOLVER")) == "true",
        SyncAutoSolver:    strings.TrimSpace(os.Getenv("IDLIX_SYNC_AUTO_SOLVER")) == "true",
        IDLIXProxyURL:     firstNonEmptyEnv("IDLIX_PROXY_URL", "PROXY_URL"),
        IDLIXUserAgent:    strings.TrimSpace(os.Getenv("IDLIX_USER_AGENT")),
    }
    if cfg.MySQLDSN == "" {
        return Config{}, fmt.Errorf("MYSQL_DSN is required")
    }
    if cfg.AdminKey == "" {
        return Config{}, fmt.Errorf("ADMIN_KEY is required")
    }
    return cfg, nil
}

// loadDotEnv reads key=value pairs from the first existing file among filenames
// and populates os environment variables that are not already set.
func loadDotEnv(filenames ...string) {
    for _, filename := range filenames {
        f, err := os.Open(filename)
        if err != nil {
            continue
        }
        defer f.Close()

        scanner := bufio.NewScanner(f)
        for scanner.Scan() {
            line := strings.TrimSpace(scanner.Text())
            if line == "" || strings.HasPrefix(line, "#") {
                continue
            }
            parts := strings.SplitN(line, "=", 2)
            if len(parts) != 2 {
                continue
            }
            key := strings.TrimSpace(parts[0])
            val := strings.TrimSpace(parts[1])
            if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
                val = val[1 : len(val)-1]
            }
            if os.Getenv(key) == "" {
                _ = os.Setenv(key, val)
            }
        }
        return
    }
}

func env(key, fallback string) string {
    if v := strings.TrimSpace(os.Getenv(key)); v != "" {
        return v
    }
    return fallback
}

func splitAndTrim(csv string) []string {
    parts := strings.Split(csv, ",")
    out := make([]string, 0, len(parts))
    for _, p := range parts {
        if trimmed := strings.TrimSpace(p); trimmed != "" {
            out = append(out, trimmed)
        }
    }
    return out
}

func parseNonNegativeIntEnv(key string, fallback int) int {
    raw := strings.TrimSpace(os.Getenv(key))
    if raw == "" {
        return fallback
    }
    v, err := strconv.Atoi(raw)
    if err != nil || v < 0 {
        return fallback
    }
    return v
}

func parsePositiveIntEnv(key string, fallback int) int {
    raw := strings.TrimSpace(os.Getenv(key))
    if raw == "" {
        return fallback
    }
    v, err := strconv.Atoi(raw)
    if err != nil || v <= 0 {
        return fallback
    }
    return v
}

func firstNonEmptyEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}
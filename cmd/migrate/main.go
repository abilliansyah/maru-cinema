package main

import (
	"context"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/abilliansyah/film-api/internal/config"
)

func main() {
	statusFlag := flag.Bool("status", false, "Print migration status without applying")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Enable multiStatements=true for running SQL scripts with multiple statements
	dsn := cfg.MySQLDSN
	if !strings.Contains(dsn, "multiStatements=") {
		if strings.Contains(dsn, "?") {
			dsn += "&multiStatements=true"
		} else {
			dsn += "?multiStatements=true"
		}
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		slog.Error("database unreachable", "error", err)
		os.Exit(1)
	}

	if err := ensureMigrationTable(ctx, db); err != nil {
		slog.Error("failed to ensure schema_migrations table", "error", err)
		os.Exit(1)
	}

	files, err := loadMigrationFiles("migrations")
	if err != nil {
		slog.Error("failed to load migration files", "error", err)
		os.Exit(1)
	}

	applied, err := getAppliedMigrations(ctx, db)
	if err != nil {
		slog.Error("failed to read applied migrations", "error", err)
		os.Exit(1)
	}

	if *statusFlag {
		printStatus(files, applied)
		return
	}

	appliedCount := 0
	for _, f := range files {
		if applied[f.Name] {
			continue
		}

		slog.Info("applying migration", "file", f.Name)
		content, err := os.ReadFile(f.Path)
		if err != nil {
			slog.Error("failed to read migration file", "file", f.Name, "error", err)
			os.Exit(1)
		}

		if _, err := db.ExecContext(ctx, string(content)); err != nil {
			slog.Error("migration failed", "file", f.Name, "error", err)
			os.Exit(1)
		}

		if _, err := db.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES (?)", f.Name); err != nil {
			slog.Error("failed to record migration", "file", f.Name, "error", err)
			os.Exit(1)
		}

		slog.Info("migration applied successfully", "file", f.Name)
		appliedCount++
	}

	if appliedCount == 0 {
		slog.Info("database schema is up to date, no migrations to apply")
	} else {
		slog.Info("all pending migrations applied successfully", "applied_count", appliedCount)
	}
}

type migrationFile struct {
	Name string
	Path string
}

func ensureMigrationTable(ctx context.Context, db *sql.DB) error {
	const query = `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;`
	_, err := db.ExecContext(ctx, query)
	return err
}

func loadMigrationFiles(dir string) ([]migrationFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []migrationFile
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".sql") && !strings.Contains(name, "down") {
			files = append(files, migrationFile{
				Name: name,
				Path: filepath.Join(dir, name),
			})
		}
	}

	sort.Slice(files, func(i, j int) bool {
		return files[i].Name < files[j].Name
	})

	return files, nil
}

func getAppliedMigrations(ctx context.Context, db *sql.DB) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

func printStatus(files []migrationFile, applied map[string]bool) {
	fmt.Println("Database Migration Status:")
	fmt.Println("-------------------------------------------")
	for _, f := range files {
		status := "[PENDING]"
		if applied[f.Name] {
			status = "[APPLIED]"
		}
		fmt.Printf("  %s %s\n", status, f.Name)
	}
	fmt.Println("-------------------------------------------")
}

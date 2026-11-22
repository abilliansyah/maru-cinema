package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"

	"github.com/abilliansyah/film-api/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		return fmt.Errorf("opening database: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}

	log.Println("✓ Connected to MySQL")

	// Check tables using safe whitelist validation
	tables := []string{"users", "films", "genres", "film_genres", "watchlist_items"}
	allowedTables := map[string]bool{
		"users":           true,
		"films":           true,
		"genres":          true,
		"film_genres":     true,
		"watchlist_items": true,
	}

	for _, table := range tables {
		if !allowedTables[table] {
			continue
		}
		var count int
		query := fmt.Sprintf("SELECT COUNT(*) FROM `%s`", table)
		if err := db.QueryRow(query).Scan(&count); err != nil {
			return fmt.Errorf("checking table %s: %w", table, err)
		}
		log.Printf("✓ Table %s: %d rows", table, count)
	}

	// Check published films
	var publishedCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM films WHERE published_at IS NOT NULL").Scan(&publishedCount); err != nil {
		return fmt.Errorf("counting published films: %w", err)
	}
	log.Printf("✓ Published films: %d", publishedCount)

	// List all films with genres
	log.Println("\n📽️  Films in database:")
	rows, err := db.Query(`
		SELECT 
			f.slug,
			f.title,
			f.release_year,
			COALESCE(GROUP_CONCAT(g.name ORDER BY g.name SEPARATOR ', '), '') as genres
		FROM films f
		LEFT JOIN film_genres fg ON f.id = fg.film_id
		LEFT JOIN genres g ON fg.genre_id = g.id
		WHERE f.published_at IS NOT NULL
		GROUP BY f.id
		ORDER BY f.release_year DESC
	`)
	if err != nil {
		return fmt.Errorf("querying films: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var slug, title, genres string
		var year int
		if err := rows.Scan(&slug, &title, &year, &genres); err != nil {
			return fmt.Errorf("scanning film: %w", err)
		}
		log.Printf("  - %s (%d) [%s] - /%s", title, year, genres, slug)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterating films: %w", err)
	}

	log.Println("\n✅ Database verification complete!")
	return nil
}

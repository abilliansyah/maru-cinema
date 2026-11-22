package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/repository"
)

func TestWatchlistStore_Add(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewWatchlistStore(db)
	ctx := context.Background()
	now := time.Now()

	t.Run("successfully adds item", func(t *testing.T) {
		mock.ExpectExec(`INSERT INTO watchlist_items \(user_id, film_id, added_at\) VALUES \(\?, \?, \?\)`).
			WithArgs(int64(1), int64(100), now).
			WillReturnResult(sqlmock.NewResult(1, 1))

		err := store.Add(ctx, 1, 100, now)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestWatchlistStore_Remove(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewWatchlistStore(db)
	ctx := context.Background()

	t.Run("successfully removes item", func(t *testing.T) {
		mock.ExpectExec(`DELETE FROM watchlist_items WHERE user_id = \? AND film_id = \?`).
			WithArgs(int64(1), int64(100)).
			WillReturnResult(sqlmock.NewResult(0, 1))

		err := store.Remove(ctx, 1, 100)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("removing non-existent item returns ErrNotInWatchlist", func(t *testing.T) {
		mock.ExpectExec(`DELETE FROM watchlist_items WHERE user_id = \? AND film_id = \?`).
			WithArgs(int64(1), int64(999)).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := store.Remove(ctx, 1, 999)
		if !errors.Is(err, domain.ErrNotInWatchlist) {
			t.Errorf("got error %v, want ErrNotInWatchlist", err)
		}
	})
}

func TestWatchlistStore_List(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewWatchlistStore(db)
	ctx := context.Background()

	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "slug", "title", "synopsis", "poster_url", "trailer_url", "stream_url",
		"release_year", "runtime_min", "vote_average", "licensed", "published_at",
	}).AddRow(1, "matrix", "The Matrix", "Reality is a simulation", "poster.jpg", "", "stream.m3u8", 1999, 136, 8.7, true, now)

	mock.ExpectQuery(`SELECT f\.id, f\.slug, f\.title, f\.synopsis, f\.poster_url, f\.trailer_url, f\.stream_url, f\.release_year, f\.runtime_min, COALESCE\(f\.vote_average, 7\.5\), f\.licensed, f\.published_at FROM watchlist_items wi JOIN films f ON f\.id = wi\.film_id WHERE wi\.user_id = \? ORDER BY wi\.added_at DESC`).
		WithArgs(int64(1)).
		WillReturnRows(rows)

	films, err := store.List(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(films) != 1 || films[0].Title != "The Matrix" {
		t.Errorf("got films %+v, want 1 film 'The Matrix'", films)
	}
}

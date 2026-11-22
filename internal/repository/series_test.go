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

func TestSeriesStore_BySlug(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	t.Run("found series returns series with genres", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		seriesRows := sqlmock.NewRows([]string{
			"id", "idlix_id", "slug", "title", "original_title", "overview", "poster_path", "backdrop_path",
			"first_air_date", "first_air_year", "number_of_seasons", "number_of_episodes",
			"vote_average", "trailer_url", "stream_url", "licensed", "published_at",
		}).AddRow(1, "idlix-123", "breaking-bad", "Breaking Bad", "Breaking Bad", "A high school chemistry teacher...", "/poster.jpg", "/backdrop.jpg",
			"2008-01-20", 2008, 5, 62, 9.5, "trailer.mp4", "stream.m3u8", true, now)

		mock.ExpectQuery(`SELECT id, idlix_id, slug, title, original_title, overview, poster_path, backdrop_path, first_air_date, first_air_year, number_of_seasons, number_of_episodes, vote_average, trailer_url, stream_url, licensed, published_at FROM series WHERE slug = \?`).
			WithArgs("breaking-bad").
			WillReturnRows(seriesRows)

		genreRows := sqlmock.NewRows([]string{"id", "name", "slug"}).
			AddRow(1, "Crime", "crime").
			AddRow(2, "Drama", "drama")

		mock.ExpectQuery(`SELECT g\.id, g\.name, g\.slug FROM genres g JOIN series_genres sg ON g\.id = sg\.genre_id WHERE sg\.series_id = \? ORDER BY g\.name ASC`).
			WithArgs(int64(1)).
			WillReturnRows(genreRows)

		ser, err := store.BySlug(ctx, "breaking-bad")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ser.Title != "Breaking Bad" {
			t.Errorf("got title %q, want Breaking Bad", ser.Title)
		}
		if len(ser.Genres) != 2 {
			t.Errorf("got %d genres, want 2", len(ser.Genres))
		}
	})

	t.Run("not found returns ErrSeriesNotFound", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		mock.ExpectQuery(`SELECT id, idlix_id, slug, title, original_title, overview, poster_path, backdrop_path, first_air_date, first_air_year, number_of_seasons, number_of_episodes, vote_average, trailer_url, stream_url, licensed, published_at FROM series WHERE slug = \?`).
			WithArgs("unknown").
			WillReturnRows(sqlmock.NewRows([]string{"id"}))

		_, err = store.BySlug(ctx, "unknown")
		if !errors.Is(err, domain.ErrSeriesNotFound) {
			t.Errorf("got error %v, want ErrSeriesNotFound", err)
		}
	})
}

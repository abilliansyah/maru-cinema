package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/repository"
	"github.com/abilliansyah/film-api/internal/service"
)

func TestFilmStore_BySlug(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewFilmStore(db)
	ctx := context.Background()
	now := time.Now()

	t.Run("found film loads film and its genres", func(t *testing.T) {
		filmRows := sqlmock.NewRows([]string{
			"id", "slug", "title", "synopsis", "poster_url", "trailer_url", "stream_url",
			"release_year", "runtime_min", "vote_average", "licensed", "published_at",
		}).AddRow(1, "interstellar", "Interstellar", "Mankind was born on Earth...", "poster.jpg", "trailer.mp4", "stream.m3u8", 2014, 169, 8.6, true, now)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE slug = \?`).
			WithArgs("interstellar").
			WillReturnRows(filmRows)

		genreRows := sqlmock.NewRows([]string{"id", "slug", "name"}).
			AddRow(1, "sci-fi", "Sci-Fi").
			AddRow(2, "drama", "Drama")

		mock.ExpectQuery(`SELECT g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id = \? ORDER BY g\.name`).
			WithArgs(int64(1)).
			WillReturnRows(genreRows)

		f, err := store.BySlug(ctx, "interstellar")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if f.Title != "Interstellar" {
			t.Errorf("got title %q, want Interstellar", f.Title)
		}
		if len(f.Genres) != 2 {
			t.Errorf("got %d genres, want 2", len(f.Genres))
		}
	})

	t.Run("not found returns ErrFilmNotFound", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE slug = \?`).
			WithArgs("unknown").
			WillReturnRows(sqlmock.NewRows([]string{"id"}))

		_, err := store.BySlug(ctx, "unknown")
		if !errors.Is(err, domain.ErrFilmNotFound) {
			t.Errorf("got error %v, want ErrFilmNotFound", err)
		}
	})
}

func TestFilmStore_List(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewFilmStore(db)
	ctx := context.Background()
	now := time.Now()

	t.Run("lists films with batch genre loading", func(t *testing.T) {
		filmRows := sqlmock.NewRows([]string{
			"id", "slug", "title", "synopsis", "poster_url", "trailer_url", "stream_url",
			"release_year", "runtime_min", "vote_average", "licensed", "published_at",
		}).
			AddRow(1, "film-1", "Film 1", "Synopsis 1", "p1.jpg", "", "s1.m3u8", 2023, 120, 7.5, true, now).
			AddRow(2, "film-2", "Film 2", "Synopsis 2", "p2.jpg", "", "s2.m3u8", 2022, 110, 8.0, true, now)

		mock.ExpectQuery(`SELECT f\.id, f\.slug, f\.title, f\.synopsis, f\.poster_url, f\.trailer_url, f\.stream_url, f\.release_year, f\.runtime_min, COALESCE\(f\.vote_average, 7\.5\), f\.licensed, f\.published_at FROM films f ORDER BY f\.release_year DESC, f\.published_at DESC LIMIT \? OFFSET \?`).
			WithArgs(20, 0).
			WillReturnRows(filmRows)

		genreRows := sqlmock.NewRows([]string{"film_id", "id", "slug", "name"}).
			AddRow(1, 10, "action", "Action").
			AddRow(2, 20, "comedy", "Comedy")

		mock.ExpectQuery(`SELECT fg\.film_id, g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id IN \(\?,\?\) ORDER BY g\.name`).
			WithArgs(int64(1), int64(2)).
			WillReturnRows(genreRows)

		films, err := store.List(ctx, service.FilmFilter{Limit: 20})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 2 {
			t.Fatalf("got %d films, want 2", len(films))
		}
		if len(films[0].Genres) != 1 || films[0].Genres[0].Name != "Action" {
			t.Errorf("expected Film 1 to have Action genre, got %+v", films[0].Genres)
		}
		if len(films[1].Genres) != 1 || films[1].Genres[0].Name != "Comedy" {
			t.Errorf("expected Film 2 to have Comedy genre, got %+v", films[1].Genres)
		}
	})
}

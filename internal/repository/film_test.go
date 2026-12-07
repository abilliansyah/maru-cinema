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

		mock.ExpectQuery(`SELECT f\.id, f\.slug, f\.title, f\.synopsis, f\.poster_url, f\.trailer_url, f\.stream_url, f\.release_year, f\.runtime_min, COALESCE\(f\.vote_average, 7\.5\), f\.licensed, f\.published_at FROM films f WHERE f\.licensed = 1 AND f\.published_at <= NOW\(\) ORDER BY f\.release_year DESC, f\.published_at DESC LIMIT \? OFFSET \?`).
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
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("sort=recent orders by published_at DESC, id DESC", func(t *testing.T) {
		filmRows := sqlmock.NewRows([]string{
			"id", "slug", "title", "synopsis", "poster_url", "trailer_url", "stream_url",
			"release_year", "runtime_min", "vote_average", "licensed", "published_at",
		}).AddRow(99, "the-sixth-sense-1999", "The Sixth Sense", "Synopsis", "p.jpg", "", "s.m3u8", 1999, 107, 8.2, true, now)

		mock.ExpectQuery(`SELECT f\.id, f\.slug, f\.title, f\.synopsis, f\.poster_url, f\.trailer_url, f\.stream_url, f\.release_year, f\.runtime_min, COALESCE\(f\.vote_average, 7\.5\), f\.licensed, f\.published_at FROM films f WHERE f\.licensed = 1 AND f\.published_at <= NOW\(\) ORDER BY f\.published_at DESC, f\.id DESC LIMIT \? OFFSET \?`).
			WithArgs(24, 0).
			WillReturnRows(filmRows)

		mock.ExpectQuery(`SELECT fg\.film_id, g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id IN \(\?\) ORDER BY g\.name`).
			WithArgs(int64(99)).
			WillReturnRows(sqlmock.NewRows([]string{"film_id", "id", "slug", "name"}))

		films, err := store.List(ctx, service.FilmFilter{Sort: "recent", Limit: 24})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 1 || films[0].Slug != "the-sixth-sense-1999" {
			t.Fatalf("unexpected films: %+v", films)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestFilmStore_Search(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewFilmStore(db)
	ctx := context.Background()
	now := time.Now()

	filmCols := []string{
		"id", "slug", "title", "synopsis", "poster_url", "trailer_url", "stream_url",
		"release_year", "runtime_min", "vote_average", "licensed", "published_at",
	}

	t.Run("short query uses prefix LIKE with licensed filter", func(t *testing.T) {
		filmRows := sqlmock.NewRows(filmCols).
			AddRow(1, "ad-astra", "Ad Astra", "Space journey", "p.jpg", "", "s.m3u8", 2019, 123, 6.5, true, now)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND \(title LIKE \? OR title LIKE \?\) ORDER BY CASE WHEN title = \? THEN 1 WHEN title LIKE \? THEN 2 ELSE 3 END ASC, COALESCE\(vote_average, 7\.5\) DESC, release_year DESC, published_at DESC LIMIT \?`).
			WithArgs("ad%", "% ad%", "ad", "ad%", 10).
			WillReturnRows(filmRows)

		mock.ExpectQuery(`SELECT fg\.film_id, g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id IN \(\?\) ORDER BY g\.name`).
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"film_id", "id", "slug", "name"}).AddRow(1, 1, "sci-fi", "Sci-Fi"))

		films, err := store.Search(ctx, "ad", 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 1 || films[0].Slug != "ad-astra" {
			t.Fatalf("unexpected films: %+v", films)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("standard query uses FULLTEXT boolean mode with licensed filter", func(t *testing.T) {
		filmRows := sqlmock.NewRows(filmCols).
			AddRow(2, "inception", "Inception", "Dreams within dreams", "p2.jpg", "", "s2.m3u8", 2010, 148, 8.8, true, now)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND MATCH\(title, synopsis\) AGAINST\(\? IN BOOLEAN MODE\) ORDER BY CASE WHEN title = \? THEN 1 WHEN title LIKE \? THEN 2 WHEN title LIKE \? THEN 3 ELSE 4 END ASC, COALESCE\(vote_average, 7\.5\) DESC, release_year DESC, published_at DESC LIMIT \?`).
			WithArgs("+inception*", "inception", "inception%", "% inception%", 10).
			WillReturnRows(filmRows)

		mock.ExpectQuery(`SELECT fg\.film_id, g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id IN \(\?\) ORDER BY g\.name`).
			WithArgs(int64(2)).
			WillReturnRows(sqlmock.NewRows([]string{"film_id", "id", "slug", "name"}).AddRow(2, 1, "sci-fi", "Sci-Fi"))

		films, err := store.Search(ctx, "inception", 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 1 || films[0].Slug != "inception" {
			t.Fatalf("unexpected films: %+v", films)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("special characters are sanitized for FULLTEXT boolean mode", func(t *testing.T) {
		filmRows := sqlmock.NewRows(filmCols)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND MATCH\(title, synopsis\) AGAINST\(\? IN BOOLEAN MODE\) ORDER BY CASE WHEN title = \? THEN 1 WHEN title LIKE \? THEN 2 WHEN title LIKE \? THEN 3 ELSE 4 END ASC, COALESCE\(vote_average, 7\.5\) DESC, release_year DESC, published_at DESC LIMIT \?`).
			WithArgs("+spider* +man* +2024*", "spider-man + (2024)", "spider-man + (2024)%", "% spider-man + (2024)%", 10).
			WillReturnRows(filmRows)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND REPLACE\(.*LOWER\(title\).*\) LIKE \?`).
			WithArgs("%spiderman2024%", 10).
			WillReturnRows(sqlmock.NewRows(filmCols))

		films, err := store.Search(ctx, "spider-man + (2024)", 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 0 {
			t.Fatalf("expected 0 films, got %d", len(films))
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("compound spacing mismatch like 'avengers end game' falls back to compact title search", func(t *testing.T) {
		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND MATCH\(title, synopsis\) AGAINST\(\? IN BOOLEAN MODE\)`).
			WithArgs("+avengers* +end* +game*", "avengers end game", "avengers end game%", "% avengers end game%", 10).
			WillReturnRows(sqlmock.NewRows(filmCols))

		fallbackRows := sqlmock.NewRows(filmCols).
			AddRow(4, "avengers-endgame-2019", "Avengers: Endgame", "Final battle", "p4.jpg", "", "s4.m3u8", 2019, 181, 8.4, true, now)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND REPLACE\(.*LOWER\(title\).*\) LIKE \?`).
			WithArgs("%avengersendgame%", 10).
			WillReturnRows(fallbackRows)

		mock.ExpectQuery(`SELECT fg\.film_id, g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id IN \(\?\) ORDER BY g\.name`).
			WithArgs(int64(4)).
			WillReturnRows(sqlmock.NewRows([]string{"film_id", "id", "slug", "name"}).AddRow(4, 1, "action", "Action"))

		films, err := store.Search(ctx, "avengers end game", 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 1 || films[0].Slug != "avengers-endgame-2019" {
			t.Fatalf("unexpected films: %+v", films)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("stopwords like 'the' are omitted from FULLTEXT boolean query", func(t *testing.T) {
		filmRows := sqlmock.NewRows(filmCols).
			AddRow(3, "the-sixth-sense-1999", "The Sixth Sense", "A boy who sees dead people", "p3.jpg", "", "s3.m3u8", 1999, 107, 8.2, true, now)

		mock.ExpectQuery(`SELECT id, slug, title, synopsis, poster_url, trailer_url, stream_url, release_year, runtime_min, COALESCE\(vote_average, 7\.5\), licensed, published_at FROM films WHERE licensed = 1 AND published_at <= NOW\(\) AND MATCH\(title, synopsis\) AGAINST\(\? IN BOOLEAN MODE\) ORDER BY CASE WHEN title = \? THEN 1 WHEN title LIKE \? THEN 2 WHEN title LIKE \? THEN 3 ELSE 4 END ASC, COALESCE\(vote_average, 7\.5\) DESC, release_year DESC, published_at DESC LIMIT \?`).
			WithArgs("+sixth*", "the sixth", "the sixth%", "% the sixth%", 10).
			WillReturnRows(filmRows)

		mock.ExpectQuery(`SELECT fg\.film_id, g\.id, g\.slug, g\.name FROM genres g JOIN film_genres fg ON fg\.genre_id = g\.id WHERE fg\.film_id IN \(\?\) ORDER BY g\.name`).
			WithArgs(int64(3)).
			WillReturnRows(sqlmock.NewRows([]string{"film_id", "id", "slug", "name"}).AddRow(3, 2, "thriller", "Thriller"))

		films, err := store.Search(ctx, "the sixth", 10)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(films) != 1 || films[0].Slug != "the-sixth-sense-1999" {
			t.Fatalf("unexpected films: %+v", films)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

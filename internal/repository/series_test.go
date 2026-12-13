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

func TestSeriesStore_GetEpisodesBySeriesID(t *testing.T) {
	ctx := context.Background()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()
	store := repository.NewSeriesStore(db)

	epRows := sqlmock.NewRows([]string{
		"id", "series_id", "season_id", "idlix_episode_id", "episode_number",
		"name", "overview", "still_path", "air_date", "runtime_min", "stream_url",
	}).
		AddRow(101, 1, 10, "ep-1-1", 1, "Pilot", "First ep", "/s1e1.jpg", "2008-01-20", 58, "stream1.m3u8").
		AddRow(102, 1, 10, "ep-1-2", 2, "Cat's in the Bag...", "Second ep", "/s1e2.jpg", "2008-01-27", 48, "stream2.m3u8").
		AddRow(201, 1, 20, "ep-2-1", 1, "Seven Thirty-Seven", "Season 2 premiere", "/s2e1.jpg", "2009-03-08", 47, "stream3.m3u8")

	mock.ExpectQuery(`SELECT id, series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url FROM series_episodes WHERE series_id = \? ORDER BY season_id ASC, episode_number ASC`).
		WithArgs(int64(1)).
		WillReturnRows(epRows)

	eps, err := store.GetEpisodesBySeriesID(ctx, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(eps) != 3 {
		t.Fatalf("got %d episodes, want 3", len(eps))
	}
	if eps[0].SeasonID != 10 || eps[0].EpisodeNumber != 1 || eps[0].Name != "Pilot" {
		t.Errorf("unexpected first episode: %+v", eps[0])
	}
	if eps[2].SeasonID != 20 || eps[2].EpisodeNumber != 1 || eps[2].Name != "Seven Thirty-Seven" {
		t.Errorf("unexpected third episode: %+v", eps[2])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestSeriesStore_SaveEpisodesBatch(t *testing.T) {
	ctx := context.Background()

	t.Run("empty slice is a no-op", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		if err := store.SaveEpisodesBatch(ctx, 1, 10, nil); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("inserts multiple episodes in a single multi-row query inside a transaction", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		episodes := []domain.Episode{
			{
				IDLIXEpisodeID: "ep-1-1",
				EpisodeNumber:  1,
				Name:           "Pilot",
				Overview:       "First",
				StillPath:      "/1.jpg",
				AirDate:        "2008-01-20",
				RuntimeMin:     58,
				StreamURL:      "s1.m3u8",
			},
			{
				IDLIXEpisodeID: "ep-1-2",
				EpisodeNumber:  2,
				Name:           "Second",
				Overview:       "Second ep",
				StillPath:      "/2.jpg",
				AirDate:        "2008-01-27",
				RuntimeMin:     48,
				StreamURL:      "s2.m3u8",
			},
		}

		mock.ExpectBegin()
		mock.ExpectExec(`INSERT INTO series_episodes \(series_id, season_id, idlix_episode_id, episode_number, name, overview, still_path, air_date, runtime_min, stream_url\) VALUES \(\?, \?, \?, \?, \?, \?, \?, \?, \?, \?\), \(\?, \?, \?, \?, \?, \?, \?, \?, \?, \?\) ON DUPLICATE KEY UPDATE`).
			WithArgs(
				int64(1), int64(10), "ep-1-1", 1, "Pilot", "First", "/1.jpg", "2008-01-20", 58, "s1.m3u8",
				int64(1), int64(10), "ep-1-2", 2, "Second", "Second ep", "/2.jpg", "2008-01-27", 48, "s2.m3u8",
			).
			WillReturnResult(sqlmock.NewResult(0, 2))
		mock.ExpectCommit()

		if err := store.SaveEpisodesBatch(ctx, 1, 10, episodes); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestSeriesStore_List(t *testing.T) {
	ctx := context.Background()
	now := time.Now()

	seriesCols := []string{
		"id", "idlix_id", "slug", "title", "original_title", "overview", "poster_path", "backdrop_path",
		"first_air_date", "first_air_year", "number_of_seasons", "number_of_episodes",
		"vote_average", "trailer_url", "stream_url", "licensed", "published_at",
	}

	t.Run("batch loads genres for listed series", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		rows := sqlmock.NewRows(seriesCols).
			AddRow(1, "idlix-1", "breaking-bad", "Breaking Bad", "Breaking Bad", "Chem teacher", "/p1.jpg", "/b1.jpg", "2008-01-20", 2008, 5, 62, 9.5, "", "", true, now).
			AddRow(2, "idlix-2", "dark", "Dark", "Dark", "Time travel", "/p2.jpg", "/b2.jpg", "2017-12-01", 2017, 3, 26, 8.8, "", "", true, now)

		mock.ExpectQuery(`SELECT s\.id, s\.idlix_id, s\.slug, s\.title, s\.original_title, s\.overview, s\.poster_path, s\.backdrop_path, s\.first_air_date, s\.first_air_year, s\.number_of_seasons, s\.number_of_episodes, s\.vote_average, s\.trailer_url, s\.stream_url, s\.licensed, s\.published_at FROM series s WHERE s\.licensed = 1 AND s\.published_at <= NOW\(\) ORDER BY s\.id DESC LIMIT \?`).
			WithArgs(20).
			WillReturnRows(rows)

		genreRows := sqlmock.NewRows([]string{"series_id", "id", "slug", "name"}).
			AddRow(1, 10, "crime", "Crime").
			AddRow(2, 20, "sci-fi", "Sci-Fi")

		mock.ExpectQuery(`SELECT sg\.series_id, g\.id, g\.slug, g\.name FROM genres g JOIN series_genres sg ON sg\.genre_id = g\.id WHERE sg\.series_id IN \(\?,\?\) ORDER BY g\.name ASC`).
			WithArgs(int64(1), int64(2)).
			WillReturnRows(genreRows)

		list, err := store.List(ctx, service.SeriesFilter{Limit: 20})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 2 {
			t.Fatalf("got %d series, want 2", len(list))
		}
		if len(list[0].Genres) != 1 || list[0].Genres[0].Name != "Crime" {
			t.Errorf("expected series 1 to have Crime genre, got %+v", list[0].Genres)
		}
		if len(list[1].Genres) != 1 || list[1].Genres[0].Name != "Sci-Fi" {
			t.Errorf("expected series 2 to have Sci-Fi genre, got %+v", list[1].Genres)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("uses FULLTEXT boolean mode for query >= 3 chars", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		rows := sqlmock.NewRows(seriesCols).
			AddRow(1, "idlix-1", "breaking-bad", "Breaking Bad", "Breaking Bad", "Chem teacher", "/p1.jpg", "/b1.jpg", "2008-01-20", 2008, 5, 62, 9.5, "", "", true, now)

		mock.ExpectQuery(`SELECT s\.id, s\.idlix_id, s\.slug, s\.title, s\.original_title, s\.overview, s\.poster_path, s\.backdrop_path, s\.first_air_date, s\.first_air_year, s\.number_of_seasons, s\.number_of_episodes, s\.vote_average, s\.trailer_url, s\.stream_url, s\.licensed, s\.published_at FROM series s WHERE s\.licensed = 1 AND s\.published_at <= NOW\(\) AND MATCH\(s\.title, s\.original_title\) AGAINST\(\? IN BOOLEAN MODE\) ORDER BY s\.id DESC LIMIT \?`).
			WithArgs("+breaking*", 10).
			WillReturnRows(rows)

		mock.ExpectQuery(`SELECT sg\.series_id, g\.id, g\.slug, g\.name FROM genres g JOIN series_genres sg ON sg\.genre_id = g\.id WHERE sg\.series_id IN \(\?\) ORDER BY g\.name ASC`).
			WithArgs(int64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"series_id", "id", "slug", "name"}).AddRow(1, 10, "crime", "Crime"))

		list, err := store.List(ctx, service.SeriesFilter{Query: "breaking", Limit: 10})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 1 || list[0].Slug != "breaking-bad" {
			t.Fatalf("unexpected list: %+v", list)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})

	t.Run("uses prefix LIKE for query < 3 chars", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("failed to create sqlmock: %v", err)
		}
		defer db.Close()
		store := repository.NewSeriesStore(db)

		rows := sqlmock.NewRows(seriesCols)

		mock.ExpectQuery(`SELECT s\.id, s\.idlix_id, s\.slug, s\.title, s\.original_title, s\.overview, s\.poster_path, s\.backdrop_path, s\.first_air_date, s\.first_air_year, s\.number_of_seasons, s\.number_of_episodes, s\.vote_average, s\.trailer_url, s\.stream_url, s\.licensed, s\.published_at FROM series s WHERE s\.licensed = 1 AND s\.published_at <= NOW\(\) AND \(s\.title LIKE \? OR s\.title LIKE \?\) ORDER BY s\.id DESC LIMIT \?`).
			WithArgs("go%", "% go%", 10).
			WillReturnRows(rows)

		list, err := store.List(ctx, service.SeriesFilter{Query: "go", Limit: 10})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(list) != 0 {
			t.Fatalf("expected 0 series, got %d", len(list))
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet sqlmock expectations: %v", err)
		}
	})
}

func TestSeriesStore_List_SortModes(t *testing.T) {
	ctx := context.Background()
	seriesCols := []string{
		"id", "idlix_id", "slug", "title", "original_title", "overview", "poster_path", "backdrop_path",
		"first_air_date", "first_air_year", "number_of_seasons", "number_of_episodes",
		"vote_average", "trailer_url", "stream_url", "licensed", "published_at",
	}

	cases := []struct {
		name          string
		sort          string
		wantOrderExpr string
	}{
		{
			name:          "recent",
			sort:          "recent",
			wantOrderExpr: `ORDER BY s\.published_at DESC, s\.id DESC`,
		},
		{
			name:          "year",
			sort:          "year",
			wantOrderExpr: `ORDER BY s\.first_air_year DESC, s\.id DESC`,
		},
		{
			name:          "rating",
			sort:          "rating",
			wantOrderExpr: `ORDER BY COALESCE\(s\.vote_average, 0\) DESC, s\.first_air_year DESC, s\.id DESC`,
		},
		{
			name:          "popular",
			sort:          "popular",
			wantOrderExpr: `ORDER BY \(SELECT COUNT\(\*\) FROM user_media_logs uml WHERE uml\.media_type = 'series' AND uml\.media_slug = s\.slug AND \(uml\.watched = 1 OR uml\.liked = 1\)\) DESC, COALESCE\(s\.vote_average, 0\) DESC, s\.id DESC`,
		},
		{
			name:          "title",
			sort:          "title",
			wantOrderExpr: `ORDER BY s\.title ASC, s\.id ASC`,
		},
		{
			name:          "unknown falls back to default",
			sort:          "bad",
			wantOrderExpr: `ORDER BY s\.id DESC`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("failed to create sqlmock: %v", err)
			}
			defer db.Close()
			store := repository.NewSeriesStore(db)

			mock.ExpectQuery(`SELECT s\.id, s\.idlix_id, s\.slug, s\.title, s\.original_title, s\.overview, s\.poster_path, s\.backdrop_path, s\.first_air_date, s\.first_air_year, s\.number_of_seasons, s\.number_of_episodes, s\.vote_average, s\.trailer_url, s\.stream_url, s\.licensed, s\.published_at FROM series s WHERE s\.licensed = 1 AND s\.published_at <= NOW\(\) ` + tc.wantOrderExpr + ` LIMIT \?`).
				WithArgs(20).
				WillReturnRows(sqlmock.NewRows(seriesCols))

			_, err = store.List(ctx, service.SeriesFilter{Sort: tc.sort, Limit: 20})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unmet sqlmock expectations: %v", err)
			}
		})
	}
}

func TestSeriesStore_Related_ReturnsGenreMatches(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSeriesStore(db)
	ctx := context.Background()
	now := time.Now()

	seriesCols := []string{
		"id", "idlix_id", "slug", "title", "original_title", "overview", "poster_path", "backdrop_path",
		"first_air_date", "first_air_year", "number_of_seasons", "number_of_episodes",
		"vote_average", "trailer_url", "stream_url", "licensed", "published_at",
	}

	rows := sqlmock.NewRows(seriesCols).
		AddRow(2, "idlix-2", "better-call-saul", "Better Call Saul", "Better Call Saul", "Lawyer origin", "/p2.jpg", "/b2.jpg", "2015-02-08", 2015, 6, 63, 9.0, "", "", true, now).
		AddRow(3, "idlix-3", "ozark", "Ozark", "Ozark", "Money laundering", "/p3.jpg", "/b3.jpg", "2017-07-21", 2017, 4, 44, 8.5, "", "", true, now)

	mock.ExpectQuery(`SELECT s\.id, s\.idlix_id, s\.slug, s\.title, s\.original_title, s\.overview, s\.poster_path, s\.backdrop_path, s\.first_air_date, s\.first_air_year, s\.number_of_seasons, s\.number_of_episodes, s\.vote_average, s\.trailer_url, s\.stream_url, s\.licensed, s\.published_at FROM series s JOIN series_genres sg ON sg\.series_id = s\.id JOIN series_genres target ON target\.genre_id = sg\.genre_id AND target\.series_id = \? WHERE s\.id <> \? AND s\.licensed = 1 AND s\.published_at <= NOW\(\) GROUP BY s\.id ORDER BY COUNT\(DISTINCT sg\.genre_id\) DESC, COALESCE\(s\.vote_average, 0\) DESC, s\.first_air_year DESC, s\.id DESC LIMIT \?`).
		WithArgs(int64(1), int64(1), 12).
		WillReturnRows(rows)

	genreRows := sqlmock.NewRows([]string{"series_id", "id", "slug", "name"}).
		AddRow(2, 10, "crime", "Crime").
		AddRow(2, 11, "drama", "Drama").
		AddRow(3, 10, "crime", "Crime")

	mock.ExpectQuery(`SELECT sg\.series_id, g\.id, g\.slug, g\.name FROM genres g JOIN series_genres sg ON sg\.genre_id = g\.id WHERE sg\.series_id IN \(\?,\?\) ORDER BY g\.name ASC`).
		WithArgs(int64(2), int64(3)).
		WillReturnRows(genreRows)

	res, err := store.Related(ctx, 1, 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(res) != 2 {
		t.Fatalf("got %d related series, want 2", len(res))
	}
	if res[0].Slug != "better-call-saul" || len(res[0].Genres) != 2 {
		t.Errorf("unexpected first related series: %+v", res[0])
	}
	if res[1].Slug != "ozark" || len(res[1].Genres) != 1 {
		t.Errorf("unexpected second related series: %+v", res[1])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

func TestSeriesStore_Related_EmptyWhenNoGenres(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	store := repository.NewSeriesStore(db)
	ctx := context.Background()

	seriesCols := []string{
		"id", "idlix_id", "slug", "title", "original_title", "overview", "poster_path", "backdrop_path",
		"first_air_date", "first_air_year", "number_of_seasons", "number_of_episodes",
		"vote_average", "trailer_url", "stream_url", "licensed", "published_at",
	}

	mock.ExpectQuery(`SELECT s\.id, s\.idlix_id, s\.slug, s\.title, s\.original_title, s\.overview, s\.poster_path, s\.backdrop_path, s\.first_air_date, s\.first_air_year, s\.number_of_seasons, s\.number_of_episodes, s\.vote_average, s\.trailer_url, s\.stream_url, s\.licensed, s\.published_at FROM series s JOIN series_genres sg ON sg\.series_id = s\.id JOIN series_genres target ON target\.genre_id = sg\.genre_id AND target\.series_id = \? WHERE s\.id <> \? AND s\.licensed = 1 AND s\.published_at <= NOW\(\) GROUP BY s\.id ORDER BY COUNT\(DISTINCT sg\.genre_id\) DESC, COALESCE\(s\.vote_average, 0\) DESC, s\.first_air_year DESC, s\.id DESC LIMIT \?`).
		WithArgs(int64(99), int64(99), 12).
		WillReturnRows(sqlmock.NewRows(seriesCols))

	res, err := store.Related(ctx, 99, 12)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res == nil {
		t.Fatalf("expected non-nil empty slice, got nil")
	}
	if len(res) != 0 {
		t.Fatalf("got %d related series, want 0", len(res))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet sqlmock expectations: %v", err)
	}
}

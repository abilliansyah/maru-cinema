package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubWatchlistRepo struct {
	addedSeries   [][2]int64
	removedSeries [][2]int64
	seriesList    []domain.Series
	addSeriesErr  error
	remSeriesErr  error
}

func (s *stubWatchlistRepo) Add(ctx context.Context, userID, filmID int64, at time.Time) error {
	return nil
}
func (s *stubWatchlistRepo) Remove(ctx context.Context, userID, filmID int64) error {
	return nil
}
func (s *stubWatchlistRepo) List(ctx context.Context, userID int64) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubWatchlistRepo) AddSeries(ctx context.Context, userID, seriesID int64, at time.Time) error {
	if s.addSeriesErr != nil {
		return s.addSeriesErr
	}
	s.addedSeries = append(s.addedSeries, [2]int64{userID, seriesID})
	return nil
}
func (s *stubWatchlistRepo) RemoveSeries(ctx context.Context, userID, seriesID int64) error {
	if s.remSeriesErr != nil {
		return s.remSeriesErr
	}
	s.removedSeries = append(s.removedSeries, [2]int64{userID, seriesID})
	return nil
}
func (s *stubWatchlistRepo) ListSeries(ctx context.Context, userID int64) ([]domain.Series, error) {
	return s.seriesList, nil
}

type stubFilmRepoForWatchlist struct{}

func (s *stubFilmRepoForWatchlist) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubFilmRepoForWatchlist) ByID(ctx context.Context, id int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubFilmRepoForWatchlist) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubFilmRepoForWatchlist) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	return 0, nil
}
func (s *stubFilmRepoForWatchlist) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubFilmRepoForWatchlist) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (s *stubFilmRepoForWatchlist) Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error) {
	return nil, nil
}

type stubSeriesRepoForWatchlist struct {
	bySlug map[string]domain.Series
}

func (s *stubSeriesRepoForWatchlist) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	ser, ok := s.bySlug[slug]
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return ser, nil
}
func (s *stubSeriesRepoForWatchlist) ByID(ctx context.Context, id int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (s *stubSeriesRepoForWatchlist) List(ctx context.Context, filter service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWatchlist) Count(ctx context.Context, filter service.SeriesFilter) (int, error) {
	return 0, nil
}
func (s *stubSeriesRepoForWatchlist) GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWatchlist) GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWatchlist) GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubSeriesRepoForWatchlist) GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (s *stubSeriesRepoForWatchlist) SaveSeason(ctx context.Context, seriesID int64, sn domain.Season) (int64, error) {
	return 0, nil
}
func (s *stubSeriesRepoForWatchlist) SaveEpisode(ctx context.Context, seriesID, seasonID int64, e domain.Episode) error {
	return nil
}
func (s *stubSeriesRepoForWatchlist) SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error {
	return nil
}
func (s *stubSeriesRepoForWatchlist) UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error {
	return nil
}
func (s *stubSeriesRepoForWatchlist) Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
	return nil, nil
}

type stubClock struct{ now time.Time }

func (c stubClock) Now() time.Time { return c.now }

func TestWatchlistService_Series(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

	repo := &stubWatchlistRepo{
		seriesList: []domain.Series{
			{ID: 10, Slug: "breaking-bad", Title: "Breaking Bad", FirstAirYear: 2008},
		},
	}
	seriesRepo := &stubSeriesRepoForWatchlist{
		bySlug: map[string]domain.Series{
			"breaking-bad": {ID: 10, Slug: "breaking-bad", Title: "Breaking Bad"},
		},
	}

	svc := service.NewWatchlistService(repo, &stubFilmRepoForWatchlist{}, seriesRepo, stubClock{now: now})

	t.Run("AddSeries resolves slug and stores series", func(t *testing.T) {
		if err := svc.AddSeries(ctx, 7, "breaking-bad"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.addedSeries) != 1 || repo.addedSeries[0] != [2]int64{7, 10} {
			t.Errorf("addedSeries = %v, want [[7 10]]", repo.addedSeries)
		}
	})

	t.Run("AddSeries returns ErrSeriesNotFound for unknown slug", func(t *testing.T) {
		err := svc.AddSeries(ctx, 7, "unknown")
		if !errors.Is(err, domain.ErrSeriesNotFound) {
			t.Errorf("got error %v, want ErrSeriesNotFound", err)
		}
	})

	t.Run("RemoveSeries resolves slug and removes series", func(t *testing.T) {
		if err := svc.RemoveSeries(ctx, 7, "breaking-bad"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.removedSeries) != 1 || repo.removedSeries[0] != [2]int64{7, 10} {
			t.Errorf("removedSeries = %v, want [[7 10]]", repo.removedSeries)
		}
	})

	t.Run("ListSeries returns saved series", func(t *testing.T) {
		got, err := svc.ListSeries(ctx, 7)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 1 || got[0].Slug != "breaking-bad" {
			t.Errorf("got %+v, want 1 series 'breaking-bad'", got)
		}
	})
}

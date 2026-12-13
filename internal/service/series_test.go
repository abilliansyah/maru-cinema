package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubSeriesRepo struct {
	series           map[string]domain.Series
	seasons          map[int64][]domain.Season
	episodes         map[int64][]domain.Episode
	related          []domain.Series
	lastRelatedID    int64
	lastRelatedLimit int
}

func newStubSeriesRepo() *stubSeriesRepo {
	return &stubSeriesRepo{
		series:   make(map[string]domain.Series),
		seasons:  make(map[int64][]domain.Season),
		episodes: make(map[int64][]domain.Episode),
	}
}

func (s *stubSeriesRepo) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	if ser, ok := s.series[slug]; ok {
		return ser, nil
	}
	return domain.Series{}, domain.ErrSeriesNotFound
}

func (s *stubSeriesRepo) ByID(ctx context.Context, id int64) (domain.Series, error) {
	for _, ser := range s.series {
		if ser.ID == id {
			return ser, nil
		}
	}
	return domain.Series{}, domain.ErrSeriesNotFound
}

func (s *stubSeriesRepo) List(ctx context.Context, filter service.SeriesFilter) ([]domain.Series, error) {
	var out []domain.Series
	for _, ser := range s.series {
		out = append(out, ser)
	}
	return out, nil
}

func (s *stubSeriesRepo) Count(ctx context.Context, filter service.SeriesFilter) (int, error) {
	return len(s.series), nil
}

func (s *stubSeriesRepo) GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error) {
	return s.seasons[seriesID], nil
}

func (s *stubSeriesRepo) GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error) {
	return s.episodes[seasonID], nil
}

func (s *stubSeriesRepo) GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error) {
	var out []domain.Episode
	for _, sn := range s.seasons[seriesID] {
		out = append(out, s.episodes[sn.ID]...)
	}
	return out, nil
}

func (s *stubSeriesRepo) GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	for _, epList := range s.episodes {
		for _, ep := range epList {
			if ep.EpisodeNumber == episodeNum {
				return ep, nil
			}
		}
	}
	return domain.Episode{}, domain.ErrEpisodeNotFound
}

func (s *stubSeriesRepo) SaveSeason(ctx context.Context, seriesID int64, season domain.Season) (int64, error) {
	season.ID = int64(len(s.seasons[seriesID]) + 1)
	s.seasons[seriesID] = append(s.seasons[seriesID], season)
	return season.ID, nil
}

func (s *stubSeriesRepo) SaveEpisode(ctx context.Context, seriesID, seasonID int64, ep domain.Episode) error {
	s.episodes[seasonID] = append(s.episodes[seasonID], ep)
	return nil
}

func (s *stubSeriesRepo) SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, eps []domain.Episode) error {
	s.episodes[seasonID] = append(s.episodes[seasonID], eps...)
	return nil
}

func (s *stubSeriesRepo) UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error {
	return nil
}

func (s *stubSeriesRepo) Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
	s.lastRelatedID = seriesID
	s.lastRelatedLimit = limit
	return s.related, nil
}

type stubSeriesFetcher struct {
	seasons  []domain.Season
	episodes []domain.Episode
}

func (f *stubSeriesFetcher) FetchSeasons(ctx context.Context, seriesSlug string) (string, string, []domain.Season, error) {
	return "Overview", "https://youtube.com/trailer", f.seasons, nil
}

func (f *stubSeriesFetcher) FetchEpisodes(ctx context.Context, seriesSlug string, seasonNum int, seriesID, seasonID int64) ([]domain.Episode, error) {
	return f.episodes, nil
}

func TestSeriesService_BySlugWithFetcher(t *testing.T) {
	repo := newStubSeriesRepo()
	repo.series["breaking-bad"] = domain.Series{
		ID:   1,
		Slug: "breaking-bad",
	}

	fetcher := &stubSeriesFetcher{
		seasons: []domain.Season{
			{SeasonNumber: 1, Name: "Season 1"},
		},
		episodes: []domain.Episode{
			{EpisodeNumber: 1, Name: "Pilot"},
		},
	}

	svc := service.NewSeriesService(repo, fetcher)
	ser, err := svc.BySlug(context.Background(), "breaking-bad")
	if err != nil {
		t.Fatalf("BySlug() error: %v", err)
	}

	if len(ser.Seasons) != 1 {
		t.Fatalf("len(Seasons) = %d, want 1", len(ser.Seasons))
	}
	if len(ser.Seasons[0].Episodes) != 1 {
		t.Fatalf("len(Episodes) = %d, want 1", len(ser.Seasons[0].Episodes))
	}
}

func TestSeriesService_SeasonEpisodes_NotFound(t *testing.T) {
	repo := newStubSeriesRepo()
	repo.series["breaking-bad"] = domain.Series{ID: 1, Slug: "breaking-bad"}
	repo.seasons[1] = []domain.Season{{ID: 10, SeriesID: 1, SeasonNumber: 1}}

	svc := service.NewSeriesService(repo, nil)
	_, err := svc.SeasonEpisodes(context.Background(), "breaking-bad", 99)
	if !errors.Is(err, domain.ErrSeasonNotFound) {
		t.Fatalf("got error %v, want ErrSeasonNotFound", err)
	}
}

func TestSeriesService_RelatedSeries_NotFound(t *testing.T) {
	repo := newStubSeriesRepo()
	svc := service.NewSeriesService(repo, nil)

	_, err := svc.RelatedSeries(context.Background(), "missing-series", 12)
	if !errors.Is(err, domain.ErrSeriesNotFound) {
		t.Fatalf("got error %v, want ErrSeriesNotFound", err)
	}
}

func TestSeriesService_RelatedSeries_ClampsLimit(t *testing.T) {
	repo := newStubSeriesRepo()
	repo.series["breaking-bad"] = domain.Series{ID: 10, Slug: "breaking-bad", Title: "Breaking Bad"}
	repo.related = []domain.Series{{ID: 11, Slug: "better-call-saul", Title: "Better Call Saul"}}

	svc := service.NewSeriesService(repo, nil)

	cases := []struct {
		name      string
		inLimit   int
		wantLimit int
	}{
		{name: "zero defaults to 12", inLimit: 0, wantLimit: 12},
		{name: "negative defaults to 12", inLimit: -3, wantLimit: 12},
		{name: "above 24 clamps to 24", inLimit: 99, wantLimit: 24},
		{name: "in-range passes through", inLimit: 8, wantLimit: 8},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := svc.RelatedSeries(context.Background(), "breaking-bad", tc.inLimit)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.lastRelatedID != 10 {
				t.Errorf("lastRelatedID = %d, want 10", repo.lastRelatedID)
			}
			if repo.lastRelatedLimit != tc.wantLimit {
				t.Errorf("lastRelatedLimit = %d, want %d", repo.lastRelatedLimit, tc.wantLimit)
			}
			if len(res) != 1 || res[0].Slug != "better-call-saul" {
				t.Errorf("unexpected related series: %+v", res)
			}
		})
	}
}

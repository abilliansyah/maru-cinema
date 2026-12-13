package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
)

// SeriesService orchestrates the TV series catalog use cases.
type SeriesService struct {
	series  SeriesRepository
	fetcher SeriesDataFetcher
}

// NewSeriesService constructs a SeriesService with injected repository and data fetcher.
func NewSeriesService(series SeriesRepository, fetcher SeriesDataFetcher) *SeriesService {
	return &SeriesService{
		series:  series,
		fetcher: fetcher,
	}
}

// BySlug returns the complete series details including its seasons and episodes.
func (s *SeriesService) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	ser, err := s.series.BySlug(ctx, slug)
	if err != nil {
		return domain.Series{}, err
	}

	seasons, err := s.series.GetSeasons(ctx, ser.ID)
	// If no seasons are stored in database yet, fetch on-the-fly from upstream API
	if err == nil && len(seasons) == 0 {
		seasons = s.fetchAndPersistSeriesSeasons(ctx, ser)
	}

	allEpisodes, epErr := s.series.GetEpisodesBySeriesID(ctx, ser.ID)
	episodesBySeason := make(map[int64][]domain.Episode)
	if epErr == nil {
		for _, ep := range allEpisodes {
			episodesBySeason[ep.SeasonID] = append(episodesBySeason[ep.SeasonID], ep)
		}
	}

	for i := range seasons {
		eps := episodesBySeason[seasons[i].ID]
		if len(eps) > 0 {
			seasons[i].Episodes = eps
		} else if i == 0 || len(seasons) == 1 {
			// Automatically load season 1 episodes if not present yet
			eps = s.fetchAndPersistSeasonEpisodes(ctx, ser.ID, seasons[i].ID, ser.Slug, seasons[i].SeasonNumber)
			seasons[i].Episodes = eps
		}
	}
	ser.Seasons = seasons
	return ser, nil
}

// SeasonEpisodes returns all episodes for a specific season, loading on-demand if needed.
func (s *SeriesService) SeasonEpisodes(ctx context.Context, seriesSlug string, seasonNum int) ([]domain.Episode, error) {
	ser, err := s.series.BySlug(ctx, slugNormalize(seriesSlug))
	if err != nil {
		return nil, err
	}

	seasons, err := s.series.GetSeasons(ctx, ser.ID)
	if err != nil || len(seasons) == 0 {
		seasons = s.fetchAndPersistSeriesSeasons(ctx, ser)
	}

	var targetSeason *domain.Season
	for i := range seasons {
		if seasons[i].SeasonNumber == seasonNum {
			targetSeason = &seasons[i]
			break
		}
	}

	if targetSeason == nil {
		return nil, fmt.Errorf("%w: season %d", domain.ErrSeasonNotFound, seasonNum)
	}

	eps, err := s.series.GetEpisodes(ctx, targetSeason.ID)
	if err == nil && len(eps) > 0 {
		return eps, nil
	}

	// Fetch and persist on-the-fly
	eps = s.fetchAndPersistSeasonEpisodes(ctx, ser.ID, targetSeason.ID, ser.Slug, seasonNum)
	return eps, nil
}

// List returns a paginated list of series.
func (s *SeriesService) List(ctx context.Context, filter SeriesFilter) ([]domain.Series, error) {
	if filter.Limit <= 0 {
		filter.Limit = 24
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}
	return s.series.List(ctx, filter)
}

// Count returns the total number of series matching the filter.
func (s *SeriesService) Count(ctx context.Context, filter SeriesFilter) (int, error) {
	return s.series.Count(ctx, filter)
}

// RelatedSeries returns published series sharing genres with the given series slug.
// Limit defaults to 12 and is clamped to 1..24.
func (s *SeriesService) RelatedSeries(ctx context.Context, slug string, limit int) ([]domain.Series, error) {
	if limit <= 0 {
		limit = 12
	}
	if limit > 24 {
		limit = 24
	}
	ser, err := s.series.BySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	related, err := s.series.Related(ctx, ser.ID, limit)
	if err != nil {
		return nil, err
	}
	if related == nil {
		return []domain.Series{}, nil
	}
	return related, nil
}

// Episode returns a specific episode of a series by its season and episode numbers.
func (s *SeriesService) Episode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	ep, err := s.series.GetEpisode(ctx, seriesSlug, seasonNum, episodeNum)
	if err == nil && ep.IDLIXEpisodeID != "" {
		return ep, nil
	}

	// If missing, try loading season episodes on the fly
	_, _ = s.SeasonEpisodes(ctx, seriesSlug, seasonNum)
	return s.series.GetEpisode(ctx, seriesSlug, seasonNum, episodeNum)
}

func (s *SeriesService) fetchAndPersistSeriesSeasons(ctx context.Context, ser domain.Series) []domain.Season {
	if s.fetcher == nil {
		return nil
	}

	overview, trailerURL, seasons, err := s.fetcher.FetchSeasons(ctx, ser.Slug)
	if err != nil {
		slog.Warn("failed to fetch IDLIX seasons", "slug", ser.Slug, "error", err)
		return nil
	}

	if overview != "" || trailerURL != "" {
		_ = s.series.UpdateOverviewAndTrailer(ctx, ser.ID, overview, trailerURL)
	}

	var savedSeasons []domain.Season
	for _, season := range seasons {
		season.SeriesID = ser.ID
		id, err := s.series.SaveSeason(ctx, ser.ID, season)
		if err == nil {
			season.ID = id
		}
		savedSeasons = append(savedSeasons, season)
	}

	return savedSeasons
}

func (s *SeriesService) fetchAndPersistSeasonEpisodes(ctx context.Context, seriesID, seasonID int64, seriesSlug string, seasonNum int) []domain.Episode {
	if s.fetcher == nil {
		return nil
	}

	episodes, err := s.fetcher.FetchEpisodes(ctx, seriesSlug, seasonNum, seriesID, seasonID)
	if err != nil {
		slog.Warn("failed to fetch season episodes", "season", seasonNum, "slug", seriesSlug, "error", err)
		return nil
	}

	if err := s.series.SaveEpisodesBatch(ctx, seriesID, seasonID, episodes); err != nil {
		slog.Warn("failed to batch save season episodes", "season", seasonNum, "slug", seriesSlug, "error", err)
	}

	return episodes
}

func slugNormalize(slug string) string {
	return strings.TrimSpace(strings.ToLower(slug))
}

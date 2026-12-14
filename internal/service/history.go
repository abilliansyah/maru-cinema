package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
)

// ErrInvalidHistoryInput is returned when watch history input fails validation.
var ErrInvalidHistoryInput = errors.New("invalid watch history input")

// HistoryService manages per-user watch history and playback progress.
type HistoryService struct {
	repo HistoryRepository
}

// NewHistoryService constructs a HistoryService from its repository port.
func NewHistoryService(repo HistoryRepository) *HistoryService {
	return &HistoryService{repo: repo}
}

// RecordProgress validates and persists a user's playback progress for a film or series.
func (s *HistoryService) RecordProgress(ctx context.Context, item domain.WatchHistoryItem) error {
	if item.MediaType != "film" && item.MediaType != "series" {
		return fmt.Errorf("%w: media_type must be 'film' or 'series'", ErrInvalidHistoryInput)
	}
	item.MediaSlug = strings.TrimSpace(item.MediaSlug)
	if item.MediaSlug == "" {
		return fmt.Errorf("%w: media_slug is required", ErrInvalidHistoryInput)
	}
	if item.ProgressSeconds < 0 || item.DurationSeconds < 0 {
		return fmt.Errorf("%w: progress_seconds and duration_seconds must be non-negative", ErrInvalidHistoryInput)
	}
	if item.SeasonNumber < 0 || item.EpisodeNumber < 0 {
		return fmt.Errorf("%w: season_number and episode_number must be non-negative", ErrInvalidHistoryInput)
	}
	if item.MediaType == "film" {
		item.SeasonNumber = 0
		item.EpisodeNumber = 0
	} else if (item.SeasonNumber > 0) != (item.EpisodeNumber > 0) {
		return fmt.Errorf("%w: season_number and episode_number must both be positive or both be zero", ErrInvalidHistoryInput)
	}

	if err := s.repo.Upsert(ctx, item); err != nil {
		return err
	}

	if item.MediaType == "series" && item.SeasonNumber > 0 && item.EpisodeNumber > 0 {
		completed := item.DurationSeconds > 0 && int64(item.ProgressSeconds)*100 >= int64(item.DurationSeconds)*90
		return s.repo.UpsertEpisodeProgress(ctx, item.UserID, domain.EpisodeProgress{
			SeriesSlug:      item.MediaSlug,
			SeasonNumber:    item.SeasonNumber,
			EpisodeNumber:   item.EpisodeNumber,
			ProgressSeconds: item.ProgressSeconds,
			DurationSeconds: item.DurationSeconds,
			Completed:       completed,
		})
	}
	return nil
}

// List returns the user's most recently watched items, clamping limit to [1..50] with a default of 20.
func (s *HistoryService) List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error) {
	if limit <= 0 {
		limit = 20
	} else if limit > 50 {
		limit = 50
	}
	return s.repo.List(ctx, userID, limit)
}

// DeleteHistory removes a user's watch_history entry for the given media.
func (s *HistoryService) DeleteHistory(ctx context.Context, userID int64, mediaType, mediaSlug string) error {
	if mediaType != "film" && mediaType != "series" {
		return fmt.Errorf("%w: media_type must be 'film' or 'series'", ErrInvalidHistoryInput)
	}
	mediaSlug = strings.TrimSpace(mediaSlug)
	if mediaSlug == "" {
		return fmt.Errorf("%w: media_slug is required", ErrInvalidHistoryInput)
	}
	return s.repo.Delete(ctx, userID, mediaType, mediaSlug)
}

// GetSeriesProgress returns the most recently watched episode and per-episode progress for a series.
func (s *HistoryService) GetSeriesProgress(ctx context.Context, userID int64, seriesSlug string) (domain.SeriesWatchProgress, error) {
	seriesSlug = strings.TrimSpace(seriesSlug)
	if seriesSlug == "" {
		return domain.SeriesWatchProgress{}, fmt.Errorf("%w: series_slug is required", ErrInvalidHistoryInput)
	}
	lastWatched, err := s.repo.GetByMedia(ctx, userID, "series", seriesSlug)
	if err != nil {
		return domain.SeriesWatchProgress{}, err
	}
	episodes, err := s.repo.ListEpisodeProgress(ctx, userID, seriesSlug)
	if err != nil {
		return domain.SeriesWatchProgress{}, err
	}
	if episodes == nil {
		episodes = []domain.EpisodeProgress{}
	}
	return domain.SeriesWatchProgress{
		LastWatched: lastWatched,
		Episodes:    episodes,
	}, nil
}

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
	return s.repo.Upsert(ctx, item)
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

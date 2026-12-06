package service

import (
	"context"

	"github.com/abilliansyah/film-api/internal/domain"
)

// WatchlistService manages a user's saved films and TV series.
type WatchlistService struct {
	watchlists WatchlistRepository
	films      FilmRepository
	series     SeriesRepository
	now        Clock
}

// NewWatchlistService constructs a WatchlistService from its ports.
func NewWatchlistService(watchlists WatchlistRepository, films FilmRepository, series SeriesRepository, now Clock) *WatchlistService {
	return &WatchlistService{watchlists: watchlists, films: films, series: series, now: now}
}

// Add saves a film to the user's watchlist.
func (s *WatchlistService) Add(ctx context.Context, userID int64, slug string) error {
	film, err := s.films.BySlug(ctx, slug)
	if err != nil {
		return err
	}
	return s.watchlists.Add(ctx, userID, film.ID, s.now.Now())
}

// Remove deletes a film from the user's watchlist.
func (s *WatchlistService) Remove(ctx context.Context, userID int64, slug string) error {
	film, err := s.films.BySlug(ctx, slug)
	if err != nil {
		return err
	}
	return s.watchlists.Remove(ctx, userID, film.ID)
}

// List returns the films the user has saved.
func (s *WatchlistService) List(ctx context.Context, userID int64) ([]FilmView, error) {
	films, err := s.watchlists.List(ctx, userID)
	if err != nil {
		return nil, err
	}
	return toFilmViews(films), nil
}

// AddSeries saves a TV series to the user's watchlist.
func (s *WatchlistService) AddSeries(ctx context.Context, userID int64, slug string) error {
	ser, err := s.series.BySlug(ctx, slug)
	if err != nil {
		return err
	}
	return s.watchlists.AddSeries(ctx, userID, ser.ID, s.now.Now())
}

// RemoveSeries deletes a TV series from the user's watchlist.
func (s *WatchlistService) RemoveSeries(ctx context.Context, userID int64, slug string) error {
	ser, err := s.series.BySlug(ctx, slug)
	if err != nil {
		return err
	}
	return s.watchlists.RemoveSeries(ctx, userID, ser.ID)
}

// ListSeries returns the TV series the user has saved.
func (s *WatchlistService) ListSeries(ctx context.Context, userID int64) ([]domain.Series, error) {
	return s.watchlists.ListSeries(ctx, userID)
}

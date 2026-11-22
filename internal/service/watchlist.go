package service

import "context"

// WatchlistService manages a user's saved films.
type WatchlistService struct {
	watchlists WatchlistRepository
	films      FilmRepository
	now        Clock
}

// NewWatchlistService constructs a WatchlistService from its ports.
func NewWatchlistService(watchlists WatchlistRepository, films FilmRepository, now Clock) *WatchlistService {
	return &WatchlistService{watchlists: watchlists, films: films, now: now}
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

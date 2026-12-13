package service

import (
	"context"

	"github.com/abilliansyah/film-api/internal/domain"
)

// CatalogService serves the read side of the film catalog.
type CatalogService struct {
	films FilmRepository
}

// NewCatalogService constructs a CatalogService from its ports.
func NewCatalogService(films FilmRepository) *CatalogService {
	return &CatalogService{films: films}
}

// GetFilm returns a single film by its URL slug.
func (s *CatalogService) GetFilm(ctx context.Context, slug string) (FilmView, error) {
	film, err := s.films.BySlug(ctx, slug)
	if err != nil {
		return FilmView{}, err
	}
	return toFilmView(film), nil
}

// BrowseFilms lists films matching the filter.
func (s *CatalogService) BrowseFilms(ctx context.Context, filter FilmFilter) ([]FilmView, error) {
	films, err := s.films.List(ctx, filter)
	if err != nil {
		return nil, err
	}
	return toFilmViews(films), nil
}

// CountFilms counts total films matching the filter.
func (s *CatalogService) CountFilms(ctx context.Context, filter FilmFilter) (int, error) {
	return s.films.Count(ctx, filter)
}

// SearchFilms performs a free-text search over the catalog.
func (s *CatalogService) SearchFilms(ctx context.Context, query string, limit int) ([]FilmView, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	films, err := s.films.Search(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	return toFilmViews(films), nil
}

// ListGenres returns genres with published item counts for "film" or "series".
// Any mediaType other than "series" defaults to "film".
func (s *CatalogService) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	if mediaType != "series" {
		mediaType = "film"
	}
	return s.films.ListGenres(ctx, mediaType)
}

// RelatedFilms returns published films sharing genres with the given film slug.
// Limit defaults to 12 and is clamped to 1..24.
func (s *CatalogService) RelatedFilms(ctx context.Context, slug string, limit int) ([]FilmView, error) {
	if limit <= 0 {
		limit = 12
	}
	if limit > 24 {
		limit = 24
	}
	film, err := s.films.BySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	related, err := s.films.Related(ctx, film.ID, limit)
	if err != nil {
		return nil, err
	}
	return toFilmViews(related), nil
}

package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type mockFilmRepo struct {
	films             []domain.Film
	genres            []domain.GenreWithCount
	lastGenreMediaTyp string
}

func (m *mockFilmRepo) BySlug(_ context.Context, slug string) (domain.Film, error) {
	for _, f := range m.films {
		if f.Slug == slug {
			return f, nil
		}
	}
	return domain.Film{}, domain.ErrFilmNotFound
}

func (m *mockFilmRepo) ByID(_ context.Context, id int64) (domain.Film, error) {
	for _, f := range m.films {
		if f.ID == id {
			return f, nil
		}
	}
	return domain.Film{}, domain.ErrFilmNotFound
}

func (m *mockFilmRepo) List(_ context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	var result []domain.Film
	for _, f := range m.films {
		if filter.YearFrom > 0 && f.ReleaseYear < filter.YearFrom {
			continue
		}
		if filter.YearTo > 0 && f.ReleaseYear > filter.YearTo {
			continue
		}
		result = append(result, f)
	}
	return result, nil
}

func (m *mockFilmRepo) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	films, err := m.List(ctx, filter)
	return len(films), err
}

func (m *mockFilmRepo) Search(_ context.Context, query string, limit int) ([]domain.Film, error) {
	var result []domain.Film
	q := strings.ToLower(query)
	for _, f := range m.films {
		if strings.Contains(strings.ToLower(f.Title), q) {
			result = append(result, f)
			if len(result) >= limit {
				break
			}
		}
	}
	return result, nil
}

func (m *mockFilmRepo) ListGenres(_ context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	m.lastGenreMediaTyp = mediaType
	return m.genres, nil
}

func TestCatalogService(t *testing.T) {
	sampleFilms := []domain.Film{
		{
			ID:          1,
			Slug:        "inception-2010",
			Title:       "Inception",
			ReleaseYear: 2010,
			VoteAverage: 8.8,
			Licensed:    true,
			PublishedAt: time.Now(),
		},
		{
			ID:          2,
			Slug:        "interstellar-2014",
			Title:       "Interstellar",
			ReleaseYear: 2014,
			VoteAverage: 8.6,
			Licensed:    true,
			PublishedAt: time.Now(),
		},
	}

	repo := &mockFilmRepo{films: sampleFilms}
	catSvc := service.NewCatalogService(repo)

	// 1. GetFilm - success
	film, err := catSvc.GetFilm(context.Background(), "inception-2010")
	if err != nil {
		t.Fatalf("unexpected error getting film: %v", err)
	}
	if film.Title != "Inception" {
		t.Errorf("expected Title Inception, got %s", film.Title)
	}

	// 2. GetFilm - not found
	_, err = catSvc.GetFilm(context.Background(), "non-existent")
	if !errors.Is(err, domain.ErrFilmNotFound) {
		t.Errorf("expected ErrFilmNotFound, got %v", err)
	}

	// 3. BrowseFilms with year filter
	filtered, err := catSvc.BrowseFilms(context.Background(), service.FilmFilter{YearFrom: 2012})
	if err != nil {
		t.Fatalf("unexpected error browsing films: %v", err)
	}
	if len(filtered) != 1 || filtered[0].Slug != "interstellar-2014" {
		t.Errorf("expected 1 interstellar film, got %d", len(filtered))
	}

	// 4. SearchFilms
	results, err := catSvc.SearchFilms(context.Background(), "Incep", 10)
	if err != nil {
		t.Fatalf("unexpected error searching films: %v", err)
	}
	if len(results) != 1 || results[0].Slug != "inception-2010" {
		t.Errorf("expected 1 search result, got %d", len(results))
	}

	// 5. ListGenres defaults to film unless series
	repo.genres = []domain.GenreWithCount{{Slug: "sci-fi", Name: "Sci-Fi", Count: 2}}
	genres, err := catSvc.ListGenres(context.Background(), "")
	if err != nil {
		t.Fatalf("unexpected error listing genres: %v", err)
	}
	if repo.lastGenreMediaTyp != "film" || len(genres) != 1 {
		t.Errorf("expected mediaType=film and 1 genre, got %q and %d", repo.lastGenreMediaTyp, len(genres))
	}
	if _, err := catSvc.ListGenres(context.Background(), "series"); err != nil {
		t.Fatalf("unexpected error listing series genres: %v", err)
	}
	if repo.lastGenreMediaTyp != "series" {
		t.Errorf("expected mediaType=series, got %q", repo.lastGenreMediaTyp)
	}
	if _, err := catSvc.ListGenres(context.Background(), "invalid"); err != nil {
		t.Fatalf("unexpected error listing invalid genres: %v", err)
	}
	if repo.lastGenreMediaTyp != "film" {
		t.Errorf("expected invalid mediaType to default to film, got %q", repo.lastGenreMediaTyp)
	}
}

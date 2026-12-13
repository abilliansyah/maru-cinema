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
	related           []domain.Film
	lastGenreMediaTyp string
	lastRelatedID     int64
	lastRelatedLimit  int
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

func (m *mockFilmRepo) Related(_ context.Context, filmID int64, limit int) ([]domain.Film, error) {
	m.lastRelatedID = filmID
	m.lastRelatedLimit = limit
	return m.related, nil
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

func TestCatalogService_RelatedFilms_NotFound(t *testing.T) {
	repo := &mockFilmRepo{films: nil}
	catSvc := service.NewCatalogService(repo)

	_, err := catSvc.RelatedFilms(context.Background(), "does-not-exist", 12)
	if !errors.Is(err, domain.ErrFilmNotFound) {
		t.Fatalf("got error %v, want ErrFilmNotFound", err)
	}
}

func TestCatalogService_RelatedFilms_ClampsLimit(t *testing.T) {
	repo := &mockFilmRepo{
		films: []domain.Film{
			{ID: 7, Slug: "inception-2010", Title: "Inception", Licensed: true, PublishedAt: time.Now()},
		},
		related: []domain.Film{
			{ID: 8, Slug: "interstellar-2014", Title: "Interstellar", Licensed: true, PublishedAt: time.Now()},
		},
	}
	catSvc := service.NewCatalogService(repo)

	cases := []struct {
		name      string
		inLimit   int
		wantLimit int
	}{
		{name: "zero defaults to 12", inLimit: 0, wantLimit: 12},
		{name: "negative defaults to 12", inLimit: -5, wantLimit: 12},
		{name: "above 24 clamps to 24", inLimit: 100, wantLimit: 24},
		{name: "in-range passes through", inLimit: 6, wantLimit: 6},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			views, err := catSvc.RelatedFilms(context.Background(), "inception-2010", tc.inLimit)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if repo.lastRelatedID != 7 {
				t.Errorf("lastRelatedID = %d, want 7", repo.lastRelatedID)
			}
			if repo.lastRelatedLimit != tc.wantLimit {
				t.Errorf("lastRelatedLimit = %d, want %d", repo.lastRelatedLimit, tc.wantLimit)
			}
			if len(views) != 1 || views[0].Slug != "interstellar-2014" {
				t.Errorf("unexpected related views: %+v", views)
			}
		})
	}
}

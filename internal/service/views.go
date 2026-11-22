package service

import "github.com/abilliansyah/film-api/internal/domain"

// FilmView is the read model the application layer hands outward.
// It is a plain structure shaped here, not a database row or an HTTP object.
type FilmView struct {
	Slug        string
	Title       string
	Synopsis    string
	PosterURL   string
	TrailerURL  string
	StreamURL   string
	ReleaseYear int
	RuntimeMin  int
	VoteAverage float64
	Genres      []string
	Licensed    bool
}

func toFilmView(f domain.Film) FilmView {
	return FilmView{
		Slug:        f.Slug,
		Title:       f.Title,
		Synopsis:    f.Synopsis,
		PosterURL:   f.PosterURL,
		TrailerURL:  f.TrailerURL,
		StreamURL:   f.StreamURL,
		ReleaseYear: f.ReleaseYear,
		RuntimeMin:  f.RuntimeMin,
		VoteAverage: f.VoteAverage,
		Genres:      genreNames(f.Genres),
		Licensed:    f.Licensed,
	}
}

func toFilmViews(films []domain.Film) []FilmView {
	views := make([]FilmView, len(films))
	for i, f := range films {
		views[i] = toFilmView(f)
	}
	return views
}

func genreNames(genres []domain.Genre) []string {
	names := make([]string, len(genres))
	for i, g := range genres {
		names[i] = g.Name
	}
	return names
}

package handler

import "github.com/abilliansyah/film-api/internal/service"

// filmResponse is the JSON shape of a film. It is deliberately separate from
// service.FilmView so the API contract can evolve without touching the use case.
type filmResponse struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Synopsis    string   `json:"synopsis"`
	PosterURL   string   `json:"poster_url"`
	TrailerURL  string   `json:"trailer_url"`
	StreamURL   string   `json:"stream_url,omitempty"`
	ReleaseYear int      `json:"release_year"`
	RuntimeMin  int      `json:"runtime_min"`
	VoteAverage float64  `json:"vote_average"`
	Genres      []string `json:"genres"`
	Licensed    bool     `json:"licensed"`
}

func toFilmResponse(v service.FilmView) filmResponse {
	return filmResponse{
		Slug:        v.Slug,
		Title:       v.Title,
		Synopsis:    v.Synopsis,
		PosterURL:   v.PosterURL,
		TrailerURL:  v.TrailerURL,
		StreamURL:   v.StreamURL,
		ReleaseYear: v.ReleaseYear,
		RuntimeMin:  v.RuntimeMin,
		VoteAverage: v.VoteAverage,
		Genres:      v.Genres,
		Licensed:    v.Licensed,
	}
}

func toFilmResponses(views []service.FilmView) []filmResponse {
	out := make([]filmResponse, len(views))
	for i, v := range views {
		out[i] = toFilmResponse(v)
	}
	return out
}

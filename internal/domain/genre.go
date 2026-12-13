package domain

import "errors"

// Genre is a film category.
type Genre struct {
	ID   int64  `json:"id,omitempty"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// GenreWithCount represents a genre along with its count of published items.
type GenreWithCount struct {
	Slug  string `json:"slug"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Validate checks the genre's invariants.
func (g Genre) Validate() error {
	if g.Slug == "" {
		return errors.New("genre slug is required")
	}
	if g.Name == "" {
		return errors.New("genre name is required")
	}
	return nil
}

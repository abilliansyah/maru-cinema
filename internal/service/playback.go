package service

import (
	"context"
	"errors"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

// PlaybackService issues signed playback URLs, enforcing that only playable films are served.
type PlaybackService struct {
	films  FilmRepository
	signer PlaybackSigner
}

// NewPlaybackService constructs a PlaybackService from its ports.
func NewPlaybackService(films FilmRepository, signer PlaybackSigner) *PlaybackService {
	return &PlaybackService{films: films, signer: signer}
}

// Playback returns a time-limited PlaybackInfo for streaming the film identified by slug.
func (s *PlaybackService) Playback(ctx context.Context, slug string) (domain.PlaybackInfo, error) {
	film, err := s.films.BySlug(ctx, slug)
	if err != nil {
		return domain.PlaybackInfo{}, err
	}
	if !film.IsPlayable() {
		return domain.PlaybackInfo{}, errors.New("film is not available for playback")
	}
	return s.signer.Sign(ctx, film, 2*time.Hour)
}

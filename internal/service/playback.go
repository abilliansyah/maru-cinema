package service

import (
	"context"
	"errors"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

// ErrSubtitleNotFound is returned when a requested subtitle file is unavailable for a film.
var ErrSubtitleNotFound = errors.New("subtitle not found")

// SubtitleFetcher fetches WebVTT subtitle content for a film and subtitle filename.
type SubtitleFetcher interface {
	FetchSubtitle(ctx context.Context, film domain.Film, fileName string) (string, error)
}

// PlaybackService issues signed playback URLs, enforcing that only playable films are served.
type PlaybackService struct {
	films     FilmRepository
	signer    PlaybackSigner
	subtitles SubtitleFetcher
}

// NewPlaybackService constructs a PlaybackService from its ports.
func NewPlaybackService(films FilmRepository, signer PlaybackSigner) *PlaybackService {
	return &PlaybackService{films: films, signer: signer}
}

// SetSubtitleFetcher configures an optional subtitle fetcher for same-origin WebVTT delivery.
func (s *PlaybackService) SetSubtitleFetcher(f SubtitleFetcher) {
	s.subtitles = f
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

// Subtitle returns WebVTT subtitle text for a playable film and verified subtitle filename.
func (s *PlaybackService) Subtitle(ctx context.Context, slug, fileName string) (string, error) {
	film, err := s.films.BySlug(ctx, slug)
	if err != nil {
		return "", err
	}
	if !film.IsPlayable() {
		return "", errors.New("film is not available for playback")
	}
	if s.subtitles == nil {
		return "", ErrSubtitleNotFound
	}
	return s.subtitles.FetchSubtitle(ctx, film, fileName)
}

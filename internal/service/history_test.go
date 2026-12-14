package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type deletedHistoryCall struct {
	userID    int64
	mediaType string
	mediaSlug string
}

type stubHistoryRepo struct {
	upserted         []domain.WatchHistoryItem
	upsertedEpisodes []domain.EpisodeProgress
	deleted          []deletedHistoryCall
	listItems        []domain.WatchHistoryItem
	byMediaItem      *domain.WatchHistoryItem
	episodeList      []domain.EpisodeProgress
	lastLimit        int
	err              error
}

func (s *stubHistoryRepo) Upsert(ctx context.Context, item domain.WatchHistoryItem) error {
	if s.err != nil {
		return s.err
	}
	s.upserted = append(s.upserted, item)
	return nil
}

func (s *stubHistoryRepo) List(ctx context.Context, userID int64, limit int) ([]domain.WatchHistoryItem, error) {
	s.lastLimit = limit
	if s.err != nil {
		return nil, s.err
	}
	return s.listItems, nil
}

func (s *stubHistoryRepo) Delete(ctx context.Context, userID int64, mediaType, mediaSlug string) error {
	if s.err != nil {
		return s.err
	}
	s.deleted = append(s.deleted, deletedHistoryCall{
		userID:    userID,
		mediaType: mediaType,
		mediaSlug: mediaSlug,
	})
	return nil
}

func (s *stubHistoryRepo) GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.byMediaItem, nil
}

func (s *stubHistoryRepo) UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error {
	if s.err != nil {
		return s.err
	}
	s.upsertedEpisodes = append(s.upsertedEpisodes, ep)
	return nil
}

func (s *stubHistoryRepo) ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.episodeList, nil
}

func TestHistoryService_RecordProgress(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects invalid media_type", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)
		err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:    1,
			MediaType: "podcast",
			MediaSlug: "foo",
		})
		if err == nil {
			t.Fatal("expected error for invalid media_type, got nil")
		}
	})

	t.Run("rejects empty media_slug", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)
		err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:    1,
			MediaType: "film",
			MediaSlug: "   ",
		})
		if err == nil {
			t.Fatal("expected error for empty media_slug, got nil")
		}
	})

	t.Run("rejects negative progress or duration", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)
		if err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:          1,
			MediaType:       "film",
			MediaSlug:       "matrix",
			ProgressSeconds: -1,
			DurationSeconds: 100,
		}); err == nil {
			t.Fatal("expected error for negative progress_seconds")
		}

		if err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:          1,
			MediaType:       "series",
			MediaSlug:       "dark",
			ProgressSeconds: 10,
			DurationSeconds: -5,
		}); err == nil {
			t.Fatal("expected error for negative duration_seconds")
		}
	})

	t.Run("records valid film and series progress", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:          7,
			MediaType:       "film",
			MediaSlug:       "inception",
			Title:           "Inception",
			PosterURL:       "https://example.com/poster.jpg",
			ProgressSeconds: 120,
			DurationSeconds: 8880,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.upserted) != 1 || repo.upserted[0].MediaSlug != "inception" {
			t.Fatalf("unexpected upserted items: %+v", repo.upserted)
		}
	})

	t.Run("film forces season and episode to 0 and never calls UpsertEpisodeProgress", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:          7,
			MediaType:       "film",
			MediaSlug:       "inception",
			ProgressSeconds: 2700,
			DurationSeconds: 3000,
			SeasonNumber:    2,
			EpisodeNumber:   5,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.upserted) != 1 {
			t.Fatalf("upserted len = %d, want 1", len(repo.upserted))
		}
		if repo.upserted[0].SeasonNumber != 0 || repo.upserted[0].EpisodeNumber != 0 {
			t.Errorf("got S%dE%d, want S0E0", repo.upserted[0].SeasonNumber, repo.upserted[0].EpisodeNumber)
		}
		if len(repo.upsertedEpisodes) != 0 {
			t.Errorf("expected no episode progress upserts for film, got %+v", repo.upsertedEpisodes)
		}
	})

	t.Run("rejects negative or partial series coordinates", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		cases := []struct {
			name   string
			season int
			ep     int
		}{
			{"negative season", -1, 1},
			{"negative episode", 1, -1},
			{"season without episode", 1, 0},
			{"episode without season", 0, 3},
		}
		for _, tc := range cases {
			err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
				UserID:          1,
				MediaType:       "series",
				MediaSlug:       "dark-2017",
				ProgressSeconds: 100,
				DurationSeconds: 3000,
				SeasonNumber:    tc.season,
				EpisodeNumber:   tc.ep,
			})
			if !errors.Is(err, service.ErrInvalidHistoryInput) {
				t.Errorf("%s: err = %v, want ErrInvalidHistoryInput", tc.name, err)
			}
		}
	})

	t.Run("series episode at 90% marks completed true", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:          7,
			MediaType:       "series",
			MediaSlug:       "dark-2017",
			ProgressSeconds: 2700,
			DurationSeconds: 3000,
			SeasonNumber:    1,
			EpisodeNumber:   4,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.upsertedEpisodes) != 1 {
			t.Fatalf("upsertedEpisodes len = %d, want 1", len(repo.upsertedEpisodes))
		}
		ep := repo.upsertedEpisodes[0]
		if ep.SeriesSlug != "dark-2017" || ep.SeasonNumber != 1 || ep.EpisodeNumber != 4 || !ep.Completed {
			t.Errorf("got episode %+v, want dark-2017 S1E4 Completed=true", ep)
		}
	})

	t.Run("series episode at 89% marks completed false", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		err := svc.RecordProgress(ctx, domain.WatchHistoryItem{
			UserID:          7,
			MediaType:       "series",
			MediaSlug:       "dark-2017",
			ProgressSeconds: 2670,
			DurationSeconds: 3000,
			SeasonNumber:    1,
			EpisodeNumber:   4,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.upsertedEpisodes) != 1 {
			t.Fatalf("upsertedEpisodes len = %d, want 1", len(repo.upsertedEpisodes))
		}
		if repo.upsertedEpisodes[0].Completed {
			t.Errorf("expected Completed=false at 89%%, got true")
		}
	})
}

func TestHistoryService_DeleteHistory(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects invalid media type or empty slug", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		if err := svc.DeleteHistory(ctx, 1, "invalid", "dark-2017"); !errors.Is(err, service.ErrInvalidHistoryInput) {
			t.Errorf("invalid type err = %v, want ErrInvalidHistoryInput", err)
		}
		if err := svc.DeleteHistory(ctx, 1, "series", "   "); !errors.Is(err, service.ErrInvalidHistoryInput) {
			t.Errorf("empty slug err = %v, want ErrInvalidHistoryInput", err)
		}
	})

	t.Run("calls repo.Delete with trimmed slug", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		if err := svc.DeleteHistory(ctx, 42, "series", "  dark-2017  "); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(repo.deleted) != 1 || repo.deleted[0].userID != 42 || repo.deleted[0].mediaType != "series" || repo.deleted[0].mediaSlug != "dark-2017" {
			t.Errorf("unexpected deleted calls: %+v", repo.deleted)
		}
	})
}

func TestHistoryService_GetSeriesProgress(t *testing.T) {
	ctx := context.Background()

	t.Run("rejects empty slug", func(t *testing.T) {
		repo := &stubHistoryRepo{}
		svc := service.NewHistoryService(repo)

		if _, err := svc.GetSeriesProgress(ctx, 1, "   "); !errors.Is(err, service.ErrInvalidHistoryInput) {
			t.Errorf("err = %v, want ErrInvalidHistoryInput", err)
		}
	})

	t.Run("returns LastWatched and non-nil Episodes", func(t *testing.T) {
		last := &domain.WatchHistoryItem{
			UserID:        42,
			MediaType:     "series",
			MediaSlug:     "dark-2017",
			SeasonNumber:  1,
			EpisodeNumber: 2,
		}
		repo := &stubHistoryRepo{
			byMediaItem: last,
			episodeList: nil,
		}
		svc := service.NewHistoryService(repo)

		got, err := svc.GetSeriesProgress(ctx, 42, "  dark-2017 ")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.LastWatched != last {
			t.Errorf("LastWatched = %+v, want %+v", got.LastWatched, last)
		}
		if got.Episodes == nil {
			t.Errorf("Episodes = nil, want non-nil empty slice")
		}
	})
}

func TestHistoryService_List(t *testing.T) {
	ctx := context.Background()

	t.Run("clamps limit default 20 and max 50", func(t *testing.T) {
		repo := &stubHistoryRepo{
			listItems: []domain.WatchHistoryItem{{MediaType: "film", MediaSlug: "a"}},
		}
		svc := service.NewHistoryService(repo)

		if _, err := svc.List(ctx, 1, 0); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastLimit != 20 {
			t.Errorf("limit = %d, want 20", repo.lastLimit)
		}

		if _, err := svc.List(ctx, 1, 100); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastLimit != 50 {
			t.Errorf("limit = %d, want 50", repo.lastLimit)
		}

		if _, err := svc.List(ctx, 1, 12); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if repo.lastLimit != 12 {
			t.Errorf("limit = %d, want 12", repo.lastLimit)
		}
	})
}

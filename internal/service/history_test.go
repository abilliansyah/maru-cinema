package service_test

import (
	"context"
	"testing"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubHistoryRepo struct {
	upserted  []domain.WatchHistoryItem
	listItems []domain.WatchHistoryItem
	lastLimit int
	err       error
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
	return s.err
}

func (s *stubHistoryRepo) GetByMedia(ctx context.Context, userID int64, mediaType, mediaSlug string) (*domain.WatchHistoryItem, error) {
	return nil, s.err
}

func (s *stubHistoryRepo) UpsertEpisodeProgress(ctx context.Context, userID int64, ep domain.EpisodeProgress) error {
	return s.err
}

func (s *stubHistoryRepo) ListEpisodeProgress(ctx context.Context, userID int64, seriesSlug string) ([]domain.EpisodeProgress, error) {
	return []domain.EpisodeProgress{}, s.err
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

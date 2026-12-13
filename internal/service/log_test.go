package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubLogRepo struct {
	upserted      []domain.MediaLog
	deleted       []string
	byUserMedia   map[string]*domain.MediaLog
	stats         domain.MediaCommunityStats
	reviews       []domain.ReviewItem
	userLogs      []domain.ReviewItem
	mostLiked     []domain.MostLikedItem
	recentReviews []domain.ReviewItem
	likeCount     int
	likeErr       error

	lastFilter    string
	lastMediaType string
	lastSort      string
	lastLimit     int
	lastOffset    int
}

func newStubLogRepo() *stubLogRepo {
	return &stubLogRepo{
		byUserMedia: make(map[string]*domain.MediaLog),
	}
}

func (s *stubLogRepo) Upsert(_ context.Context, log domain.MediaLog) (domain.MediaLog, error) {
	log.ID = int64(len(s.upserted) + 1)
	now := time.Now().UTC()
	log.CreatedAt = now
	log.UpdatedAt = now
	s.upserted = append(s.upserted, log)
	copyLog := log
	s.byUserMedia[log.MediaType+":"+log.MediaSlug] = &copyLog
	return log, nil
}

func (s *stubLogRepo) Delete(_ context.Context, userID int64, mediaType, mediaSlug string) error {
	key := mediaType + ":" + mediaSlug
	s.deleted = append(s.deleted, key)
	delete(s.byUserMedia, key)
	return nil
}

func (s *stubLogRepo) GetByUserAndMedia(_ context.Context, userID int64, mediaType, mediaSlug string) (*domain.MediaLog, error) {
	return s.byUserMedia[mediaType+":"+mediaSlug], nil
}

func (s *stubLogRepo) GetMediaStats(_ context.Context, mediaType, mediaSlug string) (domain.MediaCommunityStats, error) {
	st := s.stats
	st.MediaType = mediaType
	st.MediaSlug = mediaSlug
	return st, nil
}

func (s *stubLogRepo) ListMediaReviews(_ context.Context, mediaType, mediaSlug, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	s.lastSort = sort
	s.lastLimit = limit
	s.lastOffset = offset
	return s.reviews, nil
}

func (s *stubLogRepo) ListUserLogs(_ context.Context, userID int64, filter, mediaType, sort string, viewerID int64, limit, offset int) ([]domain.ReviewItem, error) {
	s.lastFilter = filter
	s.lastMediaType = mediaType
	s.lastSort = sort
	s.lastLimit = limit
	s.lastOffset = offset
	return s.userLogs, nil
}

func (s *stubLogRepo) SetReviewLike(_ context.Context, userID, logID int64, liked bool) (int, error) {
	if s.likeErr != nil {
		return 0, s.likeErr
	}
	return s.likeCount, nil
}

func (s *stubLogRepo) MostLiked(_ context.Context, limit int) ([]domain.MostLikedItem, error) {
	s.lastLimit = limit
	return s.mostLiked, nil
}

func (s *stubLogRepo) RecentReviews(_ context.Context, viewerID int64, limit int) ([]domain.ReviewItem, error) {
	s.lastLimit = limit
	return s.recentReviews, nil
}

type stubLogFilmRepo struct {
	films map[string]domain.Film
}

func (s *stubLogFilmRepo) BySlug(_ context.Context, slug string) (domain.Film, error) {
	f, ok := s.films[slug]
	if !ok {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	return f, nil
}
func (s *stubLogFilmRepo) ByID(context.Context, int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (s *stubLogFilmRepo) List(context.Context, service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubLogFilmRepo) Count(context.Context, service.FilmFilter) (int, error) { return 0, nil }
func (s *stubLogFilmRepo) Search(context.Context, string, int) ([]domain.Film, error) {
	return nil, nil
}
func (s *stubLogFilmRepo) ListGenres(context.Context, string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (s *stubLogFilmRepo) Related(context.Context, int64, int) ([]domain.Film, error) {
	return nil, nil
}

type stubLogSeriesRepo struct {
	series map[string]domain.Series
}

func (s *stubLogSeriesRepo) BySlug(_ context.Context, slug string) (domain.Series, error) {
	ser, ok := s.series[slug]
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return ser, nil
}
func (s *stubLogSeriesRepo) ByID(context.Context, int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (s *stubLogSeriesRepo) List(context.Context, service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (s *stubLogSeriesRepo) Count(context.Context, service.SeriesFilter) (int, error) { return 0, nil }
func (s *stubLogSeriesRepo) GetSeasons(context.Context, int64) ([]domain.Season, error) {
	return nil, nil
}
func (s *stubLogSeriesRepo) GetEpisodes(context.Context, int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubLogSeriesRepo) GetEpisodesBySeriesID(context.Context, int64) ([]domain.Episode, error) {
	return nil, nil
}
func (s *stubLogSeriesRepo) GetEpisode(context.Context, string, int, int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (s *stubLogSeriesRepo) SaveSeason(context.Context, int64, domain.Season) (int64, error) {
	return 0, nil
}
func (s *stubLogSeriesRepo) SaveEpisode(context.Context, int64, int64, domain.Episode) error {
	return nil
}
func (s *stubLogSeriesRepo) SaveEpisodesBatch(context.Context, int64, int64, []domain.Episode) error {
	return nil
}
func (s *stubLogSeriesRepo) UpdateOverviewAndTrailer(context.Context, int64, string, string) error {
	return nil
}
func (s *stubLogSeriesRepo) Related(context.Context, int64, int) ([]domain.Series, error) {
	return nil, nil
}

type stubLogUserLookup struct {
	users map[string]domain.User
}

func (s *stubLogUserLookup) ByUsername(_ context.Context, username string) (domain.User, error) {
	u, ok := s.users[domain.NormalizeUsername(username)]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func floatPtr(v float64) *float64 { return &v }

func TestLogService_UpsertLog(t *testing.T) {
	ctx := context.Background()

	newSvc := func() (*service.LogService, *stubLogRepo) {
		logs := newStubLogRepo()
		films := &stubLogFilmRepo{
			films: map[string]domain.Film{
				"dune-part-two": {
					ID:          10,
					Slug:        "dune-part-two",
					Title:       "Dune: Part Two",
					PosterURL:   "https://img/dune2.jpg",
					ReleaseYear: 2024,
				},
			},
		}
		series := &stubLogSeriesRepo{
			series: map[string]domain.Series{
				"severance": {
					ID:           20,
					Slug:         "severance",
					Title:        "Severance",
					PosterPath:   "https://img/sev.jpg",
					FirstAirYear: 2022,
				},
			},
		}
		users := &stubLogUserLookup{
			users: map[string]domain.User{
				"cinephile": {ID: 42, Username: "cinephile", DisplayName: "Cine Phile"},
			},
		}
		return service.NewLogService(logs, films, series, users), logs
	}

	t.Run("valid film log populates catalog snapshot and saves", func(t *testing.T) {
		svc, repo := newSvc()
		watchedAt := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

		saved, deleted, err := svc.UpsertLog(ctx, 42, "film", "dune-part-two", service.LogUpsertInput{
			Watched:         true,
			Liked:           true,
			Rating:          floatPtr(4.5),
			ReviewText:      "  Masterpiece sci-fi!  ",
			ContainsSpoiler: true,
			WatchedAt:       &watchedAt,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if deleted {
			t.Fatalf("deleted = true, want false")
		}
		if saved == nil || saved.Title != "Dune: Part Two" || saved.PosterURL != "https://img/dune2.jpg" || saved.ReleaseYear != 2024 {
			t.Errorf("unexpected catalog snapshot: %+v", saved)
		}
		if saved.ReviewText != "Masterpiece sci-fi!" {
			t.Errorf("ReviewText = %q, want trimmed", saved.ReviewText)
		}
		if saved.Rating == nil || *saved.Rating != 4.5 {
			t.Errorf("Rating = %v, want 4.5", saved.Rating)
		}
		if len(repo.upserted) != 1 {
			t.Errorf("upserted count = %d, want 1", len(repo.upserted))
		}
	})

	t.Run("valid series log populates series snapshot", func(t *testing.T) {
		svc, _ := newSvc()
		saved, deleted, err := svc.UpsertLog(ctx, 42, "series", "severance", service.LogUpsertInput{
			Watched: true,
			Rating:  floatPtr(5.0),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if deleted {
			t.Fatalf("deleted = true, want false")
		}
		if saved.Title != "Severance" || saved.PosterURL != "https://img/sev.jpg" || saved.ReleaseYear != 2022 {
			t.Errorf("unexpected series snapshot: %+v", saved)
		}
	})

	t.Run("unwatched with rating returns ErrCannotUnwatchRated", func(t *testing.T) {
		svc, repo := newSvc()
		_, _, err := svc.UpsertLog(ctx, 42, "film", "dune-part-two", service.LogUpsertInput{
			Watched: false,
			Rating:  floatPtr(3.5),
		})
		if !errors.Is(err, domain.ErrCannotUnwatchRated) {
			t.Fatalf("err = %v, want ErrCannotUnwatchRated", err)
		}
		if len(repo.upserted) != 0 {
			t.Errorf("should not upsert on invalid state")
		}
	})

	t.Run("unwatched with review returns ErrCannotUnwatchRated", func(t *testing.T) {
		svc, _ := newSvc()
		_, _, err := svc.UpsertLog(ctx, 42, "film", "dune-part-two", service.LogUpsertInput{
			Watched:    false,
			ReviewText: "Great cinematography",
		})
		if !errors.Is(err, domain.ErrCannotUnwatchRated) {
			t.Fatalf("err = %v, want ErrCannotUnwatchRated", err)
		}
	})

	t.Run("liked without watched is allowed", func(t *testing.T) {
		svc, repo := newSvc()
		saved, deleted, err := svc.UpsertLog(ctx, 42, "film", "dune-part-two", service.LogUpsertInput{
			Watched: false,
			Liked:   true,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if deleted {
			t.Fatalf("deleted = true, want false")
		}
		if saved == nil || saved.Watched || !saved.Liked {
			t.Errorf("unexpected saved log: %+v", saved)
		}
		if len(repo.upserted) != 1 {
			t.Errorf("upserted count = %d, want 1", len(repo.upserted))
		}
	})

	t.Run("empty state auto-deletes ghost row and returns deleted=true", func(t *testing.T) {
		svc, repo := newSvc()
		saved, deleted, err := svc.UpsertLog(ctx, 42, "film", "dune-part-two", service.LogUpsertInput{
			Watched:    false,
			Liked:      false,
			Rating:     nil,
			ReviewText: "   ",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !deleted {
			t.Fatalf("deleted = false, want true")
		}
		if saved != nil {
			t.Errorf("saved = %+v, want nil", saved)
		}
		if len(repo.deleted) != 1 || repo.deleted[0] != "film:dune-part-two" {
			t.Errorf("deleted = %v, want [film:dune-part-two]", repo.deleted)
		}
	})

	t.Run("invalid media type returns ErrInvalidMediaType", func(t *testing.T) {
		svc, _ := newSvc()
		_, _, err := svc.UpsertLog(ctx, 42, "anime", "dune-part-two", service.LogUpsertInput{Watched: true})
		if !errors.Is(err, domain.ErrInvalidMediaType) {
			t.Fatalf("err = %v, want ErrInvalidMediaType", err)
		}
	})

	t.Run("invalid rating returns ErrInvalidRating", func(t *testing.T) {
		svc, _ := newSvc()
		_, _, err := svc.UpsertLog(ctx, 42, "film", "dune-part-two", service.LogUpsertInput{
			Watched: true,
			Rating:  floatPtr(3.7),
		})
		if !errors.Is(err, domain.ErrInvalidRating) {
			t.Fatalf("err = %v, want ErrInvalidRating", err)
		}
	})

	t.Run("missing media returns ErrMediaNotFound", func(t *testing.T) {
		svc, _ := newSvc()
		_, _, err := svc.UpsertLog(ctx, 42, "film", "nonexistent", service.LogUpsertInput{Watched: true})
		if !errors.Is(err, domain.ErrMediaNotFound) {
			t.Fatalf("err = %v, want ErrMediaNotFound", err)
		}
	})
}

func TestLogService_ReadAndCommunityMethods(t *testing.T) {
	ctx := context.Background()
	logs := newStubLogRepo()
	logs.stats = domain.MediaCommunityStats{WatchedCount: 15, LikedCount: 7, RatingCount: 10, AverageRating: 4.1}
	logs.byUserMedia["film:dune-part-two"] = &domain.MediaLog{ID: 5, UserID: 42, MediaType: "film", MediaSlug: "dune-part-two", Watched: true}
	logs.likeCount = 9
	users := &stubLogUserLookup{
		users: map[string]domain.User{
			"cinephile": {ID: 42, Username: "cinephile", DisplayName: "Cine Phile"},
		},
	}
	svc := service.NewLogService(logs, &stubLogFilmRepo{}, &stubLogSeriesRepo{}, users)

	t.Run("GetMediaCommunity attaches myLog when viewerID > 0", func(t *testing.T) {
		stats, myLog, err := svc.GetMediaCommunity(ctx, "film", "dune-part-two", 42)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if stats.WatchedCount != 15 || myLog == nil || myLog.ID != 5 || stats.MyLog == nil {
			t.Errorf("unexpected community result: stats=%+v myLog=%+v", stats, myLog)
		}
	})

	t.Run("GetMediaCommunity returns nil myLog for anonymous viewer", func(t *testing.T) {
		stats, myLog, err := svc.GetMediaCommunity(ctx, "film", "dune-part-two", 0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if myLog != nil || stats.MyLog != nil {
			t.Errorf("expected nil myLog for anonymous viewer, got %+v", myLog)
		}
	})

	t.Run("ListUserLogsByUsername resolves user and normalizes defaults", func(t *testing.T) {
		items, err := svc.ListUserLogsByUsername(ctx, "CinePhile", "unknown", "all", "invalid", 0, 0, -5)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if items == nil {
			t.Errorf("expected non-nil empty slice")
		}
		if logs.lastFilter != "all" || logs.lastSort != "recent" || logs.lastLimit != 24 || logs.lastOffset != 0 {
			t.Errorf("unexpected normalized params: filter=%q sort=%q limit=%d offset=%d", logs.lastFilter, logs.lastSort, logs.lastLimit, logs.lastOffset)
		}
	})

	t.Run("ListUserLogsByUsername unknown user returns ErrUserNotFound", func(t *testing.T) {
		_, err := svc.ListUserLogsByUsername(ctx, "ghost", "all", "all", "recent", 0, 10, 0)
		if !errors.Is(err, domain.ErrUserNotFound) {
			t.Fatalf("err = %v, want ErrUserNotFound", err)
		}
	})

	t.Run("ToggleReviewLike returns updated like count", func(t *testing.T) {
		cnt, err := svc.ToggleReviewLike(ctx, 42, 5, true)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cnt != 9 {
			t.Errorf("cnt = %d, want 9", cnt)
		}
	})

	t.Run("MostLiked and RecentReviews return non-nil slices with default limits", func(t *testing.T) {
		ml, err := svc.MostLiked(ctx, 0)
		if err != nil || ml == nil || logs.lastLimit != 16 {
			t.Errorf("MostLiked got ml=%v err=%v limit=%d", ml, err, logs.lastLimit)
		}
		rr, err := svc.RecentReviews(ctx, 0, 0)
		if err != nil || rr == nil || logs.lastLimit != 6 {
			t.Errorf("RecentReviews got rr=%v err=%v limit=%d", rr, err, logs.lastLimit)
		}
	})
}

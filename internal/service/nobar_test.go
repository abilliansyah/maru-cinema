package service_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubNobarClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *stubNobarClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *stubNobarClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type stubNobarFilmRepo struct {
	bySlug map[string]domain.Film
}

func (r *stubNobarFilmRepo) BySlug(ctx context.Context, slug string) (domain.Film, error) {
	f, ok := r.bySlug[slug]
	if !ok {
		return domain.Film{}, domain.ErrFilmNotFound
	}
	return f, nil
}
func (r *stubNobarFilmRepo) ByID(ctx context.Context, id int64) (domain.Film, error) {
	return domain.Film{}, domain.ErrFilmNotFound
}
func (r *stubNobarFilmRepo) List(ctx context.Context, filter service.FilmFilter) ([]domain.Film, error) {
	return nil, nil
}
func (r *stubNobarFilmRepo) Count(ctx context.Context, filter service.FilmFilter) (int, error) {
	return 0, nil
}
func (r *stubNobarFilmRepo) Search(ctx context.Context, query string, limit int) ([]domain.Film, error) {
	return nil, nil
}
func (r *stubNobarFilmRepo) ListGenres(ctx context.Context, mediaType string) ([]domain.GenreWithCount, error) {
	return nil, nil
}
func (r *stubNobarFilmRepo) Related(ctx context.Context, filmID int64, limit int) ([]domain.Film, error) {
	return nil, nil
}

type stubNobarSeriesRepo struct {
	bySlug map[string]domain.Series
}

func (r *stubNobarSeriesRepo) BySlug(ctx context.Context, slug string) (domain.Series, error) {
	s, ok := r.bySlug[slug]
	if !ok {
		return domain.Series{}, domain.ErrSeriesNotFound
	}
	return s, nil
}
func (r *stubNobarSeriesRepo) ByID(ctx context.Context, id int64) (domain.Series, error) {
	return domain.Series{}, domain.ErrSeriesNotFound
}
func (r *stubNobarSeriesRepo) List(ctx context.Context, filter service.SeriesFilter) ([]domain.Series, error) {
	return nil, nil
}
func (r *stubNobarSeriesRepo) Count(ctx context.Context, filter service.SeriesFilter) (int, error) {
	return 0, nil
}
func (r *stubNobarSeriesRepo) GetSeasons(ctx context.Context, seriesID int64) ([]domain.Season, error) {
	return nil, nil
}
func (r *stubNobarSeriesRepo) GetEpisodes(ctx context.Context, seasonID int64) ([]domain.Episode, error) {
	return nil, nil
}
func (r *stubNobarSeriesRepo) GetEpisodesBySeriesID(ctx context.Context, seriesID int64) ([]domain.Episode, error) {
	return nil, nil
}
func (r *stubNobarSeriesRepo) GetEpisode(ctx context.Context, seriesSlug string, seasonNum, episodeNum int) (domain.Episode, error) {
	return domain.Episode{}, domain.ErrEpisodeNotFound
}
func (r *stubNobarSeriesRepo) SaveSeason(ctx context.Context, seriesID int64, s domain.Season) (int64, error) {
	return 0, nil
}
func (r *stubNobarSeriesRepo) SaveEpisode(ctx context.Context, seriesID, seasonID int64, e domain.Episode) error {
	return nil
}
func (r *stubNobarSeriesRepo) SaveEpisodesBatch(ctx context.Context, seriesID, seasonID int64, episodes []domain.Episode) error {
	return nil
}
func (r *stubNobarSeriesRepo) UpdateOverviewAndTrailer(ctx context.Context, seriesID int64, overview, trailerURL string) error {
	return nil
}
func (r *stubNobarSeriesRepo) Related(ctx context.Context, seriesID int64, limit int) ([]domain.Series, error) {
	return nil, nil
}

type stubNobarUserRepo struct {
	byID map[int64]domain.User
}

func (r *stubNobarUserRepo) ByEmail(ctx context.Context, email string) (domain.User, error) {
	return domain.User{}, domain.ErrUserNotFound
}
func (r *stubNobarUserRepo) ByID(ctx context.Context, id int64) (domain.User, error) {
	u, ok := r.byID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}
func (r *stubNobarUserRepo) Create(ctx context.Context, u domain.User) (domain.User, error) {
	return u, nil
}

func newTestNobarService() (*service.NobarService, *stubNobarClock) {
	clk := &stubNobarClock{now: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}
	films := &stubNobarFilmRepo{
		bySlug: map[string]domain.Film{
			"inception": {
				ID:        1,
				Slug:      "inception",
				Title:     "Inception",
				PosterURL: "https://img.example/inception.jpg",
			},
		},
	}
	series := &stubNobarSeriesRepo{
		bySlug: map[string]domain.Series{
			"severance": {
				ID:         2,
				Slug:       "severance",
				Title:      "Severance",
				PosterPath: "https://img.example/severance.jpg",
			},
		},
	}
	users := &stubNobarUserRepo{
		byID: map[int64]domain.User{
			10: {ID: 10, Username: "hostuser", DisplayName: "Host User", Email: "host@secret.local", PasswordHash: "hash1"},
			20: {ID: 20, Username: "guestuser", DisplayName: "Guest User", Email: "guest@secret.local", PasswordHash: "hash2"},
		},
	}
	return service.NewNobarService(films, series, users, clk), clk
}

func TestNobarService_CreateRoom(t *testing.T) {
	ctx := context.Background()
	svc, clk := newTestNobarService()

	t.Run("creates film room with zeroed season and episode", func(t *testing.T) {
		snap, err := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{
			MediaType:     "film",
			MediaSlug:     "inception",
			SeasonNumber:  2,
			EpisodeNumber: 3,
		})
		if err != nil {
			t.Fatalf("CreateRoom film failed: %v", err)
		}
		if len(snap.State.Code) != 6 {
			t.Errorf("expected 6-char code, got %q", snap.State.Code)
		}
		if snap.State.MediaType != "film" || snap.State.MediaSlug != "inception" {
			t.Errorf("unexpected media: %+v", snap.State)
		}
		if snap.State.Title != "Inception" || snap.State.PosterURL != "https://img.example/inception.jpg" {
			t.Errorf("unexpected metadata: %+v", snap.State)
		}
		if snap.State.SeasonNumber != 0 || snap.State.EpisodeNumber != 0 {
			t.Errorf("expected 0/0 season/episode for film, got %d/%d", snap.State.SeasonNumber, snap.State.EpisodeNumber)
		}
		if snap.State.Playing || snap.State.PositionSec != 0 || snap.State.HostUserID != 10 {
			t.Errorf("unexpected initial state: %+v", snap.State)
		}
		if !snap.State.CreatedAt.Equal(clk.Now()) || !snap.State.UpdatedAt.Equal(clk.Now()) {
			t.Errorf("expected timestamps equal to clock")
		}
		if len(snap.Participants) != 1 || snap.Participants[0].Username != "hostuser" || !snap.Participants[0].IsHost {
			t.Errorf("expected host participant, got %+v", snap.Participants)
		}
	})

	t.Run("creates series room defaulting to S1E1", func(t *testing.T) {
		snap, err := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{
			MediaType: "series",
			MediaSlug: "severance",
		})
		if err != nil {
			t.Fatalf("CreateRoom series failed: %v", err)
		}
		if snap.State.SeasonNumber != 1 || snap.State.EpisodeNumber != 1 {
			t.Errorf("expected default S1E1, got S%dE%d", snap.State.SeasonNumber, snap.State.EpisodeNumber)
		}
		if snap.State.PosterURL != "https://img.example/severance.jpg" {
			t.Errorf("expected series poster_path, got %q", snap.State.PosterURL)
		}
	})

	t.Run("returns error for missing media or invalid type", func(t *testing.T) {
		_, err := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{MediaType: "film", MediaSlug: "missing"})
		if !errors.Is(err, domain.ErrFilmNotFound) {
			t.Errorf("expected ErrFilmNotFound, got %v", err)
		}

		_, err = svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{MediaType: "series", MediaSlug: "missing"})
		if !errors.Is(err, domain.ErrSeriesNotFound) {
			t.Errorf("expected ErrSeriesNotFound, got %v", err)
		}

		_, err = svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{MediaType: "podcast", MediaSlug: "x"})
		if !errors.Is(err, domain.ErrNobarInvalidInput) {
			t.Errorf("expected ErrNobarInvalidInput, got %v", err)
		}
	})
}

func TestNobarService_ControlRoom(t *testing.T) {
	ctx := context.Background()
	svc, clk := newTestNobarService()

	snap, err := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{
		MediaType: "series",
		MediaSlug: "severance",
	})
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	code := snap.State.Code

	_, ch, unsub, err := svc.Subscribe(ctx, 20, code)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	defer unsub()

	t.Run("non-host returns ErrNobarForbidden without mutating or broadcasting", func(t *testing.T) {
		_, err := svc.ControlRoom(ctx, 20, code, service.NobarControlInput{
			Action:      domain.NobarControlPlay,
			PositionSec: 42,
		})
		if !errors.Is(err, domain.ErrNobarForbidden) {
			t.Fatalf("expected ErrNobarForbidden, got %v", err)
		}
		select {
		case ev := <-ch:
			t.Fatalf("expected no broadcast on forbidden control, got %+v", ev)
		default:
		}
		got, _ := svc.GetRoom(ctx, code)
		if got.State.Playing || got.State.PositionSec != 0 {
			t.Fatalf("expected state unchanged, got %+v", got.State)
		}
	})

	t.Run("host play/pause/seek/episode mutates and broadcasts sync", func(t *testing.T) {
		cases := []struct {
			in          service.NobarControlInput
			wantPlaying bool
			wantPos     float64
			wantSeason  int
			wantEpisode int
		}{
			{service.NobarControlInput{Action: domain.NobarControlPlay, PositionSec: 15.5}, true, 15.5, 1, 1},
			{service.NobarControlInput{Action: domain.NobarControlSeek, PositionSec: 90.0}, true, 90.0, 1, 1},
			{service.NobarControlInput{Action: domain.NobarControlPause, PositionSec: 91.2}, false, 91.2, 1, 1},
			{service.NobarControlInput{Action: domain.NobarControlEpisode, PositionSec: 0, SeasonNumber: 2, EpisodeNumber: 4}, true, 0, 2, 4},
		}

		for _, tc := range cases {
			clk.Advance(time.Second)
			st, err := svc.ControlRoom(ctx, 10, code, tc.in)
			if err != nil {
				t.Fatalf("ControlRoom(%s) failed: %v", tc.in.Action, err)
			}
			if st.Playing != tc.wantPlaying || st.PositionSec != tc.wantPos || st.SeasonNumber != tc.wantSeason || st.EpisodeNumber != tc.wantEpisode {
				t.Fatalf("ControlRoom(%s) state = %+v, want playing=%v pos=%v S%dE%d", tc.in.Action, st, tc.wantPlaying, tc.wantPos, tc.wantSeason, tc.wantEpisode)
			}
			select {
			case ev := <-ch:
				if ev.Type != domain.NobarEventSync || ev.State == nil || ev.State.PositionSec != tc.wantPos || ev.State.Playing != tc.wantPlaying {
					t.Fatalf("unexpected sync event: %+v", ev)
				}
			case <-time.After(time.Second):
				t.Fatalf("timed out waiting for sync event on %s", tc.in.Action)
			}
		}
	})
}

func TestNobarService_SendChat(t *testing.T) {
	ctx := context.Background()
	svc, clk := newTestNobarService()

	snap, err := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{
		MediaType: "film",
		MediaSlug: "inception",
	})
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	code := snap.State.Code

	// Reject empty and oversized messages.
	if _, err := svc.SendChat(ctx, 10, code, "   "); !errors.Is(err, domain.ErrNobarInvalidInput) {
		t.Fatalf("expected ErrNobarInvalidInput for empty chat, got %v", err)
	}
	longText := string(make([]rune, domain.NobarMaxChatLength+1))
	for i := range longText {
		_ = i
	}
	oversized := ""
	for i := 0; i < domain.NobarMaxChatLength+1; i++ {
		oversized += "a"
	}
	if _, err := svc.SendChat(ctx, 10, code, oversized); !errors.Is(err, domain.ErrNobarInvalidInput) {
		t.Fatalf("expected ErrNobarInvalidInput for oversized chat, got %v", err)
	}

	_, ch, unsub, err := svc.Subscribe(ctx, 20, code)
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	defer unsub()

	// Send 60 messages; ring buffer should retain latest 50 (msg 11..60).
	for i := 1; i <= 60; i++ {
		clk.Advance(time.Millisecond)
		msg, err := svc.SendChat(ctx, 10, code, fmt.Sprintf("msg-%d", i))
		if err != nil {
			t.Fatalf("SendChat(%d) failed: %v", i, err)
		}
		if !msg.IsHost || msg.Username != "hostuser" {
			t.Fatalf("unexpected chat sender metadata: %+v", msg)
		}
		// Drain subscriber channel so buffer of 32 doesn't drop before we check.
		select {
		case ev := <-ch:
			if ev.Type != domain.NobarEventChat || ev.Message == nil || ev.Message.Text != fmt.Sprintf("msg-%d", i) {
				t.Fatalf("unexpected chat event: %+v", ev)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for chat event %d", i)
		}
	}

	got, err := svc.GetRoom(ctx, code)
	if err != nil {
		t.Fatalf("GetRoom failed: %v", err)
	}
	if len(got.Messages) != 50 {
		t.Fatalf("expected 50 messages in ring buffer, got %d", len(got.Messages))
	}
	if got.Messages[0].Text != "msg-11" || got.Messages[49].Text != "msg-60" {
		t.Fatalf("unexpected ring buffer bounds: first=%q last=%q", got.Messages[0].Text, got.Messages[49].Text)
	}
}

func TestNobarService_SubscribeMultiTabPresence(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestNobarService()

	snap, err := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{
		MediaType: "film",
		MediaSlug: "inception",
	})
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	code := snap.State.Code

	// Observer (host) subscribes so we can observe presence broadcasts for guest user 20.
	_, hostCh, hostUnsub, err := svc.Subscribe(ctx, 10, code)
	if err != nil {
		t.Fatalf("host Subscribe failed: %v", err)
	}
	defer hostUnsub()

	// Guest opens Tab 1 (0 -> 1): appears once, host receives presence event.
	snap1, _, unsub1, err := svc.Subscribe(ctx, 20, code)
	if err != nil {
		t.Fatalf("guest tab 1 Subscribe failed: %v", err)
	}
	if len(snap1.Participants) != 2 {
		t.Fatalf("expected 2 participants, got %+v", snap1.Participants)
	}
	select {
	case ev := <-hostCh:
		if ev.Type != domain.NobarEventPresence || len(ev.Participants) != 2 {
			t.Fatalf("expected presence with 2 participants, got %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for guest join presence")
	}

	// Guest opens Tab 2 (1 -> 2): still appears once, NO new presence broadcast.
	snap2, _, unsub2, err := svc.Subscribe(ctx, 20, code)
	if err != nil {
		t.Fatalf("guest tab 2 Subscribe failed: %v", err)
	}
	if len(snap2.Participants) != 2 {
		t.Fatalf("expected still 2 unique participants, got %+v", snap2.Participants)
	}
	select {
	case ev := <-hostCh:
		t.Fatalf("expected no presence broadcast on 2nd tab, got %+v", ev)
	default:
	}

	// Guest closes Tab 1 (2 -> 1): still in participants, NO presence broadcast.
	unsub1()
	unsub1() // idempotent check
	got, _ := svc.GetRoom(ctx, code)
	if len(got.Participants) != 2 {
		t.Fatalf("expected guest still present after closing 1 of 2 tabs, got %+v", got.Participants)
	}
	select {
	case ev := <-hostCh:
		t.Fatalf("expected no presence broadcast when 1 tab remains, got %+v", ev)
	default:
	}

	// Guest closes Tab 2 (1 -> 0): removed from participants & broadcasts presence.
	unsub2()
	select {
	case ev := <-hostCh:
		if ev.Type != domain.NobarEventPresence || len(ev.Participants) != 1 || ev.Participants[0].UserID != 10 {
			t.Fatalf("expected presence with only host remaining, got %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for guest leave presence")
	}
}

func TestNobarService_PruneExpired(t *testing.T) {
	ctx := context.Background()
	svc, clk := newTestNobarService()

	r1, _ := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{MediaType: "film", MediaSlug: "inception"})
	r2, _ := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{MediaType: "film", MediaSlug: "inception"})
	r3, _ := svc.CreateRoom(ctx, 10, service.CreateNobarRoomInput{MediaType: "film", MediaSlug: "inception"})

	// r1 has an active subscriber -> must NOT be pruned even if idle.
	_, _, unsub1, err := svc.Subscribe(ctx, 20, r1.State.Code)
	if err != nil {
		t.Fatalf("Subscribe r1 failed: %v", err)
	}
	defer unsub1()

	// Advance 2 hours; touch r2 so r2 is within maxIdle.
	clk.Advance(2 * time.Hour)
	if _, err := svc.SendChat(ctx, 10, r2.State.Code, "still alive"); err != nil {
		t.Fatalf("SendChat r2 failed: %v", err)
	}

	// Prune with maxIdle = 1 hour: only r3 (empty and idle 2h) should be pruned.
	pruned := svc.PruneExpired(clk.Now(), time.Hour)
	if pruned != 1 {
		t.Fatalf("expected 1 room pruned, got %d", pruned)
	}

	if _, err := svc.GetRoom(ctx, r1.State.Code); err != nil {
		t.Errorf("expected r1 to remain, got %v", err)
	}
	if _, err := svc.GetRoom(ctx, r2.State.Code); err != nil {
		t.Errorf("expected r2 to remain, got %v", err)
	}
	if _, err := svc.GetRoom(ctx, r3.State.Code); !errors.Is(err, domain.ErrNobarRoomNotFound) {
		t.Errorf("expected r3 to be pruned (ErrNobarRoomNotFound), got %v", err)
	}
}

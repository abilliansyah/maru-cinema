package handler

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type stubNobarClock struct {
	now time.Time
}

func (c *stubNobarClock) Now() time.Time {
	return c.now
}

type stubNobarUserRepo struct {
	users map[int64]domain.User
}

func (r *stubNobarUserRepo) Create(context.Context, domain.User) (domain.User, error) {
	return domain.User{}, nil
}
func (r *stubNobarUserRepo) ByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, domain.ErrUserNotFound
}
func (r *stubNobarUserRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}
func (r *stubNobarUserRepo) MarkEmailVerified(context.Context, int64) error { return nil }
func (r *stubNobarUserRepo) UpdatePasswordHash(context.Context, int64, string) error {
	return nil
}
func (r *stubNobarUserRepo) UpdateEmail(context.Context, int64, string) error { return nil }
func (r *stubNobarUserRepo) DeleteByID(context.Context, int64) error          { return nil }

type multiUserTokenVerifier struct {
	tokens map[string]int64
}

func (m *multiUserTokenVerifier) VerifySession(_ context.Context, raw string) (middleware.VerifiedSession, error) {
	uid, ok := m.tokens[raw]
	if !ok {
		return middleware.VerifiedSession{}, domain.ErrSessionNotFound
	}
	return middleware.VerifiedSession{UserID: uid, SessionID: uid * 10}, nil
}

func setupNobarHandlerTest() (*NobarHandler, *service.NobarService, http.Handler) {
	films := &stubHandlerFilmRepo{
		films: map[string]domain.Film{
			"dune-part-two": {ID: 1, Slug: "dune-part-two", Title: "Dune: Part Two", PosterURL: "https://img/dune2.jpg"},
		},
	}
	series := &stubHandlerSeriesRepo{
		series: map[string]domain.Series{
			"severance": {ID: 2, Slug: "severance", Title: "Severance", PosterPath: "https://img/sev.jpg"},
		},
	}
	users := &stubNobarUserRepo{
		users: map[int64]domain.User{
			42: {ID: 42, Username: "hostuser", DisplayName: "Host User"},
			99: {ID: 99, Username: "guestuser", DisplayName: "Guest User"},
		},
	}
	clock := &stubNobarClock{now: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)}
	svc := service.NewNobarService(films, series, users, clock)
	h := NewNobarHandler(svc)

	r := chi.NewRouter()
	r.Use(middleware.RequireAuth(&multiUserTokenVerifier{
		tokens: map[string]int64{
			"host-token":  42,
			"guest-token": 99,
		},
	}, false))
	h.Routes(r)

	return h, svc, r
}

func TestNobarHandler_CreateAndGetRoom(t *testing.T) {
	_, _, r := setupNobarHandlerTest()

	t.Run("POST /nobar/rooms creates film room and returns 201", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms", bytes.NewBufferString(`{"media_type":"film","media_slug":"dune-part-two"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
		}
		if got := rec.Header().Get("Cache-Control"); got != "private, no-store" {
			t.Errorf("Cache-Control = %q, want %q", got, "private, no-store")
		}

		var snap domain.NobarRoomSnapshot
		if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
			t.Fatalf("unmarshal snapshot: %v", err)
		}
		if len(snap.State.Code) != 6 || snap.State.MediaType != "film" || snap.State.HostUserID != 42 {
			t.Errorf("unexpected snapshot state: %+v", snap.State)
		}

		// GET /nobar/rooms/{code} returns 200
		getReq := httptest.NewRequest(http.MethodGet, "/nobar/rooms/"+snap.State.Code, nil)
		getReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "guest-token"})
		getRec := httptest.NewRecorder()
		r.ServeHTTP(getRec, getReq)

		if getRec.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want 200; body = %s", getRec.Code, getRec.Body.String())
		}
	})

	t.Run("POST /nobar/rooms invalid input returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms", bytes.NewBufferString(`{"media_type":"podcast","media_slug":"dune-part-two"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("POST /nobar/rooms missing media returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms", bytes.NewBufferString(`{"media_type":"film","media_slug":"missing-film"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("GET /nobar/rooms/NOPE99 returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/nobar/rooms/NOPE99", nil)
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("status = %d, want 404; body = %s", rec.Code, rec.Body.String())
		}
	})
}

func TestNobarHandler_ControlAndChat(t *testing.T) {
	_, svc, r := setupNobarHandlerTest()
	snap, err := svc.CreateRoom(context.Background(), 42, service.CreateNobarRoomInput{
		MediaType: "series",
		MediaSlug: "severance",
	})
	if err != nil {
		t.Fatalf("CreateRoom error: %v", err)
	}
	code := snap.State.Code

	t.Run("host control play returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms/"+code+"/control", bytes.NewBufferString(`{"action":"play","position_sec":12.5}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200; body = %s", rec.Code, rec.Body.String())
		}
		var state domain.NobarRoomState
		if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
			t.Fatalf("unmarshal state: %v", err)
		}
		if !state.Playing || state.PositionSec != 12.5 {
			t.Errorf("unexpected state: %+v", state)
		}
	})

	t.Run("non-host control returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms/"+code+"/control", bytes.NewBufferString(`{"action":"pause","position_sec":12.5}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "guest-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Errorf("status = %d, want 403; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid control action returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms/"+code+"/control", bytes.NewBufferString(`{"action":"rewind"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("status = %d, want 400; body = %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("POST chat returns 201 and empty chat returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/nobar/rooms/"+code+"/chat", bytes.NewBufferString(`{"text":"Halo semua!"}`))
		req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "guest-token"})
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201; body = %s", rec.Code, rec.Body.String())
		}
		var msg domain.NobarChatMessage
		if err := json.Unmarshal(rec.Body.Bytes(), &msg); err != nil {
			t.Fatalf("unmarshal chat: %v", err)
		}
		if msg.Text != "Halo semua!" || msg.UserID != 99 || msg.IsHost {
			t.Errorf("unexpected chat message: %+v", msg)
		}

		badReq := httptest.NewRequest(http.MethodPost, "/nobar/rooms/"+code+"/chat", bytes.NewBufferString(`{"text":"   "}`))
		badReq.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "guest-token"})
		badRec := httptest.NewRecorder()
		r.ServeHTTP(badRec, badReq)

		if badRec.Code != http.StatusBadRequest {
			t.Errorf("empty chat status = %d, want 400; body = %s", badRec.Code, badRec.Body.String())
		}
	})
}

func TestNobarHandler_EventsSSE(t *testing.T) {
	_, svc, r := setupNobarHandlerTest()
	snap, err := svc.CreateRoom(context.Background(), 42, service.CreateNobarRoomInput{
		MediaType: "film",
		MediaSlug: "dune-part-two",
	})
	if err != nil {
		t.Fatalf("CreateRoom error: %v", err)
	}

	srv := httptest.NewServer(r)
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/nobar/rooms/"+snap.State.Code+"/events", nil)
	if err != nil {
		t.Fatalf("NewRequestWithContext error: %v", err)
	}
	req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "host-token"})

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("SSE Do error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("SSE status = %d, want 200", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", cc)
	}
	if xab := resp.Header.Get("X-Accel-Buffering"); xab != "no" {
		t.Errorf("X-Accel-Buffering = %q, want no", xab)
	}

	reader := bufio.NewReader(resp.Body)
	readEvent := func() (string, string) {
		var evName, evData string
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				t.Fatalf("ReadString error: %v", err)
			}
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				return evName, evData
			}
			if strings.HasPrefix(line, "event: ") {
				evName = strings.TrimPrefix(line, "event: ")
			} else if strings.HasPrefix(line, "data: ") {
				evData = strings.TrimPrefix(line, "data: ")
			}
		}
	}

	evName, evData := readEvent()
	if evName != "sync" {
		t.Fatalf("initial event = %q, want sync", evName)
	}
	var gotSnap domain.NobarRoomSnapshot
	if err := json.Unmarshal([]byte(evData), &gotSnap); err != nil {
		t.Fatalf("unmarshal initial snapshot: %v", err)
	}
	if gotSnap.State.Code != snap.State.Code {
		t.Errorf("snapshot code = %q, want %q", gotSnap.State.Code, snap.State.Code)
	}

	// Trigger a live chat broadcast and verify SSE receives it immediately
	if _, err := svc.SendChat(context.Background(), 99, snap.State.Code, "Live SSE message"); err != nil {
		t.Fatalf("SendChat error: %v", err)
	}

	evName2, evData2 := readEvent()
	if evName2 != domain.NobarEventChat {
		t.Fatalf("second event = %q, want %q", evName2, domain.NobarEventChat)
	}
	var ev domain.NobarEvent
	if err := json.Unmarshal([]byte(evData2), &ev); err != nil {
		t.Fatalf("unmarshal chat event: %v", err)
	}
	if ev.Message == nil || ev.Message.Text != "Live SSE message" {
		t.Errorf("unexpected chat event: %+v", ev)
	}
}

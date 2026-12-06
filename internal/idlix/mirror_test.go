package idlix

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type mockMirrorStore struct {
	mu           sync.Mutex
	mirrors      map[string]MirrorHealth
	activeMirror string
	listErr      error
	saveCalls    int
	setActive    []string
	deleted      []string
}

func newMockMirrorStore() *mockMirrorStore {
	return &mockMirrorStore{
		mirrors: make(map[string]MirrorHealth),
	}
}

func (s *mockMirrorStore) ListMirrors(ctx context.Context) ([]MirrorHealth, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.listErr != nil {
		return nil, "", s.listErr
	}
	res := make([]MirrorHealth, 0, len(s.mirrors))
	for _, h := range s.mirrors {
		res = append(res, h)
	}
	return res, s.activeMirror, nil
}

func (s *mockMirrorStore) SaveMirror(ctx context.Context, h MirrorHealth, isActive bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveCalls++
	s.mirrors[h.URL] = h
	if isActive {
		s.activeMirror = h.URL
	}
	return nil
}

func (s *mockMirrorStore) SetActiveMirrorDB(ctx context.Context, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.activeMirror = url
	s.setActive = append(s.setActive, url)
	return nil
}

func (s *mockMirrorStore) DeleteMirrorDB(ctx context.Context, url string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.mirrors, url)
	s.deleted = append(s.deleted, url)
	return nil
}

func TestCheckMirror_ISPBlockAndStatusCodes(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantStatus string
	}{
		{
			name:       "ISP block Situs Diblokir returns offline",
			statusCode: http.StatusOK,
			body:       "<html><body><h1>Situs Diblokir oleh Kominfo</h1></body></html>",
			wantStatus: "offline",
		},
		{
			name:       "ISP block Internet Positif returns offline",
			statusCode: http.StatusOK,
			body:       "<html><body>Internet Positif</body></html>",
			wantStatus: "offline",
		},
		{
			name:       "valid movie JSON returns online",
			statusCode: http.StatusOK,
			body:       `{"id":12345,"title":"Inception"}`,
			wantStatus: "online",
		},
		{
			name:       "200 HTML without movie JSON returns offline",
			statusCode: http.StatusOK,
			body:       "<html><body>Parking Page</body></html>",
			wantStatus: "offline",
		},
		{
			name:       "403 returns degraded",
			statusCode: http.StatusForbidden,
			body:       "Forbidden",
			wantStatus: "degraded",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.statusCode)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			m := newMirrorManagerWithOptions([]string{srv.URL}, nil, false)
			m.setProbeFn(func([]string) []string { return nil })
			defer m.Close()

			h := m.CheckMirror(context.Background(), srv.URL)
			if h.Status != tc.wantStatus {
				t.Fatalf("got status %q, want %q", h.Status, tc.wantStatus)
			}
		})
	}
}

func TestCheckMirror_RedirectCaptureAndDiscovery(t *testing.T) {
	targetSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":999,"title":"Inception"}`))
	}))
	defer targetSrv.Close()

	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, targetSrv.URL+r.URL.Path, http.StatusFound)
	}))
	defer redirectSrv.Close()

	store := newMockMirrorStore()
	m := newMirrorManagerWithOptions([]string{redirectSrv.URL}, store, false)
	m.setProbeFn(func([]string) []string { return nil })
	defer m.Close()

	h := m.CheckMirror(context.Background(), redirectSrv.URL)
	if h.Status != "online" {
		t.Fatalf("expected status online, got %q (err=%q)", h.Status, h.LastError)
	}
	if h.RedirectURL != targetSrv.URL {
		t.Fatalf("expected RedirectURL %q, got %q", targetSrv.URL, h.RedirectURL)
	}

	active := m.DiscoverActiveMirror(context.Background())
	if active != targetSrv.URL {
		t.Fatalf("expected DiscoverActiveMirror to promote %q, got %q", targetSrv.URL, active)
	}

	status := m.GetAllHealthStatus()
	mirrors := status["mirrors"].([]MirrorHealth)
	foundTarget := false
	for _, mir := range mirrors {
		if mir.URL == targetSrv.URL {
			foundTarget = true
			break
		}
	}
	if !foundTarget {
		t.Fatalf("expected %q to be registered in mirrors list", targetSrv.URL)
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if store.activeMirror != targetSrv.URL {
		t.Fatalf("expected store activeMirror %q, got %q", targetSrv.URL, store.activeMirror)
	}
	if _, ok := store.mirrors[targetSrv.URL]; !ok {
		t.Fatalf("expected store to persist redirected mirror %q", targetSrv.URL)
	}
}

func TestGenerateProbeCandidates(t *testing.T) {
	existing := []string{
		"https://z3.idlixku.com",
		"https://tv2.idlixku.com/",
		"https://z1.idlix.icu",
	}
	candidates := generateProbeCandidates(existing)

	seen := make(map[string]bool)
	for _, c := range candidates {
		if seen[c] {
			t.Fatalf("duplicate candidate %q", c)
		}
		seen[c] = true
		if c == "https://z3.idlixku.com" || c == "https://tv2.idlixku.com" || c == "https://z1.idlix.icu" {
			t.Fatalf("existing mirror %q should have been excluded", c)
		}
	}

	expectedPresent := []string{
		"https://z4.idlixku.com",
		"https://z10.idlixku.com",
		"https://tv3.idlixku.com",
		"https://tv10.idlixku.com",
		"https://z2.idlix.icu",
		"https://z5.idlix.icu",
	}
	for _, exp := range expectedPresent {
		if !seen[exp] {
			t.Fatalf("expected candidate %q to be generated", exp)
		}
	}
}

func TestDiscoverActiveMirror_PatternProbing(t *testing.T) {
	offlineSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer offlineSrv.Close()

	probeSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":42,"title":"Discovered"}`))
	}))
	defer probeSrv.Close()

	store := newMockMirrorStore()
	m := newMirrorManagerWithOptions([]string{offlineSrv.URL}, store, false)
	m.setProbeFn(func([]string) []string {
		return []string{probeSrv.URL}
	})
	defer m.Close()

	active := m.DiscoverActiveMirror(context.Background())
	if active != probeSrv.URL {
		t.Fatalf("expected probed mirror %q to become active, got %q", probeSrv.URL, active)
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if store.activeMirror != probeSrv.URL {
		t.Fatalf("expected store activeMirror %q, got %q", probeSrv.URL, store.activeMirror)
	}
	if _, ok := store.mirrors[probeSrv.URL]; !ok {
		t.Fatalf("expected probed mirror %q to be saved in store", probeSrv.URL)
	}
}

func TestAddMirror(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":7,"title":"Test"}`))
	}))
	defer srv.Close()

	initialSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1,"title":"Init"}`))
	}))
	defer initialSrv.Close()

	store := newMockMirrorStore()
	m := newMirrorManagerWithOptions([]string{initialSrv.URL}, store, false)
	m.setProbeFn(func([]string) []string { return nil })
	defer m.Close()

	for _, bad := range []string{"", "not-a-url", "ftp://example.com", "https://", "https://:8080"} {
		if _, err := m.AddMirror(context.Background(), bad, false); err == nil {
			t.Fatalf("expected error for invalid URL %q", bad)
		}
	}

	h, err := m.AddMirror(context.Background(), "  "+srv.URL+"/  ", true)
	if err != nil {
		t.Fatalf("unexpected error adding valid mirror: %v", err)
	}
	if h.URL != srv.URL {
		t.Fatalf("expected normalized URL %q, got %q", srv.URL, h.URL)
	}
	if h.Status != "online" {
		t.Fatalf("expected online status, got %q", h.Status)
	}
	if m.GetActiveMirror() != srv.URL {
		t.Fatalf("expected active mirror %q, got %q", srv.URL, m.GetActiveMirror())
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if store.activeMirror != srv.URL {
		t.Fatalf("expected store activeMirror %q, got %q", srv.URL, store.activeMirror)
	}
}

func TestRemoveMirror(t *testing.T) {
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":2}`))
	}))
	defer srv2.Close()

	store := newMockMirrorStore()
	m := newMirrorManagerWithOptions([]string{srv1.URL, srv2.URL}, store, false)
	m.setProbeFn(func([]string) []string { return nil })
	defer m.Close()

	m.SetActiveMirror(srv1.URL)

	if err := m.RemoveMirror(context.Background(), srv1.URL); err == nil {
		t.Fatal("expected error when removing active mirror")
	} else if !strings.Contains(err.Error(), "active") {
		t.Fatalf("expected error mentioning active mirror, got %v", err)
	}

	if err := m.RemoveMirror(context.Background(), "https://nonexistent.example"); err == nil {
		t.Fatal("expected error when removing nonexistent mirror")
	}

	if err := m.RemoveMirror(context.Background(), srv2.URL+"/"); err != nil {
		t.Fatalf("unexpected error removing inactive mirror: %v", err)
	}

	store.mu.Lock()
	deleted := append([]string(nil), store.deleted...)
	store.mu.Unlock()
	if len(deleted) != 1 || deleted[0] != srv2.URL {
		t.Fatalf("expected DeleteMirrorDB(%q), got %v", srv2.URL, deleted)
	}
}

func TestNewMirrorManagerWithStore_LoadAndSeed(t *testing.T) {
	t.Run("loads persisted mirrors when store is non-empty", func(t *testing.T) {
		store := newMockMirrorStore()
		store.mirrors["https://persisted-1.example"] = MirrorHealth{
			URL:       "https://persisted-1.example",
			Status:    "online",
			LastCheck: time.Now(),
		}
		store.mirrors["https://persisted-2.example"] = MirrorHealth{
			URL:       "https://persisted-2.example",
			Status:    "degraded",
			LastCheck: time.Now(),
		}
		store.activeMirror = "https://persisted-2.example"

		m := newMirrorManagerWithOptions([]string{"https://initial.example"}, store, false)
		m.setProbeFn(func([]string) []string { return nil })
		defer m.Close()

		if got := m.GetActiveMirror(); got != "https://persisted-2.example" {
			t.Fatalf("expected loaded active mirror %q, got %q", "https://persisted-2.example", got)
		}
	})

	t.Run("seeds initial mirrors when store is empty", func(t *testing.T) {
		store := newMockMirrorStore()
		m := newMirrorManagerWithOptions([]string{"https://seed-1.example", "https://seed-2.example"}, store, false)
		m.setProbeFn(func([]string) []string { return nil })
		defer m.Close()

		store.mu.Lock()
		defer store.mu.Unlock()
		if len(store.mirrors) != 2 {
			t.Fatalf("expected 2 seeded mirrors, got %d", len(store.mirrors))
		}
		if store.activeMirror != "https://seed-1.example" {
			t.Fatalf("expected seeded active mirror %q, got %q", "https://seed-1.example", store.activeMirror)
		}
	})

	t.Run("falls back gracefully when store returns error", func(t *testing.T) {
		store := newMockMirrorStore()
		store.listErr = errors.New("db unavailable")

		m := newMirrorManagerWithOptions([]string{"https://fallback.example"}, store, false)
		m.setProbeFn(func([]string) []string { return nil })
		defer m.Close()

		if got := m.GetActiveMirror(); got != "https://fallback.example" {
			t.Fatalf("expected fallback active mirror %q, got %q", "https://fallback.example", got)
		}
	})
}

func TestCheckMirror_RedirectLoopCapped(t *testing.T) {
	var loopSrv *httptest.Server
	loopSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, loopSrv.URL+r.URL.Path+"?hop=1", http.StatusFound)
	}))
	defer loopSrv.Close()

	m := newMirrorManagerWithOptions([]string{loopSrv.URL}, nil, false)
	m.setProbeFn(func([]string) []string { return nil })
	defer m.Close()

	h := m.CheckMirror(context.Background(), loopSrv.URL)
	if h.Status != "offline" {
		t.Fatalf("expected redirect loop to be marked offline, got %q", h.Status)
	}
	if !strings.Contains(h.LastError, "stopped after 3 redirects") {
		t.Fatalf("expected redirect cap error, got %q", h.LastError)
	}
}

func TestCheckMirror_RedirectToISPBlockNotPromoted(t *testing.T) {
	blockedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><body><h1>Situs Diblokir</h1><p>Internet Positif</p></body></html>"))
	}))
	defer blockedSrv.Close()

	redirectSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, blockedSrv.URL+r.URL.Path, http.StatusFound)
	}))
	defer redirectSrv.Close()

	store := newMockMirrorStore()
	m := newMirrorManagerWithOptions([]string{redirectSrv.URL}, store, false)
	m.setProbeFn(func([]string) []string { return nil })
	defer m.Close()

	h := m.CheckMirror(context.Background(), redirectSrv.URL)
	if h.Status != "offline" {
		t.Fatalf("expected redirected ISP-blocked mirror to be marked offline, got %q", h.Status)
	}

	active := m.DiscoverActiveMirror(context.Background())
	if active != redirectSrv.URL {
		t.Fatalf("expected active mirror to remain %q and NOT promote blocked redirect %q, got %q",
			redirectSrv.URL, blockedSrv.URL, active)
	}

	status := m.GetAllHealthStatus()
	mirrors := status["mirrors"].([]MirrorHealth)
	for _, mir := range mirrors {
		if mir.URL == blockedSrv.URL {
			t.Fatalf("blocked redirect destination %q should not have been promoted to mirrors list", blockedSrv.URL)
		}
	}
}

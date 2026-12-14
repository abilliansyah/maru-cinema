package idlix

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

func TestResolver_SetCacheLocked_PrunesExpired(t *testing.T) {
	r := NewResolver(nil)
	now := time.Now()

	r.mu.Lock()
	r.cache["expired-1"] = idlixStreamEntry{
		url:       "https://cdn.example.com/old1.m3u8",
		expiresAt: now.Add(-10 * time.Minute),
	}
	r.cache["expired-2"] = idlixStreamEntry{
		url:       "https://cdn.example.com/old2.m3u8",
		expiresAt: now.Add(-1 * time.Second),
	}
	r.cache["valid-1"] = idlixStreamEntry{
		url:       "https://cdn.example.com/valid1.m3u8",
		expiresAt: now.Add(30 * time.Minute),
	}

	r.setCacheLocked("new-entry", idlixStreamEntry{
		url:       "https://cdn.example.com/new.m3u8",
		expiresAt: now.Add(1 * time.Hour),
	})
	r.mu.Unlock()

	if _, found := r.cache["expired-1"]; found {
		t.Error("expected expired-1 to be pruned")
	}
	if _, found := r.cache["expired-2"]; found {
		t.Error("expected expired-2 to be pruned")
	}
	if _, found := r.cache["valid-1"]; !found {
		t.Error("expected valid-1 to remain in cache")
	}
	if _, found := r.cache["new-entry"]; !found {
		t.Error("expected new-entry to be stored in cache")
	}
}

func TestResolver_SetCacheLocked_EnforcesMaxEntriesAndEvictsEarliest(t *testing.T) {
	r := NewResolver(nil)
	now := time.Now()

	r.mu.Lock()
	// Fill cache to maxCacheEntries with distinct future expiration times.
	// Entry "slug-0" has the earliest expiresAt.
	for i := 0; i < maxCacheEntries; i++ {
		r.cache[fmt.Sprintf("slug-%d", i)] = idlixStreamEntry{
			url:       fmt.Sprintf("https://cdn.example.com/%d.m3u8", i),
			expiresAt: now.Add(time.Duration(i+10) * time.Minute),
		}
	}

	// Inserting a new key should evict "slug-0" (earliest expiresAt) and keep size == maxCacheEntries.
	r.setCacheLocked("slug-new", idlixStreamEntry{
		url:       "https://cdn.example.com/new.m3u8",
		expiresAt: now.Add(24 * time.Hour),
	})

	if len(r.cache) != maxCacheEntries {
		t.Fatalf("cache length = %d, want %d", len(r.cache), maxCacheEntries)
	}
	if _, found := r.cache["slug-0"]; found {
		t.Error("expected earliest-expiring entry slug-0 to be evicted")
	}
	if _, found := r.cache["slug-1"]; !found {
		t.Error("expected slug-1 to remain in cache")
	}
	if _, found := r.cache["slug-new"]; !found {
		t.Error("expected slug-new to be present in cache")
	}

	// Updating an existing key at capacity should not evict any other entry.
	r.setCacheLocked("slug-1", idlixStreamEntry{
		url:       "https://cdn.example.com/1-updated.m3u8",
		expiresAt: now.Add(48 * time.Hour),
	})
	r.mu.Unlock()

	if len(r.cache) != maxCacheEntries {
		t.Fatalf("cache length after overwrite = %d, want %d", len(r.cache), maxCacheEntries)
	}
	if r.cache["slug-1"].url != "https://cdn.example.com/1-updated.m3u8" {
		t.Errorf("slug-1 url = %q, want updated URL", r.cache["slug-1"].url)
	}
	if _, found := r.cache["slug-2"]; !found {
		t.Error("expected slug-2 to remain when updating existing key")
	}
}

type mockCookieStore struct {
	data      map[string]string
	getErr    error
	setErr    error
	deleteErr error
	getCalls  int
	setCalls  int
	delCalls  int
}

func (m *mockCookieStore) GetSetting(_ context.Context, key string) (string, error) {
	m.getCalls++
	if m.getErr != nil {
		return "", m.getErr
	}
	return m.data[key], nil
}

func (m *mockCookieStore) SetSetting(_ context.Context, key, val string) error {
	m.setCalls++
	if m.setErr != nil {
		return m.setErr
	}
	if m.data == nil {
		m.data = make(map[string]string)
	}
	m.data[key] = val
	return nil
}

func (m *mockCookieStore) DeleteSetting(_ context.Context, key string) error {
	m.delCalls++
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.data, key)
	return nil
}

func TestResolver_CookiePersistence(t *testing.T) {
	t.Run("loads persisted cookies on startup", func(t *testing.T) {
		store := &mockCookieStore{
			data: map[string]string{"idlix_cookies": "cf_clearance=abc; session=xyz"},
		}
		r := NewResolverWithStore(nil, store)

		if store.getCalls != 1 {
			t.Errorf("GetSetting calls = %d, want 1", store.getCalls)
		}
		has, length := r.GetCookiesStatus()
		if !has || length != len("cf_clearance=abc; session=xyz") {
			t.Errorf("GetCookiesStatus() = (%v, %d), want (true, %d)", has, length, len("cf_clearance=abc; session=xyz"))
		}
	})

	t.Run("handles startup load error gracefully", func(t *testing.T) {
		store := &mockCookieStore{
			getErr: errors.New("db unavailable"),
		}
		r := NewResolverWithStore(nil, store)

		has, length := r.GetCookiesStatus()
		if has || length != 0 {
			t.Errorf("GetCookiesStatus() = (%v, %d), want (false, 0)", has, length)
		}
	})

	t.Run("saves cookies on SetPremiumCookies and deletes on ClearPremiumCookies", func(t *testing.T) {
		store := &mockCookieStore{data: make(map[string]string)}
		r := NewResolverWithStore(nil, store)

		r.SetPremiumCookies("  session=newcookie  ")
		if store.setCalls != 1 {
			t.Errorf("SetSetting calls = %d, want 1", store.setCalls)
		}
		if store.data["idlix_cookies"] != "session=newcookie" {
			t.Errorf("persisted cookie = %q, want %q", store.data["idlix_cookies"], "session=newcookie")
		}
		has, _ := r.GetCookiesStatus()
		if !has {
			t.Error("expected cookies to be configured after SetPremiumCookies")
		}

		r.ClearPremiumCookies()
		if store.delCalls != 1 {
			t.Errorf("DeleteSetting calls = %d, want 1", store.delCalls)
		}
		if _, exists := store.data["idlix_cookies"]; exists {
			t.Error("expected idlix_cookies to be deleted from store")
		}
		has, length := r.GetCookiesStatus()
		if has || length != 0 {
			t.Errorf("GetCookiesStatus() after clear = (%v, %d), want (false, 0)", has, length)
		}
	})

	t.Run("handles SetSetting and DeleteSetting errors without failing in-memory update", func(t *testing.T) {
		store := &mockCookieStore{
			setErr:    errors.New("write error"),
			deleteErr: errors.New("delete error"),
		}
		r := NewResolverWithStore(nil, store)

		r.SetPremiumCookies("session=temp")
		has, _ := r.GetCookiesStatus()
		if !has {
			t.Error("expected in-memory cookies to be set even when store fails")
		}

		r.ClearPremiumCookies()
		has, _ = r.GetCookiesStatus()
		if has {
			t.Error("expected in-memory cookies to be cleared even when store fails")
		}
	})
}

func TestResolver_ResolveIDLIXStream_InflightFailureNoPanic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(50 * time.Millisecond)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	mgr := newMirrorManagerWithOptions([]string{srv.URL}, nil, false)
	defer mgr.Close()
	r := NewResolver(mgr)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, errs[idx] = r.ResolveIDLIXStream(ctx, "non-existent-film")
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err == nil {
			t.Errorf("goroutine %d: expected error on 404 upstream, got nil", i)
		}
	}
}

func TestResolver_PlayInfo401_WrapsSessionExpiredAndMarksExpired(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/movies/test-film":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"m1","title":"Test Film","slug":"test-film","hasVideo":true}`))
		case "/api/watch/play-info/movie/m1":
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"VERIFICATION_REQUIRED","detail":"session expired"}`))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	mgr := newMirrorManagerWithOptions([]string{srv.URL}, nil, false)
	defer mgr.Close()
	r := NewResolver(mgr)
	r.SetPremiumCookies("cf_clearance=abc; session=123")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.ResolveIDLIXStream(ctx, "test-film")
	if !errors.Is(err, domain.ErrUpstreamSessionExpired) {
		t.Fatalf("err = %v, want errors.Is(err, domain.ErrUpstreamSessionExpired)", err)
	}

	details := r.GetCookieDetails()
	if !details.Configured {
		t.Error("Configured = false, want true")
	}
	if details.HealthStatus != CookieHealthExpired {
		t.Errorf("HealthStatus = %q, want %q", details.HealthStatus, CookieHealthExpired)
	}
	if details.LastCheckedAt == nil {
		t.Error("LastCheckedAt = nil, want non-nil")
	}
	if details.LastError == "" {
		t.Error("LastError is empty, want non-empty")
	}
	if strings.ContainsAny(details.LastError, "\r\n") {
		t.Errorf("LastError contains newline: %q", details.LastError)
	}
}

func TestResolver_EpisodePlayInfo403_WrapsSessionExpiredAndCapsErrorBody(t *testing.T) {
	bigHTML := "<html>\n<head><title>403 Forbidden</title></head>\n<body>\n" + strings.Repeat("blocked line\n", 400) + "</body></html>"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/watch/play-info/episode/ep-99":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(bigHTML))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	mgr := newMirrorManagerWithOptions([]string{srv.URL}, nil, false)
	defer mgr.Close()
	r := NewResolver(mgr)
	r.SetPremiumCookies("session=xyz")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := r.ResolveIDLIXEpisodeStream(ctx, "test-series", 1, 1, "ep-99")
	if !errors.Is(err, domain.ErrUpstreamSessionExpired) {
		t.Fatalf("err = %v, want errors.Is(err, domain.ErrUpstreamSessionExpired)", err)
	}

	details := r.GetCookieDetails()
	if details.HealthStatus != CookieHealthExpired {
		t.Errorf("HealthStatus = %q, want %q", details.HealthStatus, CookieHealthExpired)
	}
	if len(details.LastError) > 220 {
		t.Errorf("len(LastError) = %d, want <= 220", len(details.LastError))
	}
	if strings.ContainsAny(details.LastError, "\r\n") {
		t.Errorf("LastError contains newline: %q", details.LastError)
	}
}

func TestResolver_SetAndClearCookies_ResetsHealthAndGuardsStaleGen(t *testing.T) {
	r := NewResolver(nil)
	if got := r.GetCookieDetails().HealthStatus; got != CookieHealthUnconfigured {
		t.Fatalf("initial HealthStatus = %q, want %q", got, CookieHealthUnconfigured)
	}

	r.SetPremiumCookies("a=1")
	if got := r.GetCookieDetails().HealthStatus; got != CookieHealthUntested {
		t.Fatalf("after SetPremiumCookies HealthStatus = %q, want %q", got, CookieHealthUntested)
	}

	r.mu.RLock()
	oldGen := r.cookieGen
	r.mu.RUnlock()

	r.SetPremiumCookies("a=2")
	// Simulate a stale in-flight 401 from oldGen completing after new cookies were saved
	r.recordCookieHealth(oldGen, CookieHealthExpired, "play-info HTTP 401")

	details := r.GetCookieDetails()
	if details.HealthStatus != CookieHealthUntested {
		t.Errorf("stale gen overwrote HealthStatus = %q, want %q", details.HealthStatus, CookieHealthUntested)
	}
	if details.LastError != "" {
		t.Errorf("stale gen set LastError = %q, want empty", details.LastError)
	}

	r.ClearPremiumCookies()
	cleared := r.GetCookieDetails()
	if cleared.Configured || cleared.Length != 0 {
		t.Errorf("after ClearPremiumCookies: Configured=%v Length=%d, want false, 0", cleared.Configured, cleared.Length)
	}
	if cleared.HealthStatus != CookieHealthUnconfigured {
		t.Errorf("after ClearPremiumCookies HealthStatus = %q, want %q", cleared.HealthStatus, CookieHealthUnconfigured)
	}
	if cleared.LastCheckedAt != nil || cleared.LastError != "" {
		t.Errorf("after ClearPremiumCookies LastCheckedAt=%v LastError=%q, want nil and empty", cleared.LastCheckedAt, cleared.LastError)
	}
}

func TestResolver_TestCookies_Scenarios(t *testing.T) {
	var playInfoStatus int
	var playInfoBody string
	var gotCookieHeader string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/movies":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"movies":[{"id":"m-sample","slug":"sample-2026","hasVideo":true}]}`))
		case "/api/watch/play-info/movie/m-sample":
			gotCookieHeader = r.Header.Get("Cookie")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(playInfoStatus)
			_, _ = w.Write([]byte(playInfoBody))
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	mgr := newMirrorManagerWithOptions([]string{srv.URL}, nil, false)
	defer mgr.Close()
	r := NewResolver(mgr)

	t.Run("200 with gateToken marks valid", func(t *testing.T) {
		r.SetPremiumCookies("cf_clearance=good; session=ok")
		playInfoStatus = http.StatusOK
		playInfoBody = `{"kind":"gate","gateToken":"tok-123","serverNow":1000,"unlockAt":2000}`

		res := r.TestCookies(context.Background())
		if !res.OK {
			t.Fatalf("res.OK = false, want true (message: %s)", res.Message)
		}
		if res.HealthStatus != CookieHealthValid {
			t.Errorf("res.HealthStatus = %q, want %q", res.HealthStatus, CookieHealthValid)
		}
		if res.HTTPStatus != http.StatusOK {
			t.Errorf("res.HTTPStatus = %d, want 200", res.HTTPStatus)
		}
		if !strings.Contains(gotCookieHeader, "cf_clearance=good") {
			t.Errorf("expected cookies forwarded to play-info, got Cookie=%q", gotCookieHeader)
		}
		if got := r.GetCookieDetails().HealthStatus; got != CookieHealthValid {
			t.Errorf("stored HealthStatus = %q, want %q", got, CookieHealthValid)
		}
	})

	t.Run("401 marks expired", func(t *testing.T) {
		r.SetPremiumCookies("session=expired_tok")
		playInfoStatus = http.StatusUnauthorized
		playInfoBody = `{"error":"Unauthorized"}`

		res := r.TestCookies(context.Background())
		if res.OK {
			t.Fatal("res.OK = true, want false")
		}
		if res.HealthStatus != CookieHealthExpired {
			t.Errorf("res.HealthStatus = %q, want %q", res.HealthStatus, CookieHealthExpired)
		}
		if res.HTTPStatus != http.StatusUnauthorized {
			t.Errorf("res.HTTPStatus = %d, want 401", res.HTTPStatus)
		}
		if got := r.GetCookieDetails().HealthStatus; got != CookieHealthExpired {
			t.Errorf("stored HealthStatus = %q, want %q", got, CookieHealthExpired)
		}
	})

	t.Run("500 upstream error returns error without marking valid", func(t *testing.T) {
		r.SetPremiumCookies("session=untested_tok")
		playInfoStatus = http.StatusInternalServerError
		playInfoBody = `{"error":"upstream crash"}`

		res := r.TestCookies(context.Background())
		if res.OK {
			t.Fatal("res.OK = true, want false")
		}
		if res.HealthStatus != CookieHealthError {
			t.Errorf("res.HealthStatus = %q, want %q", res.HealthStatus, CookieHealthError)
		}
		if res.HTTPStatus != http.StatusInternalServerError {
			t.Errorf("res.HTTPStatus = %d, want 500", res.HTTPStatus)
		}
		if got := r.GetCookieDetails().HealthStatus; got == CookieHealthValid {
			t.Errorf("stored HealthStatus = %q, must not become valid on 500", got)
		}
	})

	t.Run("unconfigured cookies probe keeps Configured false", func(t *testing.T) {
		r.ClearPremiumCookies()
		playInfoStatus = http.StatusUnauthorized
		playInfoBody = `{"error":"VERIFICATION_REQUIRED"}`

		res := r.TestCookies(context.Background())
		if res.OK {
			t.Fatal("res.OK = true, want false")
		}
		if res.HealthStatus != CookieHealthExpired {
			t.Errorf("res.HealthStatus = %q, want %q", res.HealthStatus, CookieHealthExpired)
		}
		details := r.GetCookieDetails()
		if details.Configured {
			t.Error("details.Configured = true, want false")
		}
	})
}

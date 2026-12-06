package idlix

import (
	"fmt"
	"testing"
	"time"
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

package service_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type touchCall struct {
	id       int64
	lastSeen time.Time
	expires  time.Time
}

type fakeSessionRepo struct {
	mu       sync.Mutex
	sessions map[int64]domain.Session
	nextID   int64
	touches  []touchCall
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{
		sessions: make(map[int64]domain.Session),
		nextID:   1,
	}
}

func (f *fakeSessionRepo) Create(_ context.Context, s domain.Session) (domain.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	s.ID = f.nextID
	f.nextID++
	hashCopy := make([]byte, len(s.TokenHash))
	copy(hashCopy, s.TokenHash)
	s.TokenHash = hashCopy
	f.sessions[s.ID] = s
	return s, nil
}

func (f *fakeSessionRepo) ByTokenHash(_ context.Context, hash []byte) (domain.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	for _, s := range f.sessions {
		if bytes.Equal(s.TokenHash, hash) {
			return s, nil
		}
	}
	return domain.Session{}, domain.ErrSessionNotFound
}

func (f *fakeSessionRepo) Touch(_ context.Context, id int64, lastSeen, expires time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	s, ok := f.sessions[id]
	if !ok {
		return domain.ErrSessionNotFound
	}
	s.LastSeenAt = lastSeen
	s.ExpiresAt = expires
	f.sessions[id] = s
	f.touches = append(f.touches, touchCall{id: id, lastSeen: lastSeen, expires: expires})
	return nil
}

func (f *fakeSessionRepo) ListByUser(_ context.Context, userID int64, now time.Time) ([]domain.Session, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	var out []domain.Session
	for _, s := range f.sessions {
		if s.UserID == userID && s.ExpiresAt.After(now) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (f *fakeSessionRepo) Delete(_ context.Context, userID, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	s, ok := f.sessions[id]
	if !ok || s.UserID != userID {
		return domain.ErrSessionNotFound
	}
	delete(f.sessions, id)
	return nil
}

func (f *fakeSessionRepo) DeleteAllForUser(_ context.Context, userID, exceptID int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	for id, s := range f.sessions {
		if s.UserID == userID && (exceptID == 0 || id != exceptID) {
			delete(f.sessions, id)
		}
	}
	return nil
}

func (f *fakeSessionRepo) DeleteExpired(_ context.Context, now time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	var count int64
	for id, s := range f.sessions {
		if !s.ExpiresAt.After(now) {
			delete(f.sessions, id)
			count++
		}
	}
	return count, nil
}

func sha256Bytes(raw string) []byte {
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}

func TestSessionService_Create_Persistent(t *testing.T) {
	repo := newFakeSessionRepo()
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	clock := &mockClock{fixed: t0}
	svc := service.NewSessionService(repo, clock)

	raw, sess, err := svc.Create(context.Background(), 42, true, "Mozilla/5.0", "203.0.113.10")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if len(raw) != 43 {
		t.Errorf("len(raw) = %d, want 43", len(raw))
	}
	if !sess.Persistent {
		t.Error("expected Persistent = true")
	}
	wantExp := t0.Add(30 * 24 * time.Hour)
	if !sess.ExpiresAt.Equal(wantExp) {
		t.Errorf("ExpiresAt = %v, want %v", sess.ExpiresAt, wantExp)
	}
	if !sess.CreatedAt.Equal(t0) || !sess.LastSeenAt.Equal(t0) {
		t.Errorf("CreatedAt/LastSeenAt = (%v, %v), want %v", sess.CreatedAt, sess.LastSeenAt, t0)
	}
	if sess.UserID != 42 || sess.IP != "203.0.113.10" || sess.UserAgent != "Mozilla/5.0" {
		t.Errorf("unexpected metadata: %+v", sess)
	}

	stored, ok := repo.sessions[sess.ID]
	if !ok {
		t.Fatalf("session %d not stored in repo", sess.ID)
	}
	if !bytes.Equal(stored.TokenHash, sha256Bytes(raw)) {
		t.Errorf("stored TokenHash = %x, want sha256(raw) %x", stored.TokenHash, sha256Bytes(raw))
	}
}

func TestSessionService_Create_Browser(t *testing.T) {
	repo := newFakeSessionRepo()
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	clock := &mockClock{fixed: t0}
	svc := service.NewSessionService(repo, clock)

	raw, sess, err := svc.Create(context.Background(), 7, false, "Safari/17", "198.51.100.2")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if len(raw) != 43 {
		t.Errorf("len(raw) = %d, want 43", len(raw))
	}
	if sess.Persistent {
		t.Error("expected Persistent = false")
	}
	wantExp := t0.Add(24 * time.Hour)
	if !sess.ExpiresAt.Equal(wantExp) {
		t.Errorf("ExpiresAt = %v, want %v", sess.ExpiresAt, wantExp)
	}
}

func TestSessionService_Create_TruncatesUserAgent(t *testing.T) {
	repo := newFakeSessionRepo()
	clock := &mockClock{fixed: time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)}
	svc := service.NewSessionService(repo, clock)

	longUA := strings.Repeat("🎬", 300)
	_, sess, err := svc.Create(context.Background(), 1, false, longUA, "127.0.0.1")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if got := utf8.RuneCountInString(sess.UserAgent); got != 255 {
		t.Errorf("UserAgent rune count = %d, want 255", got)
	}
	if !utf8.ValidString(sess.UserAgent) {
		t.Error("UserAgent is not valid UTF-8 after truncation")
	}
}

func TestSessionService_Verify_Expired(t *testing.T) {
	repo := newFakeSessionRepo()
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	clock := &mockClock{fixed: t0}
	svc := service.NewSessionService(repo, clock)

	raw, _, err := svc.Create(context.Background(), 1, false, "UA", "127.0.0.1")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Advance clock to exact expiry boundary (expires_at > now must fail at ==)
	clock.fixed = t0.Add(24 * time.Hour)
	_, _, err = svc.Verify(context.Background(), raw)
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("Verify at exact expiry error = %v, want ErrSessionNotFound", err)
	}

	// Advance clock past 24h expiry
	clock.fixed = t0.Add(24*time.Hour + time.Second)
	_, _, err = svc.Verify(context.Background(), raw)
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("Verify after expiry error = %v, want ErrSessionNotFound", err)
	}

	// Empty and unknown tokens also return ErrSessionNotFound
	_, _, err = svc.Verify(context.Background(), "")
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("Verify empty token error = %v, want ErrSessionNotFound", err)
	}
	_, _, err = svc.Verify(context.Background(), "unknown-token")
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("Verify unknown token error = %v, want ErrSessionNotFound", err)
	}
}

func TestSessionService_Verify_TouchesAfterInterval(t *testing.T) {
	repo := newFakeSessionRepo()
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	clock := &mockClock{fixed: t0}
	svc := service.NewSessionService(repo, clock)

	raw, created, err := svc.Create(context.Background(), 9, true, "UA", "127.0.0.1")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Advance clock by 61 minutes so LastSeenAt == now - 61m
	t1 := t0.Add(61 * time.Minute)
	clock.fixed = t1

	sess, extended, err := svc.Verify(context.Background(), raw)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if !extended {
		t.Error("expected extended = true")
	}
	wantExp := t1.Add(30 * 24 * time.Hour)
	if !sess.ExpiresAt.Equal(wantExp) {
		t.Errorf("returned ExpiresAt = %v, want %v", sess.ExpiresAt, wantExp)
	}
	if !sess.LastSeenAt.Equal(t1) {
		t.Errorf("returned LastSeenAt = %v, want %v", sess.LastSeenAt, t1)
	}
	if len(repo.touches) != 1 {
		t.Fatalf("repo Touch calls = %d, want 1", len(repo.touches))
	}
	if repo.touches[0].id != created.ID || !repo.touches[0].lastSeen.Equal(t1) || !repo.touches[0].expires.Equal(wantExp) {
		t.Errorf("unexpected Touch call: %+v", repo.touches[0])
	}
}

func TestSessionService_Verify_NoTouchWithinInterval(t *testing.T) {
	repo := newFakeSessionRepo()
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	clock := &mockClock{fixed: t0}
	svc := service.NewSessionService(repo, clock)

	raw, created, err := svc.Create(context.Background(), 9, true, "UA", "127.0.0.1")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Advance clock by 10 minutes so LastSeenAt == now - 10m
	clock.fixed = t0.Add(10 * time.Minute)

	sess, extended, err := svc.Verify(context.Background(), raw)
	if err != nil {
		t.Fatalf("Verify failed: %v", err)
	}
	if extended {
		t.Error("expected extended = false")
	}
	if !sess.ExpiresAt.Equal(created.ExpiresAt) {
		t.Errorf("ExpiresAt changed unexpectedly: got %v, want %v", sess.ExpiresAt, created.ExpiresAt)
	}
	if len(repo.touches) != 0 {
		t.Errorf("repo Touch calls = %d, want 0", len(repo.touches))
	}
}

func TestSessionService_Revoke_OtherUser(t *testing.T) {
	repo := newFakeSessionRepo()
	clock := &mockClock{fixed: time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)}
	svc := service.NewSessionService(repo, clock)

	_, sess, err := svc.Create(context.Background(), 10, false, "UA", "127.0.0.1")
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Different user (99) attempts to revoke user 10's session
	err = svc.Revoke(context.Background(), 99, sess.ID)
	if !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("Revoke by other user error = %v, want ErrSessionNotFound", err)
	}
	if _, exists := repo.sessions[sess.ID]; !exists {
		t.Error("session was deleted despite userID mismatch")
	}

	// Owner revoking succeeds
	if err := svc.Revoke(context.Background(), 10, sess.ID); err != nil {
		t.Errorf("Revoke by owner failed: %v", err)
	}
}

func TestSessionService_List_RevokeOthers_RevokeAll_Cleanup(t *testing.T) {
	repo := newFakeSessionRepo()
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	clock := &mockClock{fixed: t0}
	svc := service.NewSessionService(repo, clock)

	_, s1, err := svc.Create(context.Background(), 1, false, "UA1", "1.1.1.1")
	if err != nil {
		t.Fatalf("Create s1 failed: %v", err)
	}
	_, s2, err := svc.Create(context.Background(), 1, true, "UA2", "2.2.2.2")
	if err != nil {
		t.Fatalf("Create s2 failed: %v", err)
	}
	_, sOther, err := svc.Create(context.Background(), 2, false, "UA3", "3.3.3.3")
	if err != nil {
		t.Fatalf("Create sOther failed: %v", err)
	}

	list, err := svc.List(context.Background(), 1)
	if err != nil {
		t.Fatalf("List failed: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("List count = %d, want 2", len(list))
	}

	if err := svc.RevokeOthers(context.Background(), 1, s2.ID); err != nil {
		t.Fatalf("RevokeOthers failed: %v", err)
	}
	if _, ok := repo.sessions[s1.ID]; ok {
		t.Error("expected s1 to be revoked")
	}
	if _, ok := repo.sessions[s2.ID]; !ok {
		t.Error("expected s2 to remain")
	}
	if _, ok := repo.sessions[sOther.ID]; !ok {
		t.Error("expected other user's session to remain")
	}

	if err := svc.RevokeAll(context.Background(), 1); err != nil {
		t.Fatalf("RevokeAll failed: %v", err)
	}
	if _, ok := repo.sessions[s2.ID]; ok {
		t.Error("expected s2 to be revoked by RevokeAll")
	}

	// Advance past browser TTL so sOther is expired and Cleanup removes it
	clock.fixed = t0.Add(25 * time.Hour)
	cleaned, err := svc.Cleanup(context.Background())
	if err != nil {
		t.Fatalf("Cleanup failed: %v", err)
	}
	if cleaned != 1 {
		t.Errorf("Cleanup count = %d, want 1", cleaned)
	}
}

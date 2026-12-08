package service_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type mockUserRepo struct {
	usersByEmail    map[string]domain.User
	usersByID       map[int64]domain.User
	usersByUsername map[string]domain.User
	nextID          int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		usersByEmail:    make(map[string]domain.User),
		usersByID:       make(map[int64]domain.User),
		usersByUsername: make(map[string]domain.User),
		nextID:          1,
	}
}

func (m *mockUserRepo) ByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := m.usersByEmail[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *mockUserRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	if _, exists := m.usersByEmail[u.Email]; exists {
		return domain.User{}, domain.ErrEmailTaken
	}
	if u.Username != "" {
		if _, exists := m.usersByUsername[u.Username]; exists {
			return domain.User{}, domain.ErrUsernameTaken
		}
	}
	u.ID = m.nextID
	m.nextID++
	m.usersByEmail[u.Email] = u
	m.usersByID[u.ID] = u
	if u.Username != "" {
		m.usersByUsername[u.Username] = u
	}
	return u, nil
}

type mockHasher struct{}

func (mockHasher) Hash(plain string) (string, error) {
	return "hashed:" + plain, nil
}

func (mockHasher) Verify(plain, hash string) bool {
	return hash == "hashed:"+plain
}

type countingHasher struct {
	mu          sync.Mutex
	hashCalls   int
	verifyCalls int
	lastVerify  [2]string
}

func (h *countingHasher) Hash(plain string) (string, error) {
	h.mu.Lock()
	h.hashCalls++
	h.mu.Unlock()
	return "hashed:" + plain, nil
}

func (h *countingHasher) Verify(plain, hash string) bool {
	h.mu.Lock()
	h.verifyCalls++
	h.lastVerify = [2]string{plain, hash}
	h.mu.Unlock()
	return hash == "hashed:"+plain
}

type fakeVerifier struct {
	mu    sync.Mutex
	calls []int64
	err   error
}

func (v *fakeVerifier) SendVerification(_ context.Context, userID int64) error {
	v.mu.Lock()
	v.calls = append(v.calls, userID)
	v.mu.Unlock()
	return v.err
}

type mockClock struct {
	fixed time.Time
}

func (m mockClock) Now() time.Time {
	return m.fixed
}

func newTestAuthService(
	userRepo service.UserRepository,
	hasher service.PasswordHasher,
	verifier service.VerificationSender,
	t0 time.Time,
) (*service.AuthService, *service.SessionService) {
	clock := mockClock{fixed: t0}
	sessions := service.NewSessionService(newFakeSessionRepo(), clock)
	authSvc := service.NewAuthService(userRepo, hasher, sessions, verifier, clock)
	return authSvc, sessions
}

func TestAuthService_Register(t *testing.T) {
	repo := newMockUserRepo()
	verifier := &fakeVerifier{}
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	authSvc, _ := newTestAuthService(repo, mockHasher{}, verifier, t0)
	client := service.ClientInfo{UserAgent: "Mozilla/5.0", IP: "203.0.113.10"}

	// 1. Success registration
	raw, sess, err := authSvc.Register(context.Background(), "test@maru.tv", "password123", "Test User", false, client)
	if err != nil {
		t.Fatalf("unexpected error on register: %v", err)
	}
	if raw == "" {
		t.Error("expected non-empty raw session token")
	}
	if sess.UserID != 1 {
		t.Errorf("sess.UserID = %d, want 1", sess.UserID)
	}
	if sess.Persistent {
		t.Error("expected Persistent = false")
	}
	if sess.UserAgent != client.UserAgent || sess.IP != client.IP {
		t.Errorf("unexpected session client info: got (%q, %q), want (%q, %q)", sess.UserAgent, sess.IP, client.UserAgent, client.IP)
	}
	if len(verifier.calls) != 1 || verifier.calls[0] != sess.UserID {
		t.Errorf("verifier calls = %v, want [%d]", verifier.calls, sess.UserID)
	}

	// 2. Duplicate email fails
	_, _, err = authSvc.Register(context.Background(), "test@maru.tv", "password123", "Duplicate User", false, client)
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}

	// 3. Short password fails (< 8 chars)
	_, _, err = authSvc.Register(context.Background(), "other@maru.tv", "short", "User", false, client)
	if !errors.Is(err, domain.ErrWeakPassword) {
		t.Errorf("expected ErrWeakPassword, got %v", err)
	}

	// 4. Invalid email format fails
	_, _, err = authSvc.Register(context.Background(), "not-an-email", "validpassword", "User", false, client)
	if err == nil {
		t.Errorf("expected error for invalid email, got nil")
	}
}

func TestAuthService_Register_MailFailureStillSucceeds(t *testing.T) {
	repo := newMockUserRepo()
	verifier := &fakeVerifier{err: errors.New("smtp connection refused")}
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	authSvc, _ := newTestAuthService(repo, mockHasher{}, verifier, t0)
	client := service.ClientInfo{UserAgent: "Chrome/120", IP: "198.51.100.5"}

	raw, sess, err := authSvc.Register(context.Background(), "mailfail@maru.tv", "password123", "Mail Fail", true, client)
	if err != nil {
		t.Fatalf("expected Register to succeed on verifier error, got: %v", err)
	}
	if raw == "" {
		t.Error("expected non-empty raw token")
	}
	if !sess.Persistent {
		t.Error("expected Persistent = true")
	}
	if len(verifier.calls) != 1 || verifier.calls[0] != sess.UserID {
		t.Errorf("verifier calls = %v, want [%d]", verifier.calls, sess.UserID)
	}
}

func TestAuthService_Login(t *testing.T) {
	repo := newMockUserRepo()
	verifier := &fakeVerifier{}
	authSvc, _ := newTestAuthService(repo, mockHasher{}, verifier, time.Now())
	client := service.ClientInfo{UserAgent: "Safari/17", IP: "192.0.2.1"}

	// Pre-populate user
	_, _, err := authSvc.Register(context.Background(), "user@maru.tv", "securepass123", "Existing User", false, client)
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// 1. Successful login
	raw, sess, err := authSvc.Login(context.Background(), "user@maru.tv", "securepass123", false, client)
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if raw == "" {
		t.Error("expected non-empty raw session token")
	}
	if sess.Persistent {
		t.Error("expected Persistent = false")
	}

	// 2. Wrong password fails
	_, _, err = authSvc.Login(context.Background(), "user@maru.tv", "wrongpassword", false, client)
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_UnknownEmailRunsHasher(t *testing.T) {
	repo := newMockUserRepo()
	hasher := &countingHasher{}
	verifier := &fakeVerifier{}
	authSvc, _ := newTestAuthService(repo, hasher, verifier, time.Now())
	client := service.ClientInfo{UserAgent: "curl/8.0", IP: "127.0.0.1"}

	_, _, err := authSvc.Login(context.Background(), "nobody@maru.tv", "securepass123", false, client)
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
	if hasher.verifyCalls != 1 {
		t.Errorf("verifyCalls = %d, want 1", hasher.verifyCalls)
	}
	if hasher.hashCalls != 1 {
		t.Errorf("hashCalls = %d, want 1 (dummyHash computed once)", hasher.hashCalls)
	}
	if hasher.lastVerify[1] != "hashed:maru-timing-equalizer" {
		t.Errorf("dummy hash passed to Verify = %q, want %q", hasher.lastVerify[1], "hashed:maru-timing-equalizer")
	}

	// Second unknown-email login reuses cached dummyHash without calling Hash again.
	_, _, err = authSvc.Login(context.Background(), "stillnobody@maru.tv", "otherpass123", false, client)
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials on second call, got %v", err)
	}
	if hasher.verifyCalls != 2 {
		t.Errorf("verifyCalls = %d, want 2", hasher.verifyCalls)
	}
	if hasher.hashCalls != 1 {
		t.Errorf("hashCalls = %d, want 1 (sync.Once should cache dummyHash)", hasher.hashCalls)
	}
}

func TestAuthService_Login_Remember(t *testing.T) {
	repo := newMockUserRepo()
	verifier := &fakeVerifier{}
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	authSvc, _ := newTestAuthService(repo, mockHasher{}, verifier, t0)
	client := service.ClientInfo{UserAgent: "Firefox/130", IP: "203.0.113.42"}

	if _, _, err := authSvc.Register(context.Background(), "remember@maru.tv", "securepass123", "Remember User", false, client); err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	raw, sess, err := authSvc.Login(context.Background(), "remember@maru.tv", "securepass123", true, client)
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if raw == "" {
		t.Error("expected non-empty raw session token")
	}
	if !sess.Persistent {
		t.Error("expected sess.Persistent = true")
	}
	wantExp := t0.Add(service.PersistentSessionTTL)
	if !sess.ExpiresAt.Equal(wantExp) {
		t.Errorf("sess.ExpiresAt = %v, want %v", sess.ExpiresAt, wantExp)
	}
}

func TestAuthService_Logout(t *testing.T) {
	repo := newMockUserRepo()
	verifier := &fakeVerifier{}
	t0 := time.Date(2026, 12, 8, 6, 0, 0, 0, time.UTC)
	authSvc, sessions := newTestAuthService(repo, mockHasher{}, verifier, t0)
	client := service.ClientInfo{UserAgent: "Firefox/130", IP: "203.0.113.42"}

	raw, sess, err := authSvc.Register(context.Background(), "logout@maru.tv", "securepass123", "Logout User", false, client)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	if err := authSvc.Logout(context.Background(), sess.UserID, sess.ID); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if _, _, err := sessions.Verify(context.Background(), raw); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Errorf("Verify after Logout error = %v, want ErrSessionNotFound", err)
	}
}

func TestAuthService_Register_AutoUsername(t *testing.T) {
	repo := newMockUserRepo()
	verifier := &fakeVerifier{}
	authSvc, _ := newTestAuthService(repo, mockHasher{}, verifier, time.Now())
	client := service.ClientInfo{UserAgent: "UA", IP: "127.0.0.1"}

	// 1. First user gets clean base username from display name
	if _, _, err := authSvc.Register(context.Background(), "a@maru.tv", "password123", "Budi Santoso", false, client); err != nil {
		t.Fatalf("register 1 failed: %v", err)
	}
	u1, err := repo.ByEmail(context.Background(), "a@maru.tv")
	if err != nil {
		t.Fatalf("lookup u1: %v", err)
	}
	if u1.Username != "budi_santoso" {
		t.Errorf("u1.Username = %q, want %q", u1.Username, "budi_santoso")
	}

	// 2. Collision retries with suffix 2
	if _, _, err := authSvc.Register(context.Background(), "b@maru.tv", "password123", "Budi Santoso", false, client); err != nil {
		t.Fatalf("register 2 failed: %v", err)
	}
	u2, err := repo.ByEmail(context.Background(), "b@maru.tv")
	if err != nil {
		t.Fatalf("lookup u2: %v", err)
	}
	if u2.Username != "budi_santoso2" {
		t.Errorf("u2.Username = %q, want %q", u2.Username, "budi_santoso2")
	}

	// 3. Exhausting 2..21 falls back to random 4-digit hex suffix
	for i := 3; i <= 21; i++ {
		repo.usersByUsername[fmt.Sprintf("budi_santoso%d", i)] = domain.User{Username: fmt.Sprintf("budi_santoso%d", i)}
	}
	if _, _, err := authSvc.Register(context.Background(), "c@maru.tv", "password123", "Budi Santoso", false, client); err != nil {
		t.Fatalf("register fallback failed: %v", err)
	}
	u3, err := repo.ByEmail(context.Background(), "c@maru.tv")
	if err != nil {
		t.Fatalf("lookup u3: %v", err)
	}
	if !strings.HasPrefix(u3.Username, "budi_santoso_") || len(u3.Username) != len("budi_santoso_")+4 {
		t.Errorf("u3.Username = %q, want budi_santoso_<4hex>", u3.Username)
	}
	if err := domain.ValidateUsername(u3.Username); err != nil {
		t.Errorf("fallback username %q invalid: %v", u3.Username, err)
	}
}

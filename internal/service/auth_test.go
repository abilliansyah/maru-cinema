package service_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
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

type mockTokens struct{}

func (mockTokens) Issue(userID int64) (string, error) {
	return "token-for-user", nil
}

type mockClock struct {
	fixed time.Time
}

func (m mockClock) Now() time.Time {
	return m.fixed
}

func TestAuthService_Register(t *testing.T) {
	repo := newMockUserRepo()
	hasher := mockHasher{}
	tokens := mockTokens{}
	clock := mockClock{fixed: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}

	authSvc := service.NewAuthService(repo, hasher, tokens, clock)

	// 1. Success registration
	token, err := authSvc.Register(context.Background(), "test@maru.tv", "password123", "Test User")
	if err != nil {
		t.Fatalf("unexpected error on register: %v", err)
	}
	if token != "token-for-user" {
		t.Errorf("expected token-for-user, got %s", token)
	}

	// 2. Duplicate email fails
	_, err = authSvc.Register(context.Background(), "test@maru.tv", "password123", "Duplicate User")
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Errorf("expected ErrEmailTaken, got %v", err)
	}

	// 3. Short password fails (< 8 chars)
	_, err = authSvc.Register(context.Background(), "other@maru.tv", "short", "User")
	if err == nil {
		t.Errorf("expected error for short password, got nil")
	}

	// 4. Invalid email format fails
	_, err = authSvc.Register(context.Background(), "not-an-email", "validpassword", "User")
	if err == nil {
		t.Errorf("expected error for invalid email, got nil")
	}
}

func TestAuthService_Login(t *testing.T) {
	repo := newMockUserRepo()
	hasher := mockHasher{}
	tokens := mockTokens{}
	clock := mockClock{fixed: time.Now()}

	authSvc := service.NewAuthService(repo, hasher, tokens, clock)

	// Pre-populate user
	_, err := authSvc.Register(context.Background(), "user@maru.tv", "securepass123", "Existing User")
	if err != nil {
		t.Fatalf("setup failed: %v", err)
	}

	// 1. Successful login
	tok, err := authSvc.Login(context.Background(), "user@maru.tv", "securepass123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if tok != "token-for-user" {
		t.Errorf("expected token-for-user, got %s", tok)
	}

	// 2. Wrong password fails
	_, err = authSvc.Login(context.Background(), "user@maru.tv", "wrongpassword")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}

	// 3. Nonexistent email fails
	_, err = authSvc.Login(context.Background(), "nobody@maru.tv", "securepass123")
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Register_AutoUsername(t *testing.T) {
	repo := newMockUserRepo()
	authSvc := service.NewAuthService(repo, mockHasher{}, mockTokens{}, mockClock{fixed: time.Now()})

	// 1. First user gets clean base username from display name
	if _, err := authSvc.Register(context.Background(), "a@maru.tv", "password123", "Budi Santoso"); err != nil {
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
	if _, err := authSvc.Register(context.Background(), "b@maru.tv", "password123", "Budi Santoso"); err != nil {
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
	if _, err := authSvc.Register(context.Background(), "c@maru.tv", "password123", "Budi Santoso"); err != nil {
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

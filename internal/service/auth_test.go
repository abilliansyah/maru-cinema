package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type mockUserRepo struct {
	usersByEmail map[string]domain.User
	usersByID    map[int64]domain.User
	nextID       int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		usersByEmail: make(map[string]domain.User),
		usersByID:    make(map[int64]domain.User),
		nextID:       1,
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
	u.ID = m.nextID
	m.nextID++
	m.usersByEmail[u.Email] = u
	m.usersByID[u.ID] = u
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

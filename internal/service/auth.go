package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/abilliansyah/film-api/internal/domain"
)

// AuthService handles registration and login.
type AuthService struct {
	users  UserRepository
	hasher PasswordHasher
	tokens TokenIssuer
	now    Clock
}

// NewAuthService constructs an AuthService from its ports.
func NewAuthService(users UserRepository, hasher PasswordHasher, tokens TokenIssuer, now Clock) *AuthService {
	return &AuthService{users: users, hasher: hasher, tokens: tokens, now: now}
}

// Register creates a new account and returns an auth token.
func (s *AuthService) Register(ctx context.Context, email, password, displayName string) (string, error) {
	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail(email); err != nil {
		return "", err
	}

	if len(strings.TrimSpace(password)) < 8 {
		return "", errors.New("password must be at least 8 characters")
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return "", err
	}

	trimmedDisplay := strings.TrimSpace(displayName)
	base := domain.GenerateUsernameBase(trimmedDisplay, email)

	u := domain.User{
		Email:        email,
		PasswordHash: hash,
		DisplayName:  trimmedDisplay,
		CreatedAt:    s.now.Now(),
	}

	created, err := s.createWithUniqueUsername(ctx, u, base)
	if err != nil {
		return "", err
	}
	return s.tokens.Issue(created.ID)
}

func (s *AuthService) createWithUniqueUsername(ctx context.Context, u domain.User, base string) (domain.User, error) {
	u.Username = base
	created, err := s.users.Create(ctx, u)
	if !errors.Is(err, domain.ErrUsernameTaken) {
		return created, err
	}

	for i := 2; i <= 21; i++ {
		u.Username = fmt.Sprintf("%s%d", base, i)
		created, err = s.users.Create(ctx, u)
		if !errors.Is(err, domain.ErrUsernameTaken) {
			return created, err
		}
	}

	suffix, randErr := randomHex4()
	if randErr != nil {
		return domain.User{}, fmt.Errorf("generating fallback username: %w", randErr)
	}
	u.Username = fmt.Sprintf("%s_%s", base, suffix)
	return s.users.Create(ctx, u)
}

func randomHex4() (string, error) {
	var b [2]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// Login authenticates an account and returns an auth token.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.users.ByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}

	if !s.hasher.Verify(password, user.PasswordHash) {
		return "", domain.ErrInvalidCredentials
	}
	return s.tokens.Issue(user.ID)
}

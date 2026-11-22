package service

import (
	"context"
	"errors"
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

	created, err := s.users.Create(ctx, domain.User{
		Email:        email,
		PasswordHash: hash,
		DisplayName:  strings.TrimSpace(displayName),
		CreatedAt:    s.now.Now(),
	})
	if err != nil {
		return "", err
	}
	return s.tokens.Issue(created.ID)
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

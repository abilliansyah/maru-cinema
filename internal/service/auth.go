package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"

	"github.com/abilliansyah/film-api/internal/domain"
)

// ClientInfo carries request metadata recorded when issuing a session.
type ClientInfo struct {
	UserAgent string
	IP        string
}

// VerificationSender dispatches an initial email-verification message after registration.
type VerificationSender interface {
	SendVerification(ctx context.Context, userID int64) error
}

// AuthService handles registration, login, and logout.
type AuthService struct {
	users    UserRepository
	hasher   PasswordHasher
	sessions *SessionService
	verifier VerificationSender
	now      Clock

	dummyOnce sync.Once
	dummyHash string
}

// NewAuthService constructs an AuthService from its ports.
func NewAuthService(users UserRepository, hasher PasswordHasher, sessions *SessionService, verifier VerificationSender, now Clock) *AuthService {
	return &AuthService{
		users:    users,
		hasher:   hasher,
		sessions: sessions,
		verifier: verifier,
		now:      now,
	}
}

// Register creates a new account, dispatches a verification email, and issues a session.
func (s *AuthService) Register(ctx context.Context, email, password, displayName string, remember bool, client ClientInfo) (raw string, sess domain.Session, err error) {
	email = domain.NormalizeEmail(email)
	if err := domain.ValidateEmail(email); err != nil {
		return "", domain.Session{}, err
	}

	if err := domain.ValidatePassword(password); err != nil {
		return "", domain.Session{}, err
	}

	hash, err := s.hasher.Hash(password)
	if err != nil {
		return "", domain.Session{}, err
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
		return "", domain.Session{}, err
	}

	if s.verifier != nil {
		if err := s.verifier.SendVerification(ctx, created.ID); err != nil {
			slog.Warn("failed to send verification email", "user_id", created.ID, "error", err)
		}
	}

	return s.sessions.Create(ctx, created.ID, remember, client.UserAgent, client.IP)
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

// Login authenticates an account and issues a server-side session.
func (s *AuthService) Login(ctx context.Context, email, password string, remember bool, client ClientInfo) (raw string, sess domain.Session, err error) {
	user, err := s.users.ByEmail(ctx, domain.NormalizeEmail(email))
	if err != nil {
		// Equalize timing against real accounts by running the password verifier against a dummy hash.
		s.hasher.Verify(password, s.getDummyHash())
		return "", domain.Session{}, domain.ErrInvalidCredentials
	}

	if !s.hasher.Verify(password, user.PasswordHash) {
		return "", domain.Session{}, domain.ErrInvalidCredentials
	}
	return s.sessions.Create(ctx, user.ID, remember, client.UserAgent, client.IP)
}

// Logout revokes the given session if it belongs to userID.
func (s *AuthService) Logout(ctx context.Context, userID, sessionID int64) error {
	return s.sessions.Revoke(ctx, userID, sessionID)
}

func (s *AuthService) getDummyHash() string {
	s.dummyOnce.Do(func() {
		h, err := s.hasher.Hash("maru-timing-equalizer")
		if err != nil {
			slog.Warn("failed to compute dummy password hash", "error", err)
			return
		}
		s.dummyHash = h
	})
	return s.dummyHash
}

package service

import (
	"context"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

const (
	// PersistentSessionTTL is the lifetime of a "remember me" session.
	PersistentSessionTTL = 30 * 24 * time.Hour
	// BrowserSessionTTL is the lifetime of a non-persistent browser session.
	BrowserSessionTTL = 24 * time.Hour
	// SessionTouchInterval is the minimum age of last_seen_at before Verify refreshes the session.
	SessionTouchInterval = time.Hour
)

// SessionService manages server-side authenticated sessions.
type SessionService struct {
	repo SessionRepository
	now  Clock
}

// NewSessionService constructs a SessionService.
func NewSessionService(repo SessionRepository, now Clock) *SessionService {
	return &SessionService{repo: repo, now: now}
}

// Create generates a new session token, persists its SHA-256 hash, and returns the raw token and session.
func (s *SessionService) Create(ctx context.Context, userID int64, remember bool, userAgent, ip string) (raw string, sess domain.Session, err error) {
	raw, hash, err := newSecret()
	if err != nil {
		return "", domain.Session{}, err
	}

	now := s.now.Now()
	sess = domain.Session{
		UserID:     userID,
		TokenHash:  hash,
		UserAgent:  truncateRunes(userAgent, 255),
		IP:         ip,
		CreatedAt:  now,
		LastSeenAt: now,
		ExpiresAt:  now.Add(sessionTTL(remember)),
		Persistent: remember,
	}

	created, err := s.repo.Create(ctx, sess)
	if err != nil {
		return "", domain.Session{}, err
	}
	return raw, created, nil
}

// Verify resolves a raw session token, rejects unknown or expired sessions with
// domain.ErrSessionNotFound, and performs a sliding refresh when last_seen_at is
// older than SessionTouchInterval.
func (s *SessionService) Verify(ctx context.Context, raw string) (sess domain.Session, extended bool, err error) {
	if raw == "" {
		return domain.Session{}, false, domain.ErrSessionNotFound
	}

	sess, err = s.repo.ByTokenHash(ctx, hashSecret(raw))
	if err != nil {
		return domain.Session{}, false, err
	}

	now := s.now.Now()
	if !sess.ExpiresAt.After(now) {
		return domain.Session{}, false, domain.ErrSessionNotFound
	}

	if now.Sub(sess.LastSeenAt) > SessionTouchInterval {
		newExpires := now.Add(sessionTTL(sess.Persistent))
		if err := s.repo.Touch(ctx, sess.ID, now, newExpires); err != nil {
			return domain.Session{}, false, err
		}
		sess.LastSeenAt = now
		sess.ExpiresAt = newExpires
		return sess, true, nil
	}

	return sess, false, nil
}

// List returns all non-expired sessions for userID.
func (s *SessionService) List(ctx context.Context, userID int64) ([]domain.Session, error) {
	return s.repo.ListByUser(ctx, userID, s.now.Now())
}

// Revoke deletes a specific session belonging to userID.
func (s *SessionService) Revoke(ctx context.Context, userID, sessionID int64) error {
	return s.repo.Delete(ctx, userID, sessionID)
}

// RevokeOthers deletes all sessions for userID except keepID.
func (s *SessionService) RevokeOthers(ctx context.Context, userID, keepID int64) error {
	return s.repo.DeleteAllForUser(ctx, userID, keepID)
}

// RevokeAll deletes all sessions for userID.
func (s *SessionService) RevokeAll(ctx context.Context, userID int64) error {
	return s.repo.DeleteAllForUser(ctx, userID, 0)
}

// Cleanup removes expired sessions and returns the number deleted.
func (s *SessionService) Cleanup(ctx context.Context) (int64, error) {
	return s.repo.DeleteExpired(ctx, s.now.Now())
}

func sessionTTL(persistent bool) time.Duration {
	if persistent {
		return PersistentSessionTTL
	}
	return BrowserSessionTTL
}

func truncateRunes(s string, max int) string {
	if len(s) <= max {
		return s
	}
	count := 0
	for i := range s {
		if count == max {
			return s[:i]
		}
		count++
	}
	return s
}

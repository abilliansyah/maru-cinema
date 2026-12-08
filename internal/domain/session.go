package domain

import (
	"errors"
	"time"
)

// ErrSessionNotFound is returned when a session does not exist or has expired.
var ErrSessionNotFound = errors.New("session not found")

// Session represents an authenticated user session record.
type Session struct {
	ID         int64
	UserID     int64
	TokenHash  []byte
	UserAgent  string
	IP         string
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	Persistent bool
}

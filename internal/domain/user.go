package domain

import (
	"errors"
	"strings"
	"time"
)

// ErrUserNotFound is returned when no user matches the requested identifier.
var ErrUserNotFound = errors.New("user not found")

// ErrEmailTaken is returned when registering an email that already exists.
var ErrEmailTaken = errors.New("email already registered")

// ErrInvalidCredentials is returned when an email/password pair does not authenticate.
// It is deliberately identical for "unknown email" and "wrong password" to avoid leaking which.
// Defined in the domain package as a core identity/authentication business rule.
var ErrInvalidCredentials = errors.New("invalid credentials")

// User is a registered account.
type User struct {
	ID                int64
	Email             string
	Username          string
	Bio               string
	PasswordHash      string // Never leaves the persistence boundary; never logged.
	DisplayName       string
	EmailVerifiedAt   *time.Time
	PasswordChangedAt *time.Time
	CreatedAt         time.Time
}

// NormalizeEmail lowercases and trims an email so lookups are case-insensitive.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ValidateEmail performs a minimal structural check; full validation happens at the adapter edge.
func ValidateEmail(email string) error {
	e := NormalizeEmail(email)
	if e == "" {
		return errors.New("email is required")
	}
	if !strings.Contains(e, "@") {
		return errors.New("email is malformed")
	}
	return nil
}

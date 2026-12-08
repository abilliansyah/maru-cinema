package domain

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// EmailTokenPurpose identifies the action authorized by an email token.
type EmailTokenPurpose string

const (
	PurposeVerifyEmail   EmailTokenPurpose = "verify_email"
	PurposeResetPassword EmailTokenPurpose = "reset_password"
	PurposeChangeEmail   EmailTokenPurpose = "change_email"
)

// EmailToken represents a single-use hashed token sent via email.
type EmailToken struct {
	ID        int64
	UserID    int64
	Purpose   EmailTokenPurpose
	TokenHash []byte
	NewEmail  string
	CreatedAt time.Time
	ExpiresAt time.Time
	UsedAt    *time.Time
}

var (
	// ErrTokenInvalid is returned when an email token does not exist, is expired, or was already used.
	ErrTokenInvalid = errors.New("token invalid or expired")
	// ErrWrongPassword is returned when the supplied current password does not match.
	ErrWrongPassword = errors.New("current password is incorrect")
	// ErrSamePassword is returned when the requested new password matches the current password.
	ErrSamePassword = errors.New("new password must differ from current password")
	// ErrWeakPassword is returned when a password has fewer than 8 characters after trimming whitespace.
	ErrWeakPassword = errors.New("password must be at least 8 characters")
	// ErrConfirmationMismatch is returned when an account deletion username confirmation does not match.
	ErrConfirmationMismatch = errors.New("confirmation username does not match")
	// ErrTooSoon is returned when a user requests another email token before the cooldown elapses.
	ErrTooSoon = errors.New("please wait before requesting another email")
)

// ValidatePassword ensures the trimmed password is at least 8 characters long.
func ValidatePassword(pw string) error {
	if utf8.RuneCountInString(strings.TrimSpace(pw)) < 8 {
		return ErrWeakPassword
	}
	return nil
}

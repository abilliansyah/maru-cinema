package service

import (
	"context"
	"errors"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

const (
	// VerifyEmailTTL is the lifetime of an email-verification token.
	VerifyEmailTTL = 24 * time.Hour
	// ResetPasswordTTL is the lifetime of a password-reset token.
	ResetPasswordTTL = time.Hour
	// ChangeEmailTTL is the lifetime of an email-change confirmation token.
	ChangeEmailTTL = 24 * time.Hour
	// ResendCooldown is the minimum wait time between verification email sends.
	ResendCooldown = time.Minute
)

var _ VerificationSender = (*AccountService)(nil)

// AccountService handles account lifecycle and security workflows: email verification,
// password reset and change, email change, account deletion, and token cleanup.
type AccountService struct {
	users    AccountRepository
	tokens   EmailTokenRepository
	sessions *SessionService
	hasher   PasswordHasher
	mailer   AccountMailer
	baseURL  string
	now      Clock
}

// NewAccountService constructs an AccountService from its ports.
func NewAccountService(
	users AccountRepository,
	tokens EmailTokenRepository,
	sessions *SessionService,
	hasher PasswordHasher,
	mailer AccountMailer,
	baseURL string,
	now Clock,
) *AccountService {
	return &AccountService{
		users:    users,
		tokens:   tokens,
		sessions: sessions,
		hasher:   hasher,
		mailer:   mailer,
		baseURL:  strings.TrimRight(baseURL, "/"),
		now:      now,
	}
}

// SendVerification issues a verification token and emails it to userID.
// If the user's email is already verified it is a no-op returning nil.
// If another verification email was created less than ResendCooldown ago it returns domain.ErrTooSoon.
func (s *AccountService) SendVerification(ctx context.Context, userID int64) error {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.EmailVerifiedAt != nil {
		return nil
	}

	lastAt, ok, err := s.tokens.LatestCreatedAt(ctx, userID, domain.PurposeVerifyEmail)
	if err != nil {
		return err
	}
	now := s.now.Now()
	if ok && now.Sub(lastAt) < ResendCooldown {
		return domain.ErrTooSoon
	}

	raw, hash, err := newSecret()
	if err != nil {
		return err
	}
	tok := domain.EmailToken{
		UserID:    u.ID,
		Purpose:   domain.PurposeVerifyEmail,
		TokenHash: hash,
		CreatedAt: now,
		ExpiresAt: now.Add(VerifyEmailTTL),
	}
	if err := s.tokens.Create(ctx, tok); err != nil {
		return err
	}

	return s.mailer.SendVerifyEmail(ctx, u.Email, accountDisplayName(u), s.actionLink("/verifikasi-email", raw))
}

// VerifyEmail consumes a verification token and marks the user's email as verified.
func (s *AccountService) VerifyEmail(ctx context.Context, raw string) error {
	if raw == "" {
		return domain.ErrTokenInvalid
	}

	now := s.now.Now()
	tok, err := s.tokens.Consume(ctx, hashSecret(raw), domain.PurposeVerifyEmail, now)
	if err != nil {
		return err
	}
	return s.users.MarkEmailVerified(ctx, tok.UserID, now)
}

// ForgotPassword sends a password-reset link if email belongs to a verified account.
// Unknown, unverified, or recently-emailed accounts (within ResendCooldown) return nil
// without sending mail to prevent account enumeration and inbox flooding.
func (s *AccountService) ForgotPassword(ctx context.Context, email string) error {
	norm := domain.NormalizeEmail(email)
	if norm == "" {
		return nil
	}

	u, err := s.users.ByEmail(ctx, norm)
	if errors.Is(err, domain.ErrUserNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if u.EmailVerifiedAt == nil {
		return nil
	}

	lastAt, ok, err := s.tokens.LatestCreatedAt(ctx, u.ID, domain.PurposeResetPassword)
	if err != nil {
		return err
	}
	now := s.now.Now()
	if ok && now.Sub(lastAt) < ResendCooldown {
		return nil
	}

	raw, hash, err := newSecret()
	if err != nil {
		return err
	}
	tok := domain.EmailToken{
		UserID:    u.ID,
		Purpose:   domain.PurposeResetPassword,
		TokenHash: hash,
		CreatedAt: now,
		ExpiresAt: now.Add(ResetPasswordTTL),
	}
	if err := s.tokens.Create(ctx, tok); err != nil {
		return err
	}

	if err := s.mailer.SendPasswordReset(ctx, u.Email, accountDisplayName(u), s.actionLink("/reset-password", raw)); err != nil {
		slog.Warn("failed to send password reset email", "user_id", u.ID, "error", err)
	}
	return nil
}

// ResetPassword validates newPassword, consumes the reset token, updates the password,
// revokes all active sessions for the user, and sends a password-changed notice.
func (s *AccountService) ResetPassword(ctx context.Context, raw, newPassword string) error {
	if err := domain.ValidatePassword(newPassword); err != nil {
		return err
	}
	if raw == "" {
		return domain.ErrTokenInvalid
	}

	now := s.now.Now()
	tok, err := s.tokens.Consume(ctx, hashSecret(raw), domain.PurposeResetPassword, now)
	if err != nil {
		return err
	}

	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	if err := s.users.UpdatePassword(ctx, tok.UserID, hash, now); err != nil {
		return err
	}
	if err := s.sessions.RevokeAll(ctx, tok.UserID); err != nil {
		return err
	}

	u, err := s.users.ByID(ctx, tok.UserID)
	if err != nil {
		slog.Warn("failed to load user for password changed notice", "user_id", tok.UserID, "error", err)
		return nil
	}
	if err := s.mailer.SendPasswordChangedNotice(ctx, u.Email, accountDisplayName(u)); err != nil {
		slog.Warn("failed to send password changed notice", "user_id", u.ID, "error", err)
	}
	return nil
}

// ChangePassword changes an authenticated user's password, revokes all other sessions,
// and sends a password-changed notice.
// Error precedence: ErrWeakPassword -> ErrWrongPassword -> ErrSamePassword.
func (s *AccountService) ChangePassword(ctx context.Context, userID, currentSessionID int64, current, newPassword string) error {
	if err := domain.ValidatePassword(newPassword); err != nil {
		return err
	}

	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	if !s.hasher.Verify(current, u.PasswordHash) {
		return domain.ErrWrongPassword
	}
	if s.hasher.Verify(newPassword, u.PasswordHash) {
		return domain.ErrSamePassword
	}

	hash, err := s.hasher.Hash(newPassword)
	if err != nil {
		return err
	}
	now := s.now.Now()
	if err := s.users.UpdatePassword(ctx, u.ID, hash, now); err != nil {
		return err
	}
	if err := s.sessions.RevokeOthers(ctx, u.ID, currentSessionID); err != nil {
		return err
	}

	if err := s.mailer.SendPasswordChangedNotice(ctx, u.Email, accountDisplayName(u)); err != nil {
		slog.Warn("failed to send password changed notice", "user_id", u.ID, "error", err)
	}
	return nil
}

// RequestEmailChange initiates an email change by sending a confirmation link to newEmail
// and a security notice to the user's current email address.
func (s *AccountService) RequestEmailChange(ctx context.Context, userID int64, password, newEmail string) error {
	norm := domain.NormalizeEmail(newEmail)
	if err := domain.ValidateEmail(norm); err != nil {
		return err
	}

	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	if !s.hasher.Verify(password, u.PasswordHash) {
		return domain.ErrWrongPassword
	}

	if _, err := s.users.ByEmail(ctx, norm); err == nil {
		return domain.ErrEmailTaken
	} else if !errors.Is(err, domain.ErrUserNotFound) {
		return err
	}

	raw, hash, err := newSecret()
	if err != nil {
		return err
	}
	now := s.now.Now()
	tok := domain.EmailToken{
		UserID:    u.ID,
		Purpose:   domain.PurposeChangeEmail,
		TokenHash: hash,
		NewEmail:  norm,
		CreatedAt: now,
		ExpiresAt: now.Add(ChangeEmailTTL),
	}
	if err := s.tokens.Create(ctx, tok); err != nil {
		return err
	}

	name := accountDisplayName(u)
	if err := s.mailer.SendEmailChangeConfirm(ctx, norm, name, s.actionLink("/konfirmasi-email", raw)); err != nil {
		return err
	}
	if err := s.mailer.SendEmailChangedNotice(ctx, u.Email, name, norm); err != nil {
		slog.Warn("failed to send email change notice", "user_id", u.ID, "error", err)
	}
	return nil
}

// ConfirmEmailChange consumes an email-change token, updates the user's email and verified
// timestamp, and revokes all sessions other than currentSessionID.
func (s *AccountService) ConfirmEmailChange(ctx context.Context, raw string, currentSessionID int64) error {
	if raw == "" {
		return domain.ErrTokenInvalid
	}

	now := s.now.Now()
	tok, err := s.tokens.Consume(ctx, hashSecret(raw), domain.PurposeChangeEmail, now)
	if err != nil {
		return err
	}
	if tok.NewEmail == "" {
		return domain.ErrTokenInvalid
	}

	if err := s.users.UpdateEmail(ctx, tok.UserID, tok.NewEmail, now); err != nil {
		return err
	}
	return s.sessions.RevokeOthers(ctx, tok.UserID, currentSessionID)
}

// DeleteAccount verifies password and normalized username confirmation before permanently
// deleting the user's account.
func (s *AccountService) DeleteAccount(ctx context.Context, userID int64, password, confirmUsername string) error {
	u, err := s.users.ByID(ctx, userID)
	if err != nil {
		return err
	}
	if !s.hasher.Verify(password, u.PasswordHash) {
		return domain.ErrWrongPassword
	}
	if domain.NormalizeUsername(confirmUsername) != domain.NormalizeUsername(u.Username) {
		return domain.ErrConfirmationMismatch
	}
	return s.users.Delete(ctx, u.ID)
}

// CleanupTokens deletes expired email tokens and returns the number removed.
func (s *AccountService) CleanupTokens(ctx context.Context) (int64, error) {
	return s.tokens.DeleteExpired(ctx, s.now.Now())
}

func (s *AccountService) actionLink(path, raw string) string {
	return s.baseURL + path + "?token=" + url.QueryEscape(raw)
}

func accountDisplayName(u domain.User) string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Username
}

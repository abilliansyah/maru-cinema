package service_test

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/service"
)

type fakeAccountRepo struct {
	mu          sync.Mutex
	usersByID   map[int64]domain.User
	deletedIDs  []int64
	updateEmail func(ctx context.Context, userID int64, email string, verifiedAt time.Time) error
}

func newFakeAccountRepo(users ...domain.User) *fakeAccountRepo {
	r := &fakeAccountRepo{
		usersByID: make(map[int64]domain.User, len(users)),
	}
	for _, u := range users {
		r.usersByID[u.ID] = u
	}
	return r
}

func (r *fakeAccountRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeAccountRepo) ByEmail(_ context.Context, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.usersByID {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *fakeAccountRepo) MarkEmailVerified(_ context.Context, userID int64, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	ts := at
	u.EmailVerifiedAt = &ts
	r.usersByID[userID] = u
	return nil
}

func (r *fakeAccountRepo) UpdatePassword(_ context.Context, userID int64, hash string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.usersByID[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	ts := at
	u.PasswordHash = hash
	u.PasswordChangedAt = &ts
	r.usersByID[userID] = u
	return nil
}

func (r *fakeAccountRepo) UpdateEmail(ctx context.Context, userID int64, email string, verifiedAt time.Time) error {
	if r.updateEmail != nil {
		return r.updateEmail(ctx, userID, email, verifiedAt)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, u := range r.usersByID {
		if id != userID && u.Email == email {
			return domain.ErrEmailTaken
		}
	}
	u, ok := r.usersByID[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	ts := verifiedAt
	u.Email = email
	u.EmailVerifiedAt = &ts
	r.usersByID[userID] = u
	return nil
}

func (r *fakeAccountRepo) Delete(_ context.Context, userID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.usersByID[userID]; !ok {
		return domain.ErrUserNotFound
	}
	delete(r.usersByID, userID)
	r.deletedIDs = append(r.deletedIDs, userID)
	return nil
}

type fakeEmailTokenRepo struct {
	mu           sync.Mutex
	tokens       []domain.EmailToken
	nextID       int64
	deletedCount int64
}

func newFakeEmailTokenRepo() *fakeEmailTokenRepo {
	return &fakeEmailTokenRepo{nextID: 1}
}

func (r *fakeEmailTokenRepo) Create(_ context.Context, t domain.EmailToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.tokens {
		if r.tokens[i].UserID == t.UserID && r.tokens[i].Purpose == t.Purpose && r.tokens[i].UsedAt == nil {
			used := t.CreatedAt
			r.tokens[i].UsedAt = &used
		}
	}
	t.ID = r.nextID
	r.nextID++
	hashCopy := make([]byte, len(t.TokenHash))
	copy(hashCopy, t.TokenHash)
	t.TokenHash = hashCopy
	r.tokens = append(r.tokens, t)
	return nil
}

func (r *fakeEmailTokenRepo) Consume(_ context.Context, hash []byte, purpose domain.EmailTokenPurpose, now time.Time) (domain.EmailToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.tokens {
		tok := &r.tokens[i]
		if bytes.Equal(tok.TokenHash, hash) && tok.Purpose == purpose && tok.UsedAt == nil && tok.ExpiresAt.After(now) {
			used := now
			tok.UsedAt = &used
			return *tok, nil
		}
	}
	return domain.EmailToken{}, domain.ErrTokenInvalid
}

func (r *fakeEmailTokenRepo) LatestCreatedAt(_ context.Context, userID int64, purpose domain.EmailTokenPurpose) (time.Time, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var latest time.Time
	found := false
	for _, tok := range r.tokens {
		if tok.UserID == userID && tok.Purpose == purpose {
			if !found || tok.CreatedAt.After(latest) {
				latest = tok.CreatedAt
				found = true
			}
		}
	}
	return latest, found, nil
}

func (r *fakeEmailTokenRepo) DeleteExpired(_ context.Context, now time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var kept []domain.EmailToken
	var removed int64
	for _, tok := range r.tokens {
		if !tok.ExpiresAt.After(now) {
			removed++
		} else {
			kept = append(kept, tok)
		}
	}
	r.tokens = kept
	r.deletedCount += removed
	return removed, nil
}

type deleteAllCall struct {
	userID   int64
	exceptID int64
}

type recordingSessionRepo struct {
	*fakeSessionRepo
	recMu          sync.Mutex
	deleteAllCalls []deleteAllCall
}

func newRecordingSessionRepo() *recordingSessionRepo {
	return &recordingSessionRepo{fakeSessionRepo: newFakeSessionRepo()}
}

func (r *recordingSessionRepo) DeleteAllForUser(ctx context.Context, userID, exceptID int64) error {
	r.recMu.Lock()
	r.deleteAllCalls = append(r.deleteAllCalls, deleteAllCall{userID: userID, exceptID: exceptID})
	r.recMu.Unlock()
	return r.fakeSessionRepo.DeleteAllForUser(ctx, userID, exceptID)
}

type mailCall struct {
	to       string
	name     string
	link     string
	newEmail string
}

type fakeAccountMailer struct {
	mu               sync.Mutex
	verifyCalls      []mailCall
	resetCalls       []mailCall
	emailConfirm     []mailCall
	emailNotice      []mailCall
	passwordNotice   []mailCall
	verifyErr        error
	resetErr         error
	emailConfirmErr  error
	emailNoticeErr   error
	passwordNoticeErr error
}

func (m *fakeAccountMailer) SendVerifyEmail(_ context.Context, to, name, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.verifyCalls = append(m.verifyCalls, mailCall{to: to, name: name, link: link})
	return m.verifyErr
}

func (m *fakeAccountMailer) SendPasswordReset(_ context.Context, to, name, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.resetCalls = append(m.resetCalls, mailCall{to: to, name: name, link: link})
	return m.resetErr
}

func (m *fakeAccountMailer) SendEmailChangeConfirm(_ context.Context, to, name, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emailConfirm = append(m.emailConfirm, mailCall{to: to, name: name, link: link})
	return m.emailConfirmErr
}

func (m *fakeAccountMailer) SendEmailChangedNotice(_ context.Context, oldEmail, name, newEmail string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.emailNotice = append(m.emailNotice, mailCall{to: oldEmail, name: name, newEmail: newEmail})
	return m.emailNoticeErr
}

func (m *fakeAccountMailer) SendPasswordChangedNotice(_ context.Context, to, name string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.passwordNotice = append(m.passwordNotice, mailCall{to: to, name: name})
	return m.passwordNoticeErr
}

func extractTokenFromLink(t *testing.T, link, expectedPath string) string {
	t.Helper()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatalf("invalid link %q: %v", link, err)
	}
	if u.Path != expectedPath {
		t.Fatalf("link path = %q, want %q", u.Path, expectedPath)
	}
	tok := u.Query().Get("token")
	if tok == "" {
		t.Fatalf("missing token query param in %q", link)
	}
	return tok
}

func newTestAccountHarness(now time.Time, users ...domain.User) (*service.AccountService, *fakeAccountRepo, *fakeEmailTokenRepo, *recordingSessionRepo, *fakeAccountMailer) {
	acctRepo := newFakeAccountRepo(users...)
	tokRepo := newFakeEmailTokenRepo()
	sessRepo := newRecordingSessionRepo()
	clk := mockClock{fixed: now}
	sessions := service.NewSessionService(sessRepo, clk)
	mailer := &fakeAccountMailer{}
	svc := service.NewAccountService(acctRepo, tokRepo, sessions, mockHasher{}, mailer, "https://maru.example", clk)
	return svc, acctRepo, tokRepo, sessRepo, mailer
}

func TestAccount_SendVerification_Cooldown(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	user := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", PasswordHash: "hashed:secret123"}
	svc, _, tokRepo, _, mailer := newTestAccountHarness(now, user)

	// Seed a token created 30 seconds ago (< 60s cooldown).
	if err := tokRepo.Create(context.Background(), domain.EmailToken{
		UserID:    1,
		Purpose:   domain.PurposeVerifyEmail,
		TokenHash: []byte("previous-hash"),
		CreatedAt: now.Add(-30 * time.Second),
		ExpiresAt: now.Add(service.VerifyEmailTTL),
	}); err != nil {
		t.Fatalf("seed token: %v", err)
	}

	err := svc.SendVerification(context.Background(), 1)
	if !errors.Is(err, domain.ErrTooSoon) {
		t.Fatalf("SendVerification err = %v, want ErrTooSoon", err)
	}
	if len(mailer.verifyCalls) != 0 {
		t.Fatalf("verifyCalls = %d, want 0", len(mailer.verifyCalls))
	}
}

func TestAccount_SendVerification_AlreadyVerifiedSendsNothing(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	verified := now.Add(-time.Hour)
	user := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", EmailVerifiedAt: &verified}
	svc, _, _, _, mailer := newTestAccountHarness(now, user)

	if err := svc.SendVerification(context.Background(), 1); err != nil {
		t.Fatalf("SendVerification err = %v, want nil", err)
	}
	if len(mailer.verifyCalls) != 0 {
		t.Fatalf("verifyCalls = %d, want 0", len(mailer.verifyCalls))
	}
}

func TestAccount_VerifyEmail_ReusedToken(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	user := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", PasswordHash: "hashed:secret123"}
	svc, acctRepo, _, _, mailer := newTestAccountHarness(now, user)

	if err := svc.SendVerification(context.Background(), 1); err != nil {
		t.Fatalf("SendVerification: %v", err)
	}
	if len(mailer.verifyCalls) != 1 {
		t.Fatalf("verifyCalls = %d, want 1", len(mailer.verifyCalls))
	}
	raw := extractTokenFromLink(t, mailer.verifyCalls[0].link, "/verifikasi-email")

	if err := svc.VerifyEmail(context.Background(), raw); err != nil {
		t.Fatalf("first VerifyEmail: %v", err)
	}
	got, _ := acctRepo.ByID(context.Background(), 1)
	if got.EmailVerifiedAt == nil || !got.EmailVerifiedAt.Equal(now) {
		t.Fatalf("EmailVerifiedAt = %v, want %v", got.EmailVerifiedAt, now)
	}

	err := svc.VerifyEmail(context.Background(), raw)
	if !errors.Is(err, domain.ErrTokenInvalid) {
		t.Fatalf("second VerifyEmail err = %v, want ErrTokenInvalid", err)
	}
}

func TestAccount_ForgotPassword_UnverifiedSendsNothing(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	user := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", EmailVerifiedAt: nil}
	svc, _, _, _, mailer := newTestAccountHarness(now, user)

	if err := svc.ForgotPassword(context.Background(), "alice@example.com"); err != nil {
		t.Fatalf("ForgotPassword err = %v, want nil", err)
	}
	if len(mailer.resetCalls) != 0 {
		t.Fatalf("resetCalls = %d, want 0", len(mailer.resetCalls))
	}
}

func TestAccount_ForgotPassword_UnknownEmail(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	svc, _, _, _, mailer := newTestAccountHarness(now)

	if err := svc.ForgotPassword(context.Background(), "nobody@example.com"); err != nil {
		t.Fatalf("ForgotPassword err = %v, want nil", err)
	}
	if len(mailer.resetCalls) != 0 {
		t.Fatalf("resetCalls = %d, want 0", len(mailer.resetCalls))
	}
}

func TestAccount_ForgotPassword_Cooldown(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	verified := now.Add(-24 * time.Hour)
	user := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", EmailVerifiedAt: &verified}
	svc, _, tokRepo, _, mailer := newTestAccountHarness(now, user)

	// Seed a reset token created 30 seconds ago (< 60s cooldown).
	if err := tokRepo.Create(context.Background(), domain.EmailToken{
		UserID:    1,
		Purpose:   domain.PurposeResetPassword,
		TokenHash: []byte("previous-reset-hash"),
		CreatedAt: now.Add(-30 * time.Second),
		ExpiresAt: now.Add(service.ResetPasswordTTL),
	}); err != nil {
		t.Fatalf("seed token: %v", err)
	}

	if err := svc.ForgotPassword(context.Background(), "alice@example.com"); err != nil {
		t.Fatalf("ForgotPassword err = %v, want nil", err)
	}
	if len(tokRepo.tokens) != 1 {
		t.Fatalf("tokens count = %d, want 1 (no new token created)", len(tokRepo.tokens))
	}
	if len(mailer.resetCalls) != 0 {
		t.Fatalf("resetCalls = %d, want 0", len(mailer.resetCalls))
	}
}

func TestAccount_ResetPassword_RevokesAllSessions(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	verified := now.Add(-24 * time.Hour)
	user := domain.User{ID: 7, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", PasswordHash: "hashed:oldsecret1", EmailVerifiedAt: &verified}
	svc, acctRepo, _, sessRepo, mailer := newTestAccountHarness(now, user)

	if err := svc.ForgotPassword(context.Background(), "  ALICE@example.com "); err != nil {
		t.Fatalf("ForgotPassword: %v", err)
	}
	if len(mailer.resetCalls) != 1 {
		t.Fatalf("resetCalls = %d, want 1", len(mailer.resetCalls))
	}
	raw := extractTokenFromLink(t, mailer.resetCalls[0].link, "/reset-password")

	if err := svc.ResetPassword(context.Background(), raw, "newsecret99"); err != nil {
		t.Fatalf("ResetPassword: %v", err)
	}

	got, _ := acctRepo.ByID(context.Background(), 7)
	if got.PasswordHash != "hashed:newsecret99" {
		t.Fatalf("PasswordHash = %q, want %q", got.PasswordHash, "hashed:newsecret99")
	}
	if len(sessRepo.deleteAllCalls) != 1 || sessRepo.deleteAllCalls[0] != (deleteAllCall{userID: 7, exceptID: 0}) {
		t.Fatalf("deleteAllCalls = %+v, want [{userID:7 exceptID:0}]", sessRepo.deleteAllCalls)
	}
	if len(mailer.passwordNotice) != 1 || mailer.passwordNotice[0].to != "alice@example.com" {
		t.Fatalf("passwordNotice = %+v, want 1 notice to alice@example.com", mailer.passwordNotice)
	}
}

func TestAccount_ChangePassword_KeepsCurrentSession(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	user := domain.User{ID: 3, Email: "alice@example.com", Username: "alice", DisplayName: "Alice", PasswordHash: "hashed:oldsecret1"}
	svc, acctRepo, _, sessRepo, mailer := newTestAccountHarness(now, user)

	if err := svc.ChangePassword(context.Background(), 3, 42, "oldsecret1", "brandnew99"); err != nil {
		t.Fatalf("ChangePassword: %v", err)
	}

	got, _ := acctRepo.ByID(context.Background(), 3)
	if got.PasswordHash != "hashed:brandnew99" {
		t.Fatalf("PasswordHash = %q, want %q", got.PasswordHash, "hashed:brandnew99")
	}
	if len(sessRepo.deleteAllCalls) != 1 || sessRepo.deleteAllCalls[0] != (deleteAllCall{userID: 3, exceptID: 42}) {
		t.Fatalf("deleteAllCalls = %+v, want [{userID:3 exceptID:42}]", sessRepo.deleteAllCalls)
	}
	if len(mailer.passwordNotice) != 1 || mailer.passwordNotice[0].to != "alice@example.com" {
		t.Fatalf("passwordNotice = %+v, want 1 notice to alice@example.com", mailer.passwordNotice)
	}
}

func TestAccount_ChangePassword_Same(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	user := domain.User{ID: 3, Email: "alice@example.com", Username: "alice", PasswordHash: "hashed:samepass1"}
	svc, _, _, _, _ := newTestAccountHarness(now, user)

	err := svc.ChangePassword(context.Background(), 3, 42, "samepass1", "samepass1")
	if !errors.Is(err, domain.ErrSamePassword) {
		t.Fatalf("ChangePassword err = %v, want ErrSamePassword", err)
	}
}

func TestAccount_ChangePassword_ErrorPrecedence(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	user := domain.User{ID: 3, Email: "alice@example.com", Username: "alice", PasswordHash: "hashed:validpass1"}
	svc, _, _, _, _ := newTestAccountHarness(now, user)

	// Weak new password + wrong current password → ErrWeakPassword wins.
	if err := svc.ChangePassword(context.Background(), 3, 42, "wrongpass", "short"); !errors.Is(err, domain.ErrWeakPassword) {
		t.Fatalf("weak+wrong err = %v, want ErrWeakPassword", err)
	}
	// Valid new password + wrong current password → ErrWrongPassword.
	if err := svc.ChangePassword(context.Background(), 3, 42, "wrongpass", "anotherpass1"); !errors.Is(err, domain.ErrWrongPassword) {
		t.Fatalf("wrong current err = %v, want ErrWrongPassword", err)
	}
}

func TestAccount_RequestEmailChange_Taken(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", PasswordHash: "hashed:secret123"}
	bob := domain.User{ID: 2, Email: "bob@example.com", Username: "bob", PasswordHash: "hashed:secret456"}
	svc, _, _, _, mailer := newTestAccountHarness(now, alice, bob)

	err := svc.RequestEmailChange(context.Background(), 1, "secret123", "BOB@example.com")
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("RequestEmailChange err = %v, want ErrEmailTaken", err)
	}
	if len(mailer.emailConfirm) != 0 || len(mailer.emailNotice) != 0 {
		t.Fatalf("expected no mail sent on ErrEmailTaken")
	}
}

func TestAccount_RequestEmailChange_UnverifiedAllowed(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "old@example.com", Username: "alice", DisplayName: "Alice", PasswordHash: "hashed:secret123", EmailVerifiedAt: nil}
	svc, _, _, _, mailer := newTestAccountHarness(now, alice)

	if err := svc.RequestEmailChange(context.Background(), 1, "secret123", "  New@Example.com "); err != nil {
		t.Fatalf("RequestEmailChange err = %v, want nil", err)
	}
	if len(mailer.emailConfirm) != 1 {
		t.Fatalf("emailConfirm calls = %d, want 1", len(mailer.emailConfirm))
	}
	if mailer.emailConfirm[0].to != "new@example.com" {
		t.Fatalf("confirm mail to = %q, want new@example.com", mailer.emailConfirm[0].to)
	}
	_ = extractTokenFromLink(t, mailer.emailConfirm[0].link, "/konfirmasi-email")

	if len(mailer.emailNotice) != 1 {
		t.Fatalf("emailNotice calls = %d, want 1", len(mailer.emailNotice))
	}
	if mailer.emailNotice[0].to != "old@example.com" || mailer.emailNotice[0].newEmail != "new@example.com" {
		t.Fatalf("emailNotice = %+v, want old@example.com -> new@example.com", mailer.emailNotice[0])
	}
}

func TestAccount_RequestEmailChange_MailErrors(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "old@example.com", Username: "alice", PasswordHash: "hashed:secret123"}

	t.Run("confirm mail error is returned", func(t *testing.T) {
		svc, _, _, _, mailer := newTestAccountHarness(now, alice)
		mailer.emailConfirmErr = errors.New("smtp down")
		err := svc.RequestEmailChange(context.Background(), 1, "secret123", "new@example.com")
		if err == nil || !strings.Contains(err.Error(), "smtp down") {
			t.Fatalf("err = %v, want smtp down", err)
		}
	})

	t.Run("notice mail error does not fail call", func(t *testing.T) {
		svc, _, _, _, mailer := newTestAccountHarness(now, alice)
		mailer.emailNoticeErr = errors.New("notice failed")
		if err := svc.RequestEmailChange(context.Background(), 1, "secret123", "new@example.com"); err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
	})
}

func TestAccount_ConfirmEmailChange_TakenMeanwhile(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "old@example.com", Username: "alice", PasswordHash: "hashed:secret123"}
	svc, acctRepo, _, _, mailer := newTestAccountHarness(now, alice)

	if err := svc.RequestEmailChange(context.Background(), 1, "secret123", "new@example.com"); err != nil {
		t.Fatalf("RequestEmailChange: %v", err)
	}
	raw := extractTokenFromLink(t, mailer.emailConfirm[0].link, "/konfirmasi-email")

	// Simulate another user claiming new@example.com before confirmation.
	acctRepo.updateEmail = func(context.Context, int64, string, time.Time) error {
		return domain.ErrEmailTaken
	}

	err := svc.ConfirmEmailChange(context.Background(), raw, 99)
	if !errors.Is(err, domain.ErrEmailTaken) {
		t.Fatalf("ConfirmEmailChange err = %v, want ErrEmailTaken", err)
	}
}

func TestAccount_ConfirmEmailChange_UpdatesEmailAndRevokesOthers(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "old@example.com", Username: "alice", PasswordHash: "hashed:secret123"}
	svc, acctRepo, _, sessRepo, mailer := newTestAccountHarness(now, alice)

	if err := svc.RequestEmailChange(context.Background(), 1, "secret123", "new@example.com"); err != nil {
		t.Fatalf("RequestEmailChange: %v", err)
	}
	raw := extractTokenFromLink(t, mailer.emailConfirm[0].link, "/konfirmasi-email")

	if err := svc.ConfirmEmailChange(context.Background(), raw, 55); err != nil {
		t.Fatalf("ConfirmEmailChange: %v", err)
	}
	got, _ := acctRepo.ByID(context.Background(), 1)
	if got.Email != "new@example.com" {
		t.Fatalf("Email = %q, want new@example.com", got.Email)
	}
	if got.EmailVerifiedAt == nil || !got.EmailVerifiedAt.Equal(now) {
		t.Fatalf("EmailVerifiedAt = %v, want %v", got.EmailVerifiedAt, now)
	}
	if len(sessRepo.deleteAllCalls) != 1 || sessRepo.deleteAllCalls[0] != (deleteAllCall{userID: 1, exceptID: 55}) {
		t.Fatalf("deleteAllCalls = %+v, want [{userID:1 exceptID:55}]", sessRepo.deleteAllCalls)
	}
}

func TestAccount_DeleteAccount_NormalizesConfirmation(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", PasswordHash: "hashed:secret123"}
	svc, acctRepo, _, _, _ := newTestAccountHarness(now, alice)

	if err := svc.DeleteAccount(context.Background(), 1, "secret123", "  Alice "); err != nil {
		t.Fatalf("DeleteAccount err = %v, want nil", err)
	}
	if len(acctRepo.deletedIDs) != 1 || acctRepo.deletedIDs[0] != 1 {
		t.Fatalf("deletedIDs = %+v, want [1]", acctRepo.deletedIDs)
	}
}

func TestAccount_DeleteAccount_Mismatch(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", PasswordHash: "hashed:secret123"}
	svc, acctRepo, _, _, _ := newTestAccountHarness(now, alice)

	err := svc.DeleteAccount(context.Background(), 1, "secret123", "bob")
	if !errors.Is(err, domain.ErrConfirmationMismatch) {
		t.Fatalf("DeleteAccount err = %v, want ErrConfirmationMismatch", err)
	}
	if len(acctRepo.deletedIDs) != 0 {
		t.Fatalf("deletedIDs = %+v, want empty", acctRepo.deletedIDs)
	}
}

func TestAccount_DeleteAccount_WrongPassword(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	alice := domain.User{ID: 1, Email: "alice@example.com", Username: "alice", PasswordHash: "hashed:secret123"}
	svc, acctRepo, _, _, _ := newTestAccountHarness(now, alice)

	err := svc.DeleteAccount(context.Background(), 1, "wrongpass", "alice")
	if !errors.Is(err, domain.ErrWrongPassword) {
		t.Fatalf("DeleteAccount err = %v, want ErrWrongPassword", err)
	}
	if len(acctRepo.deletedIDs) != 0 {
		t.Fatalf("deletedIDs = %+v, want empty", acctRepo.deletedIDs)
	}
}

func TestAccount_CleanupTokens(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	svc, _, tokRepo, _, _ := newTestAccountHarness(now)

	_ = tokRepo.Create(context.Background(), domain.EmailToken{
		UserID:    1,
		Purpose:   domain.PurposeVerifyEmail,
		TokenHash: []byte("expired"),
		CreatedAt: now.Add(-48 * time.Hour),
		ExpiresAt: now.Add(-time.Hour),
	})
	_ = tokRepo.Create(context.Background(), domain.EmailToken{
		UserID:    2,
		Purpose:   domain.PurposeVerifyEmail,
		TokenHash: []byte("active"),
		CreatedAt: now,
		ExpiresAt: now.Add(time.Hour),
	})

	n, err := svc.CleanupTokens(context.Background())
	if err != nil {
		t.Fatalf("CleanupTokens: %v", err)
	}
	if n != 1 {
		t.Fatalf("CleanupTokens deleted = %d, want 1", n)
	}
}

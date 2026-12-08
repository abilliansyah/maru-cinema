# Akun & Keamanan Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace JWT/localStorage auth with revocable server-side sessions and add the full account lifecycle (email verification, forgot/reset password, change password/email, device list, account deletion) plus a `/pengaturan` page.

**Architecture:** A `sessions` table holds SHA-256 hashes of opaque random tokens carried in an `httpOnly` cookie `maru_session`. New `SessionService` and `AccountService` live in `internal/service` behind repository and mailer ports. MySQL adapters go in `internal/repository`, an SMTP adapter in `internal/mail`. The browser reaches Go only through the existing Next.js `/api/*` rewrite, so cookies are always first-party.

**Tech Stack:** Go 1.x, chi/v5, database/sql + MySQL 8, go-sqlmock, net/smtp + html/template + embed, Next.js 14 App Router, node:test, Mailpit (Docker).

**Spec:** `docs/superpowers/specs/2026-12-08-akun-keamanan-design.md` (read it alongside this plan).

## Global Constraints

- Layering: `domain` ← `service` (declares ports in `internal/service/ports.go`) ← `repository`/`handler`/`mail` ← `router` ← `cmd/api`. No `net/http` or `database/sql` imports in `domain` or `service`.
- Token storage: only `SHA-256(raw)` (`BINARY(32)`) is stored for sessions and email tokens. Raw = 32 bytes from `crypto/rand`, `base64.RawURLEncoding`.
- Cookie: name `maru_session`, `HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure` = `COOKIE_SECURE=true`.
- TTLs: persistent session 30 days; non-persistent 24 h server-side (browser-session cookie); sliding refresh when `last_seen_at` is older than 1 h. Verify-email token 24 h, reset-password 1 h, change-email 24 h. Resend throttle 60 s.
- Password rule: `len(strings.TrimSpace(pw)) >= 8`; a new password must differ from the current one.
- API error strings stay English JSON `{"error": "..."}`. All user-facing UI copy is Indonesian (AGENTS.md §5).
- `email` never appears in public endpoints.
- UI follows AGENTS.md §5: panels `#14181c` with border `rgba(255,255,255,0.08)`, CTA `#e11d48` with `hover:bg-[#be123c]`, `rounded-md`/`rounded-lg`, Phosphor icons. No gradients, glows or hover scaling.
- Any page using `useSearchParams()` wraps its inner component in `<Suspense>`.
- Migration number `0014`, with a `.down.sql`.
- Verification commands (PowerShell): `go test -race -count=1 ./...`, `cd frontend; npm test`, `cd frontend; npx next lint`, `cd frontend; npm run build`.
- Intermediate breakage is expected: from Task 5 until Task 9, `internal/handler`, `internal/router` and `cmd/api` may not compile (signatures change underneath them). Each task runs only the packages it names; Task 9 restores a fully green `./...`. Work on a feature branch.

## Review Focus

1. **A single-use link opened under React StrictMode (dev) fires the effect twice.** The second POST would fail, so the page would show "link tidak valid" even though verification succeeded. The page must guard with a `useRef` so it sends exactly one request. (Tasks 12 & manual check in Task 14.)
2. **A session revoked from another device while the browser still holds the cookie.** The next API call must return 401 and the UI must switch to logged-out without a reload. (Middleware test in Task 7; api.js test in Task 10.)
3. **The new email gets registered by someone else between the change request and the confirmation.** Confirm must return 409, not 500. (Service test in Task 6; handler mapping in Task 8.)
4. **Revoking a session id that belongs to another user.** Must return 404 and delete nothing. (Repository test in Task 2; service test in Task 4.)
5. **The delete-account confirmation typed with different case or whitespace** (`"  Alice "` vs username `alice`) must still match, using `domain.NormalizeUsername`. (Service test in Task 6.)

---

### Task 1: Domain types + migration 0014

**Files:**
- Create: `migrations/0014_sessions_and_account.up.sql`, `migrations/0014_sessions_and_account.down.sql`
- Create: `internal/domain/session.go`, `internal/domain/account.go`, `internal/domain/account_test.go`
- Modify: `internal/domain/user.go` (add fields)

**Interfaces:**
- Produces:
  ```go
  // session.go
  type Session struct { ID, UserID int64; TokenHash []byte; UserAgent, IP string; CreatedAt, LastSeenAt, ExpiresAt time.Time; Persistent bool }
  var ErrSessionNotFound = errors.New("session not found")
  // account.go
  type EmailTokenPurpose string
  const ( PurposeVerifyEmail EmailTokenPurpose = "verify_email"; PurposeResetPassword = "reset_password"; PurposeChangeEmail = "change_email" )
  type EmailToken struct { ID, UserID int64; Purpose EmailTokenPurpose; TokenHash []byte; NewEmail string; CreatedAt, ExpiresAt time.Time; UsedAt *time.Time }
  var ErrTokenInvalid = errors.New("token invalid or expired")
  var ErrWrongPassword = errors.New("current password is incorrect")
  var ErrSamePassword = errors.New("new password must differ from current password")
  var ErrWeakPassword = errors.New("password must be at least 8 characters")
  var ErrConfirmationMismatch = errors.New("confirmation username does not match")
  var ErrTooSoon = errors.New("please wait before requesting another email")
  func ValidatePassword(pw string) error
  // user.go: add to User
  EmailVerifiedAt   *time.Time
  PasswordChangedAt *time.Time
  ```

- [ ] **Step 1: Write the failing test** in `internal/domain/account_test.go`

```go
func TestValidatePassword(t *testing.T) {
	cases := map[string]error{"": domain.ErrWeakPassword, "  1234567  ": domain.ErrWeakPassword, "12345678": nil, "  abcdefgh ": nil}
	for in, want := range cases {
		if got := domain.ValidatePassword(in); !errors.Is(got, want) && !(got == nil && want == nil) {
			t.Errorf("ValidatePassword(%q) = %v, want %v", in, got, want)
		}
	}
}
```

- [ ] **Step 2: Run it to verify it fails.** Run: `go test -count=1 ./internal/domain/ -run TestValidatePassword`. Expected: FAIL (undefined: domain.ValidatePassword).

- [ ] **Step 3: Implement the domain types listed in Interfaces.**

- [ ] **Step 4: Write the migration.** Up:
  - `ALTER TABLE users ADD COLUMN email_verified_at DATETIME NULL, ADD COLUMN password_changed_at DATETIME NULL;`
  - `sessions`: `id BIGINT AUTO_INCREMENT PK`, `user_id BIGINT NOT NULL` (FK → `users(id)` `ON DELETE CASCADE`), `token_hash BINARY(32) NOT NULL UNIQUE`, `user_agent VARCHAR(255) NOT NULL DEFAULT ''`, `ip VARCHAR(45) NOT NULL DEFAULT ''`, `created_at DATETIME NOT NULL`, `last_seen_at DATETIME NOT NULL`, `expires_at DATETIME NOT NULL`, `persistent TINYINT(1) NOT NULL DEFAULT 0`, plus `INDEX idx_sessions_user (user_id)` and `INDEX idx_sessions_expires (expires_at)`.
  - `email_tokens`: `id` PK, `user_id` (FK cascade), `purpose ENUM('verify_email','reset_password','change_email') NOT NULL`, `token_hash BINARY(32) NOT NULL UNIQUE`, `new_email VARCHAR(255) NULL`, `created_at DATETIME NOT NULL`, `expires_at DATETIME NOT NULL`, `used_at DATETIME NULL`, plus `INDEX idx_email_tokens_user_purpose (user_id, purpose, created_at)` and `INDEX idx_email_tokens_expires (expires_at)`.
  - Both tables: `ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`.
  - Down: drop both tables, then drop the two columns.

- [ ] **Step 5: Run the tests and apply the migration.** Run: `go test -count=1 ./internal/domain/` (expected PASS), then `go run ./cmd/migrate` (expected: log shows `0014_sessions_and_account.up.sql` applied, with no error).

- [ ] **Step 6: Commit.** `git add migrations/0014_* internal/domain/; git commit -m "feat(domain): session and email token types, migration 0014"`

---

### Task 2: Repository adapters (sessions, email tokens, user account methods)

**Files:**
- Create: `internal/repository/session.go`, `internal/repository/session_test.go`, `internal/repository/email_token.go`, `internal/repository/email_token_test.go`
- Modify: `internal/repository/user.go`, `internal/repository/user_test.go` (SELECT column lists change)
- Modify: `internal/service/ports.go` (declare the new ports; keep `TokenIssuer` for now — Task 5 deletes it)

**Interfaces:**
- Consumes: Task 1 domain types.
- Produces (ports in `internal/service/ports.go`):
  ```go
  type SessionRepository interface {
  	Create(ctx context.Context, s domain.Session) (domain.Session, error)
  	ByTokenHash(ctx context.Context, hash []byte) (domain.Session, error) // ErrSessionNotFound
  	Touch(ctx context.Context, id int64, lastSeen, expires time.Time) error
  	ListByUser(ctx context.Context, userID int64, now time.Time) ([]domain.Session, error) // expires_at > now, ORDER BY last_seen_at DESC
  	Delete(ctx context.Context, userID, id int64) error                                  // WHERE id=? AND user_id=?; 0 rows → ErrSessionNotFound
  	DeleteAllForUser(ctx context.Context, userID, exceptID int64) error                   // exceptID 0 = delete all
  	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
  }
  type EmailTokenRepository interface {
  	Create(ctx context.Context, t domain.EmailToken) error // in one tx: UPDATE used_at=t.CreatedAt for unused rows of same user+purpose, then INSERT
  	Consume(ctx context.Context, hash []byte, purpose domain.EmailTokenPurpose, now time.Time) (domain.EmailToken, error) // atomic UPDATE ... WHERE used_at IS NULL AND expires_at > now; 0 rows → ErrTokenInvalid; then SELECT
  	LatestCreatedAt(ctx context.Context, userID int64, purpose domain.EmailTokenPurpose) (time.Time, bool, error)
  	DeleteExpired(ctx context.Context, now time.Time) (int64, error)
  }
  type AccountRepository interface {
  	ByID(ctx context.Context, id int64) (domain.User, error)
  	ByEmail(ctx context.Context, email string) (domain.User, error)
  	MarkEmailVerified(ctx context.Context, userID int64, at time.Time) error
  	UpdatePassword(ctx context.Context, userID int64, hash string, at time.Time) error
  	UpdateEmail(ctx context.Context, userID int64, email string, verifiedAt time.Time) error // duplicate → domain.ErrEmailTaken
  	Delete(ctx context.Context, userID int64) error
  }
  ```
  Constructors: `repository.NewSessionStore(db *sql.DB) *SessionStore` and `repository.NewEmailTokenStore(db *sql.DB) *EmailTokenStore`. `*UserStore` also satisfies `AccountRepository`. Add `var _ service.X = (*Store)(nil)` assertions as in `user.go`.

- [ ] **Step 1: Write failing sqlmock tests.** Follow the pattern in `user_test.go`. Required cases:
  - `TestSessionStore_Create` returns the session with its `LastInsertId`.
  - `TestSessionStore_ByTokenHash_NotFound` returns `domain.ErrSessionNotFound`.
  - `TestSessionStore_Delete_OtherUsersSession`: `ExpectExec(DELETE FROM sessions WHERE id = \? AND user_id = \?).WithArgs(7, 99).WillReturnResult(sqlmock.NewResult(0, 0))` gives `errors.Is(err, domain.ErrSessionNotFound)`. (Review Focus 4)
  - `TestSessionStore_DeleteAllForUser_KeepsCurrent`: SQL `WHERE user_id = ? AND id <> ?` with args `(5, 12)`.
  - `TestEmailTokenStore_Consume_AlreadyUsed`: the UPDATE affects 0 rows, giving `domain.ErrTokenInvalid`.
  - `TestEmailTokenStore_Create_InvalidatesPrevious`: expects `Begin`, the UPDATE, the INSERT, then `Commit`.
  - `TestUserStore_UpdateEmail_Duplicate`: the exec returns `&mysql.MySQLError{Number: 1062, Message: "Duplicate entry for key 'email'"}`, giving `domain.ErrEmailTaken`.
  - `TestUserStore_ByID_ScansVerification`: rows include `email_verified_at` (non-NULL) and the result has a non-nil `EmailVerifiedAt`.

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./internal/repository/`. Expected: FAIL (undefined constructors/methods).

- [ ] **Step 3: Implement.** Extend the three user `SELECT`s to `..., created_at, email_verified_at, password_changed_at`, scanning into `sql.NullTime` and converting to `*time.Time`. Update the existing regexes in `user_test.go` to match. Use `ExecContext` + `RowsAffected` for `Delete` and `Consume`, and `BeginTx` for `Create`.

- [ ] **Step 4: Run the tests to verify they pass.** Run: `go test -race -count=1 ./internal/repository/ ./internal/service/`. Expected: PASS.

- [ ] **Step 5: Commit.** `git commit -am "feat(repository): session, email token and account persistence"` (also `git add` the new files).

---

### Task 3: SMTP mailer + config

**Files:**
- Create: `internal/mail/mailer.go`, `internal/mail/templates.go`, `internal/mail/templates/*.html` (embed), `internal/mail/mailer_test.go`
- Modify: `internal/service/ports.go` (add `AccountMailer`)
- Modify: `internal/config/config.go`, `internal/config/config_test.go`, `.env.example`

**Interfaces:**
- Produces:
  ```go
  // service/ports.go
  type AccountMailer interface {
  	SendVerifyEmail(ctx context.Context, to, name, link string) error
  	SendPasswordReset(ctx context.Context, to, name, link string) error
  	SendEmailChangeConfirm(ctx context.Context, to, name, link string) error
  	SendEmailChangedNotice(ctx context.Context, oldEmail, name, newEmail string) error
  	SendPasswordChangedNotice(ctx context.Context, to, name string) error
  }
  // mail
  type Config struct { Host string; Port int; Username, Password, From string }
  type SendFunc func(addr string, a smtp.Auth, from string, to []string, msg []byte) error
  func NewSMTPMailer(cfg Config) *SMTPMailer              // send = smtp.SendMail; smtp.PlainAuth only if Username != ""
  func NewSMTPMailerWithSender(cfg Config, send SendFunc) *SMTPMailer
  // config.Config: remove JWTSecret; add
  SMTPHost string (SMTP_HOST, "localhost"); SMTPPort int (SMTP_PORT, 1025); SMTPUser, SMTPPass string
  MailFrom string (MAIL_FROM, "MARU Cinema <no-reply@maru.local>"); AppBaseURL string (APP_BASE_URL, "http://localhost:3000")
  CookieSecure bool (COOKIE_SECURE == "true")
  ```
- Exact subjects (Indonesian copy fixed by the spec):
  - verify: `Verifikasi email akun MARU Anda`
  - reset: `Atur ulang password MARU`
  - change confirm: `Konfirmasi email baru akun MARU`
  - changed notice: `Email akun MARU Anda telah diubah`
  - password changed: `Password akun MARU Anda telah diubah`

- [ ] **Step 1: Write failing tests.**
  - `TestSMTPMailer_SendVerifyEmail`: with a fake `SendFunc` capturing args, assert `addr == "localhost:1025"`, `to == []string{"a@b.c"}`, and that msg contains `Subject: Verifikasi email akun MARU Anda`, `multipart/alternative`, the link `http://localhost:3000/verifikasi-email?token=abc`, and the name.
  - `TestSMTPMailer_EscapesName`: a name of `<script>` appears HTML-escaped in the HTML part.
  - In `config_test.go`, replace the JWT cases with `TestLoadFromEnv_MailDefaults` (defaults above) and `TestLoadFromEnv_NoJWTRequired` (only `MYSQL_DSN` + `ADMIN_KEY` set → no error).

- [ ] **Step 2: Run them to verify they fail.** Run: `go test -count=1 ./internal/mail/ ./internal/config/`. Expected: FAIL.

- [ ] **Step 3: Implement.** Build a MIME `multipart/alternative` message with text and HTML parts. HTML uses `html/template` from embedded files with palette bg `#0b0c0f`, panel `#14181c`, button `#e11d48`. Each email contains a one-line Indonesian explanation plus the link/button, and the reset email mentions it expires in 1 hour. Update `.env.example`: remove `JWT_SECRET`; add `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `MAIL_FROM`, `APP_BASE_URL`, `COOKIE_SECURE`.

- [ ] **Step 4: Run the tests to verify they pass.** Same command. Expected: PASS.

- [ ] **Step 5: Commit.** `git commit -m "feat(mail): SMTP account mailer with Indonesian templates; config for SMTP/cookies"`

---

### Task 4: SessionService

**Files:**
- Create: `internal/service/secret.go`, `internal/service/session.go`, `internal/service/session_test.go`

**Interfaces:**
- Consumes: `SessionRepository`, `Clock`.
- Produces:
  ```go
  const ( PersistentSessionTTL = 30 * 24 * time.Hour; BrowserSessionTTL = 24 * time.Hour; SessionTouchInterval = time.Hour )
  func newSecret() (raw string, hash []byte, err error) // 32 bytes crypto/rand, base64.RawURLEncoding; hash = sha256
  func hashSecret(raw string) []byte
  func NewSessionService(repo SessionRepository, now Clock) *SessionService
  func (s *SessionService) Create(ctx context.Context, userID int64, remember bool, userAgent, ip string) (raw string, sess domain.Session, err error)
  func (s *SessionService) Verify(ctx context.Context, raw string) (sess domain.Session, extended bool, err error) // unknown or expired → domain.ErrSessionNotFound
  func (s *SessionService) List(ctx context.Context, userID int64) ([]domain.Session, error)
  func (s *SessionService) Revoke(ctx context.Context, userID, sessionID int64) error
  func (s *SessionService) RevokeOthers(ctx context.Context, userID, keepID int64) error
  func (s *SessionService) RevokeAll(ctx context.Context, userID int64) error
  func (s *SessionService) Cleanup(ctx context.Context) (int64, error)
  ```
  `userAgent` is truncated to 255 runes before saving.

- [ ] **Step 1: Write failing tests** with an in-memory fake `SessionRepository` and the existing `mockClock` pattern:
  - `TestSessionService_Create_Persistent`: `ExpiresAt == now+30d`, `Persistent`, stored `TokenHash == hashSecret(raw)`, `len(raw) == 43`.
  - `TestSessionService_Create_Browser`: `ExpiresAt == now+24h`, `!Persistent`.
  - `TestSessionService_Verify_Expired`: clock past `ExpiresAt` → `ErrSessionNotFound`.
  - `TestSessionService_Verify_TouchesAfterInterval`: `LastSeenAt` = now−61 min → `extended == true`, repo `Touch` called with `expires == now+30d` (persistent).
  - `TestSessionService_Verify_NoTouchWithinInterval`: `LastSeenAt` = now−10 min → `extended == false`, no `Touch`.
  - `TestSessionService_Revoke_OtherUser`: the repo returns `ErrSessionNotFound`, which propagates. (Review Focus 4)

- [ ] **Step 2: Run them to verify they fail.** `go test -count=1 ./internal/service/ -run TestSessionService` → FAIL (undefined: NewSessionService).

- [ ] **Step 3: Implement.**

- [ ] **Step 4: Run them to verify they pass.** `go test -race -count=1 ./internal/service/ -run TestSessionService` → PASS.

- [ ] **Step 5: Commit.** `git commit -m "feat(service): server-side session service"`

---

### Task 5: AuthService on sessions

**Files:**
- Modify: `internal/service/auth.go`, `internal/service/auth_test.go`

**Interfaces:**
- Consumes: `UserRepository`, `PasswordHasher`, `*SessionService`, `Clock`.
- Produces:
  ```go
  type ClientInfo struct { UserAgent, IP string }
  type VerificationSender interface { SendVerification(ctx context.Context, userID int64) error }
  func NewAuthService(users UserRepository, hasher PasswordHasher, sessions *SessionService, verifier VerificationSender, now Clock) *AuthService
  func (s *AuthService) Register(ctx context.Context, email, password, displayName string, remember bool, client ClientInfo) (raw string, sess domain.Session, err error)
  func (s *AuthService) Login(ctx context.Context, email, password string, remember bool, client ClientInfo) (raw string, sess domain.Session, err error)
  func (s *AuthService) Logout(ctx context.Context, userID, sessionID int64) error
  ```
  Register uses `domain.ValidatePassword`. After creating the user it calls `verifier.SendVerification`. On error it logs `slog.Warn` and still succeeds. Login against an unknown email runs `hasher.Verify(password, dummyHash)`, where `dummyHash` is computed once (`sync.Once`, `hasher.Hash("maru-timing-equalizer")`), then returns `ErrInvalidCredentials`.

- [ ] **Step 1: Rewrite `auth_test.go`.** Delete `mockTokens` and add a fake verifier recording calls. Tests:
  - `TestAuthService_Register` returns non-empty raw and calls the verifier once with the new user id.
  - `TestAuthService_Register_MailFailureStillSucceeds` (verifier returns an error, Register returns nil error).
  - `TestAuthService_Login_UnknownEmailRunsHasher`: a counting hasher shows `Verify` called once and the error is `ErrInvalidCredentials`.
  - `TestAuthService_Login_Remember` gives `sess.Persistent == true`.
  - Keep the existing auto-username test, adapted to the new signature.

- [ ] **Step 2: Run them to verify they fail.** `go test -count=1 ./internal/service/` → FAIL (compile errors).

- [ ] **Step 3: Implement.** Delete `TokenIssuer` from `ports.go`.

- [ ] **Step 4: Run the package tests.** `go test -race -count=1 ./internal/service/` → PASS (includes Task 4).

- [ ] **Step 5: Commit.** `git commit -m "refactor(service): auth issues server-side sessions; timing-safe login"`

---

### Task 6: AccountService (verification, reset, change password/email, delete)

**Files:**
- Create: `internal/service/account.go`, `internal/service/account_test.go`

**Interfaces:**
- Consumes: `AccountRepository`, `EmailTokenRepository`, `*SessionService`, `PasswordHasher`, `AccountMailer`, `Clock`.
- Produces:
  ```go
  const ( VerifyEmailTTL = 24 * time.Hour; ResetPasswordTTL = time.Hour; ChangeEmailTTL = 24 * time.Hour; ResendCooldown = time.Minute )
  func NewAccountService(users AccountRepository, tokens EmailTokenRepository, sessions *SessionService, hasher PasswordHasher, mailer AccountMailer, baseURL string, now Clock) *AccountService
  func (s *AccountService) SendVerification(ctx context.Context, userID int64) error                 // already verified → nil, no mail; < 60s since last → ErrTooSoon
  func (s *AccountService) VerifyEmail(ctx context.Context, raw string) error                        // ErrTokenInvalid
  func (s *AccountService) ForgotPassword(ctx context.Context, email string) error                   // unknown/unverified → nil, no mail
  func (s *AccountService) ResetPassword(ctx context.Context, raw, newPassword string) error         // revokes ALL sessions; sends password-changed notice
  func (s *AccountService) ChangePassword(ctx context.Context, userID, currentSessionID int64, current, newPassword string) error // revokes others; notice
  func (s *AccountService) RequestEmailChange(ctx context.Context, userID int64, password, newEmail string) error // confirm mail → new; notice → old
  func (s *AccountService) ConfirmEmailChange(ctx context.Context, raw string, currentSessionID int64) error     // sets email + verified; RevokeOthers(userID, currentSessionID)
  func (s *AccountService) DeleteAccount(ctx context.Context, userID int64, password, confirmUsername string) error
  func (s *AccountService) CleanupTokens(ctx context.Context) (int64, error)
  ```
  Links: `baseURL + "/verifikasi-email?token=" + raw`, `"/reset-password?token="`, `"/konfirmasi-email?token="`, with the token escaped via `url.QueryEscape`. The `UserAgent` is irrelevant here. Error precedence for ChangePassword: `ErrWeakPassword` → `ErrWrongPassword` → `ErrSamePassword`. RequestEmailChange: validate the email (`domain.ValidateEmail`) → check the password (`ErrWrongPassword`) → `ByEmail(new)` exists → `ErrEmailTaken`. Mail send errors in RequestEmailChange/ForgotPassword/notices are logged and do not fail the call, except the confirm mail in RequestEmailChange, whose error is returned.

- [ ] **Step 1: Write failing tests** (fakes for all ports; a fake mailer records calls):
  - `TestAccount_SendVerification_Cooldown`: `LatestCreatedAt` = now−30 s → `ErrTooSoon`, no mail.
  - `TestAccount_VerifyEmail_ReusedToken`: the second call with the same raw → `ErrTokenInvalid`.
  - `TestAccount_ForgotPassword_UnverifiedSendsNothing`: returns nil, `mailer.resetCalls == 0`.
  - `TestAccount_ForgotPassword_UnknownEmail`: returns nil, no mail.
  - `TestAccount_ResetPassword_RevokesAllSessions`: the sessions fake records `DeleteAllForUser(userID, 0)`, password hash updated, notice sent.
  - `TestAccount_ChangePassword_KeepsCurrentSession`: `DeleteAllForUser(userID, currentSessionID)`.
  - `TestAccount_ChangePassword_Same`: → `ErrSamePassword`.
  - `TestAccount_RequestEmailChange_Taken`: → `ErrEmailTaken`.
  - `TestAccount_RequestEmailChange_UnverifiedAllowed`: a user with `EmailVerifiedAt == nil` succeeds, the confirm mail goes to the new address and the notice to the old one.
  - `TestAccount_ConfirmEmailChange_TakenMeanwhile`: `UpdateEmail` returns `ErrEmailTaken` → the error is `ErrEmailTaken`. (Review Focus 3)
  - `TestAccount_DeleteAccount_NormalizesConfirmation`: username `alice`, confirm `"  Alice "` → `Delete` called. (Review Focus 5)
  - `TestAccount_DeleteAccount_Mismatch` → `ErrConfirmationMismatch`. `TestAccount_DeleteAccount_WrongPassword` → `ErrWrongPassword`.

- [ ] **Step 2: Run them to verify they fail.** `go test -count=1 ./internal/service/ -run TestAccount` → FAIL.

- [ ] **Step 3: Implement.** Tokens are created via `newSecret()` and stored with `hashSecret`. Consume via `tokens.Consume(hashSecret(raw), purpose, now)`.

- [ ] **Step 4: Run them to verify they pass.** `go test -race -count=1 ./internal/service/` → PASS.

- [ ] **Step 5: Commit.** `git commit -m "feat(service): account lifecycle (verify, reset, change password/email, delete)"`

---

### Task 7: Middleware: session cookie auth + same-origin guard

**Files:**
- Modify: `internal/middleware/auth.go`, `internal/middleware/auth_test.go`
- Create: `internal/middleware/session_cookie.go`, `internal/middleware/origin.go`, `internal/middleware/origin_test.go`
- Modify (mechanical): `internal/handler/history_test.go`, `list_test.go`, `log_test.go`, any other handler test using `Authorization: Bearer`, `internal/router/router_test.go`

**Interfaces:**
- Produces:
  ```go
  const SessionCookieName = "maru_session"
  type VerifiedSession struct { UserID, SessionID int64; ExpiresAt time.Time; Persistent, Extended bool }
  type SessionVerifier interface { VerifySession(ctx context.Context, raw string) (VerifiedSession, error) }
  func RequireAuth(v SessionVerifier, secureCookie bool) func(http.Handler) http.Handler
  func OptionalAuth(v SessionVerifier, secureCookie bool) func(http.Handler) http.Handler
  func UserID(ctx context.Context) (int64, bool)     // unchanged
  func SessionID(ctx context.Context) (int64, bool)
  func SessionToken(r *http.Request) (string, bool)  // reads the maru_session cookie
  func SetSessionCookie(w http.ResponseWriter, raw string, expiresAt time.Time, persistent, secure bool) // persistent → MaxAge = seconds until expiresAt; else no MaxAge
  func ClearSessionCookie(w http.ResponseWriter, secure bool)
  func RequireSameOrigin(allowed []string) func(http.Handler) http.Handler
  ```
  `TokenVerifier`, `bearerToken`, and `auth_token` support are deleted. When `Extended && Persistent`, both auth middlewares call `SetSessionCookie` again with the same raw. `RequireSameOrigin` applies only to POST/PUT/PATCH/DELETE. It uses `Origin`, falling back to the `scheme://host` of `Referer`. If both are absent it allows the request. Otherwise the request must be in `allowed`, else it gets `403 {"error":"cross-origin request rejected"}`.

- [ ] **Step 1: Write failing tests.**
  - In `auth_test.go`, replace the Bearer cases with cookie cases. Add `TestRequireAuth_RevokedSession` (the verifier returns an error for cookie `stale` → 401). (Review Focus 2) Add `TestRequireAuth_ExtendedPersistentRefreshesCookie` (response has `Set-Cookie` with `maru_session=` and `Max-Age`). Add `TestRequireAuth_IgnoresBearerHeader` (only a Bearer header → 401). Add `TestOptionalAuth_SetsSessionID`.
  - In `origin_test.go`, a table: POST with Origin `http://localhost:3000` allowed → 200; Origin `http://evil.test` → 403; no Origin with Referer `http://localhost:3000/x` → 200; neither header → 200; GET with an evil Origin → 200.

- [ ] **Step 2: Run them to verify they fail.** `go test -count=1 ./internal/middleware/` → FAIL.

- [ ] **Step 3: Implement**, then update the handler/router tests mechanically. Stub verifiers implement `VerifySession(ctx, raw) (middleware.VerifiedSession, error)`. Replace `req.Header.Set("Authorization", "Bearer X")` with `req.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "X"})`. `RequireAuth(v)` becomes `RequireAuth(v, false)`.

- [ ] **Step 4: Run them to verify they pass.** `go test -race -count=1 ./internal/middleware/` → PASS. (Handler/router packages compile again only after Task 8; their mechanically updated tests are verified there.)

- [ ] **Step 5: Commit.** `git commit -m "feat(middleware): cookie session auth and same-origin guard; drop Bearer"`

---

### Task 8: Handlers + router wiring

**Files:**
- Modify: `internal/handler/auth.go`, `internal/handler/profile.go`
- Create: `internal/handler/account.go`, `internal/handler/auth_test.go`, `internal/handler/account_test.go`
- Modify: `internal/router/router.go`, `internal/router/router_test.go`, `internal/router/cors.go` (drop `Authorization` from allowed headers)

**Interfaces:**
- Consumes: `*service.AuthService`, `*service.AccountService`, `*service.SessionService`, middleware from Task 7.
- Produces:
  ```go
  func NewAuthHandler(auth *service.AuthService, account *service.AccountService, secureCookie bool) *AuthHandler
  func (h *AuthHandler) Routes(r chi.Router)             // POST /auth/register, /auth/login, /auth/verify-email, /auth/forgot-password, /auth/reset-password
  func (h *AuthHandler) OptionalAuthRoutes(r chi.Router) // POST /auth/logout, POST /account/email/confirm
  func (h *AuthHandler) ProtectedRoutes(r chi.Router)    // POST /auth/verify-email/resend
  func NewAccountHandler(account *service.AccountService, sessions *service.SessionService, secureCookie bool) *AccountHandler
  func (h *AccountHandler) Routes(r chi.Router)          // PUT /account/password, POST /account/email, GET/DELETE /account/sessions, DELETE /account/sessions/{id}, DELETE /account
  // router.Deps: remove Tokens; add
  Sessions middleware.SessionVerifier; SecureCookie bool; Account *handler.AccountHandler
  ```
  `meResponse` gains `EmailVerified bool \`json:"email_verified"\``. The client IP comes from `r.RemoteAddr` after `RealIP`, with the port stripped via `net.SplitHostPort` when present.
- Status mapping (exact):

| Endpoint | Success | Errors |
|---|---|---|
| register | 201 `{"status":"ok"}` + cookie | `ErrEmailTaken` 409, validation 400 |
| login | 200 `{"status":"ok"}` + cookie | `ErrInvalidCredentials` 401 |
| logout | 200, cookie cleared even without a session | — |
| verify-email | 200 | `ErrTokenInvalid` 400 |
| verify-email/resend | 202 | `ErrTooSoon` 429 |
| forgot-password | always 202 `{"message":"if the email is registered, a reset link has been sent"}` | (errors logged, still 202) |
| reset-password | 200 + cookie cleared | `ErrTokenInvalid`/`ErrWeakPassword` 400 |
| PUT /account/password | 204 | `ErrWrongPassword` 403, `ErrWeakPassword`/`ErrSamePassword` 400 |
| POST /account/email | 202 | `ErrWrongPassword` 403, `ErrEmailTaken` 409, malformed 400 |
| POST /account/email/confirm | 200 | `ErrTokenInvalid` 400, `ErrEmailTaken` 409 |
| GET /account/sessions | 200 `[{id, user_agent, ip, created_at, last_seen_at, current}]`, `Cache-Control: private, no-store` | — |
| DELETE /account/sessions/{id} | 204 (if id == current: also clear cookie) | `ErrSessionNotFound` 404, non-numeric id 400 |
| DELETE /account/sessions | 204 | — |
| DELETE /account | 204 + cookie cleared | `ErrWrongPassword` 403, `ErrConfirmationMismatch` 400 |

Unexpected errors → 500 with a generic message. All bodies use `http.MaxBytesReader(w, r.Body, 1<<20)`.

- Router: `r.Use(middleware.RequireSameOrigin(deps.AllowedOrigins))` right after `cors`. `AuthHandler.Routes` goes in the 15/min auth group. `OptionalAuthRoutes` gets a new group with `RateLimit(15, time.Minute)` + `OptionalAuth`. `ProtectedRoutes` and `Account.Routes` go in the protected group.

- [ ] **Step 1: Write failing handler tests** with `httptest` against real services backed by in-memory fakes (reuse the fakes from the service tests by duplicating minimal versions in `handler` test files):
  - `TestAuthHandler_Login_SetsCookie`: response `Set-Cookie` has `maru_session`, `HttpOnly`, `SameSite=Lax`, and the body has no `token` field.
  - `TestAuthHandler_ForgotPassword_UnknownEmail202` gives the same body as for a known email.
  - `TestAccountHandler_ConfirmEmail_Taken409`. (Review Focus 3)
  - `TestAccountHandler_RevokeOtherUsersSession404`. (Review Focus 4)
  - `TestAccountHandler_Sessions_MarksCurrent` (exactly one `current: true`, `Cache-Control: private, no-store`).
  - `TestAccountHandler_DeleteAccount_ClearsCookie` (`Max-Age=0` or negative).
  - `TestProfileHandler_Me_EmailVerified`.
  - Update `router_test.go` for the new `Deps` and add `TestRouter_CrossOriginPostRejected` (POST `/auth/login` with Origin `http://evil.test` → 403).

- [ ] **Step 2: Run them to verify they fail.** `go test -count=1 ./internal/handler/ ./internal/router/` → FAIL.

- [ ] **Step 3: Implement.**

- [ ] **Step 4: Run them to verify they pass.** `go test -race -count=1 ./internal/handler/ ./internal/router/` → PASS.

- [ ] **Step 5: Commit.** `git commit -m "feat(handler): account and session endpoints; router wiring"`

---

### Task 9: Composition root, cleanup loop, remove JWT

**Files:**
- Modify: `cmd/api/main.go`
- Delete: `internal/auth/jwt.go`, `internal/auth/jwt_test.go`
- Modify: `go.mod`/`go.sum` (`go mod tidy` drops `golang-jwt`)

**Interfaces:**
- Consumes: everything above.
- Produces: `sessionVerifierAdapter` in `main.go`, implementing `middleware.SessionVerifier` by calling `SessionService.Verify` and mapping to `VerifiedSession`. Also a cleanup goroutine that runs `sessionSvc.Cleanup` and `accountSvc.CleanupTokens` at startup and then every 6 h, stopped by the existing `syncCtx` cancel on shutdown and logging counts with `slog.Info`.

- [ ] **Step 1: Wire the services.** `sessionSvc := service.NewSessionService(repository.NewSessionStore(db), clock)`. `mailer := mail.NewSMTPMailer(mail.Config{Host: cfg.SMTPHost, Port: cfg.SMTPPort, Username: cfg.SMTPUser, Password: cfg.SMTPPass, From: cfg.MailFrom})`. `accountSvc := service.NewAccountService(users, repository.NewEmailTokenStore(db), sessionSvc, hasher, mailer, cfg.AppBaseURL, clock)`. `authSvc := service.NewAuthService(users, hasher, sessionSvc, accountSvc, clock)`. Handlers and `router.Deps{Sessions: &sessionVerifierAdapter{sessionSvc}, SecureCookie: cfg.CookieSecure, Account: ...}`.

- [ ] **Step 2: Delete the JWT files and tidy.** Run `go mod tidy`.

- [ ] **Step 3: Full backend verification.** Run: `go vet ./...; go test -race -count=1 ./...; go build -o api.exe ./cmd/api`. Expected: all PASS, build succeeds, `Select-String -Path go.mod -Pattern jwt` prints nothing.

- [ ] **Step 4: Smoke run.** Start Mailpit (`docker run -d --name mailpit -p 1025:1025 -p 8025:8025 axllent/mailpit`), then `.\api.exe`. Then `curl.exe -i -X POST http://localhost:8080/auth/register -H "Content-Type: application/json" -H "Origin: http://localhost:3000" -d '{"email":"smoke@maru.local","password":"rahasia123","display_name":"Smoke","remember":true}'`. Expected: `201`, a `Set-Cookie: maru_session=...; HttpOnly; SameSite=Lax`, and the email visible at http://localhost:8025.

- [ ] **Step 5: Commit.** `git commit -m "feat(api): wire sessions, account service and mailer; remove JWT"`

---

### Task 10: Frontend API client + auth hook (cookie-only, via /api proxy)

**Files:**
- Modify: `frontend/lib/api.js`, `frontend/lib/__tests__/api.test.mjs`, `frontend/hooks/useAuth.js`, `frontend/next.config.js`, `frontend/lib/env.js`, `frontend/.env.example`
- Create: `frontend/lib/authMessages.js`, `frontend/lib/device.js`, `frontend/lib/__tests__/authMessages.test.mjs`, `frontend/lib/__tests__/device.test.mjs`

**Interfaces:**
- Produces:
  ```js
  // api.js: API_BASE_URL = '/api' (fixed); no localStorage, no Authorization header; isAuthenticated/isTokenExpired removed
  auth.register(email, password, displayName, remember = true)
  auth.login(email, password, remember = true)
  auth.logout(); auth.me(); auth.verifyEmail(token); auth.resendVerification()
  auth.forgotPassword(email); auth.resetPassword(token, newPassword)
  export const account = {
    changePassword(currentPassword, newPassword),       // PUT /account/password {current_password, new_password}
    requestEmailChange(password, newEmail),             // POST /account/email {password, new_email}
    confirmEmailChange(token),                          // POST /account/email/confirm {token}
    sessions(), revokeSession(id), revokeOtherSessions(),
    deleteAccount(password, confirmUsername),           // DELETE /account {password, confirm_username}
  }
  // authMessages.js
  export function translateAuthError(err) // → Indonesian string, keyed on err.status + err.message
  // device.js
  export function deviceLabel(userAgent)   // "Chrome di Windows", "Safari di iPhone", "Firefox di Linux", fallback "Perangkat tidak dikenal"
  // useAuth context adds: emailVerified (bool); login(email, password, remember)
  ```
  `next.config.js` rewrite destination: `${process.env.API_BASE_URL || 'http://localhost:8080'}/:path*`. Next's own `/api/featured`, `/api/tmdb`, `/api/tmdb-status` keep working because filesystem routes resolve before rewrites. Remove `NEXT_PUBLIC_API_URL` from `env.js` and `.env.example`.
- `translateAuthError` mapping (exact copy):
  - 401 on login → `Email atau password salah.`
  - 409 `email already registered` → `Email sudah terdaftar.`
  - 403 `current password is incorrect` → `Password saat ini salah.`
  - 400 `token invalid or expired` → `Link tidak valid atau sudah kedaluwarsa.`
  - 400 `new password must differ...` → `Password baru harus berbeda dari password lama.`
  - 400 `password must be at least 8 characters` → `Password minimal 8 karakter.`
  - 400 `confirmation username does not match` → `Username konfirmasi tidak cocok.`
  - 429 → `Tunggu sebentar sebelum mengirim ulang.`
  - status 0 → `Tidak dapat terhubung ke server.`
  - default → `Terjadi kesalahan. Coba lagi.`

- [ ] **Step 1: Write failing tests.**
  - In `api.test.mjs`, delete the JWT/localStorage cases. Add `fetchAPI uses /api base and never sends Authorization` (the mocked fetch receives URL `/api/auth/me` and no `Authorization` header). Add `401 on non-auth endpoint dispatches auth:unauthorized` (Review Focus 2). Add `auth.login sends remember flag` (body has `remember: false` when passed).
  - `authMessages.test.mjs`: one assertion per mapping row above.
  - `device.test.mjs`: Chrome/Windows UA → `Chrome di Windows`; iPhone Safari UA → `Safari di iPhone`; `''` → `Perangkat tidak dikenal`.

- [ ] **Step 2: Run them to verify they fail.** `cd frontend; npm test` → FAIL.

- [ ] **Step 3: Implement.** `useAuth.hydrate` always calls `auth.me()`. A 401 means anonymous; other errors leave the user null and log to the console. `login`/`register` call `refreshUser()` after success. `logout` awaits `auth.logout()` and then sets the user to null. On module load in the browser, `api.js` removes any leftover `localStorage` key `auth_token` once (migration cleanup).

- [ ] **Step 4: Run them to verify they pass.** `cd frontend; npm test` → PASS.

- [ ] **Step 5: Commit.** `git commit -m "feat(frontend): cookie-only auth client via /api proxy"`

---

### Task 11: Login & account-recovery pages

**Files:**
- Modify: `frontend/app/login/page.js`, `frontend/app/register/page.js` (use `translateAuthError`)
- Create: `frontend/app/lupa-password/page.js`, `frontend/app/reset-password/page.js`

**Interfaces:**
- Consumes: `auth.*`, `translateAuthError`, `useAuth().login(email, password, remember)`.

- [ ] **Step 1: Login.** Add a checkbox `Ingat saya` (checked by default) passed as `remember`, and a link `Lupa password?` → `/lupa-password` aligned right above the submit button. Errors go through `translateAuthError`.

- [ ] **Step 2: `/lupa-password`.** One email field and a button `Kirim link reset`. After submit, always show `Jika email terdaftar dan sudah diverifikasi, link reset sudah dikirim. Periksa inbox Anda.` with a link back to `/login`.

- [ ] **Step 3: `/reset-password?token=`** (inside `<Suspense>`). Fields: `Password baru` and `Ulangi password baru` (client-side match check with message `Password tidak sama.`). On success show `Password berhasil diubah. Silakan masuk kembali.` plus a button to `/login`. If there is no token, show `Link tidak valid atau sudah kedaluwarsa.` with a link to `/lupa-password`.

- [ ] **Step 4: Verify.** `cd frontend; npx next lint; npm run build`. Expected: no lint errors, and the build lists `/lupa-password` and `/reset-password`.

- [ ] **Step 5: Commit.** `git commit -m "feat(frontend): remember-me, forgot and reset password pages"`

---

### Task 12: Email-link pages + verification banner

**Files:**
- Create: `frontend/app/verifikasi-email/page.js`, `frontend/app/konfirmasi-email/page.js`, `frontend/components/EmailVerificationBanner.jsx`
- Modify: `frontend/components/Navbar.jsx` (render the banner under the bar; add a `Pengaturan` menu item with `GearSix` → `/pengaturan` in the desktop and mobile menus, between `Watchlist` and `Keluar`)

**Interfaces:**
- Consumes: `auth.verifyEmail`, `auth.resendVerification`, `account.confirmEmailChange`, `useAuth().emailVerified`, `useAuth().refreshUser`.

- [ ] **Step 1: `/verifikasi-email?token=`** (in `<Suspense>`). On mount it POSTs exactly once, guarded by `const sent = useRef(false)` (Review Focus 1). It has three states:
  - loading: `Memverifikasi email…`
  - success: `Email berhasil diverifikasi.`, then `refreshUser()` and a button `Ke Beranda`
  - error: `translateAuthError(err)`

- [ ] **Step 2: `/konfirmasi-email?token=`.** Same pattern. Success shows `Email baru berhasil dikonfirmasi.`

- [ ] **Step 3: Banner.** Rendered only when `isAuthenticated && !emailVerified`. A thin bar on panel `#14181c` with the text `Email Anda belum diverifikasi. Periksa inbox untuk link verifikasi.` and a button `Kirim ulang`. After a click the button is disabled with a 60-second countdown `Kirim ulang (59)`. Results: success `Email verifikasi terkirim.`; errors via `translateAuthError`.

- [ ] **Step 4: Verify.** `cd frontend; npx next lint; npm run build` → clean. Manually with `npm run dev` (StrictMode on): register, open the Mailpit link and confirm the page shows success, not the invalid-link error. (Review Focus 1)

- [ ] **Step 5: Commit.** `git commit -m "feat(frontend): email verification/confirmation pages and banner"`

---

### Task 13: `/pengaturan` page

**Files:**
- Create: `frontend/app/pengaturan/page.js`, `frontend/components/settings/ProfileSection.jsx`, `AccountSection.jsx`, `SessionsSection.jsx`, `DangerZoneSection.jsx`

**Interfaces:**
- Consumes: `useAuth()`, `profile.updateMe`, `account.*`, `deviceLabel`, `translateAuthError`.

- [ ] **Step 1: Page shell.** If `!loading && !isAuthenticated`, redirect to `/login?redirect=/pengaturan`. Layout uses the Navbar, a title `Pengaturan`, and four stacked panel sections with anchors `#profil #akun #perangkat #zona-bahaya` plus a left anchor list on `lg:` screens.

- [ ] **Step 2: ProfileSection.** Fields `Nama tampilan`, `Username`, `Bio` (300 characters, with a counter), button `Simpan profil` → `profile.updateMe`, then `refreshUser()`. On 409 show `Username sudah dipakai.`

- [ ] **Step 3: AccountSection.**
  - Email with a badge: `Terverifikasi` (`#00e054`) or `Belum diverifikasi` (`#f59e0b`) plus a `Kirim ulang` link.
  - Form `Ganti email` with fields `Email baru` and `Password`. On success: `Link konfirmasi dikirim ke email baru Anda.`
  - Form `Ganti password` with fields `Password saat ini`, `Password baru`, `Ulangi password baru`. On success: `Password berhasil diubah. Perangkat lain telah dikeluarkan.`

- [ ] **Step 4: SessionsSection.** Lists `account.sessions()`. Each row shows `deviceLabel(user_agent)`, IP, `Terakhir aktif` (relative time in Indonesian via `Intl.RelativeTimeFormat('id')`), and a badge `Perangkat ini` for `current`. Each non-current row has a button `Keluarkan`. A button `Keluar dari semua perangkat lain` is shown when there are 2 or more sessions. The list refreshes after each action.

- [ ] **Step 5: DangerZoneSection.** A red-bordered panel with the heading `Hapus akun` and the text `Semua review, list, dan riwayat Anda akan dihapus permanen. Tindakan ini tidak bisa dibatalkan.` Fields: `Password` and `Ketik username Anda (<username>) untuk konfirmasi`. The button `Hapus akun permanen` (crimson) stays disabled until both are filled. On success it calls `logout` state cleanup and `router.push('/')`.

- [ ] **Step 6: Verify.** `cd frontend; npx next lint; npm run build` → clean, and `/pengaturan` appears in the build output.

- [ ] **Step 7: Commit.** `git commit -m "feat(frontend): settings page (profile, account, devices, delete)"`

---

### Task 14: Docs + end-to-end manual verification

**Files:**
- Modify: `README.md` (Mailpit section), `AGENTS.md` (§2 config env list, §4 auth rules: `maru_session` cookie only, no Bearer; §6 add a gotcha: "browser calls Go only via the `/api` rewrite; never reintroduce `localStorage` tokens")

- [ ] **Step 1: Update the docs** as listed.

- [ ] **Step 2: Full automated check.** `go test -race -count=1 ./...; cd frontend; npm test; npx next lint; npm run build`. Expected: everything passes.

- [ ] **Step 3: Manual walkthrough** (Mailpit + `.\api.exe` + `npm run dev`, browser at **both** `http://localhost:3000` and `http://127.0.0.1:3000`). Check each item:
  1. Register → the banner appears → verify via the Mailpit link → the banner disappears.
  2. Logout → `/auth/me` returns 401 → the old cookie value replayed with curl (`-H "Cookie: maru_session=<old>"`) → 401.
  3. Login with `Ingat saya` unchecked → close and reopen the browser → logged out.
  4. Log in in two browsers → in `/pengaturan` click `Keluarkan` on the other one → its next navigation shows logged-out without a reload error. (Review Focus 2)
  5. Forgot password for an unverified account → same message, and no email in Mailpit.
  6. Reset password → all browsers logged out. Open the same reset link again → `Link tidak valid atau sudah kedaluwarsa.`
  7. Change email → the old address gets a notice and the new one a confirm link → after confirming, `/auth/me` shows the new email, `email_verified: true`.
  8. Delete account with `  ` + capitalised username → succeeds and redirects home. (Review Focus 5)
  9. DevTools → Application → Local Storage contains no `auth_token`.

- [ ] **Step 4: Commit.** `git commit -m "docs: session auth, Mailpit setup, AGENTS.md auth rules"`

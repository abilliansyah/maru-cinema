package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"sort"
	"sync"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
	"github.com/abilliansyah/film-api/internal/middleware"
	"github.com/abilliansyah/film-api/internal/service"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(t time.Time) *fakeClock {
	return &fakeClock{now: t}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

type fakePasswordHasher struct{}

func (fakePasswordHasher) Hash(plain string) (string, error) {
	return "hash:" + plain, nil
}

func (fakePasswordHasher) Verify(plain, hash string) bool {
	return hash == "hash:"+plain
}

type fakeUserAccountRepo struct {
	mu     sync.Mutex
	users  map[int64]domain.User
	nextID int64
}

func newFakeUserAccountRepo(seed ...domain.User) *fakeUserAccountRepo {
	r := &fakeUserAccountRepo{
		users:  make(map[int64]domain.User, len(seed)),
		nextID: 1,
	}
	for _, u := range seed {
		r.users[u.ID] = u
		if u.ID >= r.nextID {
			r.nextID = u.ID + 1
		}
	}
	return r
}

func (r *fakeUserAccountRepo) ByEmail(_ context.Context, email string) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if u.Email == email {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrUserNotFound
}

func (r *fakeUserAccountRepo) ByID(_ context.Context, id int64) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (r *fakeUserAccountRepo) Create(_ context.Context, u domain.User) (domain.User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return domain.User{}, domain.ErrEmailTaken
		}
		if existing.Username == u.Username {
			return domain.User{}, domain.ErrUsernameTaken
		}
	}
	u.ID = r.nextID
	r.nextID++
	r.users[u.ID] = u
	return u, nil
}

func (r *fakeUserAccountRepo) MarkEmailVerified(_ context.Context, userID int64, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	ts := at
	u.EmailVerifiedAt = &ts
	r.users[userID] = u
	return nil
}

func (r *fakeUserAccountRepo) UpdatePassword(_ context.Context, userID int64, hash string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	u, ok := r.users[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	ts := at
	u.PasswordHash = hash
	u.PasswordChangedAt = &ts
	r.users[userID] = u
	return nil
}

func (r *fakeUserAccountRepo) UpdateEmail(_ context.Context, userID int64, email string, verifiedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, u := range r.users {
		if id != userID && u.Email == email {
			return domain.ErrEmailTaken
		}
	}
	u, ok := r.users[userID]
	if !ok {
		return domain.ErrUserNotFound
	}
	ts := verifiedAt
	u.Email = email
	u.EmailVerifiedAt = &ts
	r.users[userID] = u
	return nil
}

func (r *fakeUserAccountRepo) Delete(_ context.Context, userID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[userID]; !ok {
		return domain.ErrUserNotFound
	}
	delete(r.users, userID)
	return nil
}

type fakeSessionRepo struct {
	mu       sync.Mutex
	sessions map[int64]domain.Session
	nextID   int64
}

func newFakeSessionRepo() *fakeSessionRepo {
	return &fakeSessionRepo{
		sessions: make(map[int64]domain.Session),
		nextID:   1,
	}
}

func (r *fakeSessionRepo) Create(_ context.Context, s domain.Session) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s.ID = r.nextID
	r.nextID++
	hashCopy := make([]byte, len(s.TokenHash))
	copy(hashCopy, s.TokenHash)
	s.TokenHash = hashCopy
	r.sessions[s.ID] = s
	return s, nil
}

func (r *fakeSessionRepo) ByTokenHash(_ context.Context, hash []byte) (domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.sessions {
		if bytes.Equal(s.TokenHash, hash) {
			return s, nil
		}
	}
	return domain.Session{}, domain.ErrSessionNotFound
}

func (r *fakeSessionRepo) Touch(_ context.Context, id int64, lastSeen, expires time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok {
		return domain.ErrSessionNotFound
	}
	s.LastSeenAt = lastSeen
	s.ExpiresAt = expires
	r.sessions[id] = s
	return nil
}

func (r *fakeSessionRepo) ListByUser(_ context.Context, userID int64, now time.Time) ([]domain.Session, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domain.Session
	for _, s := range r.sessions {
		if s.UserID == userID && s.ExpiresAt.After(now) {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].LastSeenAt.Equal(out[j].LastSeenAt) {
			return out[i].LastSeenAt.After(out[j].LastSeenAt)
		}
		return out[i].ID > out[j].ID
	})
	return out, nil
}

func (r *fakeSessionRepo) Delete(_ context.Context, userID, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok || s.UserID != userID {
		return domain.ErrSessionNotFound
	}
	delete(r.sessions, id)
	return nil
}

func (r *fakeSessionRepo) DeleteAllForUser(_ context.Context, userID, exceptID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, s := range r.sessions {
		if s.UserID == userID && (exceptID == 0 || id != exceptID) {
			delete(r.sessions, id)
		}
	}
	return nil
}

func (r *fakeSessionRepo) DeleteExpired(_ context.Context, now time.Time) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var removed int64
	for id, s := range r.sessions {
		if !s.ExpiresAt.After(now) {
			delete(r.sessions, id)
			removed++
		}
	}
	return removed, nil
}

type fakeEmailTokenRepo struct {
	mu     sync.Mutex
	tokens []domain.EmailToken
	nextID int64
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
	return removed, nil
}

type sentMail struct {
	Kind string
	To   string
	Link string
}

type fakeAccountMailer struct {
	mu   sync.Mutex
	sent []sentMail
}

func (m *fakeAccountMailer) SendVerifyEmail(_ context.Context, to, _, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentMail{Kind: "verify", To: to, Link: link})
	return nil
}

func (m *fakeAccountMailer) SendPasswordReset(_ context.Context, to, _, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentMail{Kind: "reset", To: to, Link: link})
	return nil
}

func (m *fakeAccountMailer) SendEmailChangeConfirm(_ context.Context, to, _, link string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentMail{Kind: "change_confirm", To: to, Link: link})
	return nil
}

func (m *fakeAccountMailer) SendEmailChangedNotice(_ context.Context, oldEmail, _, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentMail{Kind: "change_notice", To: oldEmail})
	return nil
}

func (m *fakeAccountMailer) SendPasswordChangedNotice(_ context.Context, to, _ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, sentMail{Kind: "password_changed", To: to})
	return nil
}

func (m *fakeAccountMailer) lastToken(kind string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.sent) - 1; i >= 0; i-- {
		if m.sent[i].Kind == kind {
			u, err := url.Parse(m.sent[i].Link)
			if err != nil {
				return ""
			}
			return u.Query().Get("token")
		}
	}
	return ""
}

type sessionServiceVerifier struct {
	svc *service.SessionService
}

func (v sessionServiceVerifier) VerifySession(ctx context.Context, raw string) (middleware.VerifiedSession, error) {
	sess, extended, err := v.svc.Verify(ctx, raw)
	if err != nil {
		return middleware.VerifiedSession{}, err
	}
	return middleware.VerifiedSession{
		UserID:     sess.UserID,
		SessionID:  sess.ID,
		ExpiresAt:  sess.ExpiresAt,
		Persistent: sess.Persistent,
		Extended:   extended,
	}, nil
}

func findCookie(cookies []*http.Cookie, name string) *http.Cookie {
	for _, c := range cookies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

package idlix

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/abilliansyah/film-api/internal/domain"
)

const (
	maxCacheEntries        = 1000
	idlixCookiesSettingKey = "idlix_cookies"
	cookieStoreTimeout     = 3 * time.Second
	maxErrorBodyReadBytes  = 512
	maxErrorSnippetChars   = 180
	maxStoredCookieErrLen  = 200

	CookieHealthUnconfigured = "unconfigured"
	CookieHealthUntested     = "untested"
	CookieHealthValid        = "valid"
	CookieHealthExpired      = "expired"
	CookieHealthError        = "error"
)

// CookieStatus describes the configuration and runtime health of IDLIX session cookies.
type CookieStatus struct {
	Configured    bool       `json:"configured"`
	Length        int        `json:"length"`
	HealthStatus  string     `json:"health_status"`
	LastCheckedAt *time.Time `json:"last_checked_at,omitempty"`
	LastError     string     `json:"last_error,omitempty"`
}

// CookieTestResult holds the outcome of a read-only cookie health probe against the active mirror.
type CookieTestResult struct {
	OK           bool      `json:"ok"`
	HealthStatus string    `json:"health_status"`
	HTTPStatus   int       `json:"http_status"`
	ActiveMirror string    `json:"active_mirror"`
	Message      string    `json:"message"`
	CheckedAt    time.Time `json:"checked_at"`
}

// CookiePersistence abstracts persistent key-value storage for IDLIX session cookies.
type CookiePersistence interface {
	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key, val string) error
	DeleteSetting(ctx context.Context, key string) error
}

// idlixStreamEntry stores active streaming URLs with expiration.
type idlixStreamEntry struct {
	url       string
	subtitles []domain.Subtitle
	expiresAt time.Time
}

// Resolver handles authentication, negotiation, and stream retrieval from IDLIX endpoints.
type Resolver struct {
	mu             sync.RWMutex
	cache          map[string]idlixStreamEntry
	inflight       map[string]chan struct{}
	premiumCookies string
	userAgent        string
	envUserAgent     string
	solverURL        string
	disableAutoSolve bool
	httpClient       *http.Client
	solveMu        sync.Mutex
	lastSolveAt    time.Time
	cookieGen      uint64
	cookieHealth   string
	lastCheckedAt  *time.Time
	lastCookieErr  string
	mirrors        *MirrorManager
	store          CookiePersistence
}

// NewResolver constructs a new IDLIX stream resolver without persistent cookie storage.
func NewResolver(mirrors *MirrorManager) *Resolver {
	return NewResolverWithStore(mirrors, nil)
}

// NewResolverWithStore constructs a new IDLIX stream resolver and loads persisted cookies if store is non-nil.
func NewResolverWithStore(mirrors *MirrorManager, store CookiePersistence) *Resolver {
	r := &Resolver{
		cache:        make(map[string]idlixStreamEntry),
		inflight:     make(map[string]chan struct{}),
		cookieHealth: CookieHealthUnconfigured,
		mirrors:      mirrors,
		store:        store,
	}

	if store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), cookieStoreTimeout)
		defer cancel()

		val, err := store.GetSetting(ctx, idlixCookiesSettingKey)
		if err != nil {
			log.Printf("[IDLIX] Warning: failed to load persisted cookies: %v", err)
		} else if trimmed := strings.TrimSpace(val); trimmed != "" {
			r.premiumCookies = trimmed
			r.cookieGen = 1
			r.cookieHealth = CookieHealthUntested
			names := extractCookieNames(trimmed)
			log.Printf("[IDLIX] LoadCookies: loaded %d cookies (keys=%v, length=%d chars)", len(names), names, len(trimmed))
		}
	}

	return r
}

func (r *Resolver) pruneExpiredCacheLocked(now time.Time) {
	for k, e := range r.cache {
		if now.After(e.expiresAt) {
			delete(r.cache, k)
		}
	}
}

func (r *Resolver) setCacheLocked(key string, entry idlixStreamEntry) {
	r.pruneExpiredCacheLocked(time.Now())

	if _, exists := r.cache[key]; !exists {
		for len(r.cache) >= maxCacheEntries {
			var oldestKey string
			var oldestExp time.Time
			first := true
			for k, e := range r.cache {
				if first || e.expiresAt.Before(oldestExp) {
					oldestKey = k
					oldestExp = e.expiresAt
					first = false
				}
			}
			delete(r.cache, oldestKey)
		}
	}

	r.cache[key] = entry
}

// SetPremiumCookies sets IDLIX Premium authentication cookies for 1080p streams.
// Cookie format: "cookie1=value1; cookie2=value2; cookie3=value3"
func (r *Resolver) SetPremiumCookies(cookieString string) {
	trimmed := strings.TrimSpace(cookieString)

	r.mu.Lock()
	r.premiumCookies = trimmed
	r.cookieGen++
	r.lastCheckedAt = nil
	r.lastCookieErr = ""
	if trimmed != "" {
		r.cookieHealth = CookieHealthUntested
	} else {
		r.cookieHealth = CookieHealthUnconfigured
	}
	r.mu.Unlock()

	names := extractCookieNames(trimmed)
	log.Printf("[IDLIX] SaveCookies: configured %d cookies (keys=%v, length=%d chars)", len(names), names, len(trimmed))

	if r.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), cookieStoreTimeout)
		defer cancel()
		if err := r.store.SetSetting(ctx, idlixCookiesSettingKey, trimmed); err != nil {
			log.Printf("[IDLIX] Warning: failed to persist cookies: %v", err)
		}
	}
}

func (r *Resolver) SetHTTPClient(client *http.Client) {
	if client == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.httpClient = client
}

// SetUserAgent overrides the User-Agent header used for upstream IDLIX requests.
func (r *Resolver) SetUserAgent(ua string) {
	trimmed := strings.TrimSpace(ua)
	if trimmed == "" {
		return
	}
	r.mu.Lock()
	r.envUserAgent = trimmed
	r.userAgent = trimmed
	r.mu.Unlock()
}

// SetDisableAutoSolver controls whether automatic background/stream session-solver refreshes are suppressed.
func (r *Resolver) SetDisableAutoSolver(disable bool) {
	r.mu.Lock()
	r.disableAutoSolve = disable
	r.mu.Unlock()
}

func (r *Resolver) autoSolverEnabled() bool {
	r.mu.RLock()
	enabled := r.solverURL != "" && !r.disableAutoSolve
	r.mu.RUnlock()
	return enabled
}

func (r *Resolver) newHTTPClient(timeout time.Duration, jar http.CookieJar) *http.Client {
	r.mu.RLock()
	custom := r.httpClient
	r.mu.RUnlock()

	var transport http.RoundTripper = newResolverTransport()
	if custom != nil && custom.Transport != nil {
		transport = custom.Transport
	}

	return &http.Client{
		Timeout:   timeout,
		Jar:       jar,
		Transport: transport,
	}
}

// GetCookiesStatus reports whether session/premium cookies are configured without exposing raw values.
func (r *Resolver) GetCookiesStatus() (bool, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.premiumCookies != "", len(r.premiumCookies)
}

// GetCookieDetails returns configuration and runtime health metadata for IDLIX cookies.
func (r *Resolver) GetCookieDetails() CookieStatus {
	r.mu.RLock()
	defer r.mu.RUnlock()

	configured := r.premiumCookies != ""
	health := r.cookieHealth
	if !configured {
		health = CookieHealthUnconfigured
	} else if health == "" || health == CookieHealthUnconfigured {
		health = CookieHealthUntested
	}

	var checkedCopy *time.Time
	if r.lastCheckedAt != nil {
		t := *r.lastCheckedAt
		checkedCopy = &t
	}

	return CookieStatus{
		Configured:    configured,
		Length:        len(r.premiumCookies),
		HealthStatus:  health,
		LastCheckedAt: checkedCopy,
		LastError:     r.lastCookieErr,
	}
}

// ClearPremiumCookies removes stored IDLIX session/premium cookies.
func (r *Resolver) ClearPremiumCookies() {
	r.mu.Lock()
	r.premiumCookies = ""
	r.userAgent = r.envUserAgent
	r.cookieGen++
	r.cookieHealth = CookieHealthUnconfigured
	r.lastCheckedAt = nil
	r.lastCookieErr = ""
	r.mu.Unlock()

	log.Printf("[IDLIX] Premium cookies cleared")

	if r.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), cookieStoreTimeout)
		defer cancel()
		if err := r.store.DeleteSetting(ctx, idlixCookiesSettingKey); err != nil {
			log.Printf("[IDLIX] Warning: failed to delete persisted cookies: %v", err)
		}
	}
}

func sanitizeSingleLine(s string, maxLen int) string {
	collapsed := strings.Join(strings.Fields(s), " ")
	if maxLen > 0 && len(collapsed) > maxLen {
		return collapsed[:maxLen]
	}
	return collapsed
}

func readErrorSnippet(body io.Reader) string {
	if body == nil {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(body, maxErrorBodyReadBytes))
	if err != nil || len(raw) == 0 {
		return ""
	}
	return sanitizeSingleLine(string(raw), maxErrorSnippetChars)
}

func classifyUpstreamError(stage string, statusCode int, body io.Reader) (err error, isAuthErr bool, summary string) {
	snippet := readErrorSnippet(body)
	if snippet != "" {
		summary = fmt.Sprintf("%s HTTP %d: %s", stage, statusCode, snippet)
	} else {
		summary = fmt.Sprintf("%s HTTP %d", stage, statusCode)
	}

	lowerSnippet := strings.ToLower(snippet)
	isAuthErr = statusCode == http.StatusUnauthorized ||
		statusCode == http.StatusForbidden ||
		strings.Contains(lowerSnippet, "verification_required")

	if isAuthErr {
		return fmt.Errorf("%w: %s", domain.ErrUpstreamSessionExpired, summary), true, summary
	}
	return errors.New(summary), false, summary
}

func (r *Resolver) recordCookieHealth(gen uint64, status, errMsg string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if gen != r.cookieGen {
		return
	}
	if r.premiumCookies == "" {
		r.cookieHealth = CookieHealthUnconfigured
		r.lastCookieErr = ""
		return
	}
	now := time.Now()
	r.lastCheckedAt = &now
	r.cookieHealth = status
	if status == CookieHealthValid {
		r.lastCookieErr = ""
	} else {
		r.lastCookieErr = sanitizeSingleLine(errMsg, maxStoredCookieErrLen)
	}
}

func extractSampleMovieID(raw []byte) string {
	var list []idlixMovieMeta
	if err := json.Unmarshal(raw, &list); err == nil {
		return pickMovieID(list)
	}
	var wrapped struct {
		Movies []idlixMovieMeta `json:"movies"`
		Data   []idlixMovieMeta `json:"data"`
		Items  []idlixMovieMeta `json:"items"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil {
		for _, candidate := range [][]idlixMovieMeta{wrapped.Movies, wrapped.Data, wrapped.Items} {
			if id := pickMovieID(candidate); id != "" {
				return id
			}
		}
	}
	return ""
}

func pickMovieID(items []idlixMovieMeta) string {
	var fallback string
	for _, m := range items {
		id := strings.TrimSpace(m.ID)
		if id == "" {
			continue
		}
		if m.HasVideo {
			return id
		}
		if fallback == "" {
			fallback = id
		}
	}
	return fallback
}

// TestCookies performs a fast, read-only check against the active IDLIX mirror's play-info
// endpoint using the currently configured cookies (never bypassing verification gates).
// TestCookies performs a fast, read-only check against the active IDLIX mirror's play-info
// endpoint using the currently configured cookies (never bypassing verification gates).
func (r *Resolver) TestCookies(ctx context.Context) CookieTestResult {
	checkedAt := time.Now()
	if r.mirrors == nil {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			Message:      "Mirror manager belum dikonfigurasi.",
			CheckedAt:    checkedAt,
		}
	}

	baseMirror := strings.TrimRight(strings.TrimSpace(r.mirrors.GetActiveMirror()), "/")
	if baseMirror == "" {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			Message:      "Tidak ada mirror IDLIX aktif yang tersedia.",
			CheckedAt:    checkedAt,
		}
	}

	r.mu.RLock()
	premCookies := r.premiumCookies
	gen := r.cookieGen
	proxyConfigured := r.httpClient != nil
	r.mu.RUnlock()
	ua := r.getUserAgent()

	jar, _ := cookiejar.New(nil)
	client := r.newHTTPClient(15*time.Second, jar)
	var cookieNames []string
	if premCookies != "" {
		if idlixURL, err := url.Parse(baseMirror); err == nil {
			parsedCookies := ParseCookieString(premCookies, idlixURL)
			jar.SetCookies(idlixURL, parsedCookies)
			cookieNames = make([]string, 0, len(parsedCookies))
			for _, c := range parsedCookies {
				cookieNames = append(cookieNames, c.Name)
			}
		}
	}

	moviesURL := fmt.Sprintf("%s/api/movies?page=1", baseMirror)
	moviesReq, err := http.NewRequestWithContext(ctx, http.MethodGet, moviesURL, nil)
	if err != nil {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			ActiveMirror: baseMirror,
			Message:      "Gagal menyiapkan permintaan uji katalog mirror.",
			CheckedAt:    checkedAt,
		}
	}
	moviesReq.Header.Set("User-Agent", ua)
	moviesReq.Header.Set("Referer", fmt.Sprintf("%s/", baseMirror))
	moviesReq.Header.Set("Origin", baseMirror)
	moviesReq.Header.Set("Accept", "application/json, text/plain, */*")
	moviesReq.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")

	moviesResp, err := client.Do(moviesReq)
	if err != nil {
		log.Printf("[IDLIX TestCookies] mirror=%s proxy=%v cookies=%d (%v) ua=%q error=%v",
			baseMirror, proxyConfigured, len(cookieNames), cookieNames, ua, err)
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			ActiveMirror: baseMirror,
			Message:      fmt.Sprintf("Gagal menghubungi mirror aktif (%s): %v", baseMirror, err),
			CheckedAt:    checkedAt,
		}
	}
	moviesBody, _ := io.ReadAll(io.LimitReader(moviesResp.Body, 256*1024))
	moviesResp.Body.Close()

	log.Printf("[IDLIX TestCookies] mirror=%s proxy=%v cookies=%d (%v) ua=%q status=%d cf_ray=%q cf_mitigated=%q server=%q content_type=%q",
		baseMirror, proxyConfigured, len(cookieNames), cookieNames, ua, moviesResp.StatusCode,
		moviesResp.Header.Get("CF-Ray"), moviesResp.Header.Get("Cf-Mitigated"),
		moviesResp.Header.Get("Server"), moviesResp.Header.Get("Content-Type"))

	if moviesResp.StatusCode != http.StatusOK {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			HTTPStatus:   moviesResp.StatusCode,
			ActiveMirror: baseMirror,
			Message:      fmt.Sprintf("Mirror aktif mengembalikan HTTP %d saat mengambil sampel film.", moviesResp.StatusCode),
			CheckedAt:    checkedAt,
		}
	}

	sampleID := extractSampleMovieID(moviesBody)
	if sampleID == "" {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			HTTPStatus:   moviesResp.StatusCode,
			ActiveMirror: baseMirror,
			Message:      "Tidak dapat menemukan sampel film pada mirror aktif untuk menguji sesi.",
			CheckedAt:    checkedAt,
		}
	}

	playInfoURL := fmt.Sprintf("%s/api/watch/play-info/movie/%s", baseMirror, sampleID)
	infoReq, err := http.NewRequestWithContext(ctx, http.MethodGet, playInfoURL, nil)
	if err != nil {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			ActiveMirror: baseMirror,
			Message:      "Gagal menyiapkan permintaan uji play-info.",
			CheckedAt:    checkedAt,
		}
	}
	infoReq.Header.Set("User-Agent", ua)
	infoReq.Header.Set("Referer", fmt.Sprintf("%s/", baseMirror))
	infoReq.Header.Set("Origin", baseMirror)
	infoReq.Header.Set("Accept", "application/json, text/plain, */*")
	infoReq.Header.Set("Accept-Language", "id-ID,id;q=0.9,en-US;q=0.8,en;q=0.7")

	infoResp, err := client.Do(infoReq)
	if err != nil {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			ActiveMirror: baseMirror,
			Message:      fmt.Sprintf("Gagal menguji endpoint play-info: %v", err),
			CheckedAt:    checkedAt,
		}
	}
	defer infoResp.Body.Close()

	if infoResp.StatusCode != http.StatusOK {
		_, isAuthErr, summary := classifyUpstreamError("play-info", infoResp.StatusCode, infoResp.Body)
		if isAuthErr {
			r.recordCookieHealth(gen, CookieHealthExpired, summary)
			msg := fmt.Sprintf("Cookie sesi ditolak oleh mirror %s (HTTP %d). Silakan ambil cookie baru dari browser.", baseMirror, infoResp.StatusCode)
			if premCookies == "" {
				msg = fmt.Sprintf("Sesi tanpa cookie ditolak oleh mirror %s (HTTP %d). Silakan masukkan cookie sesi dari browser.", baseMirror, infoResp.StatusCode)
			}
			return CookieTestResult{
				OK:           false,
				HealthStatus: CookieHealthExpired,
				HTTPStatus:   infoResp.StatusCode,
				ActiveMirror: baseMirror,
				Message:      msg,
				CheckedAt:    checkedAt,
			}
		}
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			HTTPStatus:   infoResp.StatusCode,
			ActiveMirror: baseMirror,
			Message:      fmt.Sprintf("Mirror %s mengembalikan gangguan sementara (%s).", baseMirror, summary),
			CheckedAt:    checkedAt,
		}
	}

	rawInfo, err := io.ReadAll(io.LimitReader(infoResp.Body, 32*1024))
	if err != nil {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			HTTPStatus:   infoResp.StatusCode,
			ActiveMirror: baseMirror,
			Message:      "Gagal membaca respons play-info dari mirror aktif.",
			CheckedAt:    checkedAt,
		}
	}
	if strings.Contains(strings.ToLower(string(rawInfo)), "verification_required") {
		summary := "play-info 200: VERIFICATION_REQUIRED"
		r.recordCookieHealth(gen, CookieHealthExpired, summary)
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthExpired,
			HTTPStatus:   infoResp.StatusCode,
			ActiveMirror: baseMirror,
			Message:      fmt.Sprintf("Mirror %s meminta verifikasi sesi (VERIFICATION_REQUIRED). Silakan perbarui cookie dari browser.", baseMirror),
			CheckedAt:    checkedAt,
		}
	}

	var info idlixPlayInfo
	if err := json.Unmarshal(rawInfo, &info); err != nil || strings.TrimSpace(info.GateToken) == "" {
		return CookieTestResult{
			OK:           false,
			HealthStatus: CookieHealthError,
			HTTPStatus:   infoResp.StatusCode,
			ActiveMirror: baseMirror,
			Message:      "Respons play-info tidak memuat token sesi yang valid.",
			CheckedAt:    checkedAt,
		}
	}

	r.recordCookieHealth(gen, CookieHealthValid, "")
	msg := fmt.Sprintf("Cookie sesi valid dan diterima oleh mirror %s.", baseMirror)
	if premCookies == "" {
		msg = fmt.Sprintf("Sesi tamu diterima oleh mirror %s tanpa cookie tambahan.", baseMirror)
	}
	return CookieTestResult{
		OK:           true,
		HealthStatus: CookieHealthValid,
		HTTPStatus:   infoResp.StatusCode,
		ActiveMirror: baseMirror,
		Message:      msg,
		CheckedAt:    checkedAt,
	}
}

type idlixMovieMeta struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Slug     string `json:"slug"`
	HasVideo bool   `json:"hasVideo"`
}

type idlixPlayInfo struct {
	Kind      string `json:"kind"`
	GateToken string `json:"gateToken"`
	ServerNow int64  `json:"serverNow"`
	UnlockAt  int64  `json:"unlockAt"`
}

type idlixClaimResponse struct {
	Kind      string `json:"kind"`
	Claim     string `json:"claim"`
	RedeemURL string `json:"redeemUrl"`
	VideoID   string `json:"videoId"`
	Title     string `json:"title"`
}

type idlixRawSubtitle struct {
	Label string `json:"label"`
	Lang  string `json:"lang"`
	Path  string `json:"path"`
}

type idlixRedeemResponse struct {
	Code      string             `json:"code"`
	URL       string             `json:"url"`
	Subtitles []idlixRawSubtitle `json:"subtitles"`
	ExpiresAt int64              `json:"expiresAt"`
}

func newResolverTransport() *http.Transport {
	return &http.Transport{
		MaxIdleConns:        10,
		IdleConnTimeout:     30 * time.Second,
		DisableCompression: false,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}
}

// PrewarmFilms starts background goroutines to resolve and cache streams for the provided slugs.
func (r *Resolver) PrewarmFilms(slugs []string) {
	go func() {
		log.Printf("[IDLIX Prewarm] Background pre-warming initiated for %d film(s)...", len(slugs))
		sem := make(chan struct{}, 3)

		for _, s := range slugs {
			r.mu.RLock()
			entry, found := r.cache[s]
			valid := found && time.Now().Before(entry.expiresAt.Add(-5*time.Minute))
			r.mu.RUnlock()
			if valid {
				continue
			}

			sem <- struct{}{}
			go func(slug string) {
				defer func() { <-sem }()
				pCtx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
				defer cancel()

				info, err := r.ResolveIDLIXStream(pCtx, slug)
				if err != nil {
					log.Printf("[IDLIX Prewarm] %s: %v", slug, err)
				} else {
					log.Printf("[IDLIX Prewarm] Ready: %s -> %s...", slug, info.URL[:min(45, len(info.URL))])
				}
			}(s)
		}
	}()
}

// ResolveIDLIXStream performs the complete Pentos stream negotiation to obtain the authentic HLS stream URL and subtitles.
// If the upstream session is rejected and a session-solver is configured, it automatically refreshes cookies once and retries.
func (r *Resolver) ResolveIDLIXStream(ctx context.Context, slug string) (domain.PlaybackInfo, error) {
	info, err := r.resolveIDLIXStreamOnce(ctx, slug)
	if err != nil && errors.Is(err, domain.ErrUpstreamSessionExpired) && r.autoSolverEnabled() {
		log.Printf("[IDLIX] Session expired for %s, refreshing via session-solver...", slug)
		if _, rErr := r.RefreshCookiesFromSolver(ctx); rErr == nil {
			return r.resolveIDLIXStreamOnce(ctx, slug)
		} else {
			log.Printf("[IDLIX] Session-solver refresh failed for %s: %v", slug, rErr)
		}
	}
	return info, err
}

func (r *Resolver) resolveIDLIXStreamOnce(ctx context.Context, slug string) (domain.PlaybackInfo, error) {
	// 1. Check existing valid cache
	r.mu.RLock()
	if entry, found := r.cache[slug]; found {
		if time.Now().Before(entry.expiresAt.Add(-5 * time.Minute)) {
			r.mu.RUnlock()
			log.Printf("[IDLIX] Cache hit for slug %s", slug)
			return domain.PlaybackInfo{URL: entry.url, Subtitles: entry.subtitles}, nil
		}
	}
	r.mu.RUnlock()

	// 2. In-flight request deduplication
	r.mu.Lock()
	if ch, active := r.inflight[slug]; active {
		r.mu.Unlock()
		log.Printf("[IDLIX] Waiting for in-flight resolution of %s...", slug)
		select {
		case <-ch:
			r.mu.RLock()
			entry := r.cache[slug]
			r.mu.RUnlock()
			if entry.url != "" {
				return domain.PlaybackInfo{URL: entry.url, Subtitles: entry.subtitles}, nil
			}
			return domain.PlaybackInfo{}, errors.New("in-flight stream resolution failed")
		case <-ctx.Done():
			return domain.PlaybackInfo{}, ctx.Err()
		}
	}

	doneChan := make(chan struct{})
	r.inflight[slug] = doneChan
	r.mu.Unlock()

	defer func() {
		r.mu.Lock()
		delete(r.inflight, slug)
		close(doneChan)
		r.mu.Unlock()
	}()

	log.Printf("[IDLIX] Resolving genuine movie stream for slug: %s", slug)

	jar, _ := cookiejar.New(nil)
	client := r.newHTTPClient(45*time.Second, jar)

	baseMirror := r.mirrors.GetActiveMirror()

	r.mu.RLock()
	premCookies := r.premiumCookies
	cookieGen := r.cookieGen
	r.mu.RUnlock()
	ua := r.getUserAgent()

	if premCookies != "" {
		idlixURL, _ := url.Parse(baseMirror)
		cookies := ParseCookieString(premCookies, idlixURL)
		jar.SetCookies(idlixURL, cookies)
		log.Printf("[IDLIX] Using Premium authentication for %s (%d cookies)", slug, len(cookies))
	}

	candidateSlugs := buildCandidateSlugs(slug)

	var meta idlixMovieMeta
	var pageURL string
	var metaResolved bool

	for _, trySlug := range candidateSlugs {
		pageURL = fmt.Sprintf("%s/movie/%s?play=1", baseMirror, trySlug)

		// Step 0: Warm session cookie
		pageReq, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
		if err != nil {
			continue
		}
		pageReq.Header.Set("User-Agent", ua)
		pageReq.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		if resp, err := client.Do(pageReq); err == nil {
			resp.Body.Close()
		}

		// Step 1: Try JSON metadata API
		metaURL := fmt.Sprintf("%s/api/movies/%s", baseMirror, trySlug)
		metaReq, err := http.NewRequestWithContext(ctx, http.MethodGet, metaURL, nil)
		if err != nil {
			continue
		}
		metaReq.Header.Set("User-Agent", ua)
		metaReq.Header.Set("Referer", pageURL)
		metaReq.Header.Set("Accept", "application/json, text/plain, */*")

		metaResp, err := client.Do(metaReq)
		if err != nil {
			r.mirrors.ReportFailure(baseMirror)
			continue
		}

		if metaResp.StatusCode == http.StatusOK {
			if err := json.NewDecoder(metaResp.Body).Decode(&meta); err == nil && meta.ID != "" {
				metaResp.Body.Close()
				if trySlug != slug {
					log.Printf("[IDLIX] Slug '%s' not found, resolved via alternative '%s'", slug, trySlug)
				}
				metaResolved = true
				break
			}
		}
		metaResp.Body.Close()
	}

	if !metaResolved {
		for _, trySlug := range candidateSlugs {
			htmlURL := fmt.Sprintf("%s/movie/%s", baseMirror, trySlug)
			htmlMeta, err := extractMetaFromHTML(ctx, client, htmlURL, ua)
			if err == nil && htmlMeta.ID != "" {
				meta = htmlMeta
				pageURL = htmlURL + "?play=1"
				metaResolved = true
				log.Printf("[IDLIX] Resolved via HTML scraping for slug '%s' -> ID=%s", trySlug, meta.ID)
				break
			}
		}
	}

	if !metaResolved || meta.ID == "" {
		return domain.PlaybackInfo{}, fmt.Errorf("film '%s' not found on IDLIX (metadata 404)", slug)
	}
	if !meta.HasVideo {
		return domain.PlaybackInfo{}, errors.New("this film does not have an available video stream on IDLIX")
	}

	// Step 2: Get play-info session
	playInfoURL := fmt.Sprintf("%s/api/watch/play-info/movie/%s", baseMirror, meta.ID)
	infoReq, err := http.NewRequestWithContext(ctx, http.MethodGet, playInfoURL, nil)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("creating play-info request: %w", err)
	}
	infoReq.Header.Set("User-Agent", ua)
	infoReq.Header.Set("Referer", pageURL)
	infoReq.Header.Set("Accept", "application/json, text/plain, */*")

	infoResp, err := client.Do(infoReq)
	if err != nil {
		r.mirrors.ReportFailure(baseMirror)
		return domain.PlaybackInfo{}, fmt.Errorf("fetching play-info: %w", err)
	}
	defer infoResp.Body.Close()

	if infoResp.StatusCode != http.StatusOK {
		if infoResp.StatusCode >= 500 {
			r.mirrors.ReportFailure(baseMirror)
		}
		classifiedErr, isAuthErr, summary := classifyUpstreamError("play-info", infoResp.StatusCode, infoResp.Body)
		if isAuthErr {
			r.recordCookieHealth(cookieGen, CookieHealthExpired, summary)
		}
		return domain.PlaybackInfo{}, classifiedErr
	}

	var info idlixPlayInfo
	if err := json.NewDecoder(infoResp.Body).Decode(&info); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding play-info: %w", err)
	}
	if strings.TrimSpace(info.GateToken) != "" {
		r.recordCookieHealth(cookieGen, CookieHealthValid, "")
	}

	// Step 3: Wait for unlock countdown if needed
	diffMs := info.UnlockAt - info.ServerNow
	if diffMs > 0 {
		waitDuration := time.Duration(diffMs+500) * time.Millisecond
		if waitDuration > 16*time.Second {
			waitDuration = 16 * time.Second
		}
		log.Printf("[IDLIX] Waiting %v for stream gate unlock (%s)...", waitDuration, slug)
		select {
		case <-ctx.Done():
			return domain.PlaybackInfo{}, ctx.Err()
		case <-time.After(waitDuration):
		}
	}

	// Step 4: Claim session
	claimURL := fmt.Sprintf("%s/api/watch/session/claim", baseMirror)
	claimPayload, _ := json.Marshal(map[string]interface{}{
		"gateToken": info.GateToken,
	})

	claimReq, err := http.NewRequestWithContext(ctx, http.MethodPost, claimURL, bytes.NewBuffer(claimPayload))
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("creating claim request: %w", err)
	}
	claimReq.Header.Set("User-Agent", ua)
	claimReq.Header.Set("Referer", pageURL)
	claimReq.Header.Set("Content-Type", "application/json")
	claimReq.Header.Set("Origin", baseMirror)

	claimResp, err := client.Do(claimReq)
	if err != nil {
		r.mirrors.ReportFailure(baseMirror)
		return domain.PlaybackInfo{}, fmt.Errorf("claiming session: %w", err)
	}
	defer claimResp.Body.Close()

	if claimResp.StatusCode != http.StatusOK {
		classifiedErr, isAuthErr, summary := classifyUpstreamError("claim session", claimResp.StatusCode, claimResp.Body)
		if isAuthErr {
			r.recordCookieHealth(cookieGen, CookieHealthExpired, summary)
		}
		return domain.PlaybackInfo{}, classifiedErr
	}

	var claim idlixClaimResponse
	if err := json.NewDecoder(claimResp.Body).Decode(&claim); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding claim response: %w", err)
	}

	// Step 5: Redeem session to acquire actual stream HLS playlist
	redeemURL := fmt.Sprintf("%s/api%s", baseMirror, claim.RedeemURL)
	redeemPayload, _ := json.Marshal(map[string]interface{}{
		"claim": claim.Claim,
		"mode":  "browser",
	})

	redeemReq, err := http.NewRequestWithContext(ctx, http.MethodPost, redeemURL, bytes.NewBuffer(redeemPayload))
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("creating redeem request: %w", err)
	}
	redeemReq.Header.Set("User-Agent", ua)
	redeemReq.Header.Set("Referer", pageURL)
	redeemReq.Header.Set("Content-Type", "application/json")
	redeemReq.Header.Set("Origin", baseMirror)

	redeemResp, err := client.Do(redeemReq)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("redeeming session: %w", err)
	}
	defer redeemResp.Body.Close()

	if redeemResp.StatusCode != http.StatusOK {
		classifiedErr, isAuthErr, summary := classifyUpstreamError("redeem session", redeemResp.StatusCode, redeemResp.Body)
		if isAuthErr {
			r.recordCookieHealth(cookieGen, CookieHealthExpired, summary)
		}
		return domain.PlaybackInfo{}, classifiedErr
	}

	var redeem idlixRedeemResponse
	if err := json.NewDecoder(redeemResp.Body).Decode(&redeem); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding redeem response: %w", err)
	}

	if redeem.URL == "" {
		return domain.PlaybackInfo{}, errors.New("empty stream URL returned from redeem")
	}

	exp := time.Now().Add(1 * time.Hour)
	if redeem.ExpiresAt > 0 {
		exp = time.Unix(redeem.ExpiresAt, 0)
	}

	var subs []domain.Subtitle
	for _, rawSub := range redeem.Subtitles {
		if rawSub.Path != "" {
			isDefault := strings.ToLower(rawSub.Lang) == "id" || strings.Contains(strings.ToLower(rawSub.Label), "indo")
			subs = append(subs, domain.Subtitle{
				Label:   rawSub.Label,
				Lang:    rawSub.Lang,
				Src:     rawSub.Path,
				Default: isDefault,
			})
		}
	}

	r.mu.Lock()
	r.setCacheLocked(slug, idlixStreamEntry{
		url:       redeem.URL,
		subtitles: subs,
		expiresAt: exp,
	})
	r.mu.Unlock()

	log.Printf("[IDLIX] Successfully resolved stream for %s: %s (expires: %v, %d subtitles)", slug, redeem.URL, exp, len(subs))
	return domain.PlaybackInfo{URL: redeem.URL, Subtitles: subs}, nil
}

func buildCandidateSlugs(slug string) []string {
	candidates := []string{slug}
	re := regexp.MustCompile(`^(.+)-(\d{4})$`)
	if m := re.FindStringSubmatch(slug); len(m) == 3 {
		candidates = append(candidates, m[1])
	}
	return candidates
}

func extractMetaFromHTML(ctx context.Context, client *http.Client, pageURL, userAgent string) (idlixMovieMeta, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return idlixMovieMeta{}, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return idlixMovieMeta{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return idlixMovieMeta{}, fmt.Errorf("HTML page HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return idlixMovieMeta{}, err
	}

	html := string(body)

	nextDataRe := regexp.MustCompile(`<script\s+id="__NEXT_DATA__"[^>]*>(.*?)</script>`)
	if m := nextDataRe.FindStringSubmatch(html); len(m) > 1 {
		var nextData struct {
			Props struct {
				PageProps struct {
					Movie idlixMovieMeta `json:"movie"`
				} `json:"pageProps"`
			} `json:"props"`
		}
		if err := json.Unmarshal([]byte(m[1]), &nextData); err == nil && nextData.Props.PageProps.Movie.ID != "" {
			return nextData.Props.PageProps.Movie, nil
		}
	}

	idRe := regexp.MustCompile(`"id"\s*:\s*"([0-9a-f-]{36})"`)
	titleRe := regexp.MustCompile(`"title"\s*:\s*"([^"]+)"`)
	if idMatch := idRe.FindStringSubmatch(html); len(idMatch) > 1 {
		meta := idlixMovieMeta{
			ID:       idMatch[1],
			HasVideo: true,
		}
		if tMatch := titleRe.FindStringSubmatch(html); len(tMatch) > 1 {
			meta.Title = tMatch[1]
		}
		return meta, nil
	}

	return idlixMovieMeta{}, errors.New("no movie ID found in HTML")
}

// ResolveIDLIXEpisodeStream resolves authentic HLS stream and subtitles for a specific series episode.
// If the upstream session is rejected and a session-solver is configured, it automatically refreshes cookies once and retries.
func (r *Resolver) ResolveIDLIXEpisodeStream(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error) {
	info, err := r.resolveIDLIXEpisodeStreamOnce(ctx, seriesSlug, seasonNum, episodeNum, episodeID)
	if err != nil && errors.Is(err, domain.ErrUpstreamSessionExpired) && r.autoSolverEnabled() {
		log.Printf("[IDLIX] Session expired for %s S%dE%d, refreshing via session-solver...", seriesSlug, seasonNum, episodeNum)
		if _, rErr := r.RefreshCookiesFromSolver(ctx); rErr == nil {
			return r.resolveIDLIXEpisodeStreamOnce(ctx, seriesSlug, seasonNum, episodeNum, episodeID)
		} else {
			log.Printf("[IDLIX] Session-solver refresh failed for %s S%dE%d: %v", seriesSlug, seasonNum, episodeNum, rErr)
		}
	}
	return info, err
}

func (r *Resolver) resolveIDLIXEpisodeStreamOnce(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error) {
	cacheKey := fmt.Sprintf("%s_s%d_e%d", seriesSlug, seasonNum, episodeNum)

	r.mu.RLock()
	if entry, found := r.cache[cacheKey]; found {
		if time.Now().Before(entry.expiresAt.Add(-5 * time.Minute)) {
			r.mu.RUnlock()
			log.Printf("[IDLIX] Cache hit for episode %s", cacheKey)
			return domain.PlaybackInfo{URL: entry.url, Subtitles: entry.subtitles}, nil
		}
	}
	r.mu.RUnlock()

	jar, _ := cookiejar.New(nil)
	client := r.newHTTPClient(45*time.Second, jar)

	baseMirror := r.mirrors.GetActiveMirror()

	r.mu.RLock()
	premCookies := r.premiumCookies
	cookieGen := r.cookieGen
	r.mu.RUnlock()
	ua := r.getUserAgent()

	if premCookies != "" {
		idlixURL, _ := url.Parse(baseMirror)
		cookies := ParseCookieString(premCookies, idlixURL)
		jar.SetCookies(idlixURL, cookies)
		log.Printf("[IDLIX] Using Premium authentication for episode S%dE%d (%d cookies)", seasonNum, episodeNum, len(cookies))
	}

	pageURL := fmt.Sprintf("%s/series/%s?play=1", baseMirror, seriesSlug)
	pageReq, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err == nil {
		pageReq.Header.Set("User-Agent", ua)
		pageReq.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
		if resp, err := client.Do(pageReq); err == nil {
			resp.Body.Close()
		}
	}

	if episodeID == "" {
		slugCandidates := buildCandidateSlugs(seriesSlug)
		for _, trySlug := range slugCandidates {
			seasonURL := fmt.Sprintf("%s/api/series/%s/season/%d", baseMirror, trySlug, seasonNum)
			sReq, err := http.NewRequestWithContext(ctx, http.MethodGet, seasonURL, nil)
			if err != nil {
				continue
			}
			sReq.Header.Set("User-Agent", ua)
			sReq.Header.Set("Referer", fmt.Sprintf("%s/series/%s?play=1", baseMirror, trySlug))
			sReq.Header.Set("Accept", "application/json, text/plain, */*")
			sResp, err := client.Do(sReq)
			if err != nil || sResp.StatusCode != http.StatusOK {
				if sResp != nil {
					sResp.Body.Close()
				}
				log.Printf("[IDLIX] Season API %d returned HTTP %v for slug '%s', trying next...", seasonNum, sResp, trySlug)
				continue
			}
			var sData struct {
				Season struct {
					Episodes []struct {
						ID            string `json:"id"`
						EpisodeNumber int    `json:"episodeNumber"`
					} `json:"episodes"`
				} `json:"season"`
			}
			json.NewDecoder(sResp.Body).Decode(&sData)
			sResp.Body.Close()
			for _, ep := range sData.Season.Episodes {
				if ep.EpisodeNumber == episodeNum {
					episodeID = ep.ID
					log.Printf("[IDLIX] Found episode ID %s for %s S%dE%d via slug '%s'", ep.ID, seriesSlug, seasonNum, episodeNum, trySlug)
					pageURL = fmt.Sprintf("%s/series/%s?play=1", baseMirror, trySlug)
					break
				}
			}
			if episodeID != "" {
				break
			}
		}
	}

	if episodeID == "" {
		return domain.PlaybackInfo{}, fmt.Errorf("episode ID not found for %s S%dE%d", seriesSlug, seasonNum, episodeNum)
	}

	// Step 2: Get play-info for episode
	playInfoURL := fmt.Sprintf("%s/api/watch/play-info/episode/%s", baseMirror, episodeID)
	infoReq, err := http.NewRequestWithContext(ctx, http.MethodGet, playInfoURL, nil)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("creating play-info request: %w", err)
	}
	infoReq.Header.Set("User-Agent", ua)
	infoReq.Header.Set("Referer", pageURL)
	infoReq.Header.Set("Accept", "application/json, text/plain, */*")

	infoResp, err := client.Do(infoReq)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("fetching episode play-info: %w", err)
	}
	defer infoResp.Body.Close()

	if infoResp.StatusCode != http.StatusOK {
		if infoResp.StatusCode >= 500 {
			r.mirrors.ReportFailure(baseMirror)
		}
		classifiedErr, isAuthErr, summary := classifyUpstreamError("episode play-info", infoResp.StatusCode, infoResp.Body)
		if isAuthErr {
			r.recordCookieHealth(cookieGen, CookieHealthExpired, summary)
		}
		return domain.PlaybackInfo{}, classifiedErr
	}

	var info idlixPlayInfo
	if err := json.NewDecoder(infoResp.Body).Decode(&info); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding episode play-info: %w", err)
	}
	if strings.TrimSpace(info.GateToken) != "" {
		r.recordCookieHealth(cookieGen, CookieHealthValid, "")
	}

	// Step 3: Wait for unlock countdown
	diffMs := info.UnlockAt - info.ServerNow
	if diffMs > 0 {
		waitDuration := time.Duration(diffMs+500) * time.Millisecond
		if waitDuration > 16*time.Second {
			waitDuration = 16 * time.Second
		}
		log.Printf("[IDLIX] Waiting %v for episode gate unlock (%s)...", waitDuration, cacheKey)
		select {
		case <-ctx.Done():
			return domain.PlaybackInfo{}, ctx.Err()
		case <-time.After(waitDuration):
		}
	}

	// Step 4: Claim session
	claimURL := fmt.Sprintf("%s/api/watch/session/claim", baseMirror)
	claimPayload, _ := json.Marshal(map[string]interface{}{
		"gateToken": info.GateToken,
	})

	claimReq, err := http.NewRequestWithContext(ctx, http.MethodPost, claimURL, bytes.NewBuffer(claimPayload))
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("creating claim request: %w", err)
	}
	claimReq.Header.Set("User-Agent", ua)
	claimReq.Header.Set("Referer", pageURL)
	claimReq.Header.Set("Content-Type", "application/json")
	claimReq.Header.Set("Origin", baseMirror)

	claimResp, err := client.Do(claimReq)
	if err != nil {
		r.mirrors.ReportFailure(baseMirror)
		return domain.PlaybackInfo{}, fmt.Errorf("claiming session: %w", err)
	}
	defer claimResp.Body.Close()

	if claimResp.StatusCode != http.StatusOK {
		classifiedErr, isAuthErr, summary := classifyUpstreamError("claim session", claimResp.StatusCode, claimResp.Body)
		if isAuthErr {
			r.recordCookieHealth(cookieGen, CookieHealthExpired, summary)
		}
		return domain.PlaybackInfo{}, classifiedErr
	}

	var claim idlixClaimResponse
	if err := json.NewDecoder(claimResp.Body).Decode(&claim); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding claim response: %w", err)
	}

	// Step 5: Redeem session
	redeemURL := fmt.Sprintf("%s/api%s", baseMirror, claim.RedeemURL)
	redeemPayload, _ := json.Marshal(map[string]interface{}{
		"claim": claim.Claim,
		"mode":  "browser",
	})

	redeemReq, err := http.NewRequestWithContext(ctx, http.MethodPost, redeemURL, bytes.NewBuffer(redeemPayload))
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("creating redeem request: %w", err)
	}
	redeemReq.Header.Set("User-Agent", ua)
	redeemReq.Header.Set("Referer", pageURL)
	redeemReq.Header.Set("Content-Type", "application/json")
	redeemReq.Header.Set("Origin", baseMirror)

	redeemResp, err := client.Do(redeemReq)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("redeeming session: %w", err)
	}
	defer redeemResp.Body.Close()

	if redeemResp.StatusCode != http.StatusOK {
		classifiedErr, isAuthErr, summary := classifyUpstreamError("redeem session", redeemResp.StatusCode, redeemResp.Body)
		if isAuthErr {
			r.recordCookieHealth(cookieGen, CookieHealthExpired, summary)
		}
		return domain.PlaybackInfo{}, classifiedErr
	}

	var redeem idlixRedeemResponse
	if err := json.NewDecoder(redeemResp.Body).Decode(&redeem); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding redeem response: %w", err)
	}

	if redeem.URL == "" {
		return domain.PlaybackInfo{}, errors.New("empty stream URL returned from redeem")
	}

	exp := time.Now().Add(1 * time.Hour)
	if redeem.ExpiresAt > 0 {
		exp = time.Unix(redeem.ExpiresAt, 0)
	}

	var subs []domain.Subtitle
	for _, rawSub := range redeem.Subtitles {
		if rawSub.Path != "" {
			isDefault := strings.ToLower(rawSub.Lang) == "id" || strings.Contains(strings.ToLower(rawSub.Label), "indo")
			subs = append(subs, domain.Subtitle{
				Label:   rawSub.Label,
				Lang:    rawSub.Lang,
				Src:     rawSub.Path,
				Default: isDefault,
			})
		}
	}

	r.mu.Lock()
	r.setCacheLocked(cacheKey, idlixStreamEntry{
		url:       redeem.URL,
		subtitles: subs,
		expiresAt: exp,
	})
	r.mu.Unlock()

	log.Printf("[IDLIX] Successfully resolved episode stream for %s: %s (expires: %v, %d subtitles)", cacheKey, redeem.URL, exp, len(subs))
	return domain.PlaybackInfo{URL: redeem.URL, Subtitles: subs}, nil
}
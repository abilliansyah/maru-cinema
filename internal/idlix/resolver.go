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
)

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
		cache:    make(map[string]idlixStreamEntry),
		inflight: make(map[string]chan struct{}),
		mirrors:  mirrors,
		store:    store,
	}

	if store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), cookieStoreTimeout)
		defer cancel()

		val, err := store.GetSetting(ctx, idlixCookiesSettingKey)
		if err != nil {
			log.Printf("[IDLIX] Warning: failed to load persisted cookies: %v", err)
		} else if trimmed := strings.TrimSpace(val); trimmed != "" {
			r.premiumCookies = trimmed
			log.Printf("[IDLIX] Loaded persisted cookies (length: %d chars)", len(trimmed))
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
	r.mu.Unlock()

	log.Printf("[IDLIX] Premium cookies configured (length: %d chars)", len(trimmed))

	if r.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), cookieStoreTimeout)
		defer cancel()
		if err := r.store.SetSetting(ctx, idlixCookiesSettingKey, trimmed); err != nil {
			log.Printf("[IDLIX] Warning: failed to persist cookies: %v", err)
		}
	}
}

// GetCookiesStatus reports whether session/premium cookies are configured without exposing raw values.
func (r *Resolver) GetCookiesStatus() (bool, int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.premiumCookies != "", len(r.premiumCookies)
}

// ClearPremiumCookies removes stored IDLIX session/premium cookies.
func (r *Resolver) ClearPremiumCookies() {
	r.mu.Lock()
	r.premiumCookies = ""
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
func (r *Resolver) ResolveIDLIXStream(ctx context.Context, slug string) (domain.PlaybackInfo, error) {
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
	client := &http.Client{
		Timeout:   45 * time.Second,
		Jar:       jar,
		Transport: newResolverTransport(),
	}

	baseMirror := r.mirrors.GetActiveMirror()

	r.mu.RLock()
	premCookies := r.premiumCookies
	r.mu.RUnlock()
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
		pageReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
		metaReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
			htmlMeta, err := extractMetaFromHTML(ctx, client, htmlURL)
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
	infoReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
		return domain.PlaybackInfo{}, fmt.Errorf("play-info HTTP %d", infoResp.StatusCode)
	}

	var info idlixPlayInfo
	if err := json.NewDecoder(infoResp.Body).Decode(&info); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding play-info: %w", err)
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
	claimReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
		claimErrBody, _ := io.ReadAll(claimResp.Body)
		return domain.PlaybackInfo{}, fmt.Errorf("claim session HTTP %d: %s", claimResp.StatusCode, string(claimErrBody))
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
	redeemReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	redeemReq.Header.Set("Referer", pageURL)
	redeemReq.Header.Set("Content-Type", "application/json")
	redeemReq.Header.Set("Origin", baseMirror)

	redeemResp, err := client.Do(redeemReq)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("redeeming session: %w", err)
	}
	defer redeemResp.Body.Close()

	if redeemResp.StatusCode != http.StatusOK {
		redeemErrBody, _ := io.ReadAll(redeemResp.Body)
		return domain.PlaybackInfo{}, fmt.Errorf("redeem session HTTP %d: %s", redeemResp.StatusCode, string(redeemErrBody))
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

func extractMetaFromHTML(ctx context.Context, client *http.Client, pageURL string) (idlixMovieMeta, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return idlixMovieMeta{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
func (r *Resolver) ResolveIDLIXEpisodeStream(ctx context.Context, seriesSlug string, seasonNum, episodeNum int, episodeID string) (domain.PlaybackInfo, error) {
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
	client := &http.Client{
		Timeout:   45 * time.Second,
		Jar:       jar,
		Transport: newResolverTransport(),
	}

	baseMirror := r.mirrors.GetActiveMirror()

	r.mu.RLock()
	premCookies := r.premiumCookies
	r.mu.RUnlock()
	if premCookies != "" {
		idlixURL, _ := url.Parse(baseMirror)
		cookies := ParseCookieString(premCookies, idlixURL)
		jar.SetCookies(idlixURL, cookies)
		log.Printf("[IDLIX] Using Premium authentication for episode S%dE%d (%d cookies)", seasonNum, episodeNum, len(cookies))
	}

	pageURL := fmt.Sprintf("%s/series/%s?play=1", baseMirror, seriesSlug)
	pageReq, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err == nil {
		pageReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
			sReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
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
	infoReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	infoReq.Header.Set("Referer", pageURL)
	infoReq.Header.Set("Accept", "application/json, text/plain, */*")

	infoResp, err := client.Do(infoReq)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("fetching episode play-info: %w", err)
	}
	defer infoResp.Body.Close()

	if infoResp.StatusCode != http.StatusOK {
		return domain.PlaybackInfo{}, fmt.Errorf("episode play-info HTTP %d", infoResp.StatusCode)
	}

	var info idlixPlayInfo
	if err := json.NewDecoder(infoResp.Body).Decode(&info); err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("decoding episode play-info: %w", err)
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
	claimReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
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
		b, _ := io.ReadAll(claimResp.Body)
		return domain.PlaybackInfo{}, fmt.Errorf("claim session HTTP %d: %s", claimResp.StatusCode, string(b))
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
	redeemReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	redeemReq.Header.Set("Referer", pageURL)
	redeemReq.Header.Set("Content-Type", "application/json")
	redeemReq.Header.Set("Origin", baseMirror)

	redeemResp, err := client.Do(redeemReq)
	if err != nil {
		return domain.PlaybackInfo{}, fmt.Errorf("redeeming session: %w", err)
	}
	defer redeemResp.Body.Close()

	if redeemResp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(redeemResp.Body)
		return domain.PlaybackInfo{}, fmt.Errorf("redeem session HTTP %d: %s", redeemResp.StatusCode, string(b))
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

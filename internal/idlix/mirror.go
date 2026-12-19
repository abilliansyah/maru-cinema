package idlix

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var defaultIDLIXMirrors = []string{
	"https://z4.idlixku.com",
	"https://z3.idlixku.com",
	"https://z2.idlixku.com",
	"https://tv2.idlixku.com",
	"https://idlixofficial.com",
	"https://tv3.idlixku.com",
	"https://idlixku.com",
}

// MirrorHealth stores connectivity health for a mirror.
type MirrorHealth struct {
	URL         string    `json:"url"`
	Status      string    `json:"status"` // "online", "degraded", "offline"
	StatusCode  int       `json:"status_code"`
	LatencyMs   int64     `json:"latency_ms"`
	LastCheck   time.Time `json:"last_check"`
	LastError   string    `json:"last_error,omitempty"`
	RedirectURL string    `json:"redirect_url,omitempty"`
}

// MirrorPersistence defines storage operations for persisting mirror health and active selection.
type MirrorPersistence interface {
	ListMirrors(ctx context.Context) ([]MirrorHealth, string, error)
	SaveMirror(ctx context.Context, h MirrorHealth, isActive bool) error
	SetActiveMirrorDB(ctx context.Context, url string) error
	DeleteMirrorDB(ctx context.Context, url string) error
}

// MirrorManager handles automatic discovery, failover, and health-checking of IDLIX mirrors.
type MirrorManager struct {
	mu           sync.RWMutex
	mirrors      []string
	activeMirror string
	health       map[string]MirrorHealth
	client       *http.Client
	store        MirrorPersistence
	probeFn      func([]string) []string
	stopChan     chan struct{}
}

// NewMirrorManager constructs a MirrorManager with candidate mirrors.
func NewMirrorManager(initialMirrors []string) *MirrorManager {
	return NewMirrorManagerWithStore(initialMirrors, nil)
}

// NewMirrorManagerWithStore constructs a MirrorManager backed by an optional MirrorPersistence store.
func NewMirrorManagerWithStore(initialMirrors []string, store MirrorPersistence) *MirrorManager {
	return newMirrorManagerWithOptions(initialMirrors, store, true)
}

func newMirrorManagerWithOptions(initialMirrors []string, store MirrorPersistence, startBackground bool) *MirrorManager {
	list := resolveInitialMirrors(initialMirrors)

	m := &MirrorManager{
		mirrors:      list,
		activeMirror: list[0],
		health:       make(map[string]MirrorHealth),
		store:        store,
		probeFn:      generateProbeCandidates,
		stopChan:     make(chan struct{}),
		client: &http.Client{
			Timeout: 4 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        10,
				IdleConnTimeout:     30 * time.Second,
				DisableCompression: false,
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: true,
				},
			},
		},
	}

	if store != nil {
		m.initFromStore(list)
	}

	if startBackground {
		// Initial async discovery
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			m.DiscoverActiveMirror(ctx)
		}()

		// Periodic healthcheck every 10 minutes
		go m.startPeriodicHealthCheck(10 * time.Minute)
	}

	return m
}

func resolveInitialMirrors(initialMirrors []string) []string {
	var list []string
	seen := make(map[string]bool)
	appendUnique := func(raw string) {
		u := normalizeMirrorURL(raw)
		if u != "" && !seen[u] {
			seen[u] = true
			list = append(list, u)
		}
	}

	for _, p := range initialMirrors {
		appendUnique(p)
	}
	if len(list) == 0 {
		if envMirrors := os.Getenv("IDLIX_MIRRORS"); envMirrors != "" {
			for _, p := range strings.Split(envMirrors, ",") {
				appendUnique(p)
			}
		}
	}
	if len(list) == 0 {
		for _, p := range defaultIDLIXMirrors {
			appendUnique(p)
		}
	}
	return list
}

func normalizeMirrorURL(raw string) string {
	return strings.TrimRight(strings.TrimSpace(raw), "/")
}

func (m *MirrorManager) initFromStore(fallbackList []string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	persisted, active, err := m.store.ListMirrors(ctx)
	if err != nil {
		log.Printf("[MirrorManager] Failed to load mirrors from store, falling back to initial list: %v", err)
		return
	}

	if len(persisted) > 0 {
		loaded := make([]string, 0, len(persisted))
		seen := make(map[string]bool, len(persisted))
		for _, h := range persisted {
			u := normalizeMirrorURL(h.URL)
			if u == "" || seen[u] {
				continue
			}
			seen[u] = true
			h.URL = u
			loaded = append(loaded, u)
			m.health[u] = h
		}
		if len(loaded) > 0 {
			m.mirrors = loaded
			activeNorm := normalizeMirrorURL(active)
			if activeNorm != "" && seen[activeNorm] {
				m.activeMirror = activeNorm
			} else {
				m.activeMirror = loaded[0]
			}
		}
		return
	}

	// Store is empty: seed with fallbackList
	for i, u := range fallbackList {
		h := MirrorHealth{
			URL:    u,
			Status: "untested",
		}
		if err := m.store.SaveMirror(ctx, h, i == 0); err != nil {
			log.Printf("[MirrorManager] Failed to seed mirror %s to store: %v", u, err)
		}
	}
}

func (m *MirrorManager) setProbeFn(fn func([]string) []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.probeFn = fn
}

// Close gracefully stops the healthcheck ticker.
func (m *MirrorManager) Close() {
	select {
	case <-m.stopChan:
	default:
		close(m.stopChan)
	}
}

// GetActiveMirror returns the currently selected healthy mirror URL.
func (m *MirrorManager) GetActiveMirror() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.activeMirror
}

// SetActiveMirror manually sets the active mirror.
func (m *MirrorManager) SetActiveMirror(mirror string) {
	normalized := normalizeMirrorURL(mirror)
	m.mu.Lock()
	m.activeMirror = normalized
	store := m.store
	m.mu.Unlock()

	if store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := store.SetActiveMirrorDB(ctx, normalized); err != nil {
			log.Printf("[MirrorManager] Failed to persist active mirror %s: %v", normalized, err)
		}
	}
	log.Printf("[MirrorManager] Active IDLIX mirror manually set to: %s", normalized)
}

// CheckMirror tests a single mirror endpoint for response code, redirect, and latency.
func (m *MirrorManager) CheckMirror(ctx context.Context, mirror string) MirrorHealth {
	mirror = normalizeMirrorURL(mirror)
	start := time.Now()
	testURL := fmt.Sprintf("%s/api/movies/inception-2010", mirror)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, testURL, nil)
	if err != nil {
		return MirrorHealth{
			URL:       mirror,
			Status:    "offline",
			LastCheck: time.Now(),
			LastError: err.Error(),
		}
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Referer", mirror+"/movie/inception-2010?play=1")
	req.Header.Set("Accept", "application/json, text/plain, */*")

	origParsed, _ := url.Parse(mirror)
	var redirectURL string

	client := *m.client
	client.CheckRedirect = func(r *http.Request, via []*http.Request) error {
		if len(via) >= 3 {
			return errors.New("stopped after 3 redirects")
		}
		if origParsed != nil && r.URL.Host != "" {
			if r.URL.Host != origParsed.Host {
				redirectURL = r.URL.Scheme + "://" + r.URL.Host
			} else {
				redirectURL = ""
			}
		}
		return nil
	}

	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		return MirrorHealth{
			URL:         mirror,
			Status:      "offline",
			LatencyMs:   latency,
			LastCheck:   time.Now(),
			LastError:   err.Error(),
			RedirectURL: redirectURL,
		}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	bodyStr := string(bodyBytes)

	status := "offline"
	if strings.Contains(bodyStr, "Situs Diblokir") || strings.Contains(bodyStr, "Internet Positif") {
		status = "offline"
	} else if resp.StatusCode == http.StatusOK && strings.Contains(bodyStr, "\"id\"") {
		status = "online"
	} else if resp.StatusCode == http.StatusForbidden {
		status = "degraded"
	}

	return MirrorHealth{
		URL:         mirror,
		Status:      status,
		StatusCode:  resp.StatusCode,
		LatencyMs:   latency,
		LastCheck:   time.Now(),
		RedirectURL: redirectURL,
	}
}

type mirrorCheckResult struct {
	mirror string
	health MirrorHealth
}

func (m *MirrorManager) checkMirrorsConcurrently(ctx context.Context, targets []string) []mirrorCheckResult {
	resChan := make(chan mirrorCheckResult, len(targets))
	var wg sync.WaitGroup

	for _, mir := range targets {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			cCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
			defer cancel()
			h := m.CheckMirror(cCtx, target)
			resChan <- mirrorCheckResult{mirror: target, health: h}
		}(mir)
	}

	wg.Wait()
	close(resChan)

	results := make([]mirrorCheckResult, 0, len(targets))
	for res := range resChan {
		results = append(results, res)
	}
	return results
}

func (m *MirrorManager) appendMirrorLocked(mirror string) {
	for _, existing := range m.mirrors {
		if existing == mirror {
			return
		}
	}
	m.mirrors = append(m.mirrors, mirror)
}

// DiscoverActiveMirror tests all candidate mirrors and switches to the best responsive one.
func (m *MirrorManager) DiscoverActiveMirror(ctx context.Context) string {
	log.Println("[MirrorManager] Running Auto-Discovery on IDLIX mirrors...")

	m.mu.RLock()
	targets := make([]string, len(m.mirrors))
	copy(targets, m.mirrors)
	probeFn := m.probeFn
	m.mu.RUnlock()

	results := m.checkMirrorsConcurrently(ctx, targets)

	m.mu.Lock()
	var bestMirror string
	var lowestLatency int64 = 999999
	updated := make([]MirrorHealth, 0, len(results))

	for _, res := range results {
		m.health[res.mirror] = res.health
		updated = append(updated, res.health)

		if res.health.Status == "online" {
			candidate := res.mirror
			if res.health.RedirectURL != "" {
				redir := normalizeMirrorURL(res.health.RedirectURL)
				if redir != "" {
					m.appendMirrorLocked(redir)
					redirHealth := res.health
					redirHealth.URL = redir
					redirHealth.RedirectURL = ""
					m.health[redir] = redirHealth
					updated = append(updated, redirHealth)
					candidate = redir
				}
			}
			if bestMirror == "" || res.health.LatencyMs < lowestLatency {
				bestMirror = candidate
				lowestLatency = res.health.LatencyMs
			}
		}
	}

	if bestMirror == "" {
		for _, mir := range m.mirrors {
			if h, ok := m.health[mir]; ok && h.Status == "degraded" {
				bestMirror = h.URL
				break
			}
		}
	}
	m.mu.Unlock()

	// All known mirrors are offline -> run pattern probing
	if bestMirror == "" && probeFn != nil {
		candidates := probeFn(targets)
		if len(candidates) > 0 {
			log.Printf("[MirrorManager] All known mirrors offline; probing %d pattern candidates...", len(candidates))
			probeResults := m.checkMirrorsConcurrently(ctx, candidates)

			m.mu.Lock()
			for _, res := range probeResults {
				if res.health.Status == "online" {
					m.appendMirrorLocked(res.mirror)
					m.health[res.mirror] = res.health
					updated = append(updated, res.health)
					if bestMirror == "" || res.health.LatencyMs < lowestLatency {
						bestMirror = res.mirror
						lowestLatency = res.health.LatencyMs
					}
				}
			}
			m.mu.Unlock()
		}
	}

	m.mu.Lock()
	if bestMirror != "" && bestMirror != m.activeMirror {
		log.Printf("[MirrorManager] Auto-Discovery switched active mirror: %s -> %s (latency: %dms)",
			m.activeMirror, bestMirror, lowestLatency)
		m.activeMirror = bestMirror
	} else if bestMirror != "" {
		log.Printf("[MirrorManager] Active mirror confirmed healthy: %s (%dms)", m.activeMirror, lowestLatency)
	} else {
		log.Printf("[MirrorManager] All mirrors unreachable. Keeping existing: %s", m.activeMirror)
	}
	active := m.activeMirror
	store := m.store
	m.mu.Unlock()

	if store != nil {
		for _, h := range updated {
			if err := store.SaveMirror(ctx, h, h.URL == active); err != nil {
				log.Printf("[MirrorManager] Failed to persist mirror %s: %v", h.URL, err)
			}
		}
		if active != "" {
			if err := store.SetActiveMirrorDB(ctx, active); err != nil {
				log.Printf("[MirrorManager] Failed to persist active mirror %s: %v", active, err)
			}
		}
	}

	return active
}

// AddMirror validates, normalizes, health-checks, and registers a new mirror URL.
func (m *MirrorManager) AddMirror(ctx context.Context, rawURL string, activate bool) (MirrorHealth, error) {
	normalized := normalizeMirrorURL(rawURL)
	parsed, err := url.ParseRequestURI(normalized)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.Hostname() == "" {
		return MirrorHealth{}, fmt.Errorf("invalid mirror URL: %q", rawURL)
	}

	h := m.CheckMirror(ctx, normalized)

	m.mu.Lock()
	m.appendMirrorLocked(normalized)
	m.health[normalized] = h
	if activate {
		m.activeMirror = normalized
	}
	isActive := m.activeMirror == normalized
	store := m.store
	m.mu.Unlock()

	if store != nil {
		if err := store.SaveMirror(ctx, h, isActive); err != nil {
			log.Printf("[MirrorManager] Failed to save added mirror %s: %v", normalized, err)
		}
		if activate {
			if err := store.SetActiveMirrorDB(ctx, normalized); err != nil {
				log.Printf("[MirrorManager] Failed to set active mirror %s: %v", normalized, err)
			}
		}
	}

	return h, nil
}

// RemoveMirror removes a non-active mirror from the manager and persistence store.
func (m *MirrorManager) RemoveMirror(ctx context.Context, rawURL string) error {
	normalized := normalizeMirrorURL(rawURL)
	if normalized == "" {
		return errors.New("mirror URL cannot be empty")
	}

	m.mu.Lock()
	if normalized == m.activeMirror {
		m.mu.Unlock()
		return errors.New("cannot remove active mirror")
	}
	idx := -1
	for i, mir := range m.mirrors {
		if mir == normalized {
			idx = i
			break
		}
	}
	if idx == -1 {
		m.mu.Unlock()
		return fmt.Errorf("mirror not found: %s", normalized)
	}
	if len(m.mirrors) <= 1 {
		m.mu.Unlock()
		return errors.New("cannot remove the last remaining mirror")
	}

	m.mirrors = append(m.mirrors[:idx], m.mirrors[idx+1:]...)
	delete(m.health, normalized)
	store := m.store
	m.mu.Unlock()

	if store != nil {
		if err := store.DeleteMirrorDB(ctx, normalized); err != nil {
			log.Printf("[MirrorManager] Failed to delete mirror %s from store: %v", normalized, err)
		}
	}

	return nil
}

func generateProbeCandidates(existing []string) []string {
	excluded := make(map[string]bool, len(existing))
	for _, u := range existing {
		excluded[normalizeMirrorURL(u)] = true
	}

	var candidates []string
	add := func(u string) {
		if !excluded[u] {
			excluded[u] = true
			candidates = append(candidates, u)
		}
	}

	for i := 3; i <= 10; i++ {
		add(fmt.Sprintf("https://z%d.idlixku.com", i))
	}
	for i := 2; i <= 10; i++ {
		add(fmt.Sprintf("https://tv%d.idlixku.com", i))
	}
	for i := 1; i <= 5; i++ {
		add(fmt.Sprintf("https://z%d.idlix.icu", i))
	}

	return candidates
}

// ReportFailure marks current mirror as degraded/offline and triggers immediate failover.
func (m *MirrorManager) ReportFailure(failedMirror string) string {
	m.mu.Lock()
	if h, ok := m.health[failedMirror]; ok {
		h.Status = "offline"
		h.LastError = "Resolver request failed"
		m.health[failedMirror] = h
	}
	m.mu.Unlock()

	log.Printf("[MirrorManager] Mirror failure reported on %s. Triggering failover...", failedMirror)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return m.DiscoverActiveMirror(ctx)
}

// GetAllHealthStatus returns health info of all candidate mirrors.
func (m *MirrorManager) GetAllHealthStatus() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	healthList := make([]MirrorHealth, 0, len(m.mirrors))
	for _, mir := range m.mirrors {
		if h, ok := m.health[mir]; ok {
			healthList = append(healthList, h)
		} else {
			healthList = append(healthList, MirrorHealth{
				URL:       mir,
				Status:    "untested",
				LastCheck: time.Time{},
			})
		}
	}

	return map[string]interface{}{
		"active_mirror": m.activeMirror,
		"total_mirrors": len(m.mirrors),
		"mirrors":       healthList,
	}
}

func (m *MirrorManager) startPeriodicHealthCheck(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			m.DiscoverActiveMirror(ctx)
			cancel()
		case <-m.stopChan:
			return
		}
	}
}

package idlix

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

var defaultIDLIXMirrors = []string{
	"https://z3.idlixku.com",
	"https://z2.idlixku.com",
	"https://tv2.idlixku.com",
	"https://idlixofficial.com",
	"https://tv3.idlixku.com",
	"https://idlixku.com",
}

// MirrorHealth stores connectivity health for a mirror.
type MirrorHealth struct {
	URL        string    `json:"url"`
	Status     string    `json:"status"` // "online", "degraded", "offline"
	StatusCode int       `json:"status_code"`
	LatencyMs  int64     `json:"latency_ms"`
	LastCheck  time.Time `json:"last_check"`
	LastError  string    `json:"last_error,omitempty"`
}

// MirrorManager handles automatic discovery, failover, and health-checking of IDLIX mirrors.
type MirrorManager struct {
	mu           sync.RWMutex
	mirrors      []string
	activeMirror string
	health       map[string]MirrorHealth
	client       *http.Client
	stopChan     chan struct{}
}

// NewMirrorManager constructs a MirrorManager with candidate mirrors.
func NewMirrorManager(initialMirrors []string) *MirrorManager {
	list := initialMirrors
	if len(list) == 0 {
		if envMirrors := os.Getenv("IDLIX_MIRRORS"); envMirrors != "" {
			parts := strings.Split(envMirrors, ",")
			var cleaned []string
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					cleaned = append(cleaned, strings.TrimRight(p, "/"))
				}
			}
			if len(cleaned) > 0 {
				list = cleaned
			}
		}
	}
	if len(list) == 0 {
		list = defaultIDLIXMirrors
	}

	m := &MirrorManager{
		mirrors:      list,
		activeMirror: list[0],
		health:       make(map[string]MirrorHealth),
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

	// Initial async discovery
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		m.DiscoverActiveMirror(ctx)
	}()

	// Periodic healthcheck every 10 minutes
	go m.startPeriodicHealthCheck(10 * time.Minute)

	return m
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
	m.mu.Lock()
	defer m.mu.Unlock()
	m.activeMirror = strings.TrimRight(mirror, "/")
	log.Printf("[MirrorManager] Active IDLIX mirror manually set to: %s", m.activeMirror)
}

// CheckMirror tests a single mirror endpoint for response code and latency.
func (m *MirrorManager) CheckMirror(ctx context.Context, mirror string) MirrorHealth {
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

	resp, err := m.client.Do(req)
	latency := time.Since(start).Milliseconds()

	if err != nil {
		return MirrorHealth{
			URL:       mirror,
			Status:    "offline",
			LatencyMs: latency,
			LastCheck: time.Now(),
			LastError: err.Error(),
		}
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	bodyStr := string(bodyBytes)

	status := "offline"
	if strings.Contains(bodyStr, "Situs Diblokir") || strings.Contains(bodyStr, "Internet Positif") {
		status = "offline"
	} else if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
		status = "online"
	} else if resp.StatusCode == http.StatusForbidden {
		status = "degraded"
	}

	return MirrorHealth{
		URL:        mirror,
		Status:     status,
		StatusCode: resp.StatusCode,
		LatencyMs:  latency,
		LastCheck:  time.Now(),
	}
}

// DiscoverActiveMirror tests all candidate mirrors and switches to the best responsive one.
func (m *MirrorManager) DiscoverActiveMirror(ctx context.Context) string {
	log.Println("[MirrorManager] Running Auto-Discovery on IDLIX mirrors...")

	type checkResult struct {
		mirror string
		health MirrorHealth
	}

	resChan := make(chan checkResult, len(m.mirrors))
	var wg sync.WaitGroup

	for _, mir := range m.mirrors {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			cCtx, cancel := context.WithTimeout(ctx, 4*time.Second)
			defer cancel()
			h := m.CheckMirror(cCtx, target)
			resChan <- checkResult{mirror: target, health: h}
		}(mir)
	}

	wg.Wait()
	close(resChan)

	m.mu.Lock()
	defer m.mu.Unlock()

	var bestMirror string
	var lowestLatency int64 = 999999

	for res := range resChan {
		m.health[res.mirror] = res.health
		if res.health.Status == "online" && (bestMirror == "" || res.health.LatencyMs < lowestLatency) {
			bestMirror = res.mirror
			lowestLatency = res.health.LatencyMs
		}
	}

	if bestMirror == "" {
		for _, h := range m.health {
			if h.Status == "degraded" {
				bestMirror = h.URL
				break
			}
		}
	}

	if bestMirror != "" && bestMirror != m.activeMirror {
		log.Printf("[MirrorManager] Auto-Discovery switched active mirror: %s -> %s (latency: %dms)",
			m.activeMirror, bestMirror, lowestLatency)
		m.activeMirror = bestMirror
	} else if bestMirror != "" {
		log.Printf("[MirrorManager] Active mirror confirmed healthy: %s (%dms)", m.activeMirror, lowestLatency)
	} else {
		log.Printf("[MirrorManager] All mirrors unreachable. Keeping existing: %s", m.activeMirror)
	}

	return m.activeMirror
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

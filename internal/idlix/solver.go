package idlix

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	idlixUserAgentSettingKey = "idlix_user_agent"
	defaultBrowserUserAgent  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	solverCooldown           = 30 * time.Second
)

type solverResponse struct {
	OK          bool   `json:"ok"`
	URL         string `json:"url"`
	Status      int    `json:"status"`
	UserAgent   string `json:"userAgent"`
	Cookie      string `json:"cookie"`
	CookieCount int    `json:"cookieCount"`
	Error       string `json:"error"`
}

// SetSolverURL configures the internal session-solver endpoint (e.g. http://session-solver.railway.internal:3000/session).
func (r *Resolver) SetSolverURL(rawURL string) {
	r.mu.Lock()
	r.solverURL = strings.TrimSpace(rawURL)
	r.mu.Unlock()
}

func (r *Resolver) hasSolver() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.solverURL != ""
}

func (r *Resolver) getUserAgent() string {
	r.mu.RLock()
	ua := strings.TrimSpace(r.userAgent)
	r.mu.RUnlock()
	if ua == "" {
		return defaultBrowserUserAgent
	}
	return ua
}

func (r *Resolver) getSessionCredentials() (cookie string, userAgent string) {
	r.mu.RLock()
	cookie = r.premiumCookies
	ua := strings.TrimSpace(r.userAgent)
	r.mu.RUnlock()
	if ua == "" {
		ua = defaultBrowserUserAgent
	}
	return cookie, ua
}

// SetSessionCredentials stores both cookie header and matching User-Agent in memory and app_settings.
func (r *Resolver) SetSessionCredentials(cookieString, userAgent string) {
	trimmedCookie := strings.TrimSpace(cookieString)
	trimmedUA := strings.TrimSpace(userAgent)

	r.mu.Lock()
	r.premiumCookies = trimmedCookie
	if trimmedUA != "" {
		r.userAgent = trimmedUA
	}
	r.cookieGen++
	r.lastCheckedAt = nil
	r.lastCookieErr = ""
	if trimmedCookie != "" {
		r.cookieHealth = CookieHealthUntested
	} else {
		r.cookieHealth = CookieHealthUnconfigured
	}
	r.mu.Unlock()

	log.Printf("[IDLIX] Session credentials updated (cookie=%d chars, custom_ua=%v)", len(trimmedCookie), trimmedUA != "")

	if r.store != nil {
		ctx, cancel := context.WithTimeout(context.Background(), cookieStoreTimeout)
		defer cancel()
		if err := r.store.SetSetting(ctx, idlixCookiesSettingKey, trimmedCookie); err != nil {
			log.Printf("[IDLIX] Warning: failed to persist cookies: %v", err)
		}
		if trimmedUA != "" {
			if err := r.store.SetSetting(ctx, idlixUserAgentSettingKey, trimmedUA); err != nil {
				log.Printf("[IDLIX] Warning: failed to persist user-agent: %v", err)
			}
		}
	}
}

// RefreshCookiesFromSolver requests a fresh cookie + User-Agent pair from session-solver
// for the active IDLIX mirror and persists it to app_settings.
func (r *Resolver) RefreshCookiesFromSolver(ctx context.Context) (CookieStatus, error) {
	r.mu.RLock()
	solverURL := r.solverURL
	r.mu.RUnlock()

	if solverURL == "" {
		return r.GetCookieDetails(), errors.New("SOLVER_URL belum dikonfigurasi")
	}
	if r.mirrors == nil {
		return r.GetCookieDetails(), errors.New("mirror manager belum dikonfigurasi")
	}

	baseMirror := strings.TrimRight(strings.TrimSpace(r.mirrors.GetActiveMirror()), "/")
	if baseMirror == "" {
		return r.GetCookieDetails(), errors.New("tidak ada mirror IDLIX aktif")
	}

	// Lock agar request bersamaan tidak memicu banyak Chromium sekaligus
	r.solveMu.Lock()
	defer r.solveMu.Unlock()

	// Jika baru saja di-refresh dalam 30 detik terakhir, langsung pakai hasil yang baru
	if time.Since(r.lastSolveAt) < solverCooldown {
		details := r.GetCookieDetails()
		if details.Configured {
			return details, nil
		}
	}

	endpoint, err := url.Parse(solverURL)
	if err != nil {
		return r.GetCookieDetails(), fmt.Errorf("SOLVER_URL tidak valid: %w", err)
	}
	q := endpoint.Query()
	q.Set("url", baseMirror)
	endpoint.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return r.GetCookieDetails(), fmt.Errorf("gagal membuat request solver: %w", err)
	}

	client := &http.Client{Timeout: 55 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return r.GetCookieDetails(), fmt.Errorf("gagal menghubungi session-solver: %w", err)
	}
	defer resp.Body.Close()

	var sr solverResponse
	if err := json.NewDecoder(resp.Body).Decode(&sr); err != nil {
		return r.GetCookieDetails(), fmt.Errorf("gagal decode respons session-solver (HTTP %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK || !sr.OK {
		msg := sr.Error
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return r.GetCookieDetails(), fmt.Errorf("session-solver gagal: %s", msg)
	}
	if strings.TrimSpace(sr.Cookie) == "" {
		return r.GetCookieDetails(), errors.New("session-solver mengembalikan cookie kosong")
	}

	r.SetSessionCredentials(sr.Cookie, sr.UserAgent)
	r.lastSolveAt = time.Now()
	log.Printf("[IDLIX] Refreshed session from solver for %s (%d cookies)", baseMirror, sr.CookieCount)

	return r.GetCookieDetails(), nil
}



package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ipBucket struct {
	tokens     float64
	lastRefill time.Time
}

// RateLimiter manages in-memory token bucket rate limits per client IP.
type RateLimiter struct {
	mu         sync.Mutex
	buckets    map[string]*ipBucket
	rate       float64       // tokens per second
	capacity   float64       // max burst tokens
	window     time.Duration // bucket expiration TTL
	lastPruned time.Time
}

// NewRateLimiter creates a RateLimiter that allows maxRequests within the given window.
func NewRateLimiter(maxRequests int, window time.Duration) *RateLimiter {
	rate := float64(maxRequests) / window.Seconds()
	return &RateLimiter{
		buckets:    make(map[string]*ipBucket),
		rate:       rate,
		capacity:   float64(maxRequests),
		window:     window,
		lastPruned: time.Now(),
	}
}

// Allow reports whether a request from ip is permitted.
func (rl *RateLimiter) Allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	// Periodic cleanup of stale buckets every 2 * window
	if now.Sub(rl.lastPruned) > 2*rl.window {
		for k, b := range rl.buckets {
			if now.Sub(b.lastRefill) > rl.window {
				delete(rl.buckets, k)
			}
		}
		rl.lastPruned = now
	}

	b, exists := rl.buckets[ip]
	if !exists {
		rl.buckets[ip] = &ipBucket{
			tokens:     rl.capacity - 1,
			lastRefill: now,
		}
		return true
	}

	// Refill tokens based on elapsed time
	elapsed := now.Sub(b.lastRefill).Seconds()
	b.tokens += elapsed * rl.rate
	if b.tokens > rl.capacity {
		b.tokens = rl.capacity
	}
	b.lastRefill = now

	if b.tokens >= 1.0 {
		b.tokens -= 1.0
		return true
	}

	return false
}

// RateLimit returns HTTP middleware that limits incoming requests per IP.
func RateLimit(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	limiter := NewRateLimiter(maxRequests, window)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := clientIP(r)
			if !limiter.Allow(ip) {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Retry-After", "30")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"rate limit exceeded, please try again later"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	// Respect X-Forwarded-For if set
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}

	// Respect X-Real-IP
	if xrip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xrip != "" {
		return xrip
	}

	// Fallback to RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

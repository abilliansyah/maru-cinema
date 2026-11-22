package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/abilliansyah/film-api/internal/middleware"
)

func TestRateLimit_BlocksExcessiveRequests(t *testing.T) {
	// Allow 2 requests per 500ms
	handler := middleware.RateLimit(2, 500*time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Request 1: OK
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "192.168.1.1:1234"
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Errorf("req 1: expected HTTP 200, got %d", rec1.Code)
	}

	// Request 2: OK
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "192.168.1.1:1234"
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Errorf("req 2: expected HTTP 200, got %d", rec2.Code)
	}

	// Request 3: 429 Too Many Requests
	req3 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req3.RemoteAddr = "192.168.1.1:1234"
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Errorf("req 3: expected HTTP 429, got %d", rec3.Code)
	}

	// Different IP: Still OK
	reqDiffIP := httptest.NewRequest(http.MethodGet, "/test", nil)
	reqDiffIP.RemoteAddr = "192.168.1.2:1234"
	recDiffIP := httptest.NewRecorder()
	handler.ServeHTTP(recDiffIP, reqDiffIP)
	if recDiffIP.Code != http.StatusOK {
		t.Errorf("different IP: expected HTTP 200, got %d", recDiffIP.Code)
	}
}

func TestRateLimit_IgnoresSpoofedXFF(t *testing.T) {
	// Allow 2 requests per 500ms
	handler := middleware.RateLimit(2, 500*time.Millisecond)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Request 1 from 10.0.0.1 with spoofed header
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "10.0.0.1:1234"
	req1.Header.Set("X-Forwarded-For", "203.0.113.1")
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("req 1: expected HTTP 200, got %d", rec1.Code)
	}

	// Request 2 from 10.0.0.1 with another spoofed header
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "10.0.0.1:1234"
	req2.Header.Set("X-Forwarded-For", "203.0.113.2")
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("req 2: expected HTTP 200, got %d", rec2.Code)
	}

	// Request 3 from 10.0.0.1 should be rate limited despite spoofed XFF
	req3 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req3.RemoteAddr = "10.0.0.1:1234"
	req3.Header.Set("X-Forwarded-For", "203.0.113.3")
	rec3 := httptest.NewRecorder()
	handler.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Errorf("expected spoofed XFF to be blocked with 429, got %d", rec3.Code)
	}
}

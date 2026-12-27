package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIPLimiterAllowAndCleanup(t *testing.T) {
	current := time.Date(2026, 12, 27, 10, 0, 0, 0, time.UTC)
	l := NewIPLimiter(1, 1)
	l.lastSweep = current
	l.now = func() time.Time { return current }

	if !l.Allow("1.2.3.4") {
		t.Fatal("expected first request to be allowed")
	}
	if l.Allow("1.2.3.4") {
		t.Fatal("expected second immediate request to be rejected")
	}
	if !l.Allow("5.6.7.8") {
		t.Fatal("expected different IP to be allowed")
	}

	current = current.Add(cleanupTTL + time.Minute)
	_ = l.Allow("9.9.9.9")

	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.visitors["1.2.3.4"]; ok {
		t.Fatal("expected stale visitor to be evicted")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/payments", nil)
	req.RemoteAddr = "10.0.0.1:4321"
	req.Header.Set("X-Forwarded-For", "203.0.113.10, 10.0.0.1")

	if got := ClientIP(req, false); got != "10.0.0.1" {
		t.Fatalf("trustProxy=false: expected 10.0.0.1, got %q", got)
	}
	if got := ClientIP(req, true); got != "203.0.113.10" {
		t.Fatalf("trustProxy=true: expected 203.0.113.10, got %q", got)
	}

	req.Header.Set("X-Real-IP", "198.51.100.7")
	if got := ClientIP(req, true); got != "198.51.100.7" {
		t.Fatalf("trustProxy=true with X-Real-IP: expected 198.51.100.7, got %q", got)
	}
}

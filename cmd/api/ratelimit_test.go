package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"golang.org/x/time/rate"
)

func TestIPRateLimiter_AllowsBurstThenDenies(t *testing.T) {
	limiter := newIPRateLimiter(rate.Every(time.Second), 2)
	now := time.Now()

	if !limiter.allow("key", now) {
		t.Fatal("expected first request to be allowed")
	}
	if !limiter.allow("key", now) {
		t.Fatal("expected second request to be allowed")
	}
	if limiter.allow("key", now) {
		t.Fatal("expected third request to be denied")
	}
}

func TestIPRateLimiter_RefillsOverTime(t *testing.T) {
	limiter := newIPRateLimiter(rate.Every(time.Second), 1)
	now := time.Now()

	if !limiter.allow("key", now) {
		t.Fatal("expected first request to be allowed")
	}
	if limiter.allow("key", now) {
		t.Fatal("expected second request to be denied")
	}
	if !limiter.allow("key", now.Add(time.Second)) {
		t.Fatal("expected request after refill to be allowed")
	}
}

func TestIPRateLimiter_CleansUpStaleEntries(t *testing.T) {
	limiter := newIPRateLimiter(rate.Every(time.Second), 1)
	now := time.Now()

	limiter.allow("old", now)
	limiter.allow("new", now.Add(rateLimiterTTL+rateLimiterCleanup))

	if _, ok := limiter.entries["old"]; ok {
		t.Error("expected stale entry to be removed")
	}
	if _, ok := limiter.entries["new"]; !ok {
		t.Error("expected new entry to be kept")
	}
}

func TestClientIP_Direct(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.5:1234"

	if got := clientIP(req, false); got != "203.0.113.5" {
		t.Fatalf("expected 203.0.113.5, got %q", got)
	}
}

func TestClientIP_TrustsForwardedHeadersWhenEnabled(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.5, 10.0.0.1")

	if got := clientIP(req, true); got != "203.0.113.5" {
		t.Fatalf("expected 203.0.113.5, got %q", got)
	}
}

func TestClientIP_IgnoresForwardedHeadersWhenDisabled(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.5")

	if got := clientIP(req, false); got != "10.0.0.1" {
		t.Fatalf("expected 10.0.0.1, got %q", got)
	}
}

func TestMiddlewareRateLimit_Returns429(t *testing.T) {
	cfg := &apiConfig{
		rateLimiter: newIPRateLimiter(rate.Every(time.Hour), 1),
	}

	called := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		w.WriteHeader(http.StatusOK)
	})
	handler := cfg.middlewareRateLimit(next)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", nil)
	req.RemoteAddr = "203.0.113.5:1234"

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, rr.Code)
	}
	if rr.Header().Get("Retry-After") == "" {
		t.Error("expected Retry-After header")
	}
	if called != 1 {
		t.Fatalf("expected next handler to be called once, got %d", called)
	}
}

func TestMiddlewareRateLimit_NilLimiterPassesThrough(t *testing.T) {
	cfg := &apiConfig{}

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", nil)
	rr := httptest.NewRecorder()
	cfg.middlewareRateLimit(next).ServeHTTP(rr, req)

	if !called {
		t.Error("expected next handler to be called")
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
}

func TestMiddlewareRateLimit_IgnoresOtherRoutes(t *testing.T) {
	cfg := &apiConfig{
		rateLimiter: newIPRateLimiter(rate.Every(time.Hour), 1),
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := cfg.middlewareRateLimit(next)

	for i := 0; i < 3; i++ {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("request %d: expected status %d, got %d", i, http.StatusOK, rr.Code)
		}
	}
}

func TestRouter_RateLimitsLogin(t *testing.T) {
	cfg := &apiConfig{
		rateLimiter: newIPRateLimiter(rate.Every(time.Hour), 1),
	}
	router := newRouter(cfg)

	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader([]byte(`{}`)))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		return rr
	}

	if rr := send(); rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected first request status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
	if rr := send(); rr.Code != http.StatusTooManyRequests {
		t.Fatalf("expected second request status %d, got %d: %s", http.StatusTooManyRequests, rr.Code, rr.Body.String())
	}
}

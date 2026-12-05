package main

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	authRequestsPerMinute = 10
	authRateBurst         = 5
	authRetryAfterSeconds = 60 / authRequestsPerMinute

	rateLimiterTTL     = 10 * time.Minute
	rateLimiterCleanup = time.Minute
)

var authRateLimitedRoutes = map[string]string{
	http.MethodPost + " /api/v1/register": "register",
	http.MethodPost + " /api/v1/login":    "login",
	http.MethodPost + " /api/v1/refresh":  "refresh",
}

type rateLimiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipRateLimiter struct {
	mu           sync.Mutex
	limit        rate.Limit
	burst        int
	entries      map[string]*rateLimiterEntry
	lastCleanup  time.Time
	ttl          time.Duration
	cleanupEvery time.Duration
}

func newIPRateLimiter(limit rate.Limit, burst int) *ipRateLimiter {
	return &ipRateLimiter{
		limit:        limit,
		burst:        burst,
		entries:      make(map[string]*rateLimiterEntry),
		ttl:          rateLimiterTTL,
		cleanupEvery: rateLimiterCleanup,
	}
}

func newAuthRateLimiter() *ipRateLimiter {
	return newIPRateLimiter(
		rate.Every(time.Minute/time.Duration(authRequestsPerMinute)),
		authRateBurst,
	)
}

func (l *ipRateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.cleanupEvery {
		l.cleanupLocked(now)
		l.lastCleanup = now
	}

	entry, ok := l.entries[key]
	if !ok {
		entry = &rateLimiterEntry{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.entries[key] = entry
	}
	entry.lastSeen = now

	return entry.limiter.AllowN(now, 1)
}

func (l *ipRateLimiter) cleanupLocked(now time.Time) {
	for key, entry := range l.entries {
		if now.Sub(entry.lastSeen) > l.ttl {
			delete(l.entries, key)
		}
	}
}

func (cfg *apiConfig) middlewareRateLimit(next http.Handler) http.Handler {
	if cfg.rateLimiter == nil {
		return next
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		route, ok := authRateLimitedRoutes[r.Method+" "+r.URL.Path]
		if !ok {
			next.ServeHTTP(w, r)
			return
		}

		key := route + "|" + clientIP(r, cfg.trustProxy)
		if !cfg.rateLimiter.allow(key, time.Now()) {
			w.Header().Set("Retry-After", strconv.Itoa(authRetryAfterSeconds))
			respondWithError(w, http.StatusTooManyRequests, "Too many requests", nil)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
			parts := strings.Split(forwarded, ",")
			if ip := strings.TrimSpace(parts[0]); net.ParseIP(ip) != nil {
				return ip
			}
		}
		if realIP := strings.TrimSpace(r.Header.Get("X-Real-IP")); net.ParseIP(realIP) != nil {
			return realIP
		}
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

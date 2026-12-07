package main

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMiddlewareMetricsInc(t *testing.T) {
	cfg := &apiConfig{}
	called := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusNoContent)
	})

	handler := cfg.middlewareMetricsInc(next)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/app/test", nil))

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rr.Code)
	}
	if got := cfg.fileserverHits.Load(); got != 1 {
		t.Errorf("expected hit count 1, got %d", got)
	}

	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/app/test", nil))
	if got := cfg.fileserverHits.Load(); got != 2 {
		t.Errorf("expected hit count 2, got %d", got)
	}
}

func TestMiddlewareBodyLimit_AllowsBodyAtLimit(t *testing.T) {
	var gotLen int
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("handler failed to read body: %v", err)
			return
		}
		gotLen = len(body)
		w.WriteHeader(http.StatusOK)
	})

	body := bytes.Repeat([]byte("a"), int(maxRequestBodyBytes))
	handler := middlewareBodyLimit(maxRequestBodyBytes, next)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}
	if gotLen != len(body) {
		t.Errorf("expected handler to read %d bytes, got %d", len(body), gotLen)
	}
}

func TestMiddlewareBodyLimit_RejectsBodyOverLimit(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	body := bytes.Repeat([]byte("a"), int(maxRequestBodyBytes)+1)
	handler := middlewareBodyLimit(maxRequestBodyBytes, next)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected status %d, got %d", http.StatusRequestEntityTooLarge, rr.Code)
	}
	if called {
		t.Error("expected next handler not to be called")
	}
}

func TestRouter_RejectsOversizedBody(t *testing.T) {
	body := bytes.Repeat([]byte("a"), int(maxRequestBodyBytes)+1)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	newRouter(&apiConfig{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected status %d, got %d: %s", http.StatusRequestEntityTooLarge, rr.Code, rr.Body.String())
	}
}

func TestMiddlewareRequestID_Generates(t *testing.T) {
	var gotID string
	handler := middlewareRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = requestIDFromContext(r.Context())
		w.WriteHeader(http.StatusNoContent)
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if gotID == "" {
		t.Fatal("expected a generated request ID in context")
	}
	if rr.Header().Get("X-Request-ID") != gotID {
		t.Errorf("expected header %q, got %q", gotID, rr.Header().Get("X-Request-ID"))
	}
}

func TestMiddlewareRequestID_HonorsValid(t *testing.T) {
	const incoming = "client-request-123"
	var gotID string
	handler := middlewareRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotID = requestIDFromContext(r.Context())
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", incoming)
	handler.ServeHTTP(rr, req)

	if gotID != incoming {
		t.Errorf("expected %q, got %q", incoming, gotID)
	}
}

func TestMiddlewareRequestID_ReplacesInvalid(t *testing.T) {
	for _, invalid := range []string{
		strings.Repeat("a", maxRequestIDLength+1),
		"bad\nvalue",
		"bad\x7fvalue",
		"bad☃value",
	} {
		var gotID string
		handler := middlewareRequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotID = requestIDFromContext(r.Context())
		}))

		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("X-Request-ID", invalid)
		handler.ServeHTTP(rr, req)

		if gotID == "" || gotID == invalid {
			t.Errorf("expected invalid ID %q to be replaced, got %q", invalid, gotID)
		}
	}
}

func TestMiddlewareLogger_LogsStatusAndRequestID(t *testing.T) {
	var buf bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	cfg := &apiConfig{}
	handler := middlewareRequestID(cfg.middlewareLogger(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTeapot)
		},
	)))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/teapot", nil)
	req.Header.Set("X-Request-ID", "logger-test")
	handler.ServeHTTP(rr, req)

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("expected one JSON log line: %v (%q)", err, buf.String())
	}
	if entry["request_id"] != "logger-test" {
		t.Errorf("unexpected request_id: %v", entry["request_id"])
	}
	if entry["status"] != float64(http.StatusTeapot) {
		t.Errorf("unexpected status: %v", entry["status"])
	}
	if entry["path"] != "/teapot" {
		t.Errorf("unexpected path: %v", entry["path"])
	}
}

func TestMiddlewareRecoverer_Returns500(t *testing.T) {
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	handler := middlewareRecoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected %d, got %d", http.StatusInternalServerError, rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Internal server error") {
		t.Errorf("unexpected body: %s", rr.Body.String())
	}
}

func TestMiddlewareRecoverer_DoesNotOverwriteCommittedResponse(t *testing.T) {
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })

	rec := &statusRecorder{ResponseWriter: httptest.NewRecorder(), status: http.StatusOK}
	handler := middlewareRecoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusAccepted)
		panic("boom")
	}))

	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/panic", nil))

	if rec.status != http.StatusAccepted {
		t.Errorf("expected committed status %d to survive, got %d", http.StatusAccepted, rec.status)
	}
}
func TestMiddlewareSecurityHeaders(t *testing.T) {
	handler := middlewareSecurityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	want := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "no-referrer",
		"Content-Security-Policy":   "default-src 'none'; frame-ancestors 'none'; base-uri 'none'",
		"Cache-Control":             "no-store",
		"Strict-Transport-Security": "max-age=31536000; includeSubDomains",
	}
	for header, value := range want {
		if got := rr.Header().Get(header); got != value {
			t.Errorf("%s: expected %q, got %q", header, value, got)
		}
	}
}

func TestRouter_SetsSecurityHeadersOnError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me", nil)
	rr := httptest.NewRecorder()
	newRouter(&apiConfig{}).ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rr.Code)
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("expected security headers on error response, got %q", got)
	}
}

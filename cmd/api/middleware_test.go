package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"net/url"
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

func TestMiddlewareLogger(t *testing.T) {
	var buf bytes.Buffer
	oldWriter := log.Writer()
	oldFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	})

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	middlewareLogger(next).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/health", nil))

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	expected := "GET " + url.PathEscape("/health")
	if !strings.Contains(buf.String(), expected) {
		t.Errorf("expected log to contain %q, got %q", expected, buf.String())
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

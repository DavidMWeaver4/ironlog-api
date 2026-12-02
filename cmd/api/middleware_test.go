package main

import (
	"bytes"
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

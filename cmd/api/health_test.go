package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlerHealth(t *testing.T) {
	cfg := &apiConfig{}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerHealth), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

func TestRouter_Health(t *testing.T) {
	router := newRouter(&apiConfig{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

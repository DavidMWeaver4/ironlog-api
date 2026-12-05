package main

import (
	"database/sql"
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
func TestHandlerReady_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerReady), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[map[string]string](t, rr)
	if response["status"] != "ready" {
		t.Errorf("expected status ready, got %q", response["status"])
	}
}

func TestHandlerReady_NilDB(t *testing.T) {
	cfg := &apiConfig{}

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerReady), req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d: %s", http.StatusServiceUnavailable, rr.Code, rr.Body.String())
	}
}

func TestHandlerReady_DatabaseUnavailable(t *testing.T) {
	db, err := sql.Open("postgres", "postgres://postgres:12345@localhost:5432/ironlog_test?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("failed to close db: %v", err)
	}

	cfg := &apiConfig{dbConn: db}

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerReady), req)

	if rr.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d: %s", http.StatusServiceUnavailable, rr.Code, rr.Body.String())
	}
}

func TestRouter_Ready(t *testing.T) {
	cfg := newTestAPIConfig(t)
	router := newRouter(cfg)

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

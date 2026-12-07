package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutes_CountAndUniqueness(t *testing.T) {
	routes := (&apiConfig{}).routes()

	if len(routes) != 55 {
		t.Fatalf("expected 55 routes, got %d", len(routes))
	}

	seen := make(map[string]struct{}, len(routes))
	for _, rt := range routes {
		key := rt.method + " " + rt.pattern
		if _, ok := seen[key]; ok {
			t.Fatalf("duplicate route: %s", key)
		}
		seen[key] = struct{}{}
	}
}

func TestRouter_NonPublicRoutesRequireAuth(t *testing.T) {
	cfg := &apiConfig{}
	router := newRouter(cfg)

	for _, rt := range cfg.routes() {
		name := rt.method + " " + rt.pattern
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(rt.method, rt.pattern, nil)
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)

			if rt.public {
				if rr.Code == http.StatusUnauthorized {
					t.Fatalf("public route returned 401: %s", rr.Body.String())
				}
				return
			}

			if rr.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d: %s", rr.Code, rr.Body.String())
			}
		})
	}
}

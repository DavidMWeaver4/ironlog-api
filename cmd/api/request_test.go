package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDecodeJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name        string
		contentType string
		body        string
		wantStatus  int
		wantName    string
	}{
		{"valid", "application/json", `{"name":"bench"}`, 0, "bench"},
		{"valid with charset", "application/json; charset=utf-8", `{"name":"bench"}`, 0, "bench"},
		{"unknown field allowed", "application/json", `{"name":"bench","extra":true}`, 0, "bench"},
		{"missing content type", "", `{"name":"bench"}`, http.StatusUnsupportedMediaType, ""},
		{"wrong content type", "text/plain", `{"name":"bench"}`, http.StatusUnsupportedMediaType, ""},
		{"malformed", "application/json", `{"name":`, http.StatusBadRequest, ""},
		{"empty body", "application/json", ``, http.StatusBadRequest, ""},
		{"trailing object", "application/json", `{"name":"bench"}{"name":"squat"}`, http.StatusBadRequest, ""},
		{"trailing garbage", "application/json", `{"name":"bench"}nope`, http.StatusBadRequest, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rr := httptest.NewRecorder()

			var got payload
			err := decodeJSON(rr, req, &got)

			if tt.wantStatus == 0 {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if got.Name != tt.wantName {
					t.Fatalf("expected name %q, got %q", tt.wantName, got.Name)
				}
				return
			}

			if err == nil {
				t.Fatal("expected an error")
			}
			if rr.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d: %s", tt.wantStatus, rr.Code, rr.Body.String())
			}
		})
	}
}

package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type errorResponse struct {
	Error string `json:"error"`
}

type payloadResponse struct {
	Message string `json:"message"`
}

func TestRespondWithError(t *testing.T) {
	w := httptest.NewRecorder()

	respondWithError(w, http.StatusBadRequest, "something went wrong", nil)

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", result.StatusCode)
	}

	var body errorResponse

	decodeResponseBody(t, result, &body)

	if body.Error != "something went wrong" {
		t.Errorf("expected error message 'something went wrong', got %q", body.Error)
	}
}

func TestRespondWithAuthError_NotFound(t *testing.T) {
	w := httptest.NewRecorder()

	respondWithAuthError(w, ErrNotFound)

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", result.StatusCode)
	}
	var body errorResponse
	decodeResponseBody(t, result, &body)

	if body.Error != "Resource not found" {
		t.Errorf("expected error message 'Resource not found', got %q", body.Error)
	}
}

func TestRespondWithAuthError_Forbidden(t *testing.T) {
	w := httptest.NewRecorder()

	respondWithAuthError(w, ErrForbidden)

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusForbidden {
		t.Fatalf("expected status 403, got %d", result.StatusCode)
	}
	var body errorResponse

	decodeResponseBody(t, result, &body)

	if body.Error != "Access denied" {
		t.Errorf("expected error message 'Access denied', got %q", body.Error)
	}
}
func TestRespondWithAuthError_Unknown(t *testing.T) {
	w := httptest.NewRecorder()
	respondWithAuthError(w, fmt.Errorf("some unexpected error"))

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", result.StatusCode)
	}
	var body errorResponse

	decodeResponseBody(t, result, &body)

	if body.Error != "Authorization failed" {
		t.Errorf("expected error message 'Authorization failed', got %q", body.Error)
	}

}

func TestRespondWithJSON(t *testing.T) {
	w := httptest.NewRecorder()

	respondWithJSON(w, http.StatusOK, msgResponse{"working"})

	result := w.Result()
	defer result.Body.Close()

	if result.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", result.StatusCode)
	}
	var body payloadResponse

	decodeResponseBody(t, result, &body)

	if body.Message != "working" {
		t.Errorf("expected message 'working', got %q", body.Message)
	}
}
func TestRespondWithJSON_ContentType(t *testing.T) {
	w := httptest.NewRecorder()

	respondWithJSON(w, http.StatusOK, msgResponse{"working"})

	result := w.Result()
	defer result.Body.Close()

	contentType := result.Header.Get("Content-Type")

	if contentType != "application/json" {
		t.Errorf("expected content type application/json, got %q", contentType)
	}
}
func TestSanitizeEmail(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"long username", "alice@example.com", "al****@example.com"},
		{"two character username", "jo@example.com", "jo****@example.com"},
		{"trim and lowercase", "  Alice@Example.COM ", "al****@example.com"},
		{"missing at sign", "not-an-email", "invalid email"},
		{"multiple at signs", "a@b@c", "invalid email"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := sanitizeEmail(tt.in); got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestCheckEmail(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    []string
		wantErr bool
	}{
		{"valid", "alice@example.com", []string{"alice", "example.com"}, false},
		{"trim and lowercase", "  Alice@Example.COM ", []string{"alice", "example.com"}, false},
		{"missing at sign", "not-an-email", nil, true},
		{"multiple at signs", "a@b@c", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := checkEmail(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("expected %d parts, got %d", len(tt.want), len(got))
			}
			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("part %d: expected %q, got %q", i, tt.want[i], got[i])
				}
			}
		})
	}
}

func TestNullStringToPtr(t *testing.T) {
	if got := nullStringToPtr(sql.NullString{}); got != nil {
		t.Errorf("expected nil, got %v", got)
	}

	value := sql.NullString{String: "hello", Valid: true}
	got := nullStringToPtr(value)
	if got == nil || *got != "hello" {
		t.Errorf("expected pointer to %q, got %v", "hello", got)
	}
}

func TestNullInt32ToPtr(t *testing.T) {
	if got := nullInt32ToPtr(sql.NullInt32{}); got != nil {
		t.Errorf("expected nil, got %v", got)
	}

	value := sql.NullInt32{Int32: 42, Valid: true}
	got := nullInt32ToPtr(value)
	if got == nil || *got != 42 {
		t.Errorf("expected pointer to 42, got %v", got)
	}
}

func TestNullFloat64ToPtr(t *testing.T) {
	if got := nullFloat64ToPtr(sql.NullFloat64{}); got != nil {
		t.Errorf("expected nil, got %v", got)
	}

	value := sql.NullFloat64{Float64: 3.5, Valid: true}
	got := nullFloat64ToPtr(value)
	if got == nil || *got != 3.5 {
		t.Errorf("expected pointer to 3.5, got %v", got)
	}
}

func TestNullUUIDToUUID(t *testing.T) {
	if got := nullUUIDToUUID(uuid.NullUUID{}); got != nil {
		t.Errorf("expected nil, got %v", got)
	}

	id := uuid.New()
	got := nullUUIDToUUID(uuid.NullUUID{UUID: id, Valid: true})
	if got == nil || *got != id {
		t.Errorf("expected pointer to %v, got %v", id, got)
	}
}

func TestRespondWithJSON_MarshalError(t *testing.T) {
	w := httptest.NewRecorder()

	respondWithJSON(w, http.StatusOK, make(chan int))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}
}

/*
 *
 * Helpers
 *
 */
func decodeResponseBody(t *testing.T, result *http.Response, v any) {
	t.Helper()

	if err := json.NewDecoder(result.Body).Decode(v); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
}

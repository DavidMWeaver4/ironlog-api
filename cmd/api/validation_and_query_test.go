package main

import (
	"net/http"
	"testing"
)

func TestValidateWeightSet(t *testing.T) {
	tests := []struct {
		name       string
		weight     float64
		setNumber  int32
		repsTarget int32
		repsActual int32
		duration   int32
		rest       int32
		wantErr    bool
	}{
		{"valid", 100, 1, 10, 10, 60, 90, false},
		{"negative weight", -1, 1, 10, 10, 60, 90, true},
		{"zero set number", 100, 0, 10, 10, 60, 90, true},
		{"negative reps target", 100, 1, -1, 10, 60, 90, true},
		{"negative reps actual", 100, 1, 10, -1, 60, 90, true},
		{"negative duration", 100, 1, 10, 10, -1, 90, true},
		{"negative rest", 100, 1, 10, 10, 60, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateWeightSet(tt.weight, tt.setNumber, tt.repsTarget, tt.repsActual, tt.duration, tt.rest)
			if (err != nil) != tt.wantErr {
				t.Errorf("expected wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestValidateCardioSet(t *testing.T) {
	tests := []struct {
		name     string
		set      int32
		distance float64
		duration int32
		wantErr  bool
	}{
		{"valid", 1, 5.0, 60, false},
		{"zero set number", 0, 5.0, 60, true},
		{"negative distance", 1, -1.0, 60, true},
		{"negative duration", 1, 5.0, -1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCardioSet(tt.set, tt.distance, tt.duration)
			if (err != nil) != tt.wantErr {
				t.Errorf("expected wantErr=%v, got err=%v", tt.wantErr, err)
			}
		})
	}
}

func TestHandlerGetMyLastSession_NotFound(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/last/me", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetMyLastSession), req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rr.Code, rr.Body.String())
	}
}

func TestHandlerGetMyXNumberLastSessions_Validation(t *testing.T) {
	x := newUserHandlerFixture(t)

	tests := []struct {
		name  string
		query string
	}{
		{"missing", ""},
		{"invalid", "?lastX=abc"},
		{"zero", "?lastX=0"},
		{"negative", "?lastX=-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/workout_sessions/last/count" + tt.query
			req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
			rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetMyXNumberLastSessions), req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandlerSearchWOSByDescription_MissingQuery(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/search/desc?query=%20%20%20", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerSearchWOSByDescription), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerSearchWOSByDateRange_Validation(t *testing.T) {
	x := newUserHandlerFixture(t)

	tests := []struct {
		name  string
		query string
	}{
		{"missing dates", "?start=&end="},
		{"invalid start", "?start=not-a-date&end=2026-01-02T00:00:00Z"},
		{"invalid end", "?start=2026-01-01T00:00:00Z&end=not-a-date"},
		{"start after end", "?start=2026-02-01T00:00:00Z&end=2026-01-01T00:00:00Z"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/workout_sessions/search/date" + tt.query
			req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
			rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerSearchWOSByDateRange), req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
			}
		})
	}
}

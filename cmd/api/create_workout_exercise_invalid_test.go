package main

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func TestHandlerCreateWorkoutExercise_InvalidInput(t *testing.T) {
	x := testingWeightHandlerSetup(t)

	tests := []struct {
		name string
		body []byte
		want int
	}{
		{
			"invalid json",
			[]byte("not-json"),
			http.StatusBadRequest,
		},
		{
			"missing exercise name",
			testingMarshalJSON(t, map[string]any{
				"workout_session_id": x.workoutSession.ID,
				"order_index":        1,
			}),
			http.StatusBadRequest,
		},
		{
			"unknown exercise",
			testingMarshalJSON(t, map[string]any{
				"exercise_name":      fmt.Sprintf("missing-%s", uuid.NewString()),
				"workout_session_id": x.workoutSession.ID,
				"order_index":        1,
			}),
			http.StatusNotFound,
		},
		{
			"negative order index",
			testingMarshalJSON(t, map[string]any{
				"exercise_name":      x.exercise.ExerciseName,
				"workout_session_id": x.workoutSession.ID,
				"order_index":        -1,
			}),
			http.StatusBadRequest,
		},
		{
			"session not found",
			testingMarshalJSON(t, map[string]any{
				"exercise_name":      x.exercise.ExerciseName,
				"workout_session_id": uuid.NewString(),
				"order_index":        1,
			}),
			http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := testingCreateAuthenticatedJSONRequest(
				http.MethodPost,
				"/api/v1/workout_exercises",
				tt.body,
				x.token,
			)
			rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerCreateWorkoutExercise), req)

			if rr.Code != tt.want {
				t.Fatalf("expected status %d, got %d: %s", tt.want, rr.Code, rr.Body.String())
			}
		})
	}
}

func TestCreateSetHandlers_InvalidJSON(t *testing.T) {
	x := testingWeightHandlerSetup(t)

	tests := []struct {
		name    string
		handler http.HandlerFunc
		path    string
	}{
		{"weight set", x.cfg.handlerCreateWeightAndSet, "/api/v1/weight_sets"},
		{"cardio set", x.cfg.handlerCreateCardioSet, "/api/v1/cardio_sets"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := testingCreateAuthenticatedJSONRequest(
				http.MethodPost,
				tt.path,
				[]byte("not-json"),
				x.token,
			)
			rr := testingExecuteRequest(tt.handler, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
			}
		})
	}
}

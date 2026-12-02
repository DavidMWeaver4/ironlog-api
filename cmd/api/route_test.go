package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter_SessionExerciseRoutes(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)
	session := createTestWorkoutSession(t, cfg, user.ID)

	router := newRouter(cfg)

	for _, path := range []string{
		"/api/v1/workout_sessions/" + session.ID.String() + "/exercises",
		"/api/v1/workout_sessions/" + session.ID.String() + "/exercises/count",
	} {
		req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, token)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d: %s", path, rr.Code, rr.Body.String())
		}
	}
}

func TestRouter_LastNSessions(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)
	createTestWorkoutSession(t, cfg, user.ID)
	createTestWorkoutSession(t, cfg, user.ID)

	req := testingCreateAuthenticatedJSONRequest(
		http.MethodGet,
		"/api/v1/workout_sessions/last/count/2",
		nil,
		token,
	)
	rr := httptest.NewRecorder()
	newRouter(cfg).ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestRouter_ExerciseVolumeAndDuration(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)
	session := createTestWorkoutSession(t, cfg, user.ID)
	exercise := createTestExercise(t, cfg, user.ID)
	workoutExercise := createTestWorkoutExercise(t, cfg, session, exercise.ID)
	createTestWeightSet(t, cfg, workoutExercise)

	router := newRouter(cfg)

	for _, path := range []string{
		"/api/v1/workout_exercises/" + workoutExercise.ID.String() + "/volume",
		"/api/v1/workout_exercises/" + workoutExercise.ID.String() + "/weight_duration",
	} {
		req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, token)
		rr := httptest.NewRecorder()
		router.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("%s: expected 200, got %d: %s", path, rr.Code, rr.Body.String())
		}
	}
}

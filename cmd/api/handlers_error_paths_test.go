package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type handlerCase struct {
	name    string
	handler http.HandlerFunc
	method  string
	path    string
}

func TestHandlers_RequireAuth(t *testing.T) {
	cfg := &apiConfig{}

	cases := []handlerCase{
		// users
		{"users", cfg.handlerUsers, http.MethodGet, "/api/v1/users"},
		{"getMe", cfg.handlerGetMe, http.MethodGet, "/api/v1/users/me"},
		{"changeEmail", cfg.handlerChangeEmail, http.MethodPut, "/api/v1/users/me/email"},
		{"changePassword", cfg.handlerChangePassword, http.MethodPut, "/api/v1/users/me/password"},
		{"deleteMe", cfg.handlerDeleteMe, http.MethodDelete, "/api/v1/users/me"},
		{"adminUsers", cfg.handlerAdminUsers, http.MethodGet, "/api/v1/admin/users"},

		// workout sessions
		{"createWorkoutSession", cfg.handlerCreateWorkoutSession, http.MethodPost, "/api/v1/workout_sessions"},
		{"getAllMyWorkoutSessions", cfg.handlerGetAllMyWorkoutSessions, http.MethodGet, "/api/v1/workout_sessions/me"},
		{"getWorkoutSessionByID", cfg.handlerGetWorkoutSessionByID, http.MethodGet, "/api/v1/workout_sessions/{id}"},
		{"updateWorkoutSession", cfg.handlerUpdateWorkoutSession, http.MethodPut, "/api/v1/workout_sessions/{id}"},
		{"deleteWorkoutSession", cfg.handlerDeleteWorkoutSession, http.MethodDelete, "/api/v1/workout_sessions/{id}"},
		{"getMyLastSession", cfg.handlerGetMyLastSession, http.MethodGet, "/api/v1/workout_sessions/last/me"},
		{"getMyXNumberLastSessions", cfg.handlerGetMyXNumberLastSessions, http.MethodGet, "/api/v1/workout_sessions/last/count/5"},
		{"countSessions", cfg.handlerCountSessions, http.MethodGet, "/api/v1/workout_sessions/count/me"},
		{"searchWorkoutSessionsByDescription", cfg.handlerSearchWOSByDescription, http.MethodGet, "/api/v1/workout_sessions/search/desc"},
		{"searchWorkoutSessionsByDateRange", cfg.handlerSearchWOSByDateRange, http.MethodGet, "/api/v1/workout_sessions/search/date"},

		// workout exercises
		{"createWorkoutExercise", cfg.handlerCreateWorkoutExercise, http.MethodPost, "/api/v1/workout_exercises"},
		{"getWorkoutExercises", cfg.handlerGetWorkoutExercises, http.MethodGet, "/api/v1/workout_exercises/{id}"},
		{"getWorkoutExercisesInSession", cfg.handlerGetWorkoutExercisesInSession, http.MethodGet, "/api/v1/workout_sessions/{id}/exercises"},
		{"deleteWorkoutExercises", cfg.handlerDeleteWorkoutExercises, http.MethodDelete, "/api/v1/workout_exercises/{id}"},
		{"getNumOfWorkoutsInSession", cfg.handlerGetNumOfWorkoutsInSession, http.MethodGet, "/api/v1/workout_sessions/{id}/exercises/count"},
		{"updateWorkoutExercise", cfg.handlerUpdateWorkoutExercise, http.MethodPut, "/api/v1/workout_exercises/{id}"},

		// weights and sets
		{"createWeightAndSet", cfg.handlerCreateWeightAndSet, http.MethodPost, "/api/v1/weight_sets"},
		{"deleteWeightAndSet", cfg.handlerDeleteWeightAndSet, http.MethodDelete, "/api/v1/weight_sets/{id}"},
		{"updateWeightAndSet", cfg.handlerUpdateWeightAndSet, http.MethodPut, "/api/v1/weight_sets/{id}"},
		{"getVolumeSet", cfg.handlerGetVolumeSet, http.MethodGet, "/api/v1/weight_sets/{id}/volume"},
		{"getTotalVolumeFromExerciseSets", cfg.handlerGetTotalVolumeFromExerciseSets, http.MethodGet, "/api/v1/workout_exercises/{id}/volume"},
		{"getTotalDuration", cfg.handlerGetTotalDuration, http.MethodGet, "/api/v1/weight_sets/{id}/duration"},
		{"getTotalDurationForExercise", cfg.handlerGetTotalDurationForExercise, http.MethodGet, "/api/v1/workout_exercises/{id}/weight_duration"},
		{"getAllSetsFromExercise", cfg.handlerGetAllSetsFromExercise, http.MethodGet, "/api/v1/workout_exercises/{id}/weight_sets"},
		{"getAllSetsFromSession", cfg.handlerGetAllSetsFromSession, http.MethodGet, "/api/v1/workout_sessions/{id}/weight_sets"},
		{"getTotalSessionVolume", cfg.handlerGetTotalSessionVolume, http.MethodGet, "/api/v1/workout_sessions/{id}/volume"},

		// cardio and sets
		{"createCardioSet", cfg.handlerCreateCardioSet, http.MethodPost, "/api/v1/cardio_sets"},
		{"deleteCardioSet", cfg.handlerDeleteCardioSet, http.MethodDelete, "/api/v1/cardio_sets/{id}"},
		{"updateCardioSet", cfg.handlerUpdateCardioSet, http.MethodPut, "/api/v1/cardio_sets/{id}"},
		{"getSetDistance", cfg.handlerGetSetDistance, http.MethodGet, "/api/v1/cardio_sets/{id}/distance"},
		{"getCardioSetDuration", cfg.handlerGetCardioSetDuration, http.MethodGet, "/api/v1/cardio_sets/{id}/duration"},
		{"getAllCardioFromExercise", cfg.handlerGetAllCardioFromExercise, http.MethodGet, "/api/v1/workout_exercises/{id}/cardio_sets"},
		{"getExerciseDistance", cfg.handlerGetExerciseDistance, http.MethodGet, "/api/v1/workout_exercises/{id}/distance"},
		{"getCardioExerciseDuration", cfg.handlerGetCardioExerciseDuration, http.MethodGet, "/api/v1/workout_exercises/{id}/duration"},
		{"getAllCardioSessionSets", cfg.handlerGetAllCardioSessionSets, http.MethodGet, "/api/v1/workout_sessions/{id}/cardio_sets"},
		{"getAllSessionDistance", cfg.handlerGetAllSessionDistance, http.MethodGet, "/api/v1/workout_sessions/{id}/distance"},
		{"getAllCardioSessionDuration", cfg.handlerGetAllCardioSessionDuration, http.MethodGet, "/api/v1/workout_sessions/{id}/duration"},

		// exercises
		{"createExercises", cfg.handlerCreateExercises, http.MethodPost, "/api/v1/exercises"},
		{"deleteExercisesByID", cfg.handlerDeleteExercisesByID, http.MethodDelete, "/api/v1/exercises/{id}"},
		{"searchExercises", cfg.handlerSearchExercises, http.MethodGet, "/api/v1/exercises/search"},
		{"updateExercise", cfg.handlerUpdateExercise, http.MethodPut, "/api/v1/exercises/{id}"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rr := testingExecuteRequest(tc.handler, req)

			if rr.Code != http.StatusUnauthorized {
				t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
			}
		})
	}
}

func TestHandlers_PathIDErrors(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)

	cases := []handlerCase{
		{"getWorkoutSessionByID", cfg.handlerGetWorkoutSessionByID, http.MethodGet, "/api/v1/workout_sessions/{id}"},
		{"updateWorkoutSession", cfg.handlerUpdateWorkoutSession, http.MethodPut, "/api/v1/workout_sessions/{id}"},
		{"deleteWorkoutSession", cfg.handlerDeleteWorkoutSession, http.MethodDelete, "/api/v1/workout_sessions/{id}"},

		{"getWorkoutExercises", cfg.handlerGetWorkoutExercises, http.MethodGet, "/api/v1/workout_exercises/{id}"},
		{"getWorkoutExercisesInSession", cfg.handlerGetWorkoutExercisesInSession, http.MethodGet, "/api/v1/workout_sessions/{id}/exercises"},
		{"deleteWorkoutExercises", cfg.handlerDeleteWorkoutExercises, http.MethodDelete, "/api/v1/workout_exercises/{id}"},
		{"getNumOfWorkoutsInSession", cfg.handlerGetNumOfWorkoutsInSession, http.MethodGet, "/api/v1/workout_sessions/{id}/exercises/count"},
		{"updateWorkoutExercise", cfg.handlerUpdateWorkoutExercise, http.MethodPut, "/api/v1/workout_exercises/{id}"},

		{"deleteWeightAndSet", cfg.handlerDeleteWeightAndSet, http.MethodDelete, "/api/v1/weight_sets/{id}"},
		{"updateWeightAndSet", cfg.handlerUpdateWeightAndSet, http.MethodPut, "/api/v1/weight_sets/{id}"},
		{"getVolumeSet", cfg.handlerGetVolumeSet, http.MethodGet, "/api/v1/weight_sets/{id}/volume"},
		{"getTotalDuration", cfg.handlerGetTotalDuration, http.MethodGet, "/api/v1/weight_sets/{id}/duration"},
		{"getTotalVolumeFromExerciseSets", cfg.handlerGetTotalVolumeFromExerciseSets, http.MethodGet, "/api/v1/workout_exercises/{id}/volume"},
		{"getTotalDurationForExercise", cfg.handlerGetTotalDurationForExercise, http.MethodGet, "/api/v1/workout_exercises/{id}/weight_duration"},
		{"getAllSetsFromExercise", cfg.handlerGetAllSetsFromExercise, http.MethodGet, "/api/v1/workout_exercises/{id}/weight_sets"},
		{"getAllSetsFromSession", cfg.handlerGetAllSetsFromSession, http.MethodGet, "/api/v1/workout_sessions/{id}/weight_sets"},
		{"getTotalSessionVolume", cfg.handlerGetTotalSessionVolume, http.MethodGet, "/api/v1/workout_sessions/{id}/volume"},

		{"deleteCardioSet", cfg.handlerDeleteCardioSet, http.MethodDelete, "/api/v1/cardio_sets/{id}"},
		{"updateCardioSet", cfg.handlerUpdateCardioSet, http.MethodPut, "/api/v1/cardio_sets/{id}"},
		{"getSetDistance", cfg.handlerGetSetDistance, http.MethodGet, "/api/v1/cardio_sets/{id}/distance"},
		{"getCardioSetDuration", cfg.handlerGetCardioSetDuration, http.MethodGet, "/api/v1/cardio_sets/{id}/duration"},
		{"getAllCardioFromExercise", cfg.handlerGetAllCardioFromExercise, http.MethodGet, "/api/v1/workout_exercises/{id}/cardio_sets"},
		{"getExerciseDistance", cfg.handlerGetExerciseDistance, http.MethodGet, "/api/v1/workout_exercises/{id}/distance"},
		{"getCardioExerciseDuration", cfg.handlerGetCardioExerciseDuration, http.MethodGet, "/api/v1/workout_exercises/{id}/duration"},
		{"getAllCardioSessionSets", cfg.handlerGetAllCardioSessionSets, http.MethodGet, "/api/v1/workout_sessions/{id}/cardio_sets"},
		{"getAllSessionDistance", cfg.handlerGetAllSessionDistance, http.MethodGet, "/api/v1/workout_sessions/{id}/distance"},
		{"getAllCardioSessionDuration", cfg.handlerGetAllCardioSessionDuration, http.MethodGet, "/api/v1/workout_sessions/{id}/duration"},

		{"deleteExercisesByID", cfg.handlerDeleteExercisesByID, http.MethodDelete, "/api/v1/exercises/{id}"},
		{"getExerciseFromID", cfg.handlerGetExerciseFromID, http.MethodGet, "/api/v1/exercises/{id}"},
		{"updateExercise", cfg.handlerUpdateExercise, http.MethodPut, "/api/v1/exercises/{id}"},
	}

	for _, tc := range cases {
		t.Run(tc.name+"/invalid_id", func(t *testing.T) {
			req := testingCreateAuthenticatedJSONRequest(tc.method, tc.path, []byte(`{}`), token)
			req.SetPathValue("id", "not-a-uuid")
			rr := testingExecuteRequest(tc.handler, req)

			if rr.Code != http.StatusBadRequest {
				t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
			}
		})

		t.Run(tc.name+"/not_found", func(t *testing.T) {
			req := testingCreateAuthenticatedJSONRequest(tc.method, tc.path, []byte(`{}`), token)
			req.SetPathValue("id", uuid.NewString())
			rr := testingExecuteRequest(tc.handler, req)

			if rr.Code != http.StatusNotFound {
				t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rr.Code, rr.Body.String())
			}
		})
	}
}

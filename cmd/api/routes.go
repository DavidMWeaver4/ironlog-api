package main

import "net/http"

type route struct {
	method  string
	pattern string
	handler http.HandlerFunc
	public  bool
}

func (cfg *apiConfig) routes() []route {
	return []route{
		// health
		{http.MethodGet, "/healthz", cfg.handlerHealth, true},
		{http.MethodGet, "/readyz", cfg.handlerReady, true},

		// auth
		{http.MethodPost, "/api/v1/register", cfg.handlerRegister, true},
		{http.MethodPost, "/api/v1/login", cfg.handlerLogin, true},
		{http.MethodPost, "/api/v1/refresh", cfg.handlerRefresh, true},
		{http.MethodPost, "/api/v1/revoke", cfg.handlerRevoke, true},

		// users
		{http.MethodGet, "/api/v1/users", cfg.handlerUsers, false},
		{http.MethodGet, "/api/v1/users/me", cfg.handlerGetMe, false},
		{http.MethodPut, "/api/v1/users/me/email", cfg.handlerChangeEmail, false},
		{http.MethodPut, "/api/v1/users/me/password", cfg.handlerChangePassword, false},
		{http.MethodDelete, "/api/v1/users/me", cfg.handlerDeleteMe, false},
		{http.MethodGet, "/api/v1/admin/users", cfg.handlerAdminUsers, false},
		{http.MethodGet, "/api/v1/admin/users/emails", cfg.handlerAdminUserEmails, false},

		// workout sessions
		{http.MethodPost, "/api/v1/workout_sessions", cfg.handlerCreateWorkoutSession, false},
		{http.MethodGet, "/api/v1/workout_sessions/me", cfg.handlerGetAllMyWorkoutSessions, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}", cfg.handlerGetWorkoutSessionByID, false},
		{http.MethodPut, "/api/v1/workout_sessions/{id}", cfg.handlerUpdateWorkoutSession, false},
		{http.MethodDelete, "/api/v1/workout_sessions/{id}", cfg.handlerDeleteWorkoutSession, false},
		{http.MethodGet, "/api/v1/workout_sessions/last/me", cfg.handlerGetMyLastSession, false},
		{http.MethodGet, "/api/v1/workout_sessions/last/count/{lastX}", cfg.handlerGetMyXNumberLastSessions, false},
		{http.MethodGet, "/api/v1/workout_sessions/count/me", cfg.handlerCountSessions, false},
		{http.MethodGet, "/api/v1/workout_sessions/search/desc", cfg.handlerSearchWOSByDescription, false},
		{http.MethodGet, "/api/v1/workout_sessions/search/date", cfg.handlerSearchWOSByDateRange, false},

		// workout exercises
		{http.MethodPost, "/api/v1/workout_exercises", cfg.handlerCreateWorkoutExercise, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}", cfg.handlerGetWorkoutExercises, false},
		{http.MethodDelete, "/api/v1/workout_exercises/{id}", cfg.handlerDeleteWorkoutExercises, false},
		{http.MethodPut, "/api/v1/workout_exercises/{id}", cfg.handlerUpdateWorkoutExercise, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/exercises/count", cfg.handlerGetNumOfWorkoutsInSession, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/exercises", cfg.handlerGetWorkoutExercisesInSession, false},

		// weights and sets
		{http.MethodPost, "/api/v1/weight_sets", cfg.handlerCreateWeightAndSet, false},
		{http.MethodDelete, "/api/v1/weight_sets/{id}", cfg.handlerDeleteWeightAndSet, false},
		{http.MethodPut, "/api/v1/weight_sets/{id}", cfg.handlerUpdateWeightAndSet, false},
		{http.MethodGet, "/api/v1/weight_sets/{id}/volume", cfg.handlerGetVolumeSet, false},
		{http.MethodGet, "/api/v1/weight_sets/{id}/duration", cfg.handlerGetTotalDuration, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}/weight_sets", cfg.handlerGetAllSetsFromExercise, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}/volume", cfg.handlerGetTotalVolumeFromExerciseSets, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}/weight_duration", cfg.handlerGetTotalDurationForExercise, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/weight_sets", cfg.handlerGetAllSetsFromSession, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/volume", cfg.handlerGetTotalSessionVolume, false},

		// cardio and sets
		{http.MethodPost, "/api/v1/cardio_sets", cfg.handlerCreateCardioSet, false},
		{http.MethodDelete, "/api/v1/cardio_sets/{id}", cfg.handlerDeleteCardioSet, false},
		{http.MethodPut, "/api/v1/cardio_sets/{id}", cfg.handlerUpdateCardioSet, false},
		{http.MethodGet, "/api/v1/cardio_sets/{id}/distance", cfg.handlerGetSetDistance, false},
		{http.MethodGet, "/api/v1/cardio_sets/{id}/duration", cfg.handlerGetCardioSetDuration, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}/cardio_sets", cfg.handlerGetAllCardioFromExercise, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}/distance", cfg.handlerGetExerciseDistance, false},
		{http.MethodGet, "/api/v1/workout_exercises/{id}/cardio_duration", cfg.handlerGetCardioExerciseDuration, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/cardio_sets", cfg.handlerGetAllCardioSessionSets, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/distance", cfg.handlerGetAllSessionDistance, false},
		{http.MethodGet, "/api/v1/workout_sessions/{id}/duration", cfg.handlerGetAllCardioSessionDuration, false},

		// exercises
		{http.MethodPost, "/api/v1/exercises", cfg.handlerCreateExercises, false},
		{http.MethodDelete, "/api/v1/exercises/{id}", cfg.handlerDeleteExercisesByID, false},
		{http.MethodGet, "/api/v1/exercises/search", cfg.handlerSearchExercises, false},
		{http.MethodGet, "/api/v1/exercises/{id}", cfg.handlerGetExerciseFromID, false},
		{http.MethodPut, "/api/v1/exercises/{id}", cfg.handlerUpdateExercise, false},
	}
}

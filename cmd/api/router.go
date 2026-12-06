package main

import "net/http"

func newRouter(cfg *apiConfig) http.Handler {
	mux := http.NewServeMux()

	// health
	mux.HandleFunc("GET /healthz", cfg.handlerHealth)
	mux.HandleFunc("GET /readyz", cfg.handlerReady)

	// auth handlers
	mux.HandleFunc("POST /api/v1/register", cfg.handlerRegister)
	mux.HandleFunc("POST /api/v1/login", cfg.handlerLogin)
	mux.HandleFunc("POST /api/v1/refresh", cfg.handlerRefresh)
	mux.HandleFunc("POST /api/v1/revoke", cfg.handlerRevoke)

	// user handlers
	mux.HandleFunc("GET /api/v1/users", cfg.handlerUsers)
	mux.HandleFunc("GET /api/v1/users/me", cfg.handlerGetMe)
	mux.HandleFunc("PUT /api/v1/users/me/email", cfg.handlerChangeEmail)
	mux.HandleFunc("PUT /api/v1/users/me/password", cfg.handlerChangePassword)
	mux.HandleFunc("DELETE /api/v1/users/me", cfg.handlerDeleteMe)
	mux.HandleFunc("GET /api/v1/admin/users", cfg.handlerAdminUsers)
	mux.HandleFunc("GET /api/v1/admin/users/emails", cfg.handlerAdminUserEmails)

	// workout_session handlers
	mux.HandleFunc("POST /api/v1/workout_sessions", cfg.handlerCreateWorkoutSession)
	mux.HandleFunc("GET /api/v1/workout_sessions/me", cfg.handlerGetAllMyWorkoutSessions)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}", cfg.handlerGetWorkoutSessionByID)
	mux.HandleFunc("PUT /api/v1/workout_sessions/{id}", cfg.handlerUpdateWorkoutSession)
	mux.HandleFunc("DELETE /api/v1/workout_sessions/{id}", cfg.handlerDeleteWorkoutSession)
	mux.HandleFunc("GET /api/v1/workout_sessions/last/me", cfg.handlerGetMyLastSession)
	mux.HandleFunc("GET /api/v1/workout_sessions/last/count/{lastX}", cfg.handlerGetMyXNumberLastSessions)
	mux.HandleFunc("GET /api/v1/workout_sessions/count/me", cfg.handlerCountSessions)
	mux.HandleFunc("GET /api/v1/workout_sessions/search/desc", cfg.handlerSearchWOSByDescription)
	mux.HandleFunc("GET /api/v1/workout_sessions/search/date", cfg.handlerSearchWOSByDateRange)

	// workout_exercise handlers — note {id}, not {session_id}
	mux.HandleFunc("POST /api/v1/workout_exercises", cfg.handlerCreateWorkoutExercise)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}", cfg.handlerGetWorkoutExercises)
	mux.HandleFunc("DELETE /api/v1/workout_exercises/{id}", cfg.handlerDeleteWorkoutExercises)
	mux.HandleFunc("PUT /api/v1/workout_exercises/{id}", cfg.handlerUpdateWorkoutExercise)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/exercises/count", cfg.handlerGetNumOfWorkoutsInSession)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/exercises", cfg.handlerGetWorkoutExercisesInSession)

	// weights and sets handlers
	mux.HandleFunc("POST /api/v1/weight_sets", cfg.handlerCreateWeightAndSet)
	mux.HandleFunc("DELETE /api/v1/weight_sets/{id}", cfg.handlerDeleteWeightAndSet)
	mux.HandleFunc("PUT /api/v1/weight_sets/{id}", cfg.handlerUpdateWeightAndSet)
	mux.HandleFunc("GET /api/v1/weight_sets/{id}/volume", cfg.handlerGetVolumeSet)
	mux.HandleFunc("GET /api/v1/weight_sets/{id}/duration", cfg.handlerGetTotalDuration)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}/weight_sets", cfg.handlerGetAllSetsFromExercise)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}/volume", cfg.handlerGetTotalVolumeFromExerciseSets)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}/weight_duration", cfg.handlerGetTotalDurationForExercise)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/weight_sets", cfg.handlerGetAllSetsFromSession)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/volume", cfg.handlerGetTotalSessionVolume)

	// cardio and sets handlers
	mux.HandleFunc("POST /api/v1/cardio_sets", cfg.handlerCreateCardioSet)
	mux.HandleFunc("DELETE /api/v1/cardio_sets/{id}", cfg.handlerDeleteCardioSet)
	mux.HandleFunc("PUT /api/v1/cardio_sets/{id}", cfg.handlerUpdateCardioSet)
	mux.HandleFunc("GET /api/v1/cardio_sets/{id}/distance", cfg.handlerGetSetDistance)
	mux.HandleFunc("GET /api/v1/cardio_sets/{id}/duration", cfg.handlerGetCardioSetDuration)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}/cardio_sets", cfg.handlerGetAllCardioFromExercise)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}/distance", cfg.handlerGetExerciseDistance)
	mux.HandleFunc("GET /api/v1/workout_exercises/{id}/cardio_duration", cfg.handlerGetCardioExerciseDuration)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/cardio_sets", cfg.handlerGetAllCardioSessionSets)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/distance", cfg.handlerGetAllSessionDistance)
	mux.HandleFunc("GET /api/v1/workout_sessions/{id}/duration", cfg.handlerGetAllCardioSessionDuration)

	// exercise handlers
	mux.HandleFunc("POST /api/v1/exercises", cfg.handlerCreateExercises)
	mux.HandleFunc("DELETE /api/v1/exercises/{id}", cfg.handlerDeleteExercisesByID)
	mux.HandleFunc("GET /api/v1/exercises/search", cfg.handlerSearchExercises)
	mux.HandleFunc("GET /api/v1/exercises/{id}", cfg.handlerGetExerciseFromID)
	mux.HandleFunc("PUT /api/v1/exercises/{id}", cfg.handlerUpdateExercise)

	return middlewareRequestID(cfg.middlewareLogger(middlewareRecoverer(cfg.middlewareRateLimit(middlewareBodyLimit(maxRequestBodyBytes, mux)))))
}

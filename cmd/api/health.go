package main

import (
	"context"
	"net/http"
	"time"
)

const readinessTimeout = 2 * time.Second

func (cfg *apiConfig) handlerHealth(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
func (cfg *apiConfig) handlerReady(w http.ResponseWriter, r *http.Request) {
	if cfg.dbConn == nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), readinessTimeout)
	defer cancel()

	if err := cfg.dbConn.PingContext(ctx); err != nil {
		respondWithError(w, http.StatusServiceUnavailable, "Database unavailable", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

package main

import "net/http"

func (cfg *apiConfig) handlerHealth(w http.ResponseWriter, r *http.Request) {
	respondWithJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

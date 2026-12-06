package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/DavidMWeaver4/ironlog-api/internal/auth"
	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

func (cfg *apiConfig) handlerUsers(w http.ResponseWriter, r *http.Request) {
	callerID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}

	if !cfg.isAdmin(callerID) {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	requestedID := callerID
	if idString := r.URL.Query().Get("userId"); idString != "" {
		requestedID, err = uuid.Parse(idString)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Invalid user_id", err)
			return
		}
	}

	user, err := cfg.db.GetUserFromID(r.Context(), requestedID)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "User not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user", err)
		return
	}
	respondWithJSON(w, http.StatusOK, userResponse{
		UserID:    user.ID,
		Email:     sanitizeEmail(user.Email),
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}

func (cfg *apiConfig) handlerGetMe(w http.ResponseWriter, r *http.Request) {
	userID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}
	user, err := cfg.db.GetUserFromID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve user", err)
		return
	}
	respondWithJSON(w, http.StatusOK, userResponse{
		UserID:    user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	})
}
func (cfg *apiConfig) handlerChangeEmail(w http.ResponseWriter, r *http.Request) {
	userID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}

	type parameters struct {
		Email string `json:"email"`
	}
	var params parameters
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	email, err := normalizeEmail(params.Email)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid email", err)
		return
	}

	err = cfg.db.UpdateUserEmail(r.Context(), database.UpdateUserEmailParams{
		Email: email,
		ID:    userID,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			respondWithError(w, http.StatusConflict, "Email already registered", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to update email", err)
		return
	}

	respondWithJSON(w, http.StatusOK, msgResponse{"email updated"})
}

func (cfg *apiConfig) handlerChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}
	type parameters struct {
		Password string `json:"password"`
	}
	var params parameters

	err = json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	hashed, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to hash new password", nil)
		return
	}

	if err := cfg.db.RevokeAllUserRefreshTokens(r.Context(), userID); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke refresh tokens", err)
		return
	}

	err = cfg.db.UpdateUserPassword(r.Context(), database.UpdateUserPasswordParams{
		PasswordHash: hashed,
		ID:           userID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to store to database", err)
		return
	}
	respondWithJSON(w, http.StatusOK, msgResponse{"password updated"})
}

func (cfg *apiConfig) handlerDeleteMe(w http.ResponseWriter, r *http.Request) {
	userID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}
	type parameters struct {
		Password string `json:"password"`
	}
	var params parameters

	err = json.NewDecoder(r.Body).Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}
	user, err := cfg.db.GetUserFromID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to get user from database", err)
		return
	}
	isValid, err := auth.CheckPasswordHash(params.Password, user.PasswordHash)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error checking password", nil)
		return
	}
	if !isValid {
		respondWithError(w, http.StatusUnauthorized, "Incorrect password entered", nil)
		return
	}
	err = cfg.db.DeleteUserByID(r.Context(), userID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete user from database", err)
		return
	}
	respondWithJSON(w, http.StatusOK, msgResponse{"user deleted"})
}
func (cfg *apiConfig) handlerAdminUsers(w http.ResponseWriter, r *http.Request) {
	userID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}
	if !cfg.isAdmin(userID) {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	limit, offset, err := parsePagination(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	users, err := cfg.db.ListUsers(r.Context(), database.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve users", err)
		return
	}

	response := make([]userResponse, 0, len(users))
	for _, u := range users {
		response = append(response, userResponse{
			UserID:    u.ID,
			Email:     u.Email,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		})
	}
	respondWithJSON(w, http.StatusOK, newOffsetPage(response, limit, offset))
}

func (cfg *apiConfig) handlerAdminUserEmails(w http.ResponseWriter, r *http.Request) {
	callerID, err := cfg.getUserIDFromToken(w, r)
	if err != nil {
		return
	}
	if !cfg.isAdmin(callerID) {
		respondWithError(w, http.StatusForbidden, "Access denied", nil)
		return
	}

	limit, offset, err := parsePagination(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	emails, err := cfg.db.GetUsersEmails(r.Context(), database.GetUsersEmailsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve emails", err)
		return
	}
	respondWithJSON(w, http.StatusOK, newOffsetPage(emails, limit, offset))
}

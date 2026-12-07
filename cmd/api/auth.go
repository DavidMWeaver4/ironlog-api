package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/DavidMWeaver4/ironlog-api/internal/auth"
	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

const (
	minPasswordLength = 8
	maxPasswordLength = 128
)

// dummyPasswordHash is a valid argon2id hash using the same parameters as
// HashPassword. Login compares against it when the email does not exist so a
// missing account takes roughly as long as a wrong password and cannot be
// identified by response timing. It is never accepted as a credential.
// #nosec G101 -- valid argon2id hash used only to equalize login timing, never a credential
const dummyPasswordHash = "$argon2id$v=19$m=65536,t=1,p=10$UkrWpRKuPkH5rWhMhTTRsA$1hbQ/RhvpRUFbQenkGmmJyGLFv07h5Ol4WGJCAF39bk"

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (cfg *apiConfig) handlerRegister(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	var params parameters
	if err := decodeJSON(w, r, &params); err != nil {
		return
	}

	email, err := normalizeEmail(params.Email)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid email", err)
		return
	}

	err = validatePassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	hashedPW, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error hashing password", err)
		return
	}

	use, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hashedPW,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			respondWithError(w, http.StatusConflict, "Email already registered", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Error storing user in database", err)
		return
	}
	respondWithJSON(w, http.StatusCreated, user{
		UserID:    use.ID,
		Email:     use.Email,
		CreatedAt: use.CreatedAt,
		UpdatedAt: use.UpdatedAt,
	})
}
func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var params parameters
	if err := decodeJSON(w, r, &params); err != nil {
		return
	}

	email, err := normalizeEmail(params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", nil)
		return
	}
	use, err := cfg.db.GetUserFromEmail(r.Context(), email)
	if errors.Is(err, sql.ErrNoRows) {
		// Burn the same work as a real password check so a missing account
		// cannot be distinguished from a wrong password by timing.
		_, _ = auth.CheckPasswordHash(params.Password, dummyPasswordHash)
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't retrieve user", err)
		return
	}

	isValid, err := auth.CheckPasswordHash(params.Password, use.PasswordHash)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal Error", nil)
		return
	}
	if !isValid {
		respondWithError(w, http.StatusUnauthorized, "Incorrect email or password", nil)
		return
	}
	if _, err := cfg.db.DeleteExpiredRefreshTokens(r.Context()); err != nil {
		slog.Warn("failed to delete expired refresh tokens", "error", err)
	}

	rawToken, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create refresh token", err)
		return
	}

	jwtString, err := auth.MakeJWT(use.ID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create JWT string", err)
		return
	}

	hashedToken := auth.HashToken(rawToken)
	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		HashedToken: hashedToken,
		UserID:      use.ID,
		ExpiresAt:   time.Now().UTC().Add(15 * 24 * time.Hour),
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create refresh token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, user{
		UserID:       use.ID,
		CreatedAt:    use.CreatedAt,
		UpdatedAt:    use.UpdatedAt,
		Email:        use.Email,
		Token:        jwtString,
		RefreshToken: rawToken,
	})
}

func (cfg *apiConfig) getUserIDFromToken(w http.ResponseWriter, r *http.Request) (uuid.UUID, error) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Missing token", err)
		return uuid.Nil, err
	}
	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid token", err)
		return uuid.Nil, err
	}
	return userID, nil
}
func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	var params refreshRequest
	if err := decodeJSON(w, r, &params); err != nil {
		return
	}
	if params.RefreshToken == "" {
		respondWithError(w, http.StatusBadRequest, "refresh_token is required", nil)
		return
	}

	hashed := auth.HashToken(params.RefreshToken)
	token, err := cfg.db.GetActiveRefreshToken(r.Context(), hashed)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve refresh token", err)
		return
	}

	dbUser, err := cfg.db.GetUserFromID(r.Context(), token.UserID)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token", nil)
		return
	}

	newRawToken, err := auth.MakeRefreshToken()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create refresh token", err)
		return
	}

	rows, err := cfg.db.RevokeActiveRefreshToken(r.Context(), hashed)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to rotate refresh token", err)
		return
	}
	if rows == 0 {
		respondWithError(w, http.StatusUnauthorized, "Invalid refresh token", nil)
		return
	}

	now := time.Now().UTC()
	_, err = cfg.db.CreateRefreshToken(r.Context(), database.CreateRefreshTokenParams{
		HashedToken: auth.HashToken(newRawToken),
		UserID:      dbUser.ID,
		ExpiresAt:   now.Add(15 * 24 * time.Hour),
		CreatedAt:   now,
		UpdatedAt:   now,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create refresh token", err)
		return
	}

	jwtString, err := auth.MakeJWT(dbUser.ID, cfg.jwtSecret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create JWT string", err)
		return
	}

	respondWithJSON(w, http.StatusOK, user{
		UserID:       dbUser.ID,
		CreatedAt:    dbUser.CreatedAt,
		UpdatedAt:    dbUser.UpdatedAt,
		Email:        dbUser.Email,
		Token:        jwtString,
		RefreshToken: newRawToken,
	})
}
func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	var params refreshRequest
	if err := decodeJSON(w, r, &params); err != nil {
		return
	}
	if params.RefreshToken == "" {
		respondWithError(w, http.StatusBadRequest, "refresh_token is required", nil)
		return
	}

	if err := cfg.db.RevokeRefreshToken(r.Context(), auth.HashToken(params.RefreshToken)); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to revoke refresh token", err)
		return
	}
	respondWithJSON(w, http.StatusOK, msgResponse{"token revoked"})
}

//helpers

func validatePassword(password string) error {
	if len(password) < minPasswordLength {
		return fmt.Errorf("password must be at least %d characters", minPasswordLength)
	}
	if len(password) > maxPasswordLength {
		return fmt.Errorf("password must be at most %d characters", maxPasswordLength)
	}
	return nil
}

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/DavidMWeaver4/ironlog-api/internal/auth"
	"github.com/google/uuid"
)

func TestHandlerRegister_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)
	email := fmt.Sprintf("%s@example.com", uuid.NewString())
	password := "register-password-123"

	body := testingMarshalJSON(t, map[string]string{
		"email":    email,
		"password": password,
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[user](t, rr)
	if response.Email != email {
		t.Errorf("expected email %q, got %q", email, response.Email)
	}

	created, err := cfg.db.GetUserFromEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("failed to retrieve created user: %v", err)
	}
	t.Cleanup(func() {
		_ = cfg.db.DeleteUserByID(context.Background(), created.ID)
	})

	match, err := auth.CheckPasswordHash(password, created.PasswordHash)
	if err != nil {
		t.Fatalf("failed to check password hash: %v", err)
	}
	if !match {
		t.Fatal("expected stored hash to match registered password")
	}
}

func TestHandlerRegister_InvalidJSON(t *testing.T) {
	cfg := newTestAPIConfig(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", []byte("not-json"), "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerRegister_DuplicateEmail(t *testing.T) {
	cfg := newTestAPIConfig(t)
	email := fmt.Sprintf("%s@example.com", uuid.NewString())
	password := "register-password-123"
	body := testingMarshalJSON(t, map[string]string{
		"email":    email,
		"password": password,
	})

	firstReq := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	firstRR := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), firstReq)
	if firstRR.Code != http.StatusCreated {
		t.Fatalf("expected first register status %d, got %d: %s", http.StatusCreated, firstRR.Code, firstRR.Body.String())
	}

	created, err := cfg.db.GetUserFromEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("failed to retrieve created user: %v", err)
	}
	t.Cleanup(func() {
		_ = cfg.db.DeleteUserByID(context.Background(), created.ID)
	})

	secondReq := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	secondRR := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), secondReq)

	if secondRR.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d: %s", http.StatusConflict, secondRR.Code, secondRR.Body.String())
	}
}
func TestHandlerLogin_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)
	testUser := createTestUser(t, cfg)

	body := testingMarshalJSON(t, map[string]string{
		"email":    testUser.Email,
		"password": "testpassword123",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[user](t, rr)
	if response.UserID != testUser.ID {
		t.Errorf("expected user ID %v, got %v", testUser.ID, response.UserID)
	}
	if response.Token == "" {
		t.Error("expected JWT token to be set")
	}
	if response.RefreshToken == "" {
		t.Error("expected refresh token to be set")
	}
}

func TestHandlerLogin_WrongPassword(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)

	body := testingMarshalJSON(t, map[string]string{
		"email":    user.Email,
		"password": "wrong-password",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerLogin_UnknownEmail(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{
		"email":    fmt.Sprintf("%s@example.com", uuid.NewString()),
		"password": "testpassword123",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerLogin_InvalidJSON(t *testing.T) {
	cfg := newTestAPIConfig(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", []byte("not-json"), "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}
func TestHandlerRegister_InvalidEmail(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{
		"email":    "not-an-email",
		"password": "register-password-123",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerRegister_EmptyEmailParts(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{
		"email":    "@example.com",
		"password": "register-password-123",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerRegister_ShortPassword(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{
		"email":    fmt.Sprintf("%s@example.com", uuid.NewString()),
		"password": "short",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerRegister_LongPassword(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{
		"email":    fmt.Sprintf("%s@example.com", uuid.NewString()),
		"password": strings.Repeat("a", 129),
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerRegister_NormalizesEmail(t *testing.T) {
	cfg := newTestAPIConfig(t)

	unique := uuid.NewString()
	rawEmail := "  Alice-" + unique + "@Example.COM "
	normalizedEmail := "alice-" + unique + "@example.com"
	password := "register-password-123"

	body := testingMarshalJSON(t, map[string]string{
		"email":    rawEmail,
		"password": password,
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/register", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRegister), req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[user](t, rr)
	if response.Email != normalizedEmail {
		t.Errorf("expected response email %q, got %q", normalizedEmail, response.Email)
	}

	created, err := cfg.db.GetUserFromEmail(context.Background(), normalizedEmail)
	if err != nil {
		t.Fatalf("failed to retrieve created user by normalized email: %v", err)
	}
	t.Cleanup(func() {
		_ = cfg.db.DeleteUserByID(context.Background(), created.ID)
	})

	if created.Email != normalizedEmail {
		t.Errorf("expected stored email %q, got %q", normalizedEmail, created.Email)
	}
}

func TestHandlerLogin_EmailCaseInsensitive(t *testing.T) {
	cfg := newTestAPIConfig(t)
	testUser := createTestUser(t, cfg)

	body := testingMarshalJSON(t, map[string]string{
		"email":    strings.ToUpper(testUser.Email),
		"password": "testpassword123",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[user](t, rr)
	if response.UserID != testUser.ID {
		t.Errorf("expected user ID %v, got %v", testUser.ID, response.UserID)
	}
}

func TestHandlerLogin_GenericError(t *testing.T) {
	cfg := newTestAPIConfig(t)
	testUser := createTestUser(t, cfg)

	unknownBody := testingMarshalJSON(t, map[string]string{
		"email":    fmt.Sprintf("%s@example.com", uuid.NewString()),
		"password": "testpassword123",
	})
	unknownReq := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", unknownBody, "")
	unknownRR := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), unknownReq)

	if unknownRR.Code != http.StatusUnauthorized {
		t.Fatalf("unknown email: expected status %d, got %d: %s", http.StatusUnauthorized, unknownRR.Code, unknownRR.Body.String())
	}

	wrongBody := testingMarshalJSON(t, map[string]string{
		"email":    testUser.Email,
		"password": "wrong-password",
	})
	wrongReq := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", wrongBody, "")
	wrongRR := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), wrongReq)

	if wrongRR.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password: expected status %d, got %d: %s", http.StatusUnauthorized, wrongRR.Code, wrongRR.Body.String())
	}

	unknownResp := testingDecodeJSONResponse[map[string]string](t, unknownRR)
	wrongResp := testingDecodeJSONResponse[map[string]string](t, wrongRR)

	if unknownResp["error"] != "Incorrect email or password" {
		t.Errorf("expected generic error message, got %q", unknownResp["error"])
	}
	if unknownResp["error"] != wrongResp["error"] {
		t.Errorf("expected identical error messages, got %q and %q", unknownResp["error"], wrongResp["error"])
	}
}
func TestHandlerRefresh_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)
	testUser := createTestUser(t, cfg)
	oldRaw := createTestRefreshToken(t, cfg, testUser.ID)

	body := testingMarshalJSON(t, map[string]string{"refresh_token": oldRaw})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/refresh", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRefresh), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[user](t, rr)
	if response.Token == "" {
		t.Error("expected a new JWT")
	}
	if response.RefreshToken == "" {
		t.Fatal("expected a new refresh token")
	}
	if response.RefreshToken == oldRaw {
		t.Error("expected refresh token to be rotated")
	}

	storedOld, err := cfg.db.GetRefreshToken(context.Background(), auth.HashToken(oldRaw))
	if err != nil {
		t.Fatalf("failed to retrieve old refresh token: %v", err)
	}
	if !storedOld.IsRevoked {
		t.Error("expected old refresh token to be revoked")
	}

	storedNew, err := cfg.db.GetRefreshToken(context.Background(), auth.HashToken(response.RefreshToken))
	if err != nil {
		t.Fatalf("failed to retrieve new refresh token: %v", err)
	}
	if storedNew.IsRevoked {
		t.Error("expected new refresh token to be active")
	}
	if storedNew.UserID != testUser.ID {
		t.Errorf("expected new refresh token for user %v, got %v", testUser.ID, storedNew.UserID)
	}
}

func TestHandlerRefresh_InvalidToken(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{"refresh_token": "not-a-real-token"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/refresh", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRefresh), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerRefresh_RevokedToken(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	raw := createTestRefreshToken(t, cfg, user.ID)

	if err := cfg.db.RevokeRefreshToken(context.Background(), auth.HashToken(raw)); err != nil {
		t.Fatalf("failed to revoke refresh token: %v", err)
	}

	body := testingMarshalJSON(t, map[string]string{"refresh_token": raw})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/refresh", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRefresh), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerRefresh_ExpiredToken(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	raw := createTestExpiredRefreshToken(t, cfg, user.ID)

	body := testingMarshalJSON(t, map[string]string{"refresh_token": raw})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/refresh", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRefresh), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerRefresh_MissingToken(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/refresh", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRefresh), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerRevoke_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	raw := createTestRefreshToken(t, cfg, user.ID)

	body := testingMarshalJSON(t, map[string]string{"refresh_token": raw})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/revoke", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRevoke), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	stored, err := cfg.db.GetRefreshToken(context.Background(), auth.HashToken(raw))
	if err != nil {
		t.Fatalf("failed to retrieve refresh token: %v", err)
	}
	if !stored.IsRevoked {
		t.Error("expected refresh token to be revoked")
	}
}

func TestHandlerRevoke_UnknownToken(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{"refresh_token": "not-a-real-token"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/revoke", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRevoke), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

func TestHandlerRevoke_MissingToken(t *testing.T) {
	cfg := newTestAPIConfig(t)

	body := testingMarshalJSON(t, map[string]string{})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/revoke", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerRevoke), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}
func TestHandlerLogin_CleansUpExpiredRefreshTokens(t *testing.T) {
	cfg := newTestAPIConfig(t)
	testUser := createTestUser(t, cfg)
	expiredRaw := createTestExpiredRefreshToken(t, cfg, testUser.ID)

	body := testingMarshalJSON(t, map[string]string{
		"email":    testUser.Email,
		"password": "testpassword123",
	})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", body, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	_, err := cfg.db.GetRefreshToken(context.Background(), auth.HashToken(expiredRaw))
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("expected expired refresh token to be deleted, got err=%v", err)
	}
}

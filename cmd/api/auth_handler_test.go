package main

import (
	"context"
	"fmt"
	"net/http"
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

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d: %s", http.StatusInternalServerError, rr.Code, rr.Body.String())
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

	if secondRR.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d: %s", http.StatusInternalServerError, secondRR.Code, secondRR.Body.String())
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

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d: %s", http.StatusInternalServerError, rr.Code, rr.Body.String())
	}
}

func TestHandlerLogin_InvalidJSON(t *testing.T) {
	cfg := newTestAPIConfig(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/login", []byte("not-json"), "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerLogin), req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d: %s", http.StatusInternalServerError, rr.Code, rr.Body.String())
	}
}

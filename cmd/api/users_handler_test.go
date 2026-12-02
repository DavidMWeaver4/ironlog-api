package main

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/DavidMWeaver4/ironlog-api/internal/auth"
	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/google/uuid"
)

type userHandlerFixture struct {
	cfg   *apiConfig
	user  database.User
	token string
}

func newUserHandlerFixture(t *testing.T) userHandlerFixture {
	t.Helper()
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)
	return userHandlerFixture{
		cfg:   cfg,
		user:  user,
		token: token,
	}
}

func TestHandlerUsers_ByToken_Success(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/users", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[userResponse](t, rr)
	if response.UserID != x.user.ID {
		t.Errorf("expected user ID %v, got %v", x.user.ID, response.UserID)
	}
	if response.Email == x.user.Email {
		t.Errorf("expected email to be sanitized, got full email %q", response.Email)
	}
	if !strings.Contains(response.Email, "****@") {
		t.Errorf("expected sanitized email, got %q", response.Email)
	}
}

func TestHandlerUsers_ByQueryID_Success(t *testing.T) {
	x := newUserHandlerFixture(t)

	path := "/api/v1/users?userId=" + x.user.ID.String()
	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[userResponse](t, rr)
	if response.UserID != x.user.ID {
		t.Errorf("expected user ID %v, got %v", x.user.ID, response.UserID)
	}
}

func TestHandlerUsers_InvalidQueryID(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/users?userId=not-a-uuid", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerUsers_NotFound(t *testing.T) {
	x := newUserHandlerFixture(t)

	path := "/api/v1/users?userId=" + uuid.NewString()
	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d: %s", http.StatusInternalServerError, rr.Code, rr.Body.String())
	}
}

func TestHandlerGetMe_Success(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/users/me", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetMe), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[userResponse](t, rr)
	if response.UserID != x.user.ID {
		t.Errorf("expected user ID %v, got %v", x.user.ID, response.UserID)
	}
	if response.Email != x.user.Email {
		t.Errorf("expected full email %q, got %q", x.user.Email, response.Email)
	}
}

func TestHandlerChangeEmail_Success(t *testing.T) {
	x := newUserHandlerFixture(t)
	newEmail := "updated-" + uuid.NewString() + "@example.com"

	body := testingMarshalJSON(t, map[string]string{"email": newEmail})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/email", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangeEmail), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	updated, err := x.cfg.db.GetUserFromID(context.Background(), x.user.ID)
	if err != nil {
		t.Fatalf("failed to retrieve updated user: %v", err)
	}
	if updated.Email != newEmail {
		t.Errorf("expected email %q, got %q", newEmail, updated.Email)
	}
}

func TestHandlerChangeEmail_InvalidJSON(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/email", []byte("not-json"), x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangeEmail), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerChangeEmail_InvalidEmail(t *testing.T) {
	x := newUserHandlerFixture(t)

	body := testingMarshalJSON(t, map[string]string{"email": "not-an-email"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/email", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangeEmail), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerChangePassword_Success(t *testing.T) {
	x := newUserHandlerFixture(t)
	newPassword := "brand-new-password-123"

	body := testingMarshalJSON(t, map[string]string{"password": newPassword})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/password", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangePassword), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	updated, err := x.cfg.db.GetUserFromID(context.Background(), x.user.ID)
	if err != nil {
		t.Fatalf("failed to retrieve updated user: %v", err)
	}
	match, err := auth.CheckPasswordHash(newPassword, updated.PasswordHash)
	if err != nil {
		t.Fatalf("failed to check password hash: %v", err)
	}
	if !match {
		t.Fatal("expected new password to match stored hash")
	}
}

func TestHandlerChangePassword_InvalidJSON(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/password", []byte("not-json"), x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangePassword), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerDeleteMe_Success(t *testing.T) {
	x := newUserHandlerFixture(t)

	body := testingMarshalJSON(t, map[string]string{"password": "testpassword123"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodDelete, "/api/v1/users/me", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerDeleteMe), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	_, err := x.cfg.db.GetUserFromID(context.Background(), x.user.ID)
	if err == nil {
		t.Fatal("expected user to be deleted")
	}
}

func TestHandlerDeleteMe_WrongPassword(t *testing.T) {
	x := newUserHandlerFixture(t)

	body := testingMarshalJSON(t, map[string]string{"password": "wrong-password"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodDelete, "/api/v1/users/me", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerDeleteMe), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}

	_, err := x.cfg.db.GetUserFromID(context.Background(), x.user.ID)
	if err != nil {
		t.Fatalf("expected user to still exist, got error: %v", err)
	}
}

func TestHandlerDeleteMe_InvalidJSON(t *testing.T) {
	x := newUserHandlerFixture(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodDelete, "/api/v1/users/me", []byte("not-json"), x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerDeleteMe), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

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
	x.cfg.adminUserIDs[x.user.ID] = struct{}{}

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
	x.cfg.adminUserIDs[x.user.ID] = struct{}{}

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
	x.cfg.adminUserIDs[x.user.ID] = struct{}{}

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/users?userId=not-a-uuid", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

func TestHandlerUsers_NotFound(t *testing.T) {
	x := newUserHandlerFixture(t)
	x.cfg.adminUserIDs[x.user.ID] = struct{}{}

	path := "/api/v1/users?userId=" + uuid.NewString()
	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rr.Code, rr.Body.String())
	}
}
func TestHandlerUsers_ForbiddenForNonAdmin(t *testing.T) {
	x := newUserHandlerFixture(t)
	other := createTestUser(t, x.cfg)

	path := "/api/v1/users?userId=" + other.ID.String()
	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUsers), req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d: %s", http.StatusForbidden, rr.Code, rr.Body.String())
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
func TestHandlerGetExerciseFromID_OtherUser(t *testing.T) {
	x := testingExerciseHandlerSetup(t)
	otherUser := createTestUser(t, x.cfg)
	otherExercise := createTestExercise(t, x.cfg, otherUser.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/exercises/"+otherExercise.ID.String(), nil, x.token)
	req.SetPathValue("id", otherExercise.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetExerciseFromID), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
}

func TestHandlerGetExerciseFromID_Unauthenticated(t *testing.T) {
	x := testingExerciseHandlerSetup(t)
	ex := createTestExercise(t, x.cfg, x.user.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/exercises/"+ex.ID.String(), nil, "")
	req.SetPathValue("id", ex.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetExerciseFromID), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerDeleteExercise_InUse(t *testing.T) {
	x := testingExerciseHandlerSetup(t)
	ex := createTestExercise(t, x.cfg, x.user.ID)
	session := createTestWorkoutSession(t, x.cfg, x.user.ID)
	createTestWorkoutExercise(t, x.cfg, session, ex.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodDelete, "/api/v1/exercises/"+ex.ID.String(), nil, x.token)
	req.SetPathValue("id", ex.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerDeleteExercisesByID), req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("expected status %d, got %d: %s", http.StatusConflict, rr.Code, rr.Body.String())
	}

	if _, err := x.cfg.db.GetExerciseFromID(context.Background(), ex.ID); err != nil {
		t.Fatalf("expected exercise to still exist, got %v", err)
	}
}

func TestHandlerDeleteExercise_NonOwner(t *testing.T) {
	x := testingExerciseHandlerSetup(t)
	otherUser := createTestUser(t, x.cfg)
	otherExercise := createTestExercise(t, x.cfg, otherUser.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodDelete, "/api/v1/exercises/"+otherExercise.ID.String(), nil, x.token)
	req.SetPathValue("id", otherExercise.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerDeleteExercisesByID), req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d: %s", http.StatusForbidden, rr.Code, rr.Body.String())
	}
}

func TestHandlerSearchExercises_ReturnsOtherUsersExercises(t *testing.T) {
	x := testingExerciseHandlerSetup(t)
	otherUser := createTestUser(t, x.cfg)
	otherExercise := createTestExercise(t, x.cfg, otherUser.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/exercises/search?muscle=chest&limit=200", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerSearchExercises), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[offsetPage[exercise]](t, rr)
	found := false
	for _, ex := range response.Items {
		if ex.ID == otherExercise.ID {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected search to return another user's exercise")
	}
}

func TestDeleteUser_ExercisesDeleteOrBecomeGlobal(t *testing.T) {
	cfg := newTestAPIConfig(t)
	owner := createTestUser(t, cfg)
	other := createTestUser(t, cfg)

	unused := createTestExercise(t, cfg, owner.ID)
	ownerOnly := createTestExercise(t, cfg, owner.ID)
	shared := createTestExercise(t, cfg, owner.ID)

	ownerSession := createTestWorkoutSession(t, cfg, owner.ID)
	createTestWorkoutExercise(t, cfg, ownerSession, ownerOnly.ID)

	otherSession := createTestWorkoutSession(t, cfg, other.ID)
	createTestWorkoutExercise(t, cfg, otherSession, shared.ID)

	if err := cfg.db.DeleteUserByID(context.Background(), owner.ID); err != nil {
		t.Fatalf("failed to delete user: %v", err)
	}

	if _, err := cfg.db.GetExerciseFromID(context.Background(), unused.ID); err == nil {
		t.Error("expected unused exercise to be deleted")
	}
	if _, err := cfg.db.GetExerciseFromID(context.Background(), ownerOnly.ID); err == nil {
		t.Error("expected owner-only exercise to be deleted")
	}

	got, err := cfg.db.GetExerciseFromID(context.Background(), shared.ID)
	if err != nil {
		t.Fatalf("expected shared exercise to survive: %v", err)
	}
	if got.UserID.Valid {
		t.Errorf("expected shared exercise user_id to be NULL, got %v", got.UserID.UUID)
	}
}
func TestHandlerAdminUsers_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)
	admin := createTestUser(t, cfg)
	other := createTestUser(t, cfg)
	cfg.adminUserIDs[admin.ID] = struct{}{}
	token := testingCreateJWT(t, cfg, admin.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUsers), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[offsetPage[userResponse]](t, rr)

	var foundAdmin, foundOther bool
	for _, u := range response.Items {
		if u.UserID == admin.ID {
			foundAdmin = true
		}
		if u.UserID == other.ID {
			foundOther = true
		}
	}
	if !foundAdmin {
		t.Error("expected admin user in response")
	}
	if !foundOther {
		t.Error("expected other user in response")
	}

}

func TestHandlerAdminUsers_Forbidden(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUsers), req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d: %s", http.StatusForbidden, rr.Code, rr.Body.String())
	}
}

func TestHandlerAdminUsers_Unauthenticated(t *testing.T) {
	cfg := newTestAPIConfig(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users", nil, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUsers), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerAdminUsers_Pagination(t *testing.T) {
	cfg := newTestAPIConfig(t)
	admin := createTestUser(t, cfg)
	cfg.adminUserIDs[admin.ID] = struct{}{}
	createTestUser(t, cfg)
	createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, admin.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users?limit=1&offset=1", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUsers), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[offsetPage[userResponse]](t, rr)
	if len(response.Items) != 1 {
		t.Fatalf("expected 1 user, got %d", len(response.Items))
	}
}

func TestHandlerAdminUsers_InvalidPagination(t *testing.T) {
	cfg := newTestAPIConfig(t)
	admin := createTestUser(t, cfg)
	cfg.adminUserIDs[admin.ID] = struct{}{}
	token := testingCreateJWT(t, cfg, admin.ID)

	paths := []string{
		"/api/v1/admin/users?limit=0",
		"/api/v1/admin/users?limit=abc",
		"/api/v1/admin/users?limit=201",
		"/api/v1/admin/users?offset=-1",
	}

	for _, path := range paths {
		req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, token)
		rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUsers), req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: expected status %d, got %d: %s", path, http.StatusBadRequest, rr.Code, rr.Body.String())
		}
	}
}

func TestHandlerUsers_QueryID_Unauthenticated(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/users?userId="+user.ID.String(), nil, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerUsers), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerChangePassword_RevokesRefreshTokens(t *testing.T) {
	x := newUserHandlerFixture(t)
	raw := createTestRefreshToken(t, x.cfg, x.user.ID)

	body := testingMarshalJSON(t, map[string]string{"password": "brand-new-password-123"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/password", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangePassword), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	stored, err := x.cfg.db.GetRefreshToken(context.Background(), auth.HashToken(raw))
	if err != nil {
		t.Fatalf("failed to retrieve refresh token: %v", err)
	}
	if !stored.IsRevoked {
		t.Error("expected refresh token to be revoked after password change")
	}
}
func TestHandlerAdminUserEmails_Success(t *testing.T) {
	cfg := newTestAPIConfig(t)
	admin := createTestUser(t, cfg)
	other := createTestUser(t, cfg)
	cfg.adminUserIDs[admin.ID] = struct{}{}
	token := testingCreateJWT(t, cfg, admin.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users/emails", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUserEmails), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	emails := testingDecodeJSONResponse[offsetPage[string]](t, rr)
	found := make(map[string]bool, len(emails.Items))
	for _, e := range emails.Items {
		found[e] = true
	}
	if !found[admin.Email] || !found[other.Email] {
		t.Errorf("expected admin and other emails, got %v", emails.Items)
	}

}

func TestHandlerAdminUserEmails_Forbidden(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users/emails", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUserEmails), req)

	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d: %s", http.StatusForbidden, rr.Code, rr.Body.String())
	}
}

func TestHandlerAdminUserEmails_Unauthenticated(t *testing.T) {
	cfg := newTestAPIConfig(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users/emails", nil, "")
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUserEmails), req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d: %s", http.StatusUnauthorized, rr.Code, rr.Body.String())
	}
}

func TestHandlerAdminUserEmails_Pagination(t *testing.T) {
	cfg := newTestAPIConfig(t)
	admin := createTestUser(t, cfg)
	createTestUser(t, cfg)
	createTestUser(t, cfg)
	cfg.adminUserIDs[admin.ID] = struct{}{}
	token := testingCreateJWT(t, cfg, admin.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/admin/users/emails?limit=1&offset=1", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(cfg.handlerAdminUserEmails), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	emails := testingDecodeJSONResponse[offsetPage[string]](t, rr)
	if len(emails.Items) != 1 {
		t.Fatalf("expected 1 email, got %d", len(emails.Items))
	}
}
func TestHandlerGetMe_UserNotFound(t *testing.T) {
	x := newUserHandlerFixture(t)
	token := testingCreateJWT(t, x.cfg, uuid.New())

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/users/me", nil, token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetMe), req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d: %s", http.StatusNotFound, rr.Code, rr.Body.String())
	}
}

func TestHandlerChangePassword_TooShort(t *testing.T) {
	x := newUserHandlerFixture(t)

	body := testingMarshalJSON(t, map[string]string{"password": "short"})
	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/users/me/password", body, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerChangePassword), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

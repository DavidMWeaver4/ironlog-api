package main

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/DavidMWeaver4/ironlog-api/internal/database"
	"github.com/google/uuid"
)

func TestHandlerCreateWorkoutSession_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)
	type requestBody struct {
		WorkoutDate time.Time `json:"workout_date"`
		Description string    `json:"description"`
		Notes       string    `json:"notes"`
	}
	body := requestBody{
		WorkoutDate: time.Now().UTC(),
		Description: "this is a test workout session",
		Notes:       "test note",
	}
	JSONBody := testingMarshalJSON(t, body)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/workout_sessions", JSONBody, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerCreateWorkoutSession), req)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d: %s", http.StatusCreated, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[workoutSessions](t, rr)

	if response.Description == nil || *response.Description != body.Description {
		t.Fatalf("expected %s, got %v", body.Description, response.Description)
	}
	if response.Notes == nil || *response.Notes != body.Notes {
		t.Fatalf("expected %s, got %v", body.Notes, response.Notes)
	}
	if response.UserID != x.user.ID {
		t.Errorf("got wrong user ID, expected %v, got %v", x.user.ID, response.UserID)
	}
	dbWorkoutSession, err := x.cfg.db.GetWorkoutSessionByID(context.Background(), response.ID)
	t.Cleanup(func() {
		x.cfg.db.DeleteWorkoutSession(context.Background(), database.DeleteWorkoutSessionParams{
			ID:     response.ID,
			UserID: x.user.ID,
		})
	})
	if err != nil {
		t.Fatal("workout session was not inserted into database")
	}
	if dbWorkoutSession.Description.String != body.Description {
		t.Errorf("database value does not match entry data")
	}
}

func TestHandlerDeleteWorkoutSession_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	workoutSessionToDelete := createTestWorkoutSession(t, x.cfg, x.user.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodDelete, "/api/v1/workout_sessions/"+workoutSessionToDelete.ID.String(), nil, x.token)
	req.SetPathValue("id", workoutSessionToDelete.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerDeleteWorkoutSession), req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	_, err := x.cfg.db.GetWorkoutSessionByID(context.Background(), workoutSessionToDelete.ID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestHandlerGetAllMyWorkoutSessions_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	workoutSessions1 := createTestWorkoutSession(t, x.cfg, x.user.ID)
	workoutSessions2 := createTestWorkoutSession(t, x.cfg, x.user.ID)
	workoutSessions3 := createTestWorkoutSession(t, x.cfg, x.user.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/me", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetAllMyWorkoutSessions), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	response := testingDecodeJSONResponse[cursorPage[workoutSessions]](t, rr)
	expectedIDs := map[uuid.UUID]bool{
		workoutSessions1.ID: false,
		workoutSessions2.ID: false,
		workoutSessions3.ID: false,
	}

	for _, rep := range response.Items {
		if _, ok := expectedIDs[rep.ID]; ok {
			expectedIDs[rep.ID] = true
		}
	}
	for id, found := range expectedIDs {
		if !found {
			t.Errorf("expected session %v in response, but it was not found", id)
		}
	}

}

func TestHandlerGetWorkoutSessionsByID_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	sessionToFind := createTestWorkoutSession(t, x.cfg, x.user.ID)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/"+sessionToFind.ID.String(), nil, x.token)
	req.SetPathValue("id", sessionToFind.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetWorkoutSessionByID), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	response := testingDecodeJSONResponse[workoutSessions](t, rr)

	if response.ID != sessionToFind.ID {
		t.Errorf("expected session ID %v, to match %v", response.ID, sessionToFind.ID)
	}
}

func TestHandlerUpdateWorkoutSession_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	sessionToUpdate := createTestWorkoutSession(t, x.cfg, x.user.ID)
	type requestBody struct {
		WorkoutDate time.Time `json:"workout_date"`
		Description string    `json:"description"`
		Notes       string    `json:"notes"`
	}
	body := requestBody{
		WorkoutDate: time.Now().UTC(),
		Description: "this is a new test workout session",
		Notes:       "new test note",
	}
	jsonBody := testingMarshalJSON(t, body)

	req := testingCreateAuthenticatedJSONRequest(http.MethodPut, "/api/v1/workout_sessions/"+sessionToUpdate.ID.String(), jsonBody, x.token)
	req.SetPathValue("id", sessionToUpdate.ID.String())
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerUpdateWorkoutSession), req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	dbSession, err := x.cfg.db.GetWorkoutSessionByID(context.Background(), sessionToUpdate.ID)
	if err != nil {
		t.Fatal("session was not updated in database")
	}
	if dbSession.Description.String != body.Description {
		t.Errorf("database Description did not match entry data")
	}
	if dbSession.Notes.String != body.Notes {
		t.Errorf("database notes does not match entry data")
	}

}

func TestHandlerGetMyLastSession_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	sessionToNotGet := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-24*time.Hour))
	lastSession := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC())

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/last/me", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetMyLastSession), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	response := testingDecodeJSONResponse[workoutSessions](t, rr)
	if response.ID == sessionToNotGet.ID {
		t.Errorf("expected last session, got first session")
	}
	if response.ID != lastSession.ID {
		t.Errorf("expected session id %v, got %v", lastSession.ID, response.ID)
	}
}
func TestHandlerGetMyXNumberLastSessions_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	nomatchsession1 := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-24*time.Hour))
	nomatchsession2 := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-12*time.Hour))
	nomatchsession3 := createTestWorkoutSession(t, x.cfg, x.user.ID)
	sessionToNotGet := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-128*time.Hour))
	numberToGet := 3

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/last/count/"+strconv.Itoa(numberToGet), nil, x.token)
	req.SetPathValue("lastX", strconv.Itoa(numberToGet))
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetMyXNumberLastSessions), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	response := testingDecodeJSONResponse[[]workoutSessions](t, rr)

	expectedIDs := map[uuid.UUID]bool{
		nomatchsession1.ID: false,
		nomatchsession2.ID: false,
		nomatchsession3.ID: false,
	}

	for _, rep := range response {
		if _, ok := expectedIDs[rep.ID]; ok {
			expectedIDs[rep.ID] = true
		}
		if rep.ID == sessionToNotGet.ID {
			t.Errorf("got wrong sessions")
		}
	}

	for id, found := range expectedIDs {
		if !found {
			t.Errorf("expected session %v in response, but it was not found", id)
		}
	}
}

func TestHandlerCountSessions_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	_ = createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-24*time.Hour))
	_ = createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-12*time.Hour))
	_ = createTestWorkoutSession(t, x.cfg, x.user.ID)
	_ = createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-128*time.Hour))

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/count/me", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerCountSessions), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	response := testingDecodeJSONResponse[countResponse](t, rr)

	if response.Count != 4 {
		t.Errorf("expected 4, got %d", response.Count)
	}

}
func TestHandlerSearchWOSByDescription_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	session1 := createTestWorkoutSessionWithDescription(t, x.cfg, x.user.ID, "first sessions descrip")
	session2 := createTestWorkoutSessionWithDescription(t, x.cfg, x.user.ID, "second sessions descrip")
	session3 := createTestWorkoutSession(t, x.cfg, x.user.ID)
	sessionToGet := createTestWorkoutSessionWithDescription(t, x.cfg, x.user.ID, "Let's match here")

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/search/desc?query=Let%27s+match", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerSearchWOSByDescription), req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	response := testingDecodeJSONResponse[cursorPage[workoutSessions]](t, rr)

	for _, rep := range response.Items {
		if rep.ID == session1.ID || rep.ID == session2.ID || rep.ID == session3.ID {
			t.Errorf("got unexpected session in results: %v", rep.ID)
		}
	}
	found := false
	for _, rep := range response.Items {
		if rep.ID == sessionToGet.ID {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected session was not returned")
	}
}
func TestHandlerSearchWOSByDateRange_Success(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	_ = createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-24*time.Hour))
	_ = createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-12*time.Hour))
	_ = createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-1*time.Hour))
	sessionOutOfRange := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, time.Now().UTC().Add(-128*time.Hour))

	endTime := time.Now().UTC()
	startTime := time.Now().UTC().Add(-72 * time.Hour)
	baseURL := "/api/v1/workout_sessions/search/date"
	params := url.Values{}
	params.Add("start", startTime.Format(time.RFC3339))
	params.Add("end", endTime.Format(time.RFC3339))
	fullURL := baseURL + "?" + params.Encode()

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, fullURL, nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerSearchWOSByDateRange), req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}
	response := testingDecodeJSONResponse[cursorPage[workoutSessions]](t, rr)

	if len(response.Items) != 3 {
		t.Errorf("expected 3 sessions got %d", len(response.Items))
	}
	for _, rep := range response.Items {
		if rep.WorkoutDate.Before(startTime) || rep.WorkoutDate.After(endTime) {
			t.Errorf("session %v has date %v outside expected range", rep.ID, rep.WorkoutDate)
		}
		if rep.ID == sessionOutOfRange.ID {
			t.Errorf("session outside date range was returned")
		}
	}

}
func TestHandlerCreateWorkoutSession_CreatesDistinctIDs(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	create := func() workoutSessions {
		t.Helper()
		body := testingMarshalJSON(t, map[string]any{
			"workout_date": time.Now().UTC(),
			"description":  "double create",
			"notes":        "test",
		})
		req := testingCreateAuthenticatedJSONRequest(http.MethodPost, "/api/v1/workout_sessions", body, x.token)
		rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerCreateWorkoutSession), req)
		if rr.Code != http.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", rr.Code, rr.Body.String())
		}
		resp := testingDecodeJSONResponse[workoutSessions](t, rr)
		t.Cleanup(func() {
			_ = x.cfg.db.DeleteWorkoutSession(context.Background(), database.DeleteWorkoutSessionParams{
				ID:     resp.ID,
				UserID: x.user.ID,
			})
		})
		return resp
	}

	first := create()
	second := create()

	if first.ID == uuid.Nil || second.ID == uuid.Nil {
		t.Fatalf("expected non-zero IDs, got %v and %v", first.ID, second.ID)
	}
	if first.ID == second.ID {
		t.Fatalf("expected distinct IDs, got %v twice", first.ID)
	}
}

// helpers
func testingWorkoutSessionHandlerSetup(t *testing.T) WorkoutSessionHandlerFixture {
	t.Helper()
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)
	token := testingCreateJWT(t, cfg, user.ID)
	return WorkoutSessionHandlerFixture{
		ctx:   context.Background(),
		cfg:   cfg,
		user:  user,
		token: token,
	}
}

type WorkoutSessionHandlerFixture struct {
	ctx   context.Context
	cfg   *apiConfig
	user  database.User
	token string
}
type countResponse struct {
	Count int64 `json:"count"`
}

func TestUpdateWorkoutSession_RejectsNonOwner(t *testing.T) {
	cfg := newTestAPIConfig(t)
	owner := createTestUser(t, cfg)
	other := createTestUser(t, cfg)
	session := createTestWorkoutSession(t, cfg, owner.ID)

	rows, err := cfg.db.UpdateWorkoutSession(context.Background(), database.UpdateWorkoutSessionParams{
		WorkoutDate: session.WorkoutDate,
		Description: sql.NullString{},
		Notes:       sql.NullString{},
		ID:          session.ID,
		UserID:      other.ID,
	})
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if rows != 0 {
		t.Fatalf("expected non-owner update to affect 0 rows, got %d", rows)
	}
}
func TestHandlerGetAllMyWorkoutSessions_KeysetPagination(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	now := time.Now().UTC()
	oldest := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, now.Add(-3*time.Hour))
	middle := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, now.Add(-2*time.Hour))
	newest := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, now.Add(-1*time.Hour))

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/me?limit=2", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetAllMyWorkoutSessions), req)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
	}

	page1 := testingDecodeJSONResponse[cursorPage[workoutSessions]](t, rr)
	if len(page1.Items) != 2 {
		t.Fatalf("expected 2 items on page 1, got %d", len(page1.Items))
	}
	if !page1.HasMore {
		t.Fatalf("expected has_more on page 1")
	}
	if page1.NextCursor == nil {
		t.Fatalf("expected next_cursor on page 1")
	}
	if page1.Items[0].ID != newest.ID || page1.Items[1].ID != middle.ID {
		t.Fatalf("unexpected page 1 order")
	}

	req2 := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/me?limit=2&cursor="+*page1.NextCursor, nil, x.token)
	rr2 := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetAllMyWorkoutSessions), req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr2.Code, rr2.Body.String())
	}

	page2 := testingDecodeJSONResponse[cursorPage[workoutSessions]](t, rr2)
	if len(page2.Items) != 1 || page2.Items[0].ID != oldest.ID {
		t.Fatalf("expected oldest session on page 2")
	}
	if page2.HasMore {
		t.Errorf("expected has_more false on page 2")
	}
	if page2.NextCursor != nil {
		t.Errorf("expected no next_cursor on page 2")
	}
}

func TestHandlerGetAllMyWorkoutSessions_KeysetSameDate(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	date := time.Now().UTC().Add(-time.Hour)
	first := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, date)
	second := createTestWorkoutSessionWithDate(t, x.cfg, x.user.ID, date)

	seen := map[uuid.UUID]bool{}
	cursor := ""
	for i := 0; i < 5; i++ {
		path := "/api/v1/workout_sessions/me?limit=1"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		req := testingCreateAuthenticatedJSONRequest(http.MethodGet, path, nil, x.token)
		rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetAllMyWorkoutSessions), req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rr.Code, rr.Body.String())
		}

		page := testingDecodeJSONResponse[cursorPage[workoutSessions]](t, rr)
		for _, item := range page.Items {
			seen[item.ID] = true
		}
		if !page.HasMore {
			break
		}
		if page.NextCursor == nil {
			t.Fatalf("expected next_cursor while has_more is true")
		}
		cursor = *page.NextCursor
	}

	if !seen[first.ID] || !seen[second.ID] {
		t.Errorf("expected both same-date sessions, saw %v", seen)
	}
	if len(seen) != 2 {
		t.Errorf("expected exactly 2 unique sessions, got %d", len(seen))
	}
}

func TestHandlerGetAllMyWorkoutSessions_InvalidCursor(t *testing.T) {
	x := testingWorkoutSessionHandlerSetup(t)

	req := testingCreateAuthenticatedJSONRequest(http.MethodGet, "/api/v1/workout_sessions/me?cursor=not-a-cursor", nil, x.token)
	rr := testingExecuteRequest(http.HandlerFunc(x.cfg.handlerGetAllMyWorkoutSessions), req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rr.Code, rr.Body.String())
	}
}

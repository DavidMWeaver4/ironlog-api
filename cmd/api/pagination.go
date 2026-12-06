package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const (
	defaultPageLimit = 50
	maxPageLimit     = 200
)

var errInvalidCursor = errors.New("invalid cursor")

type cursorPage[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor,omitempty"`
	HasMore    bool    `json:"has_more"`
}

type sessionCursor struct {
	WorkoutDate time.Time `json:"d"`
	ID          uuid.UUID `json:"i"`
}

type offsetPage[T any] struct {
	Items  []T   `json:"items"`
	Limit  int64 `json:"limit"`
	Offset int64 `json:"offset"`
}

func parsePagination(r *http.Request) (int64, int64, error) {
	limit := int64(defaultPageLimit)
	offset := int64(0)

	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 || v > maxPageLimit {
			return 0, 0, fmt.Errorf("limit must be between 1 and %d", maxPageLimit)
		}
		limit = v
	}
	if raw := r.URL.Query().Get("offset"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v < 0 {
			return 0, 0, fmt.Errorf("offset must be zero or greater")
		}
		offset = v
	}
	return limit, offset, nil
}

func newOffsetPage[T any](items []T, limit, offset int64) offsetPage[T] {
	if items == nil {
		items = []T{}
	}
	return offsetPage[T]{Items: items, Limit: limit, Offset: offset}
}

func firstPageCursor() (time.Time, uuid.UUID) {
	return time.Date(9999, 12, 31, 23, 59, 59, 999999999, time.UTC), uuid.Max
}

func parseSessionCursor(r *http.Request) (time.Time, uuid.UUID, error) {
	raw := r.URL.Query().Get("cursor")
	if raw == "" {
		date, id := firstPageCursor()
		return date, id, nil
	}

	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return time.Time{}, uuid.Nil, errInvalidCursor
	}

	var cursor sessionCursor
	if err := json.Unmarshal(decoded, &cursor); err != nil {
		return time.Time{}, uuid.Nil, errInvalidCursor
	}
	if cursor.WorkoutDate.IsZero() || cursor.ID == uuid.Nil {
		return time.Time{}, uuid.Nil, errInvalidCursor
	}

	return cursor.WorkoutDate.UTC(), cursor.ID, nil
}

func encodeSessionCursor(date time.Time, id uuid.UUID) string {
	raw, err := json.Marshal(sessionCursor{WorkoutDate: date.UTC(), ID: id})
	if err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

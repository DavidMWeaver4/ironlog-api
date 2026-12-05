package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DavidMWeaver4/ironlog-api/internal/auth"
)

func TestDeleteExpiredRefreshTokens(t *testing.T) {
	cfg := newTestAPIConfig(t)
	user := createTestUser(t, cfg)

	expiredRaw := createTestExpiredRefreshToken(t, cfg, user.ID)
	activeRaw := createTestRefreshToken(t, cfg, user.ID)

	deleted, err := cfg.db.DeleteExpiredRefreshTokens(context.Background())
	if err != nil {
		t.Fatalf("failed to delete expired refresh tokens: %v", err)
	}
	if deleted < 1 {
		t.Fatalf("expected at least one expired token deleted, got %d", deleted)
	}

	if _, err := cfg.db.GetRefreshToken(context.Background(), auth.HashToken(expiredRaw)); !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected expired token to be gone, got err=%v", err)
	}
	if _, err := cfg.db.GetRefreshToken(context.Background(), auth.HashToken(activeRaw)); err != nil {
		t.Errorf("expected active token to remain, got err=%v", err)
	}
}

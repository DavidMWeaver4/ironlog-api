package main

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

const (
	devJWTSecret = "yVTDARmVD4TMfYTg1kWWtbjwxyVB8wXafOogY+IHrC0" // #nosec G101 -- development-only fallback

	minJWTSecretLength = 32
)

func resolveJWTSecret(secret, platform string) (string, error) {
	if secret == "" {
		if platform == "dev" {
			return devJWTSecret, nil
		}
		return "", fmt.Errorf("JWT_SECRET must be set when PLATFORM is %q", platform)
	}
	if len(secret) < minJWTSecretLength {
		return "", fmt.Errorf("JWT_SECRET must be at least %d characters", minJWTSecretLength)
	}
	return secret, nil
}

func resolveAdminUserIDs(raw string) (map[uuid.UUID]struct{}, error) {
	ids := make(map[uuid.UUID]struct{})
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := uuid.Parse(part)
		if err != nil {
			return nil, fmt.Errorf("invalid ADMIN_USER_IDS entry %q: %w", part, err)
		}
		ids[id] = struct{}{}
	}
	return ids, nil
}

func resolveTrustProxy(raw string) (bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false, nil
	}

	trust, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("invalid TRUST_PROXY %q: %w", raw, err)
	}
	return trust, nil
}

func resolveLogLevel(raw string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid LOG_LEVEL %q: want debug, info, warn, or error", raw)
	}
}

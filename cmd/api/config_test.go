package main

import (
	"log/slog"
	"testing"

	"github.com/google/uuid"
)

func TestResolveJWTSecret_DevFallback(t *testing.T) {
	got, err := resolveJWTSecret("", "dev")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != devJWTSecret {
		t.Errorf("expected dev fallback secret, got %q", got)
	}
}

func TestResolveJWTSecret_MissingOutsideDev(t *testing.T) {
	if _, err := resolveJWTSecret("", "docker"); err == nil {
		t.Fatal("expected error when JWT_SECRET is missing outside dev")
	}
}

func TestResolveJWTSecret_TooShort(t *testing.T) {
	if _, err := resolveJWTSecret("too-short", "dev"); err == nil {
		t.Fatal("expected error for short JWT_SECRET")
	}
}

func TestResolveJWTSecret_Valid(t *testing.T) {
	want := "0123456789abcdef0123456789abcdef"
	got, err := resolveJWTSecret(want, "docker")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
func TestResolveAdminUserIDs_Empty(t *testing.T) {
	got, err := resolveAdminUserIDs("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected no admin IDs, got %d", len(got))
	}
}

func TestResolveAdminUserIDs_Valid(t *testing.T) {
	first := uuid.New()
	second := uuid.New()

	got, err := resolveAdminUserIDs(" " + first.String() + " , " + second.String() + " ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 admin IDs, got %d", len(got))
	}
	if _, ok := got[first]; !ok {
		t.Errorf("expected %v to be an admin", first)
	}
	if _, ok := got[second]; !ok {
		t.Errorf("expected %v to be an admin", second)
	}
}

func TestResolveAdminUserIDs_Invalid(t *testing.T) {
	if _, err := resolveAdminUserIDs("not-a-uuid"); err == nil {
		t.Fatal("expected error for invalid admin user ID")
	}
}
func TestResolveTrustProxy(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    bool
		wantErr bool
	}{
		{name: "empty", raw: "", want: false},
		{name: "true", raw: "true", want: true},
		{name: "false", raw: "false", want: false},
		{name: "whitespace", raw: " true ", want: true},
		{name: "invalid", raw: "yes", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveTrustProxy(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
func TestResolveLogLevel(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    slog.Level
		wantErr bool
	}{
		{name: "default", raw: "", want: slog.LevelInfo},
		{name: "debug", raw: "debug", want: slog.LevelDebug},
		{name: "info mixed case", raw: "INFO", want: slog.LevelInfo},
		{name: "warn", raw: "warn", want: slog.LevelWarn},
		{name: "warning alias", raw: " warning ", want: slog.LevelWarn},
		{name: "error", raw: "error", want: slog.LevelError},
		{name: "invalid", raw: "verbose", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := resolveLogLevel(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

package auth

import (
	"encoding/hex"
	"net/http"
	"testing"
)

func TestMakeRefreshToken(t *testing.T) {
	token, err := MakeRefreshToken()
	if err != nil {
		t.Fatalf("MakeRefreshToken returned error: %v", err)
	}
	if len(token) != 64 {
		t.Fatalf("expected 64 hex characters, got %d", len(token))
	}
	if _, err := hex.DecodeString(token); err != nil {
		t.Fatalf("expected valid hex token, got error: %v", err)
	}

	second, err := MakeRefreshToken()
	if err != nil {
		t.Fatalf("MakeRefreshToken returned error: %v", err)
	}
	if token == second {
		t.Fatal("expected refresh tokens to be unique")
	}
}

func TestGetAPIKey_Valid(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "ApiKey my-api-key")

	got, err := GetAPIKey(headers)
	if err != nil {
		t.Fatalf("GetAPIKey returned error: %v", err)
	}
	if got != "my-api-key" {
		t.Errorf("expected %q, got %q", "my-api-key", got)
	}
}

func TestGetAPIKey_Missing(t *testing.T) {
	_, err := GetAPIKey(http.Header{})
	if err == nil {
		t.Fatal("expected error for missing authorization header")
	}
}

func TestGetAPIKey_InvalidFormat(t *testing.T) {
	headers := http.Header{}
	headers.Set("Authorization", "Bearer my-api-key")

	_, err := GetAPIKey(headers)
	if err == nil {
		t.Fatal("expected error for invalid authorization format")
	}
}

func TestHashToken(t *testing.T) {
	first := HashToken("token-value")
	if len(first) != 64 {
		t.Fatalf("expected 64 hex characters, got %d", len(first))
	}
	if first != HashToken("token-value") {
		t.Fatal("expected HashToken to be deterministic")
	}
	if first == HashToken("other-value") {
		t.Fatal("expected different inputs to produce different hashes")
	}
}

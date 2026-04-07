package auth

import (
	"testing"
	"time"
)

func TestJWTRoundTrip(t *testing.T) {
	secret := "test-secret-key-at-least-32-bytes!"
	j := NewJWTService(secret, 15*time.Minute)

	token, err := j.GenerateAccessToken("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	claims, err := j.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("ValidateAccessToken failed: %v", err)
	}

	if claims.UserID != "user-123" {
		t.Errorf("expected UserID user-123, got %s", claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected Email test@example.com, got %s", claims.Email)
	}
}

func TestJWTExpired(t *testing.T) {
	secret := "test-secret-key-at-least-32-bytes!"
	j := NewJWTService(secret, -1*time.Minute)

	token, err := j.GenerateAccessToken("user-123", "test@example.com")
	if err != nil {
		t.Fatalf("GenerateAccessToken failed: %v", err)
	}

	_, err = j.ValidateAccessToken(token)
	if err == nil {
		t.Error("expected error for expired token")
	}
}

package utils

import (
	"testing"
	"time"
)

func TestGenerateAndVerifyJWT(t *testing.T) {
	secret := "test-secret-key-123"
	token, err := GenerateJWT(42, "user@example.com", true, secret, 1*time.Hour)
	if err != nil {
		t.Fatalf("unexpected error generating token: %v", err)
	}

	if token == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := VerifyJWT(token, secret)
	if err != nil {
		t.Fatalf("unexpected error verifying token: %v", err)
	}

	if claims.UserID != 42 {
		t.Errorf("expected UserID 42, got %d", claims.UserID)
	}

	if claims.Email != "user@example.com" {
		t.Errorf("expected email 'user@example.com', got %s", claims.Email)
	}

	if !claims.IsShopOwner {
		t.Errorf("expected IsShopOwner to be true")
	}
}

func TestVerifyJWTWrongSecret(t *testing.T) {
	secret := "secret-one"
	token, err := GenerateJWT(1, "test@test.com", false, secret, 1*time.Hour)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	_, err = VerifyJWT(token, "wrong-secret")
	if err == nil {
		t.Fatal("expected error with wrong secret, got nil")
	}
}

func TestVerifyJWTExpired(t *testing.T) {
	secret := "test-secret"
	// Generate an already expired token (-1 second)
	token, err := GenerateJWT(1, "test@test.com", false, secret, -1*time.Second)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	_, err = VerifyJWT(token, secret)
	if err != ErrTokenExpired {
		t.Fatalf("expected ErrTokenExpired, got %v", err)
	}
}

func TestVerifyJWTInvalidFormat(t *testing.T) {
	_, err := VerifyJWT("not.a.valid.jwt.token", "secret")
	if err != ErrInvalidToken {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

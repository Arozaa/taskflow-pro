package token_test

import (
	"testing"
	"time"

	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
)

func newTestManager() *token.Manager {
	return token.NewManager("super-secret-test-key-32-bytes!!", 15*time.Minute, 7*24*time.Hour)
}

func TestGenerateAndValidateAccessToken(t *testing.T) {
	mgr := newTestManager()

	pair, err := mgr.GenerateTokenPair("user-123", "test@example.com", "user")
	if err != nil {
		t.Fatalf("expected no error generating token pair, got: %v", err)
	}

	if pair.AccessToken == "" {
		t.Fatal("expected non-empty access token")
	}
	if pair.RefreshToken == "" {
		t.Fatal("expected non-empty refresh token")
	}

	// Validate the access token we just generated
	claims, err := mgr.ValidateAccessToken(pair.AccessToken)
	if err != nil {
		t.Fatalf("expected valid token, got error: %v", err)
	}

	if claims.UserID != "user-123" {
		t.Errorf("expected UserID %q, got %q", "user-123", claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected Email %q, got %q", "test@example.com", claims.Email)
	}
	if claims.PlatformRole != "user" {
		t.Errorf("expected Role %q, got %q", "user", claims.PlatformRole)
	}
}

func TestValidateExpiredToken(t *testing.T) {
	// Create a manager with a 1 nanosecond TTL — token expires immediately
	mgr := token.NewManager("super-secret-test-key-32-bytes!!", time.Nanosecond, time.Hour)

	pair, err := mgr.GenerateTokenPair("user-123", "test@example.com", "user")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Sleep long enough for the token to expire
	time.Sleep(time.Millisecond * 10)

	_, err = mgr.ValidateAccessToken(pair.AccessToken)
	if err != token.ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got: %v", err)
	}
}

func TestValidateInvalidToken(t *testing.T) {
	mgr := newTestManager()

	_, err := mgr.ValidateAccessToken("not.a.valid.token")
	if err != token.ErrTokenInvalid {
		t.Errorf("expected ErrTokenInvalid, got: %v", err)
	}
}

func TestHashToken(t *testing.T) {
	plaintext := "my-refresh-token"
	hash1 := token.HashToken(plaintext)
	hash2 := token.HashToken(plaintext)

	// Same input must always produce same hash (deterministic)
	if hash1 != hash2 {
		t.Error("HashToken should be deterministic")
	}

	// Hash must not equal plaintext
	if hash1 == plaintext {
		t.Error("hash should not equal plaintext")
	}

	// SHA-256 hex = 64 chars
	if len(hash1) != 64 {
		t.Errorf("expected 64-char hex hash, got length %d", len(hash1))
	}
}

func TestRefreshTokensAreDifferentEachCall(t *testing.T) {
	mgr := newTestManager()

	pair1, _ := mgr.GenerateTokenPair("user-123", "a@b.com", "user")
	pair2, _ := mgr.GenerateTokenPair("user-123", "a@b.com", "user")

	// Refresh tokens are random — they must never repeat
	if pair1.RefreshToken == pair2.RefreshToken {
		t.Error("refresh tokens should be unique per call")
	}
}

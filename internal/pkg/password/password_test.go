package password_test

import (
	"testing"

	"github.com/Arozaa/taskflow-pro/internal/pkg/password"
)

func TestHashAndVerify(t *testing.T) {
	plaintext := "securePassword123!"

	hash, err := password.Hash(plaintext)
	if err != nil {
		t.Fatalf("Hash() returned unexpected error: %v", err)
	}

	if hash == "" {
		t.Fatal("expected non-empty hash")
	}

	// Hash must not be the same as the plaintext
	if hash == plaintext {
		t.Error("hash should not equal plaintext")
	}

	// Verification with correct password must succeed
	if err := password.Verify(plaintext, hash); err != nil {
		t.Errorf("Verify() with correct password returned error: %v", err)
	}
}

func TestVerifyWrongPassword(t *testing.T) {
	hash, _ := password.Hash("correctPassword")

	err := password.Verify("wrongPassword", hash)
	if err == nil {
		t.Error("Verify() with wrong password should return error")
	}
}

func TestHashIsNonDeterministic(t *testing.T) {
	// bcrypt uses random salt — two hashes of the same password must differ
	hash1, _ := password.Hash("samePassword")
	hash2, _ := password.Hash("samePassword")

	if hash1 == hash2 {
		t.Error("bcrypt hashes should be non-deterministic (different salts)")
	}

	// But both must verify correctly
	if err := password.Verify("samePassword", hash1); err != nil {
		t.Errorf("hash1 verification failed: %v", err)
	}
	if err := password.Verify("samePassword", hash2); err != nil {
		t.Errorf("hash2 verification failed: %v", err)
	}
}

// Package password provides secure password hashing using bcrypt.
//
// Why bcrypt over SHA-256?
// SHA-256 is a fast hash — designed to be fast. That's bad for passwords
// because attackers can run billions of guesses per second on a GPU.
// bcrypt is intentionally slow. Cost 12 means ~250ms per hash, which is
// fine for login (human doesn't notice) but devastating for brute force.
//
// Why not argon2id?
// argon2id is technically superior but bcrypt is the industry standard
// for Go backends. It's in the standard library (golang.org/x/crypto),
// well-understood, and battle-tested. Use argon2id for greenfield systems.
package password

import (
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

// Hash returns a bcrypt hash of the plaintext password.
// Cost 12 is a good default as of 2024 — increase it as hardware gets faster.
func Hash(plaintext string) (string, error) {
	// bcrypt.GenerateFromPassword truncates passwords at 72 bytes.
	// For longer passwords, consider pre-hashing with SHA-256 first.
	// For this project, 72 bytes is acceptable.
	bytes, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// Verify compares a plaintext password against a stored hash.
// Returns nil if they match, non-nil error if they don't.
// This is a constant-time comparison — safe against timing attacks.
func Verify(plaintext, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plaintext))
}

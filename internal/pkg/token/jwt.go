// Package token handles JWT creation and validation.
//
// We use HS256 (HMAC-SHA256) here for simplicity.
// In production with multiple services, switch to RS256 (RSA) so the
// private key stays in the auth service and other services only need
// the public key to verify tokens.
//
// JWT structure:
//   Header: {"alg": "HS256", "typ": "JWT"}
//   Payload: {"sub": user_id, "role": "user", "jti": uuid, "exp": timestamp}
//   Signature: HMAC-SHA256(base64(header) + "." + base64(payload), secret)
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims is our custom JWT payload. Embedding jwt.RegisteredClaims gives
// us standard fields (Sub, ExpiresAt, IssuedAt, etc.) for free.
type Claims struct {
	jwt.RegisteredClaims
	UserID       string `json:"uid"`
	Email        string `json:"email"`
	PlatformRole string `json:"role"`
}

// TokenPair holds both tokens returned after authentication.
type TokenPair struct {
	AccessToken  string
	RefreshToken string // plaintext — we hash it before storing in DB
}

// Manager handles token generation and validation.
// It's a struct (not a package-level function) so it can be injected
// and mocked in tests.
type Manager struct {
	secret          []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

// NewManager creates a token manager with the given configuration.
func NewManager(secret string, accessTTL, refreshTTL time.Duration) *Manager {
	return &Manager{
		secret:          []byte(secret),
		accessTokenTTL:  accessTTL,
		refreshTokenTTL: refreshTTL,
	}
}

// GenerateTokenPair creates a new access + refresh token pair for a user.
// The refresh token is a cryptographically random opaque string — NOT a JWT.
// Opaque refresh tokens are simpler to revoke (just delete from DB).
func (m *Manager) GenerateTokenPair(userID, email, role string) (*TokenPair, error) {
	accessToken, err := m.generateAccessToken(userID, email, role)
	if err != nil {
		return nil, fmt.Errorf("generating access token: %w", err)
	}

	refreshToken, err := generateOpaqueToken()
	if err != nil {
		return nil, fmt.Errorf("generating refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// generateAccessToken creates a signed JWT for the given user.
func (m *Manager) generateAccessToken(userID, email, role string) (string, error) {
	now := time.Now()

	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			// jti (JWT ID) is unique per token — used for blacklisting on logout
			ID:        uuid.New().String(),
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
		UserID:       userID,
		Email:        email,
		PlatformRole: role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ValidateAccessToken parses and validates a JWT string.
// Returns the claims on success, an error on any validation failure.
func (m *Manager) ValidateAccessToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&Claims{},
		// keyFunc is called with the parsed (but not yet verified) token.
		// We verify the algorithm here to prevent "alg: none" attacks.
		func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}

	return claims, nil
}

// AccessTokenTTL returns the configured TTL for access tokens.
// Used by the logout handler to set the blacklist TTL in Redis.
func (m *Manager) AccessTokenTTL() time.Duration {
	return m.accessTokenTTL
}

// RefreshTokenTTL returns the configured TTL for refresh tokens.
func (m *Manager) RefreshTokenTTL() time.Duration {
	return m.refreshTokenTTL
}

// generateOpaqueToken creates a 32-byte cryptographically secure random token
// and returns it as a hex string (64 chars).
func generateOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashToken creates a SHA-256 hash of the plaintext token for storage.
// We store hashes so a DB leak doesn't expose usable tokens.
func HashToken(plaintext string) string {
	h := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(h[:])
}

// Sentinel errors for type-checking in middleware.
var (
	ErrTokenExpired = errors.New("token expired")
	ErrTokenInvalid = errors.New("token invalid")
)

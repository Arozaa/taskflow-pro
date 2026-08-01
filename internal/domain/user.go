package domain

import (
	"time"

	"github.com/google/uuid"
)

// PlatformRole is the user's role on the entire platform.
// This is separate from workspace-level and project-level roles.
type PlatformRole string

const (
	PlatformRoleAdmin PlatformRole = "admin"
	PlatformRoleUser  PlatformRole = "user"
)

// User is the core identity entity. A user exists independently of any
// workspace — they can belong to many workspaces simultaneously.
type User struct {
	ID           uuid.UUID    `json:"id"`
	Email        string       `json:"email"`
	Username     string       `json:"username"`
	PasswordHash string       `json:"-"` // NEVER serialised to JSON
	FullName     string       `json:"full_name"`
	AvatarURL    string       `json:"avatar_url,omitempty"`
	IsVerified   bool         `json:"is_verified"`
	PlatformRole PlatformRole `json:"platform_role"`
	LastLoginAt  *time.Time   `json:"last_login_at,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    *time.Time   `json:"deleted_at,omitempty"`
}

// RefreshToken represents a stored refresh token.
// We store the HASH of the token, never the plaintext.
// This limits damage if the token table is compromised.
type RefreshToken struct {
	ID        uuid.UUID  `json:"id"`
	UserID    uuid.UUID  `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	IsRevoked bool       `json:"is_revoked"`
	CreatedAt time.Time  `json:"created_at"`
}

package domain

import (
	"time"

	"github.com/google/uuid"
)

// WorkspacePlan controls feature limits (e.g., max members, storage).
type WorkspacePlan string

const (
	PlanFree       WorkspacePlan = "free"
	PlanPro        WorkspacePlan = "pro"
	PlanEnterprise WorkspacePlan = "enterprise"
)

// WorkspaceRole is the user's role within a specific workspace.
// owner > admin > member > viewer (decreasing permissions)
type WorkspaceRole string

const (
	WorkspaceRoleOwner  WorkspaceRole = "owner"
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleMember WorkspaceRole = "member"
	WorkspaceRoleViewer WorkspaceRole = "viewer"
)

// Workspace is the top-level tenant boundary.
// Every project, task, and member belongs to exactly one workspace.
// The slug is the human-readable URL identifier (e.g., "acme-corp").
type Workspace struct {
	ID          uuid.UUID     `json:"id"`
	Name        string        `json:"name"`
	Slug        string        `json:"slug"`
	Description string        `json:"description,omitempty"`
	OwnerID     uuid.UUID     `json:"owner_id"`
	Plan        WorkspacePlan `json:"plan"`
	LogoURL     string        `json:"logo_url,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	DeletedAt   *time.Time    `json:"deleted_at,omitempty"`
}

// WorkspaceMember is the join between a User and a Workspace with a role.
type WorkspaceMember struct {
	ID          uuid.UUID     `json:"id"`
	WorkspaceID uuid.UUID     `json:"workspace_id"`
	UserID      uuid.UUID     `json:"user_id"`
	Role        WorkspaceRole `json:"role"`
	InvitedBy   uuid.UUID     `json:"invited_by"`
	JoinedAt    time.Time     `json:"joined_at"`
	CreatedAt   time.Time     `json:"created_at"`
	// Populated via JOIN — not a DB column
	User *User `json:"user,omitempty"`
}

// CanManageMembers returns true if the role can invite or remove members.
func (r WorkspaceRole) CanManageMembers() bool {
	return r == WorkspaceRoleOwner || r == WorkspaceRoleAdmin
}

// CanManageProjects returns true if the role can create/archive projects.
func (r WorkspaceRole) CanManageProjects() bool {
	return r == WorkspaceRoleOwner || r == WorkspaceRoleAdmin || r == WorkspaceRoleMember
}

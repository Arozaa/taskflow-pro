package dto

// CreateWorkspaceRequest is the payload for POST /workspaces
type CreateWorkspaceRequest struct {
	Name        string `json:"name"        validate:"required,min=2,max=100"`
	Slug        string `json:"slug"        validate:"required,min=2,max=50,lowercase,alphanum_dash"`
	Description string `json:"description" validate:"omitempty,max=500"`
}

// UpdateWorkspaceRequest is the payload for PATCH /workspaces/:slug
type UpdateWorkspaceRequest struct {
	Name        string `json:"name"        validate:"omitempty,min=2,max=100"`
	Description string `json:"description" validate:"omitempty,max=500"`
	LogoURL     string `json:"logo_url"    validate:"omitempty,url"`
}

// InviteMemberRequest is the payload for POST /workspaces/:slug/members/invite
type InviteMemberRequest struct {
	Email string `json:"email" validate:"required,email"`
	Role  string `json:"role"  validate:"required,oneof=admin member viewer"`
}

// UpdateMemberRoleRequest is the payload for PATCH /workspaces/:slug/members/:userId
type UpdateMemberRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=admin member viewer"`
}

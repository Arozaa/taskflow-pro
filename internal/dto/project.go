package dto

import "time"

// CreateProjectRequest is the payload for POST /workspaces/:slug/projects
type CreateProjectRequest struct {
	Name        string     `json:"name"        validate:"required,min=2,max=100"`
	Description string     `json:"description" validate:"omitempty,max=1000"`
	Visibility  string     `json:"visibility"  validate:"required,oneof=public private"`
	DueDate     *time.Time `json:"due_date"    validate:"omitempty"`
}

// UpdateProjectRequest is the payload for PATCH /workspaces/:slug/projects/:id
type UpdateProjectRequest struct {
	Name        string     `json:"name"        validate:"omitempty,min=2,max=100"`
	Description string     `json:"description" validate:"omitempty,max=1000"`
	Status      string     `json:"status"      validate:"omitempty,oneof=active archived on_hold"`
	Visibility  string     `json:"visibility"  validate:"omitempty,oneof=public private"`
	DueDate     *time.Time `json:"due_date"    validate:"omitempty"`
}

// ProjectListQuery are the query parameters for GET /workspaces/:slug/projects
type ProjectListQuery struct {
	Search string `query:"search"`
	Status string `query:"status" validate:"omitempty,oneof=active archived on_hold"`
	SortBy string `query:"sort_by" validate:"omitempty,oneof=name created_at due_date"`
	SortDir string `query:"sort_dir" validate:"omitempty,oneof=asc desc"`
	Page   int    `query:"page"    validate:"omitempty,min=1"`
	Limit  int    `query:"limit"   validate:"omitempty,min=1,max=100"`
}

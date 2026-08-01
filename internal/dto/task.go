package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateTaskRequest is the payload for POST /workspaces/:slug/projects/:id/tasks
type CreateTaskRequest struct {
	Title          string     `json:"title"           validate:"required,min=1,max=255"`
	Description    string     `json:"description"     validate:"omitempty,max=10000"`
	Priority       string     `json:"priority"        validate:"omitempty,oneof=none low medium high urgent"`
	AssigneeID     *uuid.UUID `json:"assignee_id"     validate:"omitempty"`
	ParentTaskID   *uuid.UUID `json:"parent_task_id"  validate:"omitempty"`
	DueDate        *time.Time `json:"due_date"        validate:"omitempty"`
	EstimatedHours float64    `json:"estimated_hours" validate:"omitempty,min=0"`
	LabelIDs       []uuid.UUID `json:"label_ids"      validate:"omitempty"`
}

// UpdateTaskRequest is the payload for PATCH /workspaces/:slug/tasks/:taskId
type UpdateTaskRequest struct {
	Title          string     `json:"title"           validate:"omitempty,min=1,max=255"`
	Description    string     `json:"description"     validate:"omitempty,max=10000"`
	Priority       string     `json:"priority"        validate:"omitempty,oneof=none low medium high urgent"`
	AssigneeID     *uuid.UUID `json:"assignee_id"     validate:"omitempty"`
	DueDate        *time.Time `json:"due_date"        validate:"omitempty"`
	EstimatedHours float64    `json:"estimated_hours" validate:"omitempty,min=0"`
	LabelIDs       []uuid.UUID `json:"label_ids"      validate:"omitempty"`
}

// MoveTaskRequest is the payload for POST .../tasks/:taskId/move
type MoveTaskRequest struct {
	Status string `json:"status" validate:"required,oneof=backlog todo in_progress in_review done cancelled"`
}

// AssignTaskRequest is the payload for POST .../tasks/:taskId/assign
type AssignTaskRequest struct {
	AssigneeID *uuid.UUID `json:"assignee_id"` // nil = unassign
}

// TaskListQuery are the query parameters for GET .../projects/:id/tasks
type TaskListQuery struct {
	Search   string `query:"search"`
	Status   string `query:"status"   validate:"omitempty,oneof=backlog todo in_progress in_review done cancelled"`
	Priority string `query:"priority" validate:"omitempty,oneof=none low medium high urgent"`
	Assignee string `query:"assignee"`
	SortBy   string `query:"sort_by"  validate:"omitempty,oneof=title created_at due_date priority position"`
	SortDir  string `query:"sort_dir" validate:"omitempty,oneof=asc desc"`
	Page     int    `query:"page"     validate:"omitempty,min=1"`
	Limit    int    `query:"limit"    validate:"omitempty,min=1,max=100"`
}

// CreateCommentRequest is the payload for POST .../tasks/:taskId/comments
type CreateCommentRequest struct {
	Body string `json:"body" validate:"required,min=1,max=10000"`
}

// UpdateCommentRequest is the payload for PATCH .../comments/:id
type UpdateCommentRequest struct {
	Body string `json:"body" validate:"required,min=1,max=10000"`
}

// CreateTimeLogRequest is the payload for POST .../tasks/:taskId/time-logs
type CreateTimeLogRequest struct {
	Description     string    `json:"description"      validate:"omitempty,max=500"`
	LoggedAt        time.Time `json:"logged_at"        validate:"required"`
	DurationMinutes int       `json:"duration_minutes" validate:"required,min=1,max=1440"`
}

// CreateLabelRequest is the payload for POST /workspaces/:slug/labels
type CreateLabelRequest struct {
	Name  string `json:"name"  validate:"required,min=1,max=50"`
	Color string `json:"color" validate:"required,hexcolor"`
}

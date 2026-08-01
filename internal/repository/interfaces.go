// Package repository defines the data access interfaces.
// Services depend on THESE interfaces — never on concrete implementations.
// This is the Dependency Inversion Principle from SOLID.
package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

// UserRepository defines all user-related data operations.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, params pagination.Params) ([]domain.User, int64, error)
}

// RefreshTokenRepository manages refresh token storage.
type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	GetByHash(ctx context.Context, hash string) (*domain.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
	DeleteExpired(ctx context.Context) error
}

// WorkspaceRepository manages workspace CRUD and membership.
type WorkspaceRepository interface {
	Create(ctx context.Context, ws *domain.Workspace) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Workspace, error)
	GetBySlug(ctx context.Context, slug string) (*domain.Workspace, error)
	Update(ctx context.Context, ws *domain.Workspace) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	ListForUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]domain.Workspace, int64, error)

	// Member operations
	AddMember(ctx context.Context, member *domain.WorkspaceMember) error
	GetMember(ctx context.Context, workspaceID, userID uuid.UUID) (*domain.WorkspaceMember, error)
	UpdateMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role domain.WorkspaceRole) error
	RemoveMember(ctx context.Context, workspaceID, userID uuid.UUID) error
	ListMembers(ctx context.Context, workspaceID uuid.UUID, params pagination.Params) ([]domain.WorkspaceMember, int64, error)
}

// ProjectRepository manages project CRUD and membership.
type ProjectRepository interface {
	Create(ctx context.Context, project *domain.Project) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	Update(ctx context.Context, project *domain.Project) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, workspaceID uuid.UUID, query dto.ProjectListQuery, params pagination.Params) ([]domain.Project, int64, error)

	// Member operations
	AddMember(ctx context.Context, member *domain.ProjectMember) error
	GetMember(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectMember, error)
	RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error
	ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.ProjectMember, error)
}

// TaskRepository manages task CRUD, comments, labels, and time logs.
type TaskRepository interface {
	Create(ctx context.Context, task *domain.Task) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	Update(ctx context.Context, task *domain.Task) error
	SoftDelete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, projectID uuid.UUID, query dto.TaskListQuery, params pagination.Params) ([]domain.Task, int64, error)
	GetMaxPosition(ctx context.Context, projectID uuid.UUID) (float64, error)

	// Labels
	SetLabels(ctx context.Context, taskID uuid.UUID, labelIDs []uuid.UUID) error

	// Comments
	CreateComment(ctx context.Context, comment *domain.Comment) error
	GetComment(ctx context.Context, id uuid.UUID) (*domain.Comment, error)
	UpdateComment(ctx context.Context, comment *domain.Comment) error
	DeleteComment(ctx context.Context, id uuid.UUID) error
	ListComments(ctx context.Context, taskID uuid.UUID, params pagination.Params) ([]domain.Comment, int64, error)

	// Time logs
	CreateTimeLog(ctx context.Context, log *domain.TimeLog) error
	ListTimeLogs(ctx context.Context, taskID uuid.UUID) ([]domain.TimeLog, error)
	DeleteTimeLog(ctx context.Context, id uuid.UUID) error
}

// LabelRepository manages workspace labels.
type LabelRepository interface {
	Create(ctx context.Context, label *domain.Label) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Label, error)
	Update(ctx context.Context, label *domain.Label) error
	Delete(ctx context.Context, id uuid.UUID) error
	ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]domain.Label, error)
}

// ActivityRepository records audit trail entries.
type ActivityRepository interface {
	Create(ctx context.Context, log *domain.ActivityLog) error
	List(ctx context.Context, workspaceID uuid.UUID, params pagination.Params) ([]domain.ActivityLog, int64, error)
	ListForEntity(ctx context.Context, entityType string, entityID uuid.UUID, params pagination.Params) ([]domain.ActivityLog, int64, error)
}

// NotificationRepository manages user notifications.
type NotificationRepository interface {
	Create(ctx context.Context, n *domain.Notification) error
	List(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]domain.Notification, int64, error)
	MarkRead(ctx context.Context, id, userID uuid.UUID) error
	MarkAllRead(ctx context.Context, userID uuid.UUID) error
}

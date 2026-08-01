package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

type projectModel struct {
	ID          uuid.UUID  `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID  `gorm:"type:uuid;not null"`
	Name        string     `gorm:"not null"`
	Description string
	Status      string     `gorm:"default:active"`
	Visibility  string     `gorm:"default:public"`
	OwnerID     uuid.UUID  `gorm:"type:uuid;not null"`
	DueDate     *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index"`
}

func (projectModel) TableName() string { return "projects" }

func (m *projectModel) toDomain() *domain.Project {
	return &domain.Project{
		ID:          m.ID,
		WorkspaceID: m.WorkspaceID,
		Name:        m.Name,
		Description: m.Description,
		Status:      domain.ProjectStatus(m.Status),
		Visibility:  domain.ProjectVisibility(m.Visibility),
		OwnerID:     m.OwnerID,
		DueDate:     m.DueDate,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   m.DeletedAt,
	}
}

type projectMemberModel struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProjectID uuid.UUID `gorm:"type:uuid;not null"`
	UserID    uuid.UUID `gorm:"type:uuid;not null"`
	Role      string    `gorm:"default:contributor"`
	CreatedAt time.Time
}

func (projectMemberModel) TableName() string { return "project_members" }

type ProjectRepo struct {
	db *gorm.DB
}

func NewProjectRepo(db *gorm.DB) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) Create(ctx context.Context, project *domain.Project) error {
	if project.ID == uuid.Nil {
		project.ID = uuid.New()
	}

	model := &projectModel{
		ID:          project.ID,
		WorkspaceID: project.WorkspaceID,
		Name:        project.Name,
		Description: project.Description,
		Status:      string(project.Status),
		Visibility:  string(project.Visibility),
		OwnerID:     project.OwnerID,
		DueDate:     project.DueDate,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return apperror.Internal(err)
	}

	project.CreatedAt = model.CreatedAt
	project.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *ProjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	var model projectModel
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("project")
		}
		return nil, apperror.Internal(err)
	}
	return model.toDomain(), nil
}

func (r *ProjectRepo) Update(ctx context.Context, project *domain.Project) error {
	updates := map[string]any{
		"name":        project.Name,
		"description": project.Description,
		"status":      string(project.Status),
		"visibility":  string(project.Visibility),
		"due_date":    project.DueDate,
	}

	result := r.db.WithContext(ctx).
		Model(&projectModel{}).
		Where("id = ? AND deleted_at IS NULL", project.ID).
		Updates(updates)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("project")
	}
	return nil
}

func (r *ProjectRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&projectModel{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("project")
	}
	return nil
}

// List retrieves projects with filtering, searching, and sorting.
// This demonstrates how query building works without raw string concatenation.
func (r *ProjectRepo) List(ctx context.Context, workspaceID uuid.UUID, query dto.ProjectListQuery, params pagination.Params) ([]domain.Project, int64, error) {
	var models []projectModel
	var total int64

	q := r.db.WithContext(ctx).
		Model(&projectModel{}).
		Where("workspace_id = ? AND deleted_at IS NULL", workspaceID)

	// Dynamic filter: status
	if query.Status != "" {
		q = q.Where("status = ?", query.Status)
	}

	// Dynamic search: full-text search on name using PostgreSQL tsvector
	if query.Search != "" {
		q = q.Where("to_tsvector('english', name) @@ plainto_tsquery('english', ?)", query.Search)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	// Dynamic sort
	sortBy := "created_at"
	sortDir := "DESC"
	if query.SortBy != "" {
		sortBy = query.SortBy
	}
	if query.SortDir == "asc" {
		sortDir = "ASC"
	}
	// Prevent SQL injection in ORDER BY: we only allow whitelisted column names.
	// The validator ensures SortBy can only be specific values.
	q = q.Order(fmt.Sprintf("%s %s", sortBy, sortDir))

	result := q.
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	projects := make([]domain.Project, len(models))
	for i, m := range models {
		projects[i] = *m.toDomain()
	}
	return projects, total, nil
}

func (r *ProjectRepo) AddMember(ctx context.Context, member *domain.ProjectMember) error {
	if member.ID == uuid.Nil {
		member.ID = uuid.New()
	}

	model := &projectMemberModel{
		ID:        member.ID,
		ProjectID: member.ProjectID,
		UserID:    member.UserID,
		Role:      string(member.Role),
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.Conflict("user is already a member of this project")
		}
		return apperror.Internal(err)
	}
	return nil
}

func (r *ProjectRepo) GetMember(ctx context.Context, projectID, userID uuid.UUID) (*domain.ProjectMember, error) {
	var model projectMemberModel
	err := r.db.WithContext(ctx).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("project member")
		}
		return nil, apperror.Internal(err)
	}

	return &domain.ProjectMember{
		ID:        model.ID,
		ProjectID: model.ProjectID,
		UserID:    model.UserID,
		Role:      domain.ProjectRole(model.Role),
		CreatedAt: model.CreatedAt,
	}, nil
}

func (r *ProjectRepo) RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("project_id = ? AND user_id = ?", projectID, userID).
		Delete(&projectMemberModel{})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("project member")
	}
	return nil
}

func (r *ProjectRepo) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.ProjectMember, error) {
	var models []projectMemberModel

	if err := r.db.WithContext(ctx).
		Where("project_id = ?", projectID).
		Find(&models).Error; err != nil {
		return nil, apperror.Internal(err)
	}

	members := make([]domain.ProjectMember, len(models))
	for i, m := range models {
		members[i] = domain.ProjectMember{
			ID:        m.ID,
			ProjectID: m.ProjectID,
			UserID:    m.UserID,
			Role:      domain.ProjectRole(m.Role),
			CreatedAt: m.CreatedAt,
		}
	}
	return members, nil
}

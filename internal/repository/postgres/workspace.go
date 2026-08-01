package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

type workspaceModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name        string    `gorm:"not null"`
	Slug        string    `gorm:"uniqueIndex;not null"`
	Description string
	OwnerID     uuid.UUID `gorm:"type:uuid;not null"`
	Plan        string    `gorm:"default:free"`
	LogoURL     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time `gorm:"index"`
}

func (workspaceModel) TableName() string { return "workspaces" }

func (m *workspaceModel) toDomain() *domain.Workspace {
	return &domain.Workspace{
		ID:          m.ID,
		Name:        m.Name,
		Slug:        m.Slug,
		Description: m.Description,
		OwnerID:     m.OwnerID,
		Plan:        domain.WorkspacePlan(m.Plan),
		LogoURL:     m.LogoURL,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		DeletedAt:   m.DeletedAt,
	}
}

type workspaceMemberModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null"`
	UserID      uuid.UUID `gorm:"type:uuid;not null"`
	Role        string    `gorm:"default:member"`
	InvitedBy   uuid.UUID `gorm:"type:uuid"`
	JoinedAt    time.Time
	CreatedAt   time.Time
}

func (workspaceMemberModel) TableName() string { return "workspace_members" }

type WorkspaceRepo struct {
	db *gorm.DB
}

func NewWorkspaceRepo(db *gorm.DB) *WorkspaceRepo {
	return &WorkspaceRepo{db: db}
}

func (r *WorkspaceRepo) Create(ctx context.Context, ws *domain.Workspace) error {
	if ws.ID == uuid.Nil {
		ws.ID = uuid.New()
	}

	model := &workspaceModel{
		ID:          ws.ID,
		Name:        ws.Name,
		Slug:        ws.Slug,
		Description: ws.Description,
		OwnerID:     ws.OwnerID,
		Plan:        string(ws.Plan),
		LogoURL:     ws.LogoURL,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.Conflict("workspace slug already exists")
		}
		return apperror.Internal(err)
	}

	ws.CreatedAt = model.CreatedAt
	ws.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *WorkspaceRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Workspace, error) {
	var model workspaceModel
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("workspace")
		}
		return nil, apperror.Internal(err)
	}
	return model.toDomain(), nil
}

func (r *WorkspaceRepo) GetBySlug(ctx context.Context, slug string) (*domain.Workspace, error) {
	var model workspaceModel
	err := r.db.WithContext(ctx).
		Where("slug = ? AND deleted_at IS NULL", slug).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("workspace")
		}
		return nil, apperror.Internal(err)
	}
	return model.toDomain(), nil
}

func (r *WorkspaceRepo) Update(ctx context.Context, ws *domain.Workspace) error {
	result := r.db.WithContext(ctx).
		Model(&workspaceModel{}).
		Where("id = ? AND deleted_at IS NULL", ws.ID).
		Updates(map[string]any{
			"name":        ws.Name,
			"description": ws.Description,
			"logo_url":    ws.LogoURL,
			"plan":        string(ws.Plan),
		})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("workspace")
	}
	return nil
}

func (r *WorkspaceRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&workspaceModel{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("workspace")
	}
	return nil
}

func (r *WorkspaceRepo) ListForUser(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]domain.Workspace, int64, error) {
	var models []workspaceModel
	var total int64

	// Join with workspace_members so we only return workspaces the user belongs to.
	baseQuery := r.db.WithContext(ctx).
		Model(&workspaceModel{}).
		Joins("JOIN workspace_members wm ON wm.workspace_id = workspaces.id AND wm.user_id = ?", userID).
		Where("workspaces.deleted_at IS NULL")

	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	result := baseQuery.
		Order("workspaces.created_at DESC").
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	workspaces := make([]domain.Workspace, len(models))
	for i, m := range models {
		workspaces[i] = *m.toDomain()
	}
	return workspaces, total, nil
}

func (r *WorkspaceRepo) AddMember(ctx context.Context, member *domain.WorkspaceMember) error {
	if member.ID == uuid.Nil {
		member.ID = uuid.New()
	}

	model := &workspaceMemberModel{
		ID:          member.ID,
		WorkspaceID: member.WorkspaceID,
		UserID:      member.UserID,
		Role:        string(member.Role),
		InvitedBy:   member.InvitedBy,
		JoinedAt:    time.Now().UTC(),
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.Conflict("user is already a member of this workspace")
		}
		return apperror.Internal(err)
	}
	member.JoinedAt = model.JoinedAt
	return nil
}

func (r *WorkspaceRepo) GetMember(ctx context.Context, workspaceID, userID uuid.UUID) (*domain.WorkspaceMember, error) {
	var model workspaceMemberModel
	err := r.db.WithContext(ctx).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("workspace member")
		}
		return nil, apperror.Internal(err)
	}

	return &domain.WorkspaceMember{
		ID:          model.ID,
		WorkspaceID: model.WorkspaceID,
		UserID:      model.UserID,
		Role:        domain.WorkspaceRole(model.Role),
		InvitedBy:   model.InvitedBy,
		JoinedAt:    model.JoinedAt,
		CreatedAt:   model.CreatedAt,
	}, nil
}

func (r *WorkspaceRepo) UpdateMemberRole(ctx context.Context, workspaceID, userID uuid.UUID, role domain.WorkspaceRole) error {
	result := r.db.WithContext(ctx).
		Model(&workspaceMemberModel{}).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		Update("role", string(role))

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("workspace member")
	}
	return nil
}

func (r *WorkspaceRepo) RemoveMember(ctx context.Context, workspaceID, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("workspace_id = ? AND user_id = ?", workspaceID, userID).
		Delete(&workspaceMemberModel{})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("workspace member")
	}
	return nil
}

func (r *WorkspaceRepo) ListMembers(ctx context.Context, workspaceID uuid.UUID, params pagination.Params) ([]domain.WorkspaceMember, int64, error) {
	// Raw SQL with JOIN to fetch member + user in one query (no N+1)
	type memberWithUser struct {
		workspaceMemberModel
		UserEmail    string `gorm:"column:user_email"`
		UserFullName string `gorm:"column:user_full_name"`
		UserAvatar   string `gorm:"column:user_avatar"`
		UserUsername string `gorm:"column:user_username"`
	}

	var results []memberWithUser
	var total int64

	baseQuery := r.db.WithContext(ctx).
		Table("workspace_members wm").
		Select("wm.*, u.email as user_email, u.full_name as user_full_name, u.avatar_url as user_avatar, u.username as user_username").
		Joins("JOIN users u ON u.id = wm.user_id AND u.deleted_at IS NULL").
		Where("wm.workspace_id = ?", workspaceID)

	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	if err := baseQuery.Offset(params.Offset()).Limit(params.Limit).Scan(&results).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	members := make([]domain.WorkspaceMember, len(results))
	for i, r := range results {
		members[i] = domain.WorkspaceMember{
			ID:          r.ID,
			WorkspaceID: r.WorkspaceID,
			UserID:      r.UserID,
			Role:        domain.WorkspaceRole(r.Role),
			JoinedAt:    r.JoinedAt,
			CreatedAt:   r.CreatedAt,
			User: &domain.User{
				ID:       r.UserID,
				Email:    r.UserEmail,
				FullName: r.UserFullName,
				AvatarURL: r.UserAvatar,
				Username: r.UserUsername,
			},
		}
	}
	return members, total, nil
}

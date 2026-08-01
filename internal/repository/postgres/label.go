package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
)

type labelModel struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID `gorm:"type:uuid;not null"`
	Name        string    `gorm:"not null"`
	Color       string    `gorm:"default:#6B7280"`
	CreatedAt   time.Time
}

func (labelModel) TableName() string { return "labels" }

type LabelRepo struct {
	db *gorm.DB
}

func NewLabelRepo(db *gorm.DB) *LabelRepo {
	return &LabelRepo{db: db}
}

func (r *LabelRepo) Create(ctx context.Context, label *domain.Label) error {
	if label.ID == uuid.Nil {
		label.ID = uuid.New()
	}

	model := &labelModel{
		ID:          label.ID,
		WorkspaceID: label.WorkspaceID,
		Name:        label.Name,
		Color:       label.Color,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		if isUniqueViolation(err) {
			return apperror.Conflict("label with this name already exists in the workspace")
		}
		return apperror.Internal(err)
	}
	label.CreatedAt = model.CreatedAt
	return nil
}

func (r *LabelRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Label, error) {
	var model labelModel
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&model).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("label")
		}
		return nil, apperror.Internal(err)
	}
	return &domain.Label{
		ID:          model.ID,
		WorkspaceID: model.WorkspaceID,
		Name:        model.Name,
		Color:       model.Color,
		CreatedAt:   model.CreatedAt,
	}, nil
}

func (r *LabelRepo) Update(ctx context.Context, label *domain.Label) error {
	result := r.db.WithContext(ctx).
		Model(&labelModel{}).
		Where("id = ?", label.ID).
		Updates(map[string]any{"name": label.Name, "color": label.Color})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("label")
	}
	return nil
}

func (r *LabelRepo) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).Where("id = ?", id).Delete(&labelModel{})
	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("label")
	}
	return nil
}

func (r *LabelRepo) ListByWorkspace(ctx context.Context, workspaceID uuid.UUID) ([]domain.Label, error) {
	var models []labelModel
	if err := r.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("name ASC").
		Find(&models).Error; err != nil {
		return nil, apperror.Internal(err)
	}

	labels := make([]domain.Label, len(models))
	for i, m := range models {
		labels[i] = domain.Label{
			ID:          m.ID,
			WorkspaceID: m.WorkspaceID,
			Name:        m.Name,
			Color:       m.Color,
			CreatedAt:   m.CreatedAt,
		}
	}
	return labels, nil
}

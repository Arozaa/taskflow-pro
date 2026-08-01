package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

type activityLogModel struct {
	ID          uuid.UUID       `gorm:"type:uuid;primaryKey"`
	WorkspaceID uuid.UUID       `gorm:"type:uuid;not null"`
	ActorID     uuid.UUID       `gorm:"type:uuid;not null"`
	EntityType  string          `gorm:"not null"`
	EntityID    uuid.UUID       `gorm:"type:uuid;not null"`
	Action      string          `gorm:"not null"`
	Changes     json.RawMessage `gorm:"type:jsonb"`
	CreatedAt   time.Time
}

func (activityLogModel) TableName() string { return "activity_logs" }

type notificationModel struct {
	ID        uuid.UUID       `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID       `gorm:"type:uuid;not null"`
	Type      string          `gorm:"not null"`
	Payload   json.RawMessage `gorm:"type:jsonb"`
	IsRead    bool            `gorm:"default:false"`
	CreatedAt time.Time
}

func (notificationModel) TableName() string { return "notifications" }

type ActivityRepo struct {
	db *gorm.DB
}

func NewActivityRepo(db *gorm.DB) *ActivityRepo {
	return &ActivityRepo{db: db}
}

func (r *ActivityRepo) Create(ctx context.Context, log *domain.ActivityLog) error {
	if log.ID == uuid.Nil {
		log.ID = uuid.New()
	}

	model := &activityLogModel{
		ID:          log.ID,
		WorkspaceID: log.WorkspaceID,
		ActorID:     log.ActorID,
		EntityType:  log.EntityType,
		EntityID:    log.EntityID,
		Action:      log.Action,
		Changes:     log.Changes,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return apperror.Internal(err)
	}
	log.CreatedAt = model.CreatedAt
	return nil
}

func (r *ActivityRepo) List(ctx context.Context, workspaceID uuid.UUID, params pagination.Params) ([]domain.ActivityLog, int64, error) {
	var models []activityLogModel
	var total int64

	q := r.db.WithContext(ctx).
		Model(&activityLogModel{}).
		Where("workspace_id = ?", workspaceID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	result := q.
		Order("created_at DESC").
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	logs := make([]domain.ActivityLog, len(models))
	for i, m := range models {
		logs[i] = domain.ActivityLog{
			ID:          m.ID,
			WorkspaceID: m.WorkspaceID,
			ActorID:     m.ActorID,
			EntityType:  m.EntityType,
			EntityID:    m.EntityID,
			Action:      m.Action,
			Changes:     m.Changes,
			CreatedAt:   m.CreatedAt,
		}
	}
	return logs, total, nil
}

func (r *ActivityRepo) ListForEntity(ctx context.Context, entityType string, entityID uuid.UUID, params pagination.Params) ([]domain.ActivityLog, int64, error) {
	var models []activityLogModel
	var total int64

	q := r.db.WithContext(ctx).
		Model(&activityLogModel{}).
		Where("entity_type = ? AND entity_id = ?", entityType, entityID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	result := q.
		Order("created_at DESC").
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	logs := make([]domain.ActivityLog, len(models))
	for i, m := range models {
		logs[i] = domain.ActivityLog{
			ID:          m.ID,
			WorkspaceID: m.WorkspaceID,
			ActorID:     m.ActorID,
			EntityType:  m.EntityType,
			EntityID:    m.EntityID,
			Action:      m.Action,
			Changes:     m.Changes,
			CreatedAt:   m.CreatedAt,
		}
	}
	return logs, total, nil
}

// NotificationRepo implements repository.NotificationRepository.
type NotificationRepo struct {
	db *gorm.DB
}

func NewNotificationRepo(db *gorm.DB) *NotificationRepo {
	return &NotificationRepo{db: db}
}

func (r *NotificationRepo) Create(ctx context.Context, n *domain.Notification) error {
	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}

	model := &notificationModel{
		ID:      n.ID,
		UserID:  n.UserID,
		Type:    n.Type,
		Payload: n.Payload,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (r *NotificationRepo) List(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]domain.Notification, int64, error) {
	var models []notificationModel
	var total int64

	q := r.db.WithContext(ctx).
		Model(&notificationModel{}).
		Where("user_id = ?", userID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	result := q.
		Order("created_at DESC").
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	notifications := make([]domain.Notification, len(models))
	for i, m := range models {
		notifications[i] = domain.Notification{
			ID:        m.ID,
			UserID:    m.UserID,
			Type:      m.Type,
			Payload:   m.Payload,
			IsRead:    m.IsRead,
			CreatedAt: m.CreatedAt,
		}
	}
	return notifications, total, nil
}

func (r *NotificationRepo) MarkRead(ctx context.Context, id, userID uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Model(&notificationModel{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("is_read", true)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("notification")
	}
	return nil
}

func (r *NotificationRepo) MarkAllRead(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&notificationModel{}).
		Where("user_id = ? AND is_read = false", userID).
		Update("is_read", true).Error
}

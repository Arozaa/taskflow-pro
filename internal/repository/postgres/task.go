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

type taskModel struct {
	ID             uuid.UUID  `gorm:"type:uuid;primaryKey"`
	ProjectID      uuid.UUID  `gorm:"type:uuid;not null"`
	Title          string     `gorm:"not null"`
	Description    string
	Status         string     `gorm:"default:backlog"`
	Priority       string     `gorm:"default:none"`
	AssigneeID     *uuid.UUID `gorm:"type:uuid"`
	ReporterID     uuid.UUID  `gorm:"type:uuid;not null"`
	ParentTaskID   *uuid.UUID `gorm:"type:uuid"`
	Position       float64    `gorm:"default:0"`
	DueDate        *time.Time
	EstimatedHours float64
	ActualHours    float64
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time `gorm:"index"`
}

func (taskModel) TableName() string { return "tasks" }

func (m *taskModel) toDomain() *domain.Task {
	return &domain.Task{
		ID:             m.ID,
		ProjectID:      m.ProjectID,
		Title:          m.Title,
		Description:    m.Description,
		Status:         domain.TaskStatus(m.Status),
		Priority:       domain.TaskPriority(m.Priority),
		AssigneeID:     m.AssigneeID,
		ReporterID:     m.ReporterID,
		ParentTaskID:   m.ParentTaskID,
		Position:       m.Position,
		DueDate:        m.DueDate,
		EstimatedHours: m.EstimatedHours,
		ActualHours:    m.ActualHours,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
		DeletedAt:      m.DeletedAt,
	}
}

type commentModel struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey"`
	TaskID    uuid.UUID  `gorm:"type:uuid;not null"`
	AuthorID  uuid.UUID  `gorm:"type:uuid;not null"`
	Body      string     `gorm:"not null"`
	IsEdited  bool       `gorm:"default:false"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time `gorm:"index"`
}

func (commentModel) TableName() string { return "comments" }

type timeLogModel struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey"`
	TaskID          uuid.UUID `gorm:"type:uuid;not null"`
	UserID          uuid.UUID `gorm:"type:uuid;not null"`
	Description     string
	LoggedAt        time.Time `gorm:"not null"`
	DurationMinutes int       `gorm:"not null"`
	CreatedAt       time.Time
}

func (timeLogModel) TableName() string { return "time_logs" }

type TaskRepo struct {
	db *gorm.DB
}

func NewTaskRepo(db *gorm.DB) *TaskRepo {
	return &TaskRepo{db: db}
}

func (r *TaskRepo) Create(ctx context.Context, task *domain.Task) error {
	if task.ID == uuid.Nil {
		task.ID = uuid.New()
	}

	model := &taskModel{
		ID:             task.ID,
		ProjectID:      task.ProjectID,
		Title:          task.Title,
		Description:    task.Description,
		Status:         string(task.Status),
		Priority:       string(task.Priority),
		AssigneeID:     task.AssigneeID,
		ReporterID:     task.ReporterID,
		ParentTaskID:   task.ParentTaskID,
		Position:       task.Position,
		DueDate:        task.DueDate,
		EstimatedHours: task.EstimatedHours,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return apperror.Internal(err)
	}

	task.CreatedAt = model.CreatedAt
	task.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *TaskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	var model taskModel
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("task")
		}
		return nil, apperror.Internal(err)
	}
	return model.toDomain(), nil
}

func (r *TaskRepo) Update(ctx context.Context, task *domain.Task) error {
	updates := map[string]any{
		"title":           task.Title,
		"description":     task.Description,
		"status":          string(task.Status),
		"priority":        string(task.Priority),
		"assignee_id":     task.AssigneeID,
		"due_date":        task.DueDate,
		"estimated_hours": task.EstimatedHours,
		"position":        task.Position,
	}

	result := r.db.WithContext(ctx).
		Model(&taskModel{}).
		Where("id = ? AND deleted_at IS NULL", task.ID).
		Updates(updates)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("task")
	}
	return nil
}

func (r *TaskRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&taskModel{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("task")
	}
	return nil
}

func (r *TaskRepo) List(ctx context.Context, projectID uuid.UUID, query dto.TaskListQuery, params pagination.Params) ([]domain.Task, int64, error) {
	var models []taskModel
	var total int64

	q := r.db.WithContext(ctx).
		Model(&taskModel{}).
		Where("project_id = ? AND deleted_at IS NULL AND parent_task_id IS NULL", projectID)

	if query.Status != "" {
		q = q.Where("status = ?", query.Status)
	}
	if query.Priority != "" {
		q = q.Where("priority = ?", query.Priority)
	}
	if query.Assignee != "" {
		q = q.Where("assignee_id = ?", query.Assignee)
	}
	if query.Search != "" {
		q = q.Where(
			"to_tsvector('english', title || ' ' || COALESCE(description, '')) @@ plainto_tsquery('english', ?)",
			query.Search,
		)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	sortBy := "position"
	sortDir := "ASC"
	if query.SortBy != "" {
		sortBy = query.SortBy
	}
	if query.SortDir == "desc" {
		sortDir = "DESC"
	}

	result := q.
		Order(fmt.Sprintf("%s %s", sortBy, sortDir)).
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	tasks := make([]domain.Task, len(models))
	for i, m := range models {
		tasks[i] = *m.toDomain()
	}
	return tasks, total, nil
}

func (r *TaskRepo) GetMaxPosition(ctx context.Context, projectID uuid.UUID) (float64, error) {
	var maxPos *float64
	err := r.db.WithContext(ctx).
		Model(&taskModel{}).
		Select("MAX(position)").
		Where("project_id = ? AND deleted_at IS NULL", projectID).
		Scan(&maxPos).Error

	if err != nil {
		return 0, apperror.Internal(err)
	}
	if maxPos == nil {
		return 0, nil
	}
	return *maxPos, nil
}

func (r *TaskRepo) SetLabels(ctx context.Context, taskID uuid.UUID, labelIDs []uuid.UUID) error {
	// Use a transaction: delete all existing labels then re-insert.
	// This is simpler than a diff and correct for small label sets.
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("DELETE FROM task_labels WHERE task_id = ?", taskID).Error; err != nil {
			return err
		}

		if len(labelIDs) == 0 {
			return nil
		}

		// Build bulk insert values
		type taskLabel struct {
			TaskID  uuid.UUID `gorm:"column:task_id"`
			LabelID uuid.UUID `gorm:"column:label_id"`
		}

		rows := make([]taskLabel, len(labelIDs))
		for i, lid := range labelIDs {
			rows[i] = taskLabel{TaskID: taskID, LabelID: lid}
		}

		return tx.Table("task_labels").Create(&rows).Error
	})
}

// ---- Comments ----

func (r *TaskRepo) CreateComment(ctx context.Context, comment *domain.Comment) error {
	if comment.ID == uuid.Nil {
		comment.ID = uuid.New()
	}

	model := &commentModel{
		ID:       comment.ID,
		TaskID:   comment.TaskID,
		AuthorID: comment.AuthorID,
		Body:     comment.Body,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return apperror.Internal(err)
	}
	comment.CreatedAt = model.CreatedAt
	comment.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *TaskRepo) GetComment(ctx context.Context, id uuid.UUID) (*domain.Comment, error) {
	var model commentModel
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&model).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("comment")
		}
		return nil, apperror.Internal(err)
	}

	return &domain.Comment{
		ID:        model.ID,
		TaskID:    model.TaskID,
		AuthorID:  model.AuthorID,
		Body:      model.Body,
		IsEdited:  model.IsEdited,
		CreatedAt: model.CreatedAt,
		UpdatedAt: model.UpdatedAt,
	}, nil
}

func (r *TaskRepo) UpdateComment(ctx context.Context, comment *domain.Comment) error {
	result := r.db.WithContext(ctx).
		Model(&commentModel{}).
		Where("id = ? AND deleted_at IS NULL", comment.ID).
		Updates(map[string]any{"body": comment.Body, "is_edited": true})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("comment")
	}
	return nil
}

func (r *TaskRepo) DeleteComment(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&commentModel{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("comment")
	}
	return nil
}

func (r *TaskRepo) ListComments(ctx context.Context, taskID uuid.UUID, params pagination.Params) ([]domain.Comment, int64, error) {
	var models []commentModel
	var total int64

	q := r.db.WithContext(ctx).
		Model(&commentModel{}).
		Where("task_id = ? AND deleted_at IS NULL", taskID)

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	result := q.
		Order("created_at ASC").
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	comments := make([]domain.Comment, len(models))
	for i, m := range models {
		comments[i] = domain.Comment{
			ID:        m.ID,
			TaskID:    m.TaskID,
			AuthorID:  m.AuthorID,
			Body:      m.Body,
			IsEdited:  m.IsEdited,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		}
	}
	return comments, total, nil
}

// ---- Time Logs ----

func (r *TaskRepo) CreateTimeLog(ctx context.Context, log *domain.TimeLog) error {
	if log.ID == uuid.Nil {
		log.ID = uuid.New()
	}

	model := &timeLogModel{
		ID:              log.ID,
		TaskID:          log.TaskID,
		UserID:          log.UserID,
		Description:     log.Description,
		LoggedAt:        log.LoggedAt,
		DurationMinutes: log.DurationMinutes,
	}

	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return apperror.Internal(err)
	}
	log.CreatedAt = model.CreatedAt
	return nil
}

func (r *TaskRepo) ListTimeLogs(ctx context.Context, taskID uuid.UUID) ([]domain.TimeLog, error) {
	var models []timeLogModel

	if err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Order("logged_at DESC").
		Find(&models).Error; err != nil {
		return nil, apperror.Internal(err)
	}

	logs := make([]domain.TimeLog, len(models))
	for i, m := range models {
		logs[i] = domain.TimeLog{
			ID:              m.ID,
			TaskID:          m.TaskID,
			UserID:          m.UserID,
			Description:     m.Description,
			LoggedAt:        m.LoggedAt,
			DurationMinutes: m.DurationMinutes,
			CreatedAt:       m.CreatedAt,
		}
	}
	return logs, nil
}

func (r *TaskRepo) DeleteTimeLog(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id = ?", id).
		Delete(&timeLogModel{})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("time log")
	}
	return nil
}

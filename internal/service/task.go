package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
	"github.com/Arozaa/taskflow-pro/internal/repository"
)

// TaskService handles task business logic including state machine enforcement.
type TaskService struct {
	taskRepo     repository.TaskRepository
	projectRepo  repository.ProjectRepository
	wsRepo       repository.WorkspaceRepository
	activityRepo repository.ActivityRepository
	notifRepo    repository.NotificationRepository
}

func NewTaskService(
	taskRepo repository.TaskRepository,
	projectRepo repository.ProjectRepository,
	wsRepo repository.WorkspaceRepository,
	activityRepo repository.ActivityRepository,
	notifRepo repository.NotificationRepository,
) *TaskService {
	return &TaskService{
		taskRepo:     taskRepo,
		projectRepo:  projectRepo,
		wsRepo:       wsRepo,
		activityRepo: activityRepo,
		notifRepo:    notifRepo,
	}
}

func (s *TaskService) CreateTask(ctx context.Context, projectID, reporterID uuid.UUID, req dto.CreateTaskRequest) (*domain.Task, error) {
	// Verify project exists
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Check reporter has at least contributor access
	if err := s.requireProjectRole(ctx, projectID, reporterID, domain.ProjectRoleContributor); err != nil {
		return nil, err
	}

	// New task goes to end of the list (max position + 1000)
	maxPos, err := s.taskRepo.GetMaxPosition(ctx, projectID)
	if err != nil {
		return nil, err
	}

	priority := domain.TaskPriorityNone
	if req.Priority != "" {
		priority = domain.TaskPriority(req.Priority)
	}

	task := &domain.Task{
		ProjectID:      projectID,
		Title:          req.Title,
		Description:    req.Description,
		Status:         domain.TaskStatusBacklog,
		Priority:       priority,
		AssigneeID:     req.AssigneeID,
		ReporterID:     reporterID,
		ParentTaskID:   req.ParentTaskID,
		Position:       maxPos + 1000,
		DueDate:        req.DueDate,
		EstimatedHours: req.EstimatedHours,
	}

	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}

	// Set labels in a separate operation
	if len(req.LabelIDs) > 0 {
		if err := s.taskRepo.SetLabels(ctx, task.ID, req.LabelIDs); err != nil {
			return nil, err
		}
	}

	// If there's an assignee, send them a notification asynchronously.
	if req.AssigneeID != nil && *req.AssigneeID != reporterID {
		go s.notifyAssignment(task.ID, *req.AssigneeID, reporterID, task.Title)
	}

	go s.logTaskActivity(project.WorkspaceID, reporterID, task.ID, "created", nil)

	return task, nil
}

func (s *TaskService) GetTask(ctx context.Context, taskID uuid.UUID) (*domain.Task, error) {
	return s.taskRepo.GetByID(ctx, taskID)
}

func (s *TaskService) ListTasks(ctx context.Context, projectID uuid.UUID, query dto.TaskListQuery, params pagination.Params) ([]domain.Task, int64, error) {
	return s.taskRepo.List(ctx, projectID, query, params)
}

func (s *TaskService) UpdateTask(ctx context.Context, taskID, actorID uuid.UUID, req dto.UpdateTaskRequest) (*domain.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if err := s.requireProjectRole(ctx, task.ProjectID, actorID, domain.ProjectRoleContributor); err != nil {
		return nil, err
	}

	before, _ := json.Marshal(task)

	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.Priority != "" {
		task.Priority = domain.TaskPriority(req.Priority)
	}
	if req.DueDate != nil {
		task.DueDate = req.DueDate
	}
	if req.EstimatedHours > 0 {
		task.EstimatedHours = req.EstimatedHours
	}

	// Handle assignee update and notification
	if req.AssigneeID != task.AssigneeID {
		task.AssigneeID = req.AssigneeID
		if req.AssigneeID != nil && *req.AssigneeID != actorID {
			go s.notifyAssignment(task.ID, *req.AssigneeID, actorID, task.Title)
		}
	}

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	if len(req.LabelIDs) > 0 {
		if err := s.taskRepo.SetLabels(ctx, task.ID, req.LabelIDs); err != nil {
			return nil, err
		}
	}

	after, _ := json.Marshal(task)
	changes, _ := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})

	project, _ := s.projectRepo.GetByID(ctx, task.ProjectID)
	if project != nil {
		go s.logTaskActivity(project.WorkspaceID, actorID, task.ID, "updated", changes)
	}

	return task, nil
}

// MoveTask validates and applies a task status transition.
// This is the state machine enforcement — invalid transitions are rejected.
func (s *TaskService) MoveTask(ctx context.Context, taskID, actorID uuid.UUID, req dto.MoveTaskRequest) (*domain.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if err := s.requireProjectRole(ctx, task.ProjectID, actorID, domain.ProjectRoleContributor); err != nil {
		return nil, err
	}

	newStatus := domain.TaskStatus(req.Status)

	// Enforce the state machine
	if !task.Status.CanTransitionTo(newStatus) {
		return nil, apperror.BadRequest(
			"invalid status transition from "+string(task.Status)+" to "+string(newStatus),
			nil,
		)
	}

	task.Status = newStatus

	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, err
	}

	project, _ := s.projectRepo.GetByID(ctx, task.ProjectID)
	if project != nil {
		changes, _ := json.Marshal(map[string]string{"status": string(newStatus)})
		go s.logTaskActivity(project.WorkspaceID, actorID, task.ID, "status_changed", changes)
	}

	return task, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, taskID, actorID uuid.UUID) error {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return err
	}

	// Reporter OR manager can delete
	isReporter := task.ReporterID == actorID
	isManager := s.requireProjectRole(ctx, task.ProjectID, actorID, domain.ProjectRoleManager) == nil
	if !isReporter && !isManager {
		return apperror.Forbidden("only the task reporter or a project manager can delete tasks")
	}

	return s.taskRepo.SoftDelete(ctx, taskID)
}

// ---- Comments ----

func (s *TaskService) AddComment(ctx context.Context, taskID, authorID uuid.UUID, req dto.CreateCommentRequest) (*domain.Comment, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if err := s.requireProjectRole(ctx, task.ProjectID, authorID, domain.ProjectRoleViewer); err != nil {
		return nil, err
	}

	comment := &domain.Comment{
		TaskID:   taskID,
		AuthorID: authorID,
		Body:     req.Body,
	}

	if err := s.taskRepo.CreateComment(ctx, comment); err != nil {
		return nil, err
	}

	return comment, nil
}

func (s *TaskService) UpdateComment(ctx context.Context, commentID, actorID uuid.UUID, req dto.UpdateCommentRequest) (*domain.Comment, error) {
	comment, err := s.taskRepo.GetComment(ctx, commentID)
	if err != nil {
		return nil, err
	}

	// Only the author can edit their comment
	if comment.AuthorID != actorID {
		return nil, apperror.Forbidden("you can only edit your own comments")
	}

	comment.Body = req.Body
	if err := s.taskRepo.UpdateComment(ctx, comment); err != nil {
		return nil, err
	}

	return comment, nil
}

func (s *TaskService) DeleteComment(ctx context.Context, commentID, actorID uuid.UUID) error {
	comment, err := s.taskRepo.GetComment(ctx, commentID)
	if err != nil {
		return err
	}

	if comment.AuthorID != actorID {
		return apperror.Forbidden("you can only delete your own comments")
	}

	return s.taskRepo.DeleteComment(ctx, commentID)
}

func (s *TaskService) ListComments(ctx context.Context, taskID uuid.UUID, params pagination.Params) ([]domain.Comment, int64, error) {
	return s.taskRepo.ListComments(ctx, taskID, params)
}

// ---- Time logs ----

func (s *TaskService) AddTimeLog(ctx context.Context, taskID, userID uuid.UUID, req dto.CreateTimeLogRequest) (*domain.TimeLog, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, err
	}

	if err := s.requireProjectRole(ctx, task.ProjectID, userID, domain.ProjectRoleContributor); err != nil {
		return nil, err
	}

	log := &domain.TimeLog{
		TaskID:          taskID,
		UserID:          userID,
		Description:     req.Description,
		LoggedAt:        req.LoggedAt,
		DurationMinutes: req.DurationMinutes,
	}

	if err := s.taskRepo.CreateTimeLog(ctx, log); err != nil {
		return nil, err
	}

	return log, nil
}

func (s *TaskService) ListTimeLogs(ctx context.Context, taskID uuid.UUID) ([]domain.TimeLog, error) {
	return s.taskRepo.ListTimeLogs(ctx, taskID)
}

func (s *TaskService) DeleteTimeLog(ctx context.Context, logID uuid.UUID) error {
	return s.taskRepo.DeleteTimeLog(ctx, logID)
}

// ---- Helpers ----

func (s *TaskService) requireProjectRole(ctx context.Context, projectID, userID uuid.UUID, minRole domain.ProjectRole) error {
	member, err := s.projectRepo.GetMember(ctx, projectID, userID)
	if err != nil {
		return apperror.Forbidden("you are not a member of this project")
	}

	roleOrder := map[domain.ProjectRole]int{
		domain.ProjectRoleViewer:      1,
		domain.ProjectRoleContributor: 2,
		domain.ProjectRoleManager:     3,
	}

	if roleOrder[member.Role] < roleOrder[minRole] {
		return apperror.Forbidden("insufficient project permissions")
	}
	return nil
}

func (s *TaskService) logTaskActivity(workspaceID, actorID, taskID uuid.UUID, action string, changes json.RawMessage) {
	_ = s.activityRepo.Create(context.Background(), &domain.ActivityLog{
		WorkspaceID: workspaceID,
		ActorID:     actorID,
		EntityType:  "task",
		EntityID:    taskID,
		Action:      action,
		Changes:     changes,
	})
}

func (s *TaskService) notifyAssignment(taskID, assigneeID, assignerID uuid.UUID, taskTitle string) {
	payload, _ := json.Marshal(map[string]string{
		"task_id":    taskID.String(),
		"task_title": taskTitle,
		"assigner":   assignerID.String(),
	})
	_ = s.notifRepo.Create(context.Background(), &domain.Notification{
		UserID:  assigneeID,
		Type:    "task_assigned",
		Payload: payload,
	})
}

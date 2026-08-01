package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/middleware"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
	"github.com/Arozaa/taskflow-pro/internal/service"
)

// TaskHandler handles task, comment, and time-log endpoints.
type TaskHandler struct {
	taskSvc  *service.TaskService
	validate *validator.Validator
}

func NewTaskHandler(taskSvc *service.TaskService, validate *validator.Validator) *TaskHandler {
	return &TaskHandler{taskSvc: taskSvc, validate: validate}
}

// CreateTask handles POST /api/v1/workspaces/:slug/projects/:projectId/tasks
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.CreateTaskRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	task, err := h.taskSvc.CreateTask(r.Context(), projectID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, task)
}

// ListTasks handles GET /api/v1/workspaces/:slug/projects/:projectId/tasks
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))
	params := pagination.ParseFromRequest(r)

	q := dto.TaskListQuery{
		Search:   r.URL.Query().Get("search"),
		Status:   r.URL.Query().Get("status"),
		Priority: r.URL.Query().Get("priority"),
		Assignee: r.URL.Query().Get("assignee"),
		SortBy:   r.URL.Query().Get("sort_by"),
		SortDir:  r.URL.Query().Get("sort_dir"),
	}

	tasks, total, err := h.taskSvc.ListTasks(r.Context(), projectID, q, params)
	if err != nil {
		Error(w, err)
		return
	}

	meta := pagination.NewMeta(params, total)
	OK(w, pagination.NewResponse(tasks, meta))
}

// GetTask handles GET /api/v1/workspaces/:slug/tasks/:taskId
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))

	task, err := h.taskSvc.GetTask(r.Context(), taskID)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, task)
}

// UpdateTask handles PATCH /api/v1/workspaces/:slug/tasks/:taskId
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.UpdateTaskRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	task, err := h.taskSvc.UpdateTask(r.Context(), taskID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, task)
}

// MoveTask handles POST /api/v1/workspaces/:slug/tasks/:taskId/move
func (h *TaskHandler) MoveTask(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.MoveTaskRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	task, err := h.taskSvc.MoveTask(r.Context(), taskID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, task)
}

// DeleteTask handles DELETE /api/v1/workspaces/:slug/tasks/:taskId
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	if err := h.taskSvc.DeleteTask(r.Context(), taskID, actorID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// ---- Comments ----

// AddComment handles POST /api/v1/workspaces/:slug/tasks/:taskId/comments
func (h *TaskHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.CreateCommentRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	comment, err := h.taskSvc.AddComment(r.Context(), taskID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, comment)
}

// ListComments handles GET /api/v1/workspaces/:slug/tasks/:taskId/comments
func (h *TaskHandler) ListComments(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	params := pagination.ParseFromRequest(r)

	comments, total, err := h.taskSvc.ListComments(r.Context(), taskID, params)
	if err != nil {
		Error(w, err)
		return
	}

	meta := pagination.NewMeta(params, total)
	OK(w, pagination.NewResponse(comments, meta))
}

// UpdateComment handles PATCH /api/v1/workspaces/:slug/tasks/:taskId/comments/:commentId
func (h *TaskHandler) UpdateComment(w http.ResponseWriter, r *http.Request) {
	commentID := mustParseUUID(chi.URLParam(r, "commentId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.UpdateCommentRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	comment, err := h.taskSvc.UpdateComment(r.Context(), commentID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, comment)
}

// DeleteComment handles DELETE /api/v1/workspaces/:slug/tasks/:taskId/comments/:commentId
func (h *TaskHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	commentID := mustParseUUID(chi.URLParam(r, "commentId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	if err := h.taskSvc.DeleteComment(r.Context(), commentID, actorID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// ---- Time Logs ----

// AddTimeLog handles POST /api/v1/workspaces/:slug/tasks/:taskId/time-logs
func (h *TaskHandler) AddTimeLog(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.CreateTimeLogRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	log, err := h.taskSvc.AddTimeLog(r.Context(), taskID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, log)
}

// ListTimeLogs handles GET /api/v1/workspaces/:slug/tasks/:taskId/time-logs
func (h *TaskHandler) ListTimeLogs(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))

	logs, err := h.taskSvc.ListTimeLogs(r.Context(), taskID)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, logs)
}

// DeleteTimeLog handles DELETE /api/v1/workspaces/:slug/time-logs/:logId
func (h *TaskHandler) DeleteTimeLog(w http.ResponseWriter, r *http.Request) {
	logID := mustParseUUID(chi.URLParam(r, "logId"))

	if err := h.taskSvc.DeleteTimeLog(r.Context(), logID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// AssignTask handles POST /api/v1/workspaces/:slug/tasks/:taskId/assign
func (h *TaskHandler) AssignTask(w http.ResponseWriter, r *http.Request) {
	taskID := mustParseUUID(chi.URLParam(r, "taskId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.AssignTaskRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	updateReq := dto.UpdateTaskRequest{AssigneeID: req.AssigneeID}
	task, err := h.taskSvc.UpdateTask(r.Context(), taskID, actorID, updateReq)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, task)
}

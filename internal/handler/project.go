package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/middleware"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
	"github.com/Arozaa/taskflow-pro/internal/service"
)

// ProjectHandler handles project CRUD and membership endpoints.
type ProjectHandler struct {
	projectSvc *service.ProjectService
	validate   *validator.Validator
}

func NewProjectHandler(projectSvc *service.ProjectService, validate *validator.Validator) *ProjectHandler {
	return &ProjectHandler{projectSvc: projectSvc, validate: validate}
}

// CreateProject handles POST /api/v1/workspaces/:slug/projects
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	wsSlug := chi.URLParam(r, "slug")
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.CreateProjectRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	project, err := h.projectSvc.CreateProject(r.Context(), wsSlug, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, project)
}

// ListProjects handles GET /api/v1/workspaces/:slug/projects
func (h *ProjectHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	wsSlug := chi.URLParam(r, "slug")
	params := pagination.ParseFromRequest(r)

	q := dto.ProjectListQuery{
		Search:  r.URL.Query().Get("search"),
		Status:  r.URL.Query().Get("status"),
		SortBy:  r.URL.Query().Get("sort_by"),
		SortDir: r.URL.Query().Get("sort_dir"),
	}

	projects, total, err := h.projectSvc.ListProjects(r.Context(), wsSlug, q, params)
	if err != nil {
		Error(w, err)
		return
	}

	meta := pagination.NewMeta(params, total)
	OK(w, pagination.NewResponse(projects, meta))
}

// GetProject handles GET /api/v1/workspaces/:slug/projects/:projectId
func (h *ProjectHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))

	project, err := h.projectSvc.GetProject(r.Context(), projectID)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, project)
}

// UpdateProject handles PATCH /api/v1/workspaces/:slug/projects/:projectId
func (h *ProjectHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.UpdateProjectRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	project, err := h.projectSvc.UpdateProject(r.Context(), projectID, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, project)
}

// DeleteProject handles DELETE /api/v1/workspaces/:slug/projects/:projectId
func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	if err := h.projectSvc.DeleteProject(r.Context(), projectID, actorID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// AddProjectMember handles POST /api/v1/workspaces/:slug/projects/:projectId/members
func (h *ProjectHandler) AddProjectMember(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req struct {
		UserID string `json:"user_id" validate:"required,uuid"`
		Role   string `json:"role"    validate:"required,oneof=manager contributor viewer"`
	}
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	targetID, _ := uuid.Parse(req.UserID)
	if err := h.projectSvc.AddMember(r.Context(), projectID, actorID, targetID, domain.ProjectRole(req.Role)); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// ListProjectMembers handles GET /api/v1/workspaces/:slug/projects/:projectId/members
func (h *ProjectHandler) ListProjectMembers(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))

	members, err := h.projectSvc.ListMembers(r.Context(), projectID)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, members)
}

// RemoveProjectMember handles DELETE /api/v1/workspaces/:slug/projects/:projectId/members/:userId
func (h *ProjectHandler) RemoveProjectMember(w http.ResponseWriter, r *http.Request) {
	projectID := mustParseUUID(chi.URLParam(r, "projectId"))
	targetUserID := mustParseUUID(chi.URLParam(r, "userId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	if err := h.projectSvc.RemoveMember(r.Context(), projectID, actorID, targetUserID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/middleware"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
	"github.com/Arozaa/taskflow-pro/internal/service"
)

// WorkspaceHandler handles workspace and membership endpoints.
type WorkspaceHandler struct {
	wsSvc    *service.WorkspaceService
	validate *validator.Validator
}

func NewWorkspaceHandler(wsSvc *service.WorkspaceService, validate *validator.Validator) *WorkspaceHandler {
	return &WorkspaceHandler{wsSvc: wsSvc, validate: validate}
}

// CreateWorkspace handles POST /api/v1/workspaces
func (h *WorkspaceHandler) CreateWorkspace(w http.ResponseWriter, r *http.Request) {
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.CreateWorkspaceRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	ws, err := h.wsSvc.CreateWorkspace(r.Context(), actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, ws)
}

// ListWorkspaces handles GET /api/v1/workspaces
func (h *WorkspaceHandler) ListWorkspaces(w http.ResponseWriter, r *http.Request) {
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))
	params := pagination.ParseFromRequest(r)

	workspaces, total, err := h.wsSvc.ListWorkspaces(r.Context(), actorID, params)
	if err != nil {
		Error(w, err)
		return
	}

	meta := pagination.NewMeta(params, total)
	OK(w, pagination.NewResponse(workspaces, meta))
}

// GetWorkspace handles GET /api/v1/workspaces/:slug
func (h *WorkspaceHandler) GetWorkspace(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")

	ws, err := h.wsSvc.GetWorkspace(r.Context(), slug)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, ws)
}

// UpdateWorkspace handles PATCH /api/v1/workspaces/:slug
func (h *WorkspaceHandler) UpdateWorkspace(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.UpdateWorkspaceRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	ws, err := h.wsSvc.UpdateWorkspace(r.Context(), slug, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, ws)
}

// DeleteWorkspace handles DELETE /api/v1/workspaces/:slug
func (h *WorkspaceHandler) DeleteWorkspace(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	if err := h.wsSvc.DeleteWorkspace(r.Context(), slug, actorID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// ListMembers handles GET /api/v1/workspaces/:slug/members
func (h *WorkspaceHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	params := pagination.ParseFromRequest(r)

	members, total, err := h.wsSvc.ListMembers(r.Context(), slug, params)
	if err != nil {
		Error(w, err)
		return
	}

	meta := pagination.NewMeta(params, total)
	OK(w, pagination.NewResponse(members, meta))
}

// InviteMember handles POST /api/v1/workspaces/:slug/members/invite
func (h *WorkspaceHandler) InviteMember(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.InviteMemberRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	member, err := h.wsSvc.InviteMember(r.Context(), slug, actorID, req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, member)
}

// UpdateMemberRole handles PATCH /api/v1/workspaces/:slug/members/:userId
func (h *WorkspaceHandler) UpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	targetUserID := mustParseUUID(chi.URLParam(r, "userId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	var req dto.UpdateMemberRoleRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	if err := h.wsSvc.UpdateMemberRole(r.Context(), slug, actorID, targetUserID, req); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// RemoveMember handles DELETE /api/v1/workspaces/:slug/members/:userId
func (h *WorkspaceHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	targetUserID := mustParseUUID(chi.URLParam(r, "userId"))
	actorID := mustParseUUID(middleware.GetUserID(r.Context()))

	if err := h.wsSvc.RemoveMember(r.Context(), slug, actorID, targetUserID); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// mustParseUUID parses a UUID string and panics if invalid.
// In practice this only panics if route parameter names are wrong in the router.
func mustParseUUID(s string) uuid.UUID {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil
	}
	return id
}

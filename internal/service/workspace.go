package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
	"github.com/Arozaa/taskflow-pro/internal/repository"
	"github.com/Arozaa/taskflow-pro/internal/repository/cache"
)

// WorkspaceService handles workspace and membership business logic.
type WorkspaceService struct {
	wsRepo   repository.WorkspaceRepository
	userRepo repository.UserRepository
	cache    pkgcache.Cache
}

func NewWorkspaceService(
	wsRepo repository.WorkspaceRepository,
	userRepo repository.UserRepository,
	c pkgcache.Cache,
) *WorkspaceService {
	return &WorkspaceService{
		wsRepo:   wsRepo,
		userRepo: userRepo,
		cache:    c,
	}
}

// CreateWorkspace creates a workspace and automatically adds the creator as owner.
func (s *WorkspaceService) CreateWorkspace(ctx context.Context, ownerID uuid.UUID, req dto.CreateWorkspaceRequest) (*domain.Workspace, error) {
	ws := &domain.Workspace{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		OwnerID:     ownerID,
		Plan:        domain.PlanFree,
	}

	if err := s.wsRepo.Create(ctx, ws); err != nil {
		return nil, err
	}

	// Add the creator as owner.
	member := &domain.WorkspaceMember{
		WorkspaceID: ws.ID,
		UserID:      ownerID,
		Role:        domain.WorkspaceRoleOwner,
		InvitedBy:   ownerID,
	}
	if err := s.wsRepo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	return ws, nil
}

// GetWorkspace returns a workspace by slug, with cache-aside.
func (s *WorkspaceService) GetWorkspace(ctx context.Context, slug string) (*domain.Workspace, error) {
	// 1. Try cache
	var ws domain.Workspace
	err := s.cache.Get(ctx, cache.WorkspaceKey(slug), &ws)
	if err == nil {
		return &ws, nil // cache hit
	}

	// 2. Cache miss — hit the database
	dbWS, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// 3. Populate cache for next time (10 min TTL)
	_ = s.cache.Set(ctx, cache.WorkspaceKey(slug), dbWS, 10*time.Minute)

	return dbWS, nil
}

// ListWorkspaces returns all workspaces the user belongs to.
func (s *WorkspaceService) ListWorkspaces(ctx context.Context, userID uuid.UUID, params pagination.Params) ([]domain.Workspace, int64, error) {
	return s.wsRepo.ListForUser(ctx, userID, params)
}

// UpdateWorkspace updates workspace metadata.
func (s *WorkspaceService) UpdateWorkspace(ctx context.Context, slug string, actorID uuid.UUID, req dto.UpdateWorkspaceRequest) (*domain.Workspace, error) {
	ws, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// Authorisation: only owner/admin can update workspace
	member, err := s.wsRepo.GetMember(ctx, ws.ID, actorID)
	if err != nil {
		return nil, apperror.Forbidden("you are not a member of this workspace")
	}
	if !member.Role.CanManageMembers() {
		return nil, apperror.Forbidden("only workspace owners and admins can update workspace settings")
	}

	if req.Name != "" {
		ws.Name = req.Name
	}
	if req.Description != "" {
		ws.Description = req.Description
	}
	if req.LogoURL != "" {
		ws.LogoURL = req.LogoURL
	}

	if err := s.wsRepo.Update(ctx, ws); err != nil {
		return nil, err
	}

	// Invalidate cache
	_ = s.cache.Delete(ctx, cache.WorkspaceKey(slug))

	return ws, nil
}

// DeleteWorkspace soft-deletes a workspace. Only the owner can do this.
func (s *WorkspaceService) DeleteWorkspace(ctx context.Context, slug string, actorID uuid.UUID) error {
	ws, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}

	if ws.OwnerID != actorID {
		return apperror.Forbidden("only the workspace owner can delete the workspace")
	}

	if err := s.wsRepo.SoftDelete(ctx, ws.ID); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, cache.WorkspaceKey(slug))
	return nil
}

// InviteMember adds a user to a workspace by email.
func (s *WorkspaceService) InviteMember(ctx context.Context, slug string, inviterID uuid.UUID, req dto.InviteMemberRequest) (*domain.WorkspaceMember, error) {
	ws, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	// Check inviter has permission
	inviter, err := s.wsRepo.GetMember(ctx, ws.ID, inviterID)
	if err != nil {
		return nil, apperror.Forbidden("you are not a member of this workspace")
	}
	if !inviter.Role.CanManageMembers() {
		return nil, apperror.Forbidden("only workspace owners and admins can invite members")
	}

	// Find the user to invite
	invitee, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, apperror.NotFound("user with email " + req.Email)
	}

	// Prevent owners from being demoted via invite
	if req.Role == "owner" {
		return nil, apperror.BadRequest("cannot assign owner role via invite", nil)
	}

	member := &domain.WorkspaceMember{
		WorkspaceID: ws.ID,
		UserID:      invitee.ID,
		Role:        domain.WorkspaceRole(req.Role),
		InvitedBy:   inviterID,
	}

	if err := s.wsRepo.AddMember(ctx, member); err != nil {
		return nil, err
	}

	// Invalidate members cache
	_ = s.cache.Delete(ctx, cache.WorkspaceMembersKey(ws.ID.String()))

	return member, nil
}

// UpdateMemberRole changes a member's role within a workspace.
func (s *WorkspaceService) UpdateMemberRole(ctx context.Context, slug string, actorID, targetUserID uuid.UUID, req dto.UpdateMemberRoleRequest) error {
	ws, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}

	actor, err := s.wsRepo.GetMember(ctx, ws.ID, actorID)
	if err != nil {
		return apperror.Forbidden("you are not a member of this workspace")
	}
	if !actor.Role.CanManageMembers() {
		return apperror.Forbidden("insufficient permissions")
	}

	// Cannot change the owner's role
	if ws.OwnerID == targetUserID {
		return apperror.BadRequest("cannot change the workspace owner's role", nil)
	}

	if err := s.wsRepo.UpdateMemberRole(ctx, ws.ID, targetUserID, domain.WorkspaceRole(req.Role)); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, cache.WorkspaceMembersKey(ws.ID.String()))
	return nil
}

// RemoveMember removes a user from the workspace.
func (s *WorkspaceService) RemoveMember(ctx context.Context, slug string, actorID, targetUserID uuid.UUID) error {
	ws, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}

	// Users can remove themselves; admins/owners can remove others
	if actorID != targetUserID {
		actor, err := s.wsRepo.GetMember(ctx, ws.ID, actorID)
		if err != nil {
			return apperror.Forbidden("you are not a member of this workspace")
		}
		if !actor.Role.CanManageMembers() {
			return apperror.Forbidden("insufficient permissions")
		}
	}

	// Cannot remove the owner
	if ws.OwnerID == targetUserID {
		return apperror.BadRequest("cannot remove the workspace owner", nil)
	}

	if err := s.wsRepo.RemoveMember(ctx, ws.ID, targetUserID); err != nil {
		return err
	}

	_ = s.cache.Delete(ctx, cache.WorkspaceMembersKey(ws.ID.String()))
	return nil
}

// ListMembers returns workspace members with user details.
func (s *WorkspaceService) ListMembers(ctx context.Context, slug string, params pagination.Params) ([]domain.WorkspaceMember, int64, error) {
	ws, err := s.wsRepo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, 0, err
	}
	return s.wsRepo.ListMembers(ctx, ws.ID, params)
}

// GetMembership returns a user's membership in a workspace (for RBAC checks).
func (s *WorkspaceService) GetMembership(ctx context.Context, workspaceID, userID uuid.UUID) (*domain.WorkspaceMember, error) {
	return s.wsRepo.GetMember(ctx, workspaceID, userID)
}

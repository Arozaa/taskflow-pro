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

// ProjectService handles project and project membership business logic.
type ProjectService struct {
	projectRepo  repository.ProjectRepository
	wsRepo       repository.WorkspaceRepository
	activityRepo repository.ActivityRepository
}

func NewProjectService(
	projectRepo repository.ProjectRepository,
	wsRepo repository.WorkspaceRepository,
	activityRepo repository.ActivityRepository,
) *ProjectService {
	return &ProjectService{
		projectRepo:  projectRepo,
		wsRepo:       wsRepo,
		activityRepo: activityRepo,
	}
}

func (s *ProjectService) CreateProject(ctx context.Context, wsSlug string, ownerID uuid.UUID, req dto.CreateProjectRequest) (*domain.Project, error) {
	ws, err := s.wsRepo.GetBySlug(ctx, wsSlug)
	if err != nil {
		return nil, err
	}

	// Verify actor is a workspace member with create permission
	member, err := s.wsRepo.GetMember(ctx, ws.ID, ownerID)
	if err != nil {
		return nil, apperror.Forbidden("you are not a member of this workspace")
	}
	if !member.Role.CanManageProjects() {
		return nil, apperror.Forbidden("workspace viewers cannot create projects")
	}

	project := &domain.Project{
		WorkspaceID: ws.ID,
		Name:        req.Name,
		Description: req.Description,
		Status:      domain.ProjectStatusActive,
		Visibility:  domain.ProjectVisibility(req.Visibility),
		OwnerID:     ownerID,
		DueDate:     req.DueDate,
	}

	if err := s.projectRepo.Create(ctx, project); err != nil {
		return nil, err
	}

	// Add creator as project manager automatically
	pm := &domain.ProjectMember{
		ProjectID: project.ID,
		UserID:    ownerID,
		Role:      domain.ProjectRoleManager,
	}
	_ = s.projectRepo.AddMember(ctx, pm)

	// Log the activity asynchronously — audit trail shouldn't block the response
	go s.logActivity(ws.ID, ownerID, "project", project.ID, "created", nil)

	return project, nil
}

func (s *ProjectService) GetProject(ctx context.Context, projectID uuid.UUID) (*domain.Project, error) {
	return s.projectRepo.GetByID(ctx, projectID)
}

func (s *ProjectService) ListProjects(ctx context.Context, wsSlug string, query dto.ProjectListQuery, params pagination.Params) ([]domain.Project, int64, error) {
	ws, err := s.wsRepo.GetBySlug(ctx, wsSlug)
	if err != nil {
		return nil, 0, err
	}
	return s.projectRepo.List(ctx, ws.ID, query, params)
}

func (s *ProjectService) UpdateProject(ctx context.Context, projectID, actorID uuid.UUID, req dto.UpdateProjectRequest) (*domain.Project, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, err
	}

	if err := s.requireProjectRole(ctx, projectID, actorID, domain.ProjectRoleManager); err != nil {
		return nil, err
	}

	// Capture before-state for audit log
	before, _ := json.Marshal(project)

	if req.Name != "" {
		project.Name = req.Name
	}
	if req.Description != "" {
		project.Description = req.Description
	}
	if req.Status != "" {
		project.Status = domain.ProjectStatus(req.Status)
	}
	if req.Visibility != "" {
		project.Visibility = domain.ProjectVisibility(req.Visibility)
	}
	if req.DueDate != nil {
		project.DueDate = req.DueDate
	}

	if err := s.projectRepo.Update(ctx, project); err != nil {
		return nil, err
	}

	after, _ := json.Marshal(project)
	changes, _ := json.Marshal(map[string]json.RawMessage{"before": before, "after": after})
	go s.logActivity(project.WorkspaceID, actorID, "project", project.ID, "updated", changes)

	return project, nil
}

func (s *ProjectService) DeleteProject(ctx context.Context, projectID, actorID uuid.UUID) error {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return err
	}

	if err := s.requireProjectRole(ctx, projectID, actorID, domain.ProjectRoleManager); err != nil {
		return err
	}

	if err := s.projectRepo.SoftDelete(ctx, projectID); err != nil {
		return err
	}

	go s.logActivity(project.WorkspaceID, actorID, "project", project.ID, "deleted", nil)
	return nil
}

func (s *ProjectService) AddMember(ctx context.Context, projectID, actorID, targetUserID uuid.UUID, role domain.ProjectRole) error {
	if err := s.requireProjectRole(ctx, projectID, actorID, domain.ProjectRoleManager); err != nil {
		return err
	}

	member := &domain.ProjectMember{
		ProjectID: projectID,
		UserID:    targetUserID,
		Role:      role,
	}
	return s.projectRepo.AddMember(ctx, member)
}

func (s *ProjectService) RemoveMember(ctx context.Context, projectID, actorID, targetUserID uuid.UUID) error {
	if err := s.requireProjectRole(ctx, projectID, actorID, domain.ProjectRoleManager); err != nil {
		return err
	}
	return s.projectRepo.RemoveMember(ctx, projectID, targetUserID)
}

func (s *ProjectService) ListMembers(ctx context.Context, projectID uuid.UUID) ([]domain.ProjectMember, error) {
	return s.projectRepo.ListMembers(ctx, projectID)
}

// requireProjectRole returns a Forbidden error if the actor doesn't have the minimum role.
func (s *ProjectService) requireProjectRole(ctx context.Context, projectID, userID uuid.UUID, minRole domain.ProjectRole) error {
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

// logActivity is a fire-and-forget helper for the audit log.
// It runs in a goroutine so it never blocks the main request.
func (s *ProjectService) logActivity(workspaceID, actorID uuid.UUID, entityType string, entityID uuid.UUID, action string, changes json.RawMessage) {
	ctx := context.Background()
	log := &domain.ActivityLog{
		WorkspaceID: workspaceID,
		ActorID:     actorID,
		EntityType:  entityType,
		EntityID:    entityID,
		Action:      action,
		Changes:     changes,
	}
	_ = s.activityRepo.Create(ctx, log)
}

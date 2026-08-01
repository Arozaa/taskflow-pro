// Package router wires all routes to their handlers.
package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/Arozaa/taskflow-pro/internal/config"
	"github.com/Arozaa/taskflow-pro/internal/handler"
	"github.com/Arozaa/taskflow-pro/internal/middleware"
	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
)

// Deps holds all handler dependencies for route registration.
type Deps struct {
	Health    *handler.HealthHandler
	Auth      *handler.AuthHandler
	Workspace *handler.WorkspaceHandler
	Project   *handler.ProjectHandler
	Task      *handler.TaskHandler
}

// New builds and returns the root Chi router with all routes registered.
func New(cfg *config.Config, deps Deps, tokenMgr *token.Manager, c pkgcache.Cache) http.Handler {
	r := chi.NewRouter()

	// ---- Global middleware ----
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CORS(cfg.CORS.AllowedOrigins))
	r.Use(middleware.RateLimit(c, cfg.Rate.Requests, cfg.Rate.Window))

	// ---- Health (no auth) ----
	r.Get("/health", deps.Health.Liveness)
	r.Get("/readyz", deps.Health.Readiness)

	// ---- API v1 ----
	r.Route("/api/v1", func(r chi.Router) {

		// Auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Use(middleware.StrictRateLimit(c))

			r.Post("/register", deps.Auth.Register)
			r.Post("/login", deps.Auth.Login)
			r.Post("/refresh", deps.Auth.Refresh)

			r.Group(func(r chi.Router) {
				r.Use(middleware.Authenticate(tokenMgr, c))
				r.Post("/logout", deps.Auth.Logout)
				r.Get("/me", deps.Auth.GetMe)
				r.Patch("/me", deps.Auth.UpdateMe)
			})
		})

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(tokenMgr, c))

			r.Route("/workspaces", func(r chi.Router) {
				r.Post("/", deps.Workspace.CreateWorkspace)
				r.Get("/", deps.Workspace.ListWorkspaces)

				r.Route("/{slug}", func(r chi.Router) {
					r.Get("/", deps.Workspace.GetWorkspace)
					r.Patch("/", deps.Workspace.UpdateWorkspace)
					r.Delete("/", deps.Workspace.DeleteWorkspace)

					r.Route("/members", func(r chi.Router) {
						r.Get("/", deps.Workspace.ListMembers)
						r.Post("/invite", deps.Workspace.InviteMember)
						r.Patch("/{userId}", deps.Workspace.UpdateMemberRole)
						r.Delete("/{userId}", deps.Workspace.RemoveMember)
					})

					r.Route("/projects", func(r chi.Router) {
						r.Post("/", deps.Project.CreateProject)
						r.Get("/", deps.Project.ListProjects)

						r.Route("/{projectId}", func(r chi.Router) {
							r.Get("/", deps.Project.GetProject)
							r.Patch("/", deps.Project.UpdateProject)
							r.Delete("/", deps.Project.DeleteProject)

							r.Route("/members", func(r chi.Router) {
								r.Get("/", deps.Project.ListProjectMembers)
								r.Post("/", deps.Project.AddProjectMember)
								r.Delete("/{userId}", deps.Project.RemoveProjectMember)
							})

							r.Route("/tasks", func(r chi.Router) {
								r.Post("/", deps.Task.CreateTask)
								r.Get("/", deps.Task.ListTasks)
							})
						})
					})

					r.Route("/tasks/{taskId}", func(r chi.Router) {
						r.Get("/", deps.Task.GetTask)
						r.Patch("/", deps.Task.UpdateTask)
						r.Delete("/", deps.Task.DeleteTask)
						r.Post("/move", deps.Task.MoveTask)
						r.Post("/assign", deps.Task.AssignTask)

						r.Route("/comments", func(r chi.Router) {
							r.Post("/", deps.Task.AddComment)
							r.Get("/", deps.Task.ListComments)
							r.Patch("/{commentId}", deps.Task.UpdateComment)
							r.Delete("/{commentId}", deps.Task.DeleteComment)
						})

						r.Route("/time-logs", func(r chi.Router) {
							r.Post("/", deps.Task.AddTimeLog)
							r.Get("/", deps.Task.ListTimeLogs)
						})
					})

					r.Delete("/time-logs/{logId}", deps.Task.DeleteTimeLog)
				})
			})
		})

		// Admin routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.Authenticate(tokenMgr, c))
			r.Use(middleware.RequirePlatformRole("admin"))

			r.Route("/admin", func(r chi.Router) {
				r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
					handler.OK(w, map[string]string{"admin": "ok"})
				})
			})
		})
	})

	return r
}

// Package main is the entry point and composition root.
// All dependencies are wired here (Dependency Injection).
// Startup sequence: config → logger → database → infrastructure → services → server.
package main

import (
	"os"

	"github.com/rs/zerolog/log"

	"github.com/Arozaa/taskflow-pro/internal/config"
	"github.com/Arozaa/taskflow-pro/internal/database"
	"github.com/Arozaa/taskflow-pro/internal/handler"
	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/pkg/logger"
	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
	"github.com/Arozaa/taskflow-pro/internal/repository/cache"
	pgRepo "github.com/Arozaa/taskflow-pro/internal/repository/postgres"
	"github.com/Arozaa/taskflow-pro/internal/router"
	"github.com/Arozaa/taskflow-pro/internal/server"
	"github.com/Arozaa/taskflow-pro/internal/service"
)

func main() {
	// ── 1. Configuration ──────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load configuration")
		os.Exit(1)
	}

	// ── 2. Logger ─────────────────────────────────────────────────────────────
	logger.New(cfg.Log.Level, cfg.Log.Format)
	log.Info().Str("env", cfg.App.Env).Msg("TaskFlow Pro starting up")

	// ── 3. Database connections ───────────────────────────────────────────────
	db, err := database.NewPostgres(cfg.Database, cfg.App.Env)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to PostgreSQL")
	}
	log.Info().Msg("PostgreSQL connected")

	redisClient, err := database.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to Redis")
	}
	log.Info().Msg("Redis connected")

	// ── 4. Infrastructure layer ───────────────────────────────────────────────
	// redisCache implements pkgcache.Cache interface
	redisCache := cache.New(redisClient)
	var appCache pkgcache.Cache = redisCache

	tokenMgr := token.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTokenTTL, cfg.JWT.RefreshTokenTTL)
	validate := validator.New()

	// ── 5. Repositories ───────────────────────────────────────────────────────
	userRepo := pgRepo.NewUserRepo(db)
	tokenRepo := pgRepo.NewRefreshTokenRepo(db)
	wsRepo := pgRepo.NewWorkspaceRepo(db)
	projectRepo := pgRepo.NewProjectRepo(db)
	taskRepo := pgRepo.NewTaskRepo(db)
	activityRepo := pgRepo.NewActivityRepo(db)
	notifRepo := pgRepo.NewNotificationRepo(db)
	_ = pgRepo.NewLabelRepo(db) // wired but handler pending

	// ── 6. Services ───────────────────────────────────────────────────────────
	authSvc := service.NewAuthService(userRepo, tokenRepo, tokenMgr, appCache)
	wsSvc := service.NewWorkspaceService(wsRepo, userRepo, appCache)
	projectSvc := service.NewProjectService(projectRepo, wsRepo, activityRepo)
	taskSvc := service.NewTaskService(taskRepo, projectRepo, wsRepo, activityRepo, notifRepo)

	// ── 7. Handlers ───────────────────────────────────────────────────────────
	healthHandler := handler.NewHealthHandler(db, redisClient)
	authHandler := handler.NewAuthHandler(authSvc, validate, cfg.JWT.AccessTokenTTL)
	wsHandler := handler.NewWorkspaceHandler(wsSvc, validate)
	projectHandler := handler.NewProjectHandler(projectSvc, validate)
	taskHandler := handler.NewTaskHandler(taskSvc, validate)

	// ── 8. Router ─────────────────────────────────────────────────────────────
	deps := router.Deps{
		Health:    healthHandler,
		Auth:      authHandler,
		Workspace: wsHandler,
		Project:   projectHandler,
		Task:      taskHandler,
	}

	httpRouter := router.New(cfg, deps, tokenMgr, appCache)

	// ── 9. Server (with graceful shutdown) ────────────────────────────────────
	srv := server.New(httpRouter, cfg.App.Port)

	log.Info().Str("port", cfg.App.Port).Msg("server ready")
	if err := srv.Start(); err != nil {
		log.Fatal().Err(err).Msg("server stopped with error")
	}
}

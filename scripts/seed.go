//go:build ignore

// Seed script — populates the database with sample data for local development.
// Run with: go run ./scripts/seed.go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/Arozaa/taskflow-pro/internal/config"
	"github.com/Arozaa/taskflow-pro/internal/database"
	"github.com/Arozaa/taskflow-pro/internal/domain"
	pgRepo "github.com/Arozaa/taskflow-pro/internal/repository/postgres"
	"github.com/Arozaa/taskflow-pro/internal/pkg/password"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	db, err := database.NewPostgres(cfg.Database, "development")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	userRepo := pgRepo.NewUserRepo(db)
	wsRepo := pgRepo.NewWorkspaceRepo(db)

	// ── Create admin user ──
	hash, _ := password.Hash("Admin1234!")
	admin := &domain.User{
		ID:           uuid.New(),
		Email:        "admin@taskflow.dev",
		Username:     "admin",
		PasswordHash: hash,
		FullName:     "Platform Admin",
		PlatformRole: domain.PlatformRoleAdmin,
		IsVerified:   true,
	}
	if err := userRepo.Create(ctx, admin); err != nil {
		fmt.Printf("admin user (may already exist): %v\n", err)
	} else {
		fmt.Println("✓ created admin user: admin@taskflow.dev / Admin1234!")
	}

	// ── Create regular user ──
	hash2, _ := password.Hash("User1234!")
	user := &domain.User{
		ID:           uuid.New(),
		Email:        "alice@taskflow.dev",
		Username:     "alice",
		PasswordHash: hash2,
		FullName:     "Alice Smith",
		PlatformRole: domain.PlatformRoleUser,
		IsVerified:   true,
	}
	if err := userRepo.Create(ctx, user); err != nil {
		fmt.Printf("alice user (may already exist): %v\n", err)
	} else {
		fmt.Println("✓ created user: alice@taskflow.dev / User1234!")
	}

	// ── Create workspace ──
	ws := &domain.Workspace{
		Name:        "Acme Corp",
		Slug:        "acme-corp",
		Description: "Sample workspace for Acme Corporation",
		OwnerID:     admin.ID,
		Plan:        domain.PlanPro,
	}
	if err := wsRepo.Create(ctx, ws); err != nil {
		fmt.Printf("workspace (may already exist): %v\n", err)
	} else {
		fmt.Println("✓ created workspace: acme-corp")

		// Add owner as member
		_ = wsRepo.AddMember(ctx, &domain.WorkspaceMember{
			WorkspaceID: ws.ID,
			UserID:      admin.ID,
			Role:        domain.WorkspaceRoleOwner,
			InvitedBy:   admin.ID,
			JoinedAt:    time.Now(),
		})

		// Invite alice
		_ = wsRepo.AddMember(ctx, &domain.WorkspaceMember{
			WorkspaceID: ws.ID,
			UserID:      user.ID,
			Role:        domain.WorkspaceRoleMember,
			InvitedBy:   admin.ID,
			JoinedAt:    time.Now(),
		})
		fmt.Println("✓ added alice to acme-corp as member")
	}

	fmt.Println("\nSeed complete. API running at http://localhost:8080")
}

package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/password"
	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
	"github.com/Arozaa/taskflow-pro/internal/service"
	"github.com/Arozaa/taskflow-pro/tests/mocks"
)

func newTestAuthService(userRepo *mocks.UserRepoMock, tokenRepo *mocks.RefreshTokenRepoMock) *service.AuthService {
	tokenMgr := token.NewManager("test-secret-key-at-least-32bytes!!", 15*time.Minute, 7*24*time.Hour)
	cacheMock := mocks.NewCacheMock()
	return service.NewAuthService(userRepo, tokenRepo, tokenMgr, cacheMock)
}

func TestRegister_Success(t *testing.T) {
	userRepo := &mocks.UserRepoMock{
		CreateFn: func(ctx context.Context, user *domain.User) error {
			user.CreatedAt = time.Now()
			user.UpdatedAt = time.Now()
			return nil
		},
	}
	tokenRepo := &mocks.RefreshTokenRepoMock{}

	svc := newTestAuthService(userRepo, tokenRepo)

	resp, err := svc.Register(context.Background(), dto.RegisterRequest{
		Email:    "alice@example.com",
		Username: "alice",
		Password: "securepass123",
		FullName: "Alice Smith",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("expected non-empty access token")
	}
	if resp.RefreshToken == "" {
		t.Error("expected non-empty refresh token")
	}
	if resp.User.Email != "alice@example.com" {
		t.Errorf("expected email %q, got %q", "alice@example.com", resp.User.Email)
	}
	if resp.User.PlatformRole != "user" {
		t.Errorf("expected platform role 'user', got %q", resp.User.PlatformRole)
	}
	if len(userRepo.CreateCalls) != 1 {
		t.Errorf("expected Create to be called once, got %d", len(userRepo.CreateCalls))
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	userRepo := &mocks.UserRepoMock{
		CreateFn: func(ctx context.Context, user *domain.User) error {
			return apperror.Conflict("email or username already exists")
		},
	}
	tokenRepo := &mocks.RefreshTokenRepoMock{}
	svc := newTestAuthService(userRepo, tokenRepo)

	_, err := svc.Register(context.Background(), dto.RegisterRequest{
		Email:    "dup@example.com",
		Username: "dupuser",
		Password: "password123",
		FullName: "Dup User",
	})

	if err == nil {
		t.Fatal("expected error for duplicate email, got nil")
	}

	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected *apperror.AppError, got %T", err)
	}
	if appErr.Code != apperror.CodeConflict {
		t.Errorf("expected code %q, got %q", apperror.CodeConflict, appErr.Code)
	}
}

func TestLogin_Success(t *testing.T) {
	hash, _ := password.Hash("correctpassword")
	userID := uuid.New()

	userRepo := &mocks.UserRepoMock{
		GetByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return &domain.User{
				ID:           userID,
				Email:        email,
				Username:     "alice",
				PasswordHash: hash,
				FullName:     "Alice",
				PlatformRole: domain.PlatformRoleUser,
			}, nil
		},
		UpdateFn: func(ctx context.Context, user *domain.User) error { return nil },
	}
	tokenRepo := &mocks.RefreshTokenRepoMock{}
	svc := newTestAuthService(userRepo, tokenRepo)

	resp, err := svc.Login(context.Background(), dto.LoginRequest{
		Email:    "alice@example.com",
		Password: "correctpassword",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if resp.AccessToken == "" {
		t.Error("expected access token")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	hash, _ := password.Hash("correctpassword")

	userRepo := &mocks.UserRepoMock{
		GetByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return &domain.User{
				ID:           uuid.New(),
				Email:        email,
				PasswordHash: hash,
				PlatformRole: domain.PlatformRoleUser,
			}, nil
		},
	}
	tokenRepo := &mocks.RefreshTokenRepoMock{}
	svc := newTestAuthService(userRepo, tokenRepo)

	_, err := svc.Login(context.Background(), dto.LoginRequest{
		Email:    "alice@example.com",
		Password: "wrongpassword",
	})

	if err == nil {
		t.Fatal("expected error for wrong password, got nil")
	}

	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != apperror.CodeUnauthorized {
		t.Errorf("expected UNAUTHORIZED, got %q", appErr.Code)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	userRepo := &mocks.UserRepoMock{
		GetByEmailFn: func(ctx context.Context, email string) (*domain.User, error) {
			return nil, apperror.NotFound("user")
		},
	}
	tokenRepo := &mocks.RefreshTokenRepoMock{}
	svc := newTestAuthService(userRepo, tokenRepo)

	_, err := svc.Login(context.Background(), dto.LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "anything",
	})

	// Must return generic "invalid credentials" — not "user not found"
	// to prevent email enumeration attacks.
	var appErr *apperror.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T", err)
	}
	if appErr.Code != apperror.CodeUnauthorized {
		t.Errorf("must return UNAUTHORIZED to prevent email enumeration, got %q", appErr.Code)
	}
	if appErr.Message != "invalid credentials" {
		t.Errorf("must return generic message, got %q", appErr.Message)
	}
}

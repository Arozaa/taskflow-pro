// Package mocks provides hand-written mock implementations of repository interfaces.
// We use hand-written mocks instead of a code generator (mockery/gomock) to avoid
// extra toolchain dependencies and to keep things explicit and readable.
//
// Each mock records calls and lets tests configure return values.
package mocks

import (
	"context"
	"sync"

	"github.com/google/uuid"
	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

// UserRepoMock is a mock implementation of repository.UserRepository.
// Tests configure it via the public fields (CreateFn, GetByIDFn, etc.).
type UserRepoMock struct {
	mu sync.Mutex

	// Each function field can be overridden in individual tests.
	// If nil, the method returns zero values and no error.
	CreateFn      func(ctx context.Context, user *domain.User) error
	GetByIDFn     func(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmailFn  func(ctx context.Context, email string) (*domain.User, error)
	GetByUsernameFn func(ctx context.Context, username string) (*domain.User, error)
	UpdateFn      func(ctx context.Context, user *domain.User) error
	SoftDeleteFn  func(ctx context.Context, id uuid.UUID) error
	ListFn        func(ctx context.Context, params pagination.Params) ([]domain.User, int64, error)

	// Call tracking — lets tests assert a method was called with specific args.
	CreateCalls []domain.User
}

func (m *UserRepoMock) Create(ctx context.Context, user *domain.User) error {
	m.mu.Lock()
	m.CreateCalls = append(m.CreateCalls, *user)
	m.mu.Unlock()

	if m.CreateFn != nil {
		return m.CreateFn(ctx, user)
	}
	return nil
}

func (m *UserRepoMock) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	if m.GetByIDFn != nil {
		return m.GetByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *UserRepoMock) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	if m.GetByEmailFn != nil {
		return m.GetByEmailFn(ctx, email)
	}
	return nil, nil
}

func (m *UserRepoMock) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	if m.GetByUsernameFn != nil {
		return m.GetByUsernameFn(ctx, username)
	}
	return nil, nil
}

func (m *UserRepoMock) Update(ctx context.Context, user *domain.User) error {
	if m.UpdateFn != nil {
		return m.UpdateFn(ctx, user)
	}
	return nil
}

func (m *UserRepoMock) SoftDelete(ctx context.Context, id uuid.UUID) error {
	if m.SoftDeleteFn != nil {
		return m.SoftDeleteFn(ctx, id)
	}
	return nil
}

func (m *UserRepoMock) List(ctx context.Context, params pagination.Params) ([]domain.User, int64, error) {
	if m.ListFn != nil {
		return m.ListFn(ctx, params)
	}
	return nil, 0, nil
}

package mocks

import (
	"context"

	"github.com/google/uuid"
	"github.com/Arozaa/taskflow-pro/internal/domain"
)

// RefreshTokenRepoMock mocks repository.RefreshTokenRepository.
type RefreshTokenRepoMock struct {
	CreateFn         func(ctx context.Context, token *domain.RefreshToken) error
	GetByHashFn      func(ctx context.Context, hash string) (*domain.RefreshToken, error)
	RevokeFn         func(ctx context.Context, id uuid.UUID) error
	RevokeAllFn      func(ctx context.Context, userID uuid.UUID) error
	DeleteExpiredFn  func(ctx context.Context) error
}

func (m *RefreshTokenRepoMock) Create(ctx context.Context, token *domain.RefreshToken) error {
	if m.CreateFn != nil {
		return m.CreateFn(ctx, token)
	}
	return nil
}

func (m *RefreshTokenRepoMock) GetByHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	if m.GetByHashFn != nil {
		return m.GetByHashFn(ctx, hash)
	}
	return nil, nil
}

func (m *RefreshTokenRepoMock) Revoke(ctx context.Context, id uuid.UUID) error {
	if m.RevokeFn != nil {
		return m.RevokeFn(ctx, id)
	}
	return nil
}

func (m *RefreshTokenRepoMock) RevokeAllForUser(ctx context.Context, userID uuid.UUID) error {
	if m.RevokeAllFn != nil {
		return m.RevokeAllFn(ctx, userID)
	}
	return nil
}

func (m *RefreshTokenRepoMock) DeleteExpired(ctx context.Context) error {
	if m.DeleteExpiredFn != nil {
		return m.DeleteExpiredFn(ctx)
	}
	return nil
}

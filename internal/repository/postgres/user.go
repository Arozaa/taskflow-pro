// Package postgres provides PostgreSQL implementations of all repository interfaces.
// We use GORM here. Each method is a thin wrapper that:
//   1. Translates domain types to GORM models
//   2. Executes the query
//   3. Translates results back to domain types
//   4. Maps GORM errors to our AppError types
package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/pagination"
)

// userModel is the GORM model. It has database-specific tags.
// It lives in the postgres package, NOT in domain. Domain models
// must stay clean of framework concerns.
type userModel struct {
	ID           uuid.UUID    `gorm:"type:uuid;primaryKey"`
	Email        string       `gorm:"uniqueIndex;not null"`
	Username     string       `gorm:"uniqueIndex;not null"`
	PasswordHash string       `gorm:"not null"`
	FullName     string       `gorm:"not null"`
	AvatarURL    string
	IsVerified   bool
	PlatformRole string `gorm:"not null;default:user"`
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time `gorm:"index"`
}

func (userModel) TableName() string { return "users" }

// toDomain converts a GORM model to a domain entity.
// This is where the translation happens — one direction only.
func (m *userModel) toDomain() *domain.User {
	return &domain.User{
		ID:           m.ID,
		Email:        m.Email,
		Username:     m.Username,
		PasswordHash: m.PasswordHash,
		FullName:     m.FullName,
		AvatarURL:    m.AvatarURL,
		IsVerified:   m.IsVerified,
		PlatformRole: domain.PlatformRole(m.PlatformRole),
		LastLoginAt:  m.LastLoginAt,
		CreatedAt:    m.CreatedAt,
		UpdatedAt:    m.UpdatedAt,
		DeletedAt:    m.DeletedAt,
	}
}

// fromDomain converts a domain entity to a GORM model.
func fromUserDomain(u *domain.User) *userModel {
	return &userModel{
		ID:           u.ID,
		Email:        u.Email,
		Username:     u.Username,
		PasswordHash: u.PasswordHash,
		FullName:     u.FullName,
		AvatarURL:    u.AvatarURL,
		IsVerified:   u.IsVerified,
		PlatformRole: string(u.PlatformRole),
		LastLoginAt:  u.LastLoginAt,
	}
}

// UserRepo is the PostgreSQL implementation of repository.UserRepository.
type UserRepo struct {
	db *gorm.DB
}

// NewUserRepo creates a new UserRepo.
// It accepts *gorm.DB — the dependency is injected, never constructed here.
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, user *domain.User) error {
	// Generate UUID if not set. This lets tests set predictable IDs.
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}

	model := fromUserDomain(user)

	result := r.db.WithContext(ctx).Create(model)
	if result.Error != nil {
		// pg error code 23505 = unique_violation
		if isUniqueViolation(result.Error) {
			return apperror.Conflict("email or username already exists")
		}
		return apperror.Internal(result.Error)
	}

	// Copy DB-generated fields back to the domain object.
	user.CreatedAt = model.CreatedAt
	user.UpdatedAt = model.UpdatedAt
	return nil
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var model userModel
	result := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&model)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal(result.Error)
	}

	return model.toDomain(), nil
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var model userModel
	result := r.db.WithContext(ctx).
		Where("email = ? AND deleted_at IS NULL", email).
		First(&model)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal(result.Error)
	}

	return model.toDomain(), nil
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	var model userModel
	result := r.db.WithContext(ctx).
		Where("username = ? AND deleted_at IS NULL", username).
		First(&model)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user")
		}
		return nil, apperror.Internal(result.Error)
	}

	return model.toDomain(), nil
}

func (r *UserRepo) Update(ctx context.Context, user *domain.User) error {
	result := r.db.WithContext(ctx).
		Model(&userModel{}).
		Where("id = ? AND deleted_at IS NULL", user.ID).
		Updates(map[string]any{
			"full_name":     user.FullName,
			"avatar_url":    user.AvatarURL,
			"is_verified":   user.IsVerified,
			"platform_role": string(user.PlatformRole),
			"last_login_at": user.LastLoginAt,
			"password_hash": user.PasswordHash,
		})

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("user")
	}
	return nil
}

func (r *UserRepo) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	result := r.db.WithContext(ctx).
		Model(&userModel{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now)

	if result.Error != nil {
		return apperror.Internal(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound("user")
	}
	return nil
}

func (r *UserRepo) List(ctx context.Context, params pagination.Params) ([]domain.User, int64, error) {
	var models []userModel
	var total int64

	query := r.db.WithContext(ctx).Model(&userModel{}).Where("deleted_at IS NULL")

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, apperror.Internal(err)
	}

	result := query.
		Order("created_at DESC").
		Offset(params.Offset()).
		Limit(params.Limit).
		Find(&models)

	if result.Error != nil {
		return nil, 0, apperror.Internal(result.Error)
	}

	users := make([]domain.User, len(models))
	for i, m := range models {
		users[i] = *m.toDomain()
	}

	return users, total, nil
}

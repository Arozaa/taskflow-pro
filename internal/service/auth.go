// Package service contains all business logic.
// Services are the heart of the application — they enforce rules,
// coordinate repositories, and are completely independent of HTTP.
package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/domain"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/password"
	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
	"github.com/Arozaa/taskflow-pro/internal/repository"
	"github.com/Arozaa/taskflow-pro/internal/repository/cache"
)

// AuthService handles all authentication and token management.
type AuthService struct {
	userRepo  repository.UserRepository
	tokenRepo repository.RefreshTokenRepository
	tokenMgr  *token.Manager
	cache     pkgcache.Cache
}

// NewAuthService creates an AuthService with all dependencies injected.
// Notice: we accept interfaces (UserRepository), not concrete structs.
// This makes the service independently testable.
func NewAuthService(
	userRepo repository.UserRepository,
	tokenRepo repository.RefreshTokenRepository,
	tokenMgr *token.Manager,
	c pkgcache.Cache,
) *AuthService {
	return &AuthService{
		userRepo:  userRepo,
		tokenRepo: tokenRepo,
		tokenMgr:  tokenMgr,
		cache:     c,
	}
}

// Register creates a new user account.
// Business rules enforced here:
//   - Email must be unique (enforced by DB + checked here for better errors)
//   - Password is hashed before storage
//   - New users start with "user" platform role (never "admin")
func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	// Hash password BEFORE any DB operation.
	// If the DB write fails, we haven't stored an unhashed password anywhere.
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	user := &domain.User{
		ID:           uuid.New(),
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		PlatformRole: domain.PlatformRoleUser, // hardcoded — users can never self-assign admin
		IsVerified:   false,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, err // already an AppError from the repo
	}

	return s.issueTokenPair(ctx, user)
}

// Login authenticates a user by email and password.
// We use a constant-time comparison to prevent timing attacks.
func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Return a generic error — never reveal whether the email exists.
		// Returning "user not found" leaks email enumeration info.
		return nil, apperror.Unauthorized("invalid credentials")
	}

	if err := password.Verify(req.Password, user.PasswordHash); err != nil {
		return nil, apperror.Unauthorized("invalid credentials")
	}

	// Update last_login_at asynchronously — don't block the login response.
	// We pass a background context because the request context may be cancelled
	// after the response is sent.
	go func() {
		now := time.Now().UTC()
		user.LastLoginAt = &now
		if err := s.userRepo.Update(context.Background(), user); err != nil {
			log.Error().Err(err).Str("user_id", user.ID.String()).Msg("failed to update last_login_at")
		}
	}()

	return s.issueTokenPair(ctx, user)
}

// Logout revokes the refresh token and blacklists the access token.
// After this call, both tokens are permanently invalid.
func (s *AuthService) Logout(ctx context.Context, refreshTokenStr, accessTokenJTI string, accessTokenTTL time.Duration) error {
	hash := token.HashToken(refreshTokenStr)

	rt, err := s.tokenRepo.GetByHash(ctx, hash)
	if err != nil {
		// Token not found or already revoked — treat as success (idempotent logout)
		return nil
	}

	if err := s.tokenRepo.Revoke(ctx, rt.ID); err != nil {
		return err
	}

	// Blacklist the access token JTI in Redis. TTL = remaining access token life.
	if accessTokenJTI != "" {
		if err := s.cache.Blacklist(ctx, accessTokenJTI, accessTokenTTL); err != nil {
			log.Warn().Err(err).Str("jti", accessTokenJTI).Msg("failed to blacklist access token")
		}
	}

	return nil
}

// RefreshTokens validates a refresh token and issues a new token pair (rotation).
func (s *AuthService) RefreshTokens(ctx context.Context, refreshTokenStr string) (*dto.AuthResponse, error) {
	hash := token.HashToken(refreshTokenStr)

	rt, err := s.tokenRepo.GetByHash(ctx, hash)
	if err != nil {
		return nil, apperror.Unauthorized("invalid or expired refresh token")
	}

	// Revoke the used token immediately — token rotation.
	if err := s.tokenRepo.Revoke(ctx, rt.ID); err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, rt.UserID)
	if err != nil {
		return nil, apperror.Unauthorized("user not found")
	}

	return s.issueTokenPair(ctx, user)
}

// GetProfile returns the authenticated user's profile.
func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (*domain.User, error) {
	return s.userRepo.GetByID(ctx, userID)
}

// UpdateProfile updates allowed profile fields.
func (s *AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, req dto.UpdateProfileRequest) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.FullName != "" {
		user.FullName = req.FullName
	}
	if req.AvatarURL != "" {
		user.AvatarURL = req.AvatarURL
	}

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}

	// Invalidate the cached profile.
	_ = s.cache.Delete(ctx, cache.UserProfileKey(userID.String()))

	return user, nil
}

// issueTokenPair is a private helper that generates tokens and stores the refresh token.
func (s *AuthService) issueTokenPair(ctx context.Context, user *domain.User) (*dto.AuthResponse, error) {
	pair, err := s.tokenMgr.GenerateTokenPair(
		user.ID.String(),
		user.Email,
		string(user.PlatformRole),
	)
	if err != nil {
		return nil, apperror.Internal(err)
	}

	rt := &domain.RefreshToken{
		UserID:    user.ID,
		TokenHash: token.HashToken(pair.RefreshToken),
		ExpiresAt: time.Now().Add(s.tokenMgr.RefreshTokenTTL()),
	}

	if err := s.tokenRepo.Create(ctx, rt); err != nil {
		return nil, err
	}

	return &dto.AuthResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(s.tokenMgr.AccessTokenTTL().Seconds()),
		User: dto.UserResponse{
			ID:           user.ID.String(),
			Email:        user.Email,
			Username:     user.Username,
			FullName:     user.FullName,
			AvatarURL:    user.AvatarURL,
			IsVerified:   user.IsVerified,
			PlatformRole: string(user.PlatformRole),
		},
	}, nil
}

package handler

import (
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/Arozaa/taskflow-pro/internal/dto"
	"github.com/Arozaa/taskflow-pro/internal/middleware"
	"github.com/Arozaa/taskflow-pro/internal/pkg/validator"
	"github.com/Arozaa/taskflow-pro/internal/service"
)

// AuthHandler handles all authentication endpoints.
type AuthHandler struct {
	authSvc  *service.AuthService
	validate *validator.Validator
	tokenTTL time.Duration
}

func NewAuthHandler(authSvc *service.AuthService, validate *validator.Validator, tokenTTL time.Duration) *AuthHandler {
	return &AuthHandler{
		authSvc:  authSvc,
		validate: validate,
		tokenTTL: tokenTTL,
	}
}

// Register handles POST /api/v1/auth/register
// @Summary      Register a new user
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.RegisterRequest true "Registration payload"
// @Success      201 {object} dto.AuthResponse
// @Failure      409 {object} apperror.AppError
// @Failure      422 {object} apperror.AppError
// @Router       /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	resp, err := h.authSvc.Register(r.Context(), req)
	if err != nil {
		Error(w, err)
		return
	}

	Created(w, resp)
}

// Login handles POST /api/v1/auth/login
// @Summary      Login with email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "Login payload"
// @Success      200 {object} dto.AuthResponse
// @Failure      401 {object} apperror.AppError
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	resp, err := h.authSvc.Login(r.Context(), req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, resp)
}

// Logout handles POST /api/v1/auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req dto.LogoutRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	jti := middleware.GetTokenJTI(r.Context())

	if err := h.authSvc.Logout(r.Context(), req.RefreshToken, jti, h.tokenTTL); err != nil {
		Error(w, err)
		return
	}

	NoContent(w)
}

// Refresh handles POST /api/v1/auth/refresh
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	resp, err := h.authSvc.RefreshTokens(r.Context(), req.RefreshToken)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, resp)
}

// GetMe handles GET /api/v1/auth/me
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r.Context())
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		Error(w, err)
		return
	}

	user, err := h.authSvc.GetProfile(r.Context(), userID)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, user)
}

// UpdateMe handles PATCH /api/v1/auth/me
func (h *AuthHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userIDStr := middleware.GetUserID(r.Context())
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		Error(w, err)
		return
	}

	var req dto.UpdateProfileRequest
	if appErr := h.validate.DecodeAndValidate(r, &req); appErr != nil {
		Error(w, appErr)
		return
	}

	user, err := h.authSvc.UpdateProfile(r.Context(), userID, req)
	if err != nil {
		Error(w, err)
		return
	}

	OK(w, user)
}

// Package middleware contains HTTP middleware for cross-cutting concerns.
package middleware

import (
	"context"
	"net/http"
	"strings"

	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
	"github.com/Arozaa/taskflow-pro/internal/pkg/token"
)

// contextKey is an unexported type to prevent key collisions in context.
type contextKey string

const (
	ContextKeyUserID      contextKey = "user_id"
	ContextKeyUserEmail   contextKey = "user_email"
	ContextKeyUserRole    contextKey = "user_role"
	ContextKeyTokenJTI    contextKey = "token_jti"
	ContextKeyWorkspaceID contextKey = "workspace_id"
)

// Authenticate validates the JWT in the Authorization header and
// injects the user's claims into the request context.
func Authenticate(tokenMgr *token.Manager, c pkgcache.Cache) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				renderError(w, apperror.Unauthorized("authorization header is required"))
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
				renderError(w, apperror.Unauthorized("invalid authorization header format"))
				return
			}

			tokenStr := parts[1]

			claims, err := tokenMgr.ValidateAccessToken(tokenStr)
			if err != nil {
				if err == token.ErrTokenExpired {
					renderError(w, apperror.Unauthorized("access token expired"))
					return
				}
				renderError(w, apperror.Unauthorized("invalid access token"))
				return
			}

			// Check if token has been blacklisted (logged out)
			blacklisted, err := c.IsBlacklisted(r.Context(), claims.ID)
			if err == nil && blacklisted {
				renderError(w, apperror.Unauthorized("token has been revoked"))
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
			ctx = context.WithValue(ctx, ContextKeyUserEmail, claims.Email)
			ctx = context.WithValue(ctx, ContextKeyUserRole, claims.PlatformRole)
			ctx = context.WithValue(ctx, ContextKeyTokenJTI, claims.ID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequirePlatformRole enforces platform-level role. Apply AFTER Authenticate.
func RequirePlatformRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := r.Context().Value(ContextKeyUserRole).(string)
			if !ok || userRole != role {
				renderError(w, apperror.Forbidden("this endpoint requires "+role+" role"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// GetUserID extracts the authenticated user's ID from context.
func GetUserID(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyUserID).(string)
	return v
}

// GetUserRole extracts the platform role from context.
func GetUserRole(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyUserRole).(string)
	return v
}

// GetTokenJTI extracts the JWT ID from context.
func GetTokenJTI(ctx context.Context) string {
	v, _ := ctx.Value(ContextKeyTokenJTI).(string)
	return v
}

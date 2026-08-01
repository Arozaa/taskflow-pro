package middleware

import (
	"fmt"
	"net/http"
	"time"

	pkgcache "github.com/Arozaa/taskflow-pro/internal/pkg/cache"
	"github.com/Arozaa/taskflow-pro/internal/pkg/apperror"
)

// RateLimit implements a sliding window rate limiter using Redis.
func RateLimit(c pkgcache.Cache, maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			identifier := GetUserID(r.Context())
			if identifier == "" {
				identifier = r.RemoteAddr
			}

			key := fmt.Sprintf("rate:%s", identifier)

			count, err := c.IncrRateLimit(r.Context(), key, window)
			if err != nil {
				// Fail open if Redis is unavailable
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", maxRequests))
			remaining := int64(maxRequests) - count
			if remaining < 0 {
				remaining = 0
			}
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

			if count > int64(maxRequests) {
				renderError(w, apperror.TooManyRequests())
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// StrictRateLimit is a tighter limit for sensitive endpoints like /auth/login.
func StrictRateLimit(c pkgcache.Cache) func(http.Handler) http.Handler {
	return RateLimit(c, 10, time.Minute)
}

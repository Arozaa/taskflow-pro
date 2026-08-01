// Package cache defines the Cache interface used by services.
// This allows services to depend on an interface rather than a concrete Redis type,
// making them fully testable without a running Redis instance.
package cache

import (
	"context"
	"time"
)

// Cache is the interface services depend on.
// Both the real RedisCache and CacheMock implement this.
type Cache interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Get(ctx context.Context, key string, dest any) error
	Delete(ctx context.Context, keys ...string) error
	Blacklist(ctx context.Context, jti string, ttl time.Duration) error
	IsBlacklisted(ctx context.Context, jti string) (bool, error)
	IncrRateLimit(ctx context.Context, key string, window time.Duration) (int64, error)
}

// Package cache provides Redis-backed caching operations.
// RedisCache implements the pkgcache.Cache interface.
//
// We use a Cache-Aside pattern:
//   1. On read: check Redis first. If miss, read from DB, then populate Redis.
//   2. On write/delete: update DB, then invalidate (delete) the Redis key.
package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache wraps the Redis client with typed helper methods.
// It implements pkgcache.Cache.
type RedisCache struct {
	client *redis.Client
}

// New creates a RedisCache.
func New(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

// Set serialises value to JSON and stores it with a TTL.
func (c *RedisCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshalling cache value: %w", err)
	}
	return c.client.Set(ctx, key, data, ttl).Err()
}

// Get retrieves a value and deserialises it into dest.
// Returns ErrCacheMiss if the key doesn't exist.
func (c *RedisCache) Get(ctx context.Context, key string, dest any) error {
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return ErrCacheMiss
		}
		return fmt.Errorf("getting from cache: %w", err)
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("unmarshalling cache value: %w", err)
	}
	return nil
}

// Delete removes one or more keys from cache.
func (c *RedisCache) Delete(ctx context.Context, keys ...string) error {
	return c.client.Del(ctx, keys...).Err()
}

// Exists returns true if the key exists in Redis.
func (c *RedisCache) Exists(ctx context.Context, key string) (bool, error) {
	n, err := c.client.Exists(ctx, key).Result()
	return n > 0, err
}

// SetNX sets a key only if it does NOT already exist.
func (c *RedisCache) SetNX(ctx context.Context, key string, value any, ttl time.Duration) (bool, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return false, err
	}
	return c.client.SetNX(ctx, key, data, ttl).Result()
}

// Blacklist adds a JWT JTI to the token blacklist.
func (c *RedisCache) Blacklist(ctx context.Context, jti string, ttl time.Duration) error {
	return c.client.Set(ctx, blacklistKey(jti), "1", ttl).Err()
}

// IsBlacklisted returns true if the JTI has been revoked.
func (c *RedisCache) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	return c.Exists(ctx, blacklistKey(jti))
}

// IncrRateLimit increments a rate limit counter for a key.
func (c *RedisCache) IncrRateLimit(ctx context.Context, key string, window time.Duration) (int64, error) {
	pipe := c.client.Pipeline()
	incrCmd := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return incrCmd.Val(), nil
}

// ---- Key helpers ----

func blacklistKey(jti string) string        { return fmt.Sprintf("blacklist:%s", jti) }
func WorkspaceKey(slug string) string       { return fmt.Sprintf("ws:%s", slug) }
func WorkspaceMembersKey(wsID string) string { return fmt.Sprintf("ws:%s:members", wsID) }
func UserProfileKey(userID string) string   { return fmt.Sprintf("user:%s:profile", userID) }

// ErrCacheMiss is returned when a key is not found in the cache.
var ErrCacheMiss = errors.New("cache miss")

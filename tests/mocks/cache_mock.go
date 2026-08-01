package mocks

import (
	"context"
	"errors"
	"sync"
	"time"
)

// CacheMock is an in-memory mock that implements pkgcache.Cache.
// No Redis needed for unit tests.
type CacheMock struct {
	mu          sync.RWMutex
	store       map[string]string
	blacklisted map[string]bool
}

func NewCacheMock() *CacheMock {
	return &CacheMock{
		store:       make(map[string]string),
		blacklisted: make(map[string]bool),
	}
}

func (c *CacheMock) Set(_ context.Context, key string, _ any, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = "cached"
	return nil
}

func (c *CacheMock) Get(_ context.Context, _ string, _ any) error {
	// Always cache miss in unit tests
	return errors.New("cache miss")
}

func (c *CacheMock) Delete(_ context.Context, keys ...string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, k := range keys {
		delete(c.store, k)
	}
	return nil
}

func (c *CacheMock) Blacklist(_ context.Context, jti string, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.blacklisted[jti] = true
	return nil
}

func (c *CacheMock) IsBlacklisted(_ context.Context, jti string) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.blacklisted[jti], nil
}

func (c *CacheMock) IncrRateLimit(_ context.Context, _ string, _ time.Duration) (int64, error) {
	return 1, nil
}

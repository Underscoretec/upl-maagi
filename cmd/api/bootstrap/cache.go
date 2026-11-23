package bootstrap

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// SimpleMemoryCache is an in-memory cache implementation for development/testing
// TODO: Replace with Redis in production
type SimpleMemoryCache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
}

type cacheItem struct {
	value     []byte
	expiresAt time.Time
}

// NewSimpleMemoryCache creates a new in-memory cache instance with automatic cleanup
func NewSimpleMemoryCache() *SimpleMemoryCache {
	cache := &SimpleMemoryCache{
		items: make(map[string]cacheItem),
	}
	// Start background cleanup
	go cache.cleanup()
	return cache
}

// Get retrieves a value from the cache by key
func (c *SimpleMemoryCache) Get(ctx context.Context, key string) ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	if time.Now().After(item.expiresAt) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	return item.value, nil
}

// Set stores a value in the cache with a TTL in seconds
func (c *SimpleMemoryCache) Set(ctx context.Context, key string, value []byte, ttl int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = cacheItem{
		value:     value,
		expiresAt: time.Now().Add(time.Duration(ttl) * time.Second),
	}

	return nil
}

// Delete removes a value from the cache
func (c *SimpleMemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
	return nil
}

// Exists checks if a key exists and is not expired
func (c *SimpleMemoryCache) Exists(ctx context.Context, key string) (bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return false, nil
	}

	if time.Now().After(item.expiresAt) {
		return false, nil
	}

	return true, nil
}

// Clear removes all cached items matching the pattern
func (c *SimpleMemoryCache) Clear(ctx context.Context, pattern string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Simple pattern matching - for now just clear all if pattern is "*"
	if pattern == "*" {
		c.items = make(map[string]cacheItem)
	}

	return nil
}

// cleanup runs in background and removes expired items every minute
func (c *SimpleMemoryCache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.expiresAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}

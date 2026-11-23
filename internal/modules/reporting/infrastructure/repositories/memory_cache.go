package repositories

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// CacheItem represents a cached item with expiration
type CacheItem struct {
	Value     interface{}
	ExpiresAt time.Time
}

// InMemoryCache provides an in-memory cache implementation for testing
type InMemoryCache struct {
	mu    sync.RWMutex
	items map[string]CacheItem
}

// NewInMemoryCache creates a new in-memory cache
func NewInMemoryCache() *InMemoryCache {
	cache := &InMemoryCache{
		items: make(map[string]CacheItem),
	}
	
	// Start cleanup goroutine
	go cache.cleanup()
	
	return cache
}

// Get retrieves a value from the cache
func (c *InMemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	item, exists := c.items[key]
	if !exists {
		return nil, domain.NewDomainError("not_found", "Cache key not found")
	}
	
	// Check if expired
	if time.Now().After(item.ExpiresAt) {
		// Remove expired item
		delete(c.items, key)
		return nil, domain.NewDomainError("not_found", "Cache key expired")
	}
	
	return item.Value, nil
}

// Set stores a value in the cache with TTL
func (c *InMemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.items[key] = CacheItem{
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
	}
	
	return nil
}

// Delete removes a value from the cache
func (c *InMemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	delete(c.items, key)
	return nil
}

// Clear removes all items from the cache
func (c *InMemoryCache) Clear(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.items = make(map[string]CacheItem)
	return nil
}

// DeletePattern removes all keys matching the given pattern
func (c *InMemoryCache) DeletePattern(ctx context.Context, pattern string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	// Simple pattern matching using filepath.Match
	for key := range c.items {
		matched, err := filepath.Match(pattern, key)
		if err != nil {
			return fmt.Errorf("invalid pattern: %w", err)
		}
		if matched {
			delete(c.items, key)
		}
	}
	
	return nil
}

// GetStats returns cache statistics
func (c *InMemoryCache) GetStats(ctx context.Context) (*reportingDomain.CacheStats, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	totalKeys := int64(len(c.items))
	
	// Calculate memory usage (rough estimation)
	memoryUsage := totalKeys * 100 // Rough estimate of 100 bytes per key-value pair
	
	return &reportingDomain.CacheStats{
		HitCount:    0, // Would need counters to track this properly
		MissCount:   0, // Would need counters to track this properly
		HitRate:     0, // Would need counters to track this properly
		TotalKeys:   totalKeys,
		MemoryUsage: memoryUsage,
		EvictedKeys: 0, // Would need counters to track this properly
		AvgTTL:      time.Hour, // Default assumption
		LastClearAt: nil,
	}, nil
}

// WarmupReportCache warms up the cache for a specific report
func (c *InMemoryCache) WarmupReportCache(ctx context.Context, reportID domain.ID) error {
	// For testing purposes, this is a no-op
	// In a real implementation, this would preload report-related cache entries
	return nil
}

// WarmupDashboardCache warms up the cache for a specific dashboard
func (c *InMemoryCache) WarmupDashboardCache(ctx context.Context, dashboardID domain.ID) error {
	// For testing purposes, this is a no-op
	// In a real implementation, this would preload dashboard-related cache entries
	return nil
}

// cleanup removes expired items periodically
func (c *InMemoryCache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.ExpiresAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}
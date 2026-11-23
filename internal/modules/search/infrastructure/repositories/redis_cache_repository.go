package repositories

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/search/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RedisCacheRepository implements SearchCacheRepository using Redis
type RedisCacheRepository struct {
	cache  sharedDomain.CacheManager
	logger sharedDomain.Logger
}

// NewRedisCacheRepository creates a new Redis cache repository
func NewRedisCacheRepository(
	cache sharedDomain.CacheManager,
	logger sharedDomain.Logger,
) *RedisCacheRepository {
	return &RedisCacheRepository{
		cache:  cache,
		logger: logger,
	}
}

// GetCachedSearch retrieves a cached search result
func (r *RedisCacheRepository) GetCachedSearch(ctx context.Context, cacheKey string) (*domain.SearchResult, error) {
	// Get from cache
	data, err := r.cache.Get(ctx, cacheKey)
	if err != nil {
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}
	
	if len(data) == 0 {
		return nil, fmt.Errorf("cache miss")
	}
	
	// Deserialize
	var result domain.SearchResult
	if err := json.Unmarshal(data, &result); err != nil {
		r.logger.Error("Failed to deserialize cached search result",
			sharedDomain.Field{Key: "cache_key", Value: cacheKey},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to deserialize cached result: %w", err)
	}
	
	r.logger.Debug("Cache hit for search",
		sharedDomain.Field{Key: "cache_key", Value: cacheKey})
	
	return &result, nil
}

// SetCachedSearch stores a search result in cache
func (r *RedisCacheRepository) SetCachedSearch(ctx context.Context, cacheKey string, result *domain.SearchResult, ttl time.Duration) error {
	// Serialize
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("failed to serialize search result: %w", err)
	}
	
	// Store in cache
	if err := r.cache.Set(ctx, cacheKey, data, int(ttl.Seconds())); err != nil {
		return fmt.Errorf("failed to store in cache: %w", err)
	}
	
	r.logger.Debug("Cached search result",
		sharedDomain.Field{Key: "cache_key", Value: cacheKey},
		sharedDomain.Field{Key: "ttl", Value: ttl},
		sharedDomain.Field{Key: "result_count", Value: result.TotalResults})
	
	return nil
}

// InvalidateSearchCache invalidates cached search results matching a pattern
func (r *RedisCacheRepository) InvalidateSearchCache(ctx context.Context, pattern string) error {
	// Use the Clear method from CacheManager interface
	if err := r.cache.Clear(ctx, pattern); err != nil {
		return fmt.Errorf("failed to clear cache with pattern %s: %w", pattern, err)
	}
	
	r.logger.Info("Invalidated search cache",
		sharedDomain.Field{Key: "pattern", Value: pattern})
	
	return nil
}

// GetCacheStats returns cache performance statistics
func (r *RedisCacheRepository) GetCacheStats(ctx context.Context) (*domain.CacheStats, error) {
	// Since the CacheManager interface doesn't provide stats methods,
	// return basic placeholder stats
	stats := &domain.CacheStats{
		HitRate:             0.0,
		MissRate:            0.0,
		TotalRequests:       0,
		CachedQueries:       0,
		AverageResponseTime: 0.0,
		CacheSize:           0,
		MemoryUsage:         0,
	}
	
	r.logger.Debug("Cache stats requested - returning placeholder data")
	
	return stats, nil
}

// WarmupCache pre-loads popular searches into cache
func (r *RedisCacheRepository) WarmupCache(ctx context.Context, popularQueries []domain.SearchQuery) error {
	if len(popularQueries) == 0 {
		r.logger.Debug("No popular queries provided for cache warmup")
		return nil
	}
	
	r.logger.Info("Starting cache warmup",
		sharedDomain.Field{Key: "query_count", Value: len(popularQueries)})
	
	warmedUp := 0
	failed := 0
	
	for _, query := range popularQueries {
		// Generate cache key for the query
		cacheKey := r.generateCacheKey(query)
		
		// Check if already cached
		if _, err := r.GetCachedSearch(ctx, cacheKey); err == nil {
			// Already cached, skip
			continue
		}
		
		// Create a placeholder result for warmup
		// In a real implementation, you might want to execute the search
		// For now, we'll create a minimal placeholder
		placeholder := &domain.SearchResult{
			TotalResults:  0,
			TotalPages:    0,
			CurrentPage:   1,
			ExecutionTime: 0,
			Properties:    []domain.PropertyResult{},
		}
		
		// Cache the placeholder with a shorter TTL for warmup
		warmupTTL := 30 * time.Minute
		if err := r.SetCachedSearch(ctx, cacheKey, placeholder, warmupTTL); err != nil {
			r.logger.Error("Failed to warmup cache for query",
				sharedDomain.Field{Key: "cache_key", Value: cacheKey},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			failed++
			continue
		}
		
		warmedUp++
	}
	
	r.logger.Info("Cache warmup completed",
		sharedDomain.Field{Key: "warmed_up", Value: warmedUp},
		sharedDomain.Field{Key: "failed", Value: failed})
	
	return nil
}

// Helper method to generate cache key for a query (simplified version)
func (r *RedisCacheRepository) generateCacheKey(query domain.SearchQuery) string {
	// Create a simplified cache key for warmup
	keyParts := []string{"search"}
	
	if query.Query != "" {
		keyParts = append(keyParts, fmt.Sprintf("q:%s", query.Query))
	}
	
	if len(query.SearchTypes) > 0 {
		keyParts = append(keyParts, fmt.Sprintf("types:%v", query.SearchTypes))
	}
	
	if query.Location != nil && query.Location.City != "" {
		keyParts = append(keyParts, fmt.Sprintf("city:%s", query.Location.City))
	}
	
	if query.Property != nil && len(query.Property.PropertyTypes) > 0 {
		keyParts = append(keyParts, fmt.Sprintf("ptypes:%v", query.Property.PropertyTypes))
	}
	
	keyParts = append(keyParts, fmt.Sprintf("limit:%d", query.Limit))
	keyParts = append(keyParts, fmt.Sprintf("offset:%d", query.Offset))
	
	return strings.Join(keyParts, ":")
}
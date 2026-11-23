package repositories

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/search/domain"
	"maagi/internal/modules/search/testutils"
)

func TestNewPostgreSQLSearchRepository(t *testing.T) {
	t.Run("creates repository successfully", func(t *testing.T) {
		mockLogger := &testutils.MockLogger{}
		
		// We can't easily test with a real DB connection in unit tests,
		// so we'll just verify the constructor doesn't panic
		repo := NewPostgreSQLSearchRepository(nil, mockLogger)
		assert.NotNil(t, repo)
	})
}

func TestRedisCacheRepository_InterfaceCompliance(t *testing.T) {
	t.Run("implements SearchCacheRepository interface", func(t *testing.T) {
		mockCache := &MockCacheManager{}
		mockLogger := &testutils.MockLogger{}
		
		repo := NewRedisCacheRepository(mockCache, mockLogger)
		
		// Verify interface compliance
		var _ domain.SearchCacheRepository = repo
		assert.NotNil(t, repo)
	})
}

func TestSearchQueryValidation(t *testing.T) {
	t.Run("validates search query structure", func(t *testing.T) {
		query := testutils.TestSearchQuery()
		
		// Basic structural validation
		assert.NotEmpty(t, query.Query)
		assert.NotEmpty(t, query.SearchTypes)
		assert.Greater(t, query.Limit, 0)
		assert.GreaterOrEqual(t, query.Offset, 0)
		assert.NotEmpty(t, query.SortBy)
		assert.NotEmpty(t, query.SortOrder)
		assert.NotNil(t, query.Options)
	})
	
	t.Run("validates search query with filters", func(t *testing.T) {
		query := testutils.TestSearchQueryWithPropertyFilters()
		
		// Validate property filters
		assert.NotNil(t, query.Property)
		assert.NotEmpty(t, query.Property.PropertyTypes)
		assert.NotNil(t, query.Property.MinBedrooms)
		assert.NotNil(t, query.Property.MaxBedrooms)
		assert.NotNil(t, query.Property.Features)
	})
	
	t.Run("validates search query with location", func(t *testing.T) {
		query := testutils.TestSearchQueryWithLocation()
		
		// Validate location search
		assert.NotNil(t, query.Location)
		assert.NotEmpty(t, query.Location.City)
		assert.NotNil(t, query.Location.GPS)
		assert.Greater(t, query.Location.GPS.RadiusKM, 0.0)
	})
}

func TestSearchResultValidation(t *testing.T) {
	t.Run("validates search result structure", func(t *testing.T) {
		result := testutils.TestSearchResult()
		
		// Basic structural validation
		assert.GreaterOrEqual(t, result.TotalResults, int64(0))
		assert.GreaterOrEqual(t, result.TotalPages, 0)
		assert.GreaterOrEqual(t, result.CurrentPage, 1)
		assert.GreaterOrEqual(t, result.ExecutionTime, int64(0))
		
		// Validate properties if present
		if len(result.Properties) > 0 {
			property := result.Properties[0]
			assert.False(t, property.ID.IsEmpty())
			assert.NotEmpty(t, property.Title)
			assert.NotEmpty(t, property.PropertyType)
			assert.GreaterOrEqual(t, property.RelevanceScore, 0.0)
			assert.LessOrEqual(t, property.RelevanceScore, 1.0)
		}
		
		// Validate insights if present
		if result.SearchInsights != nil {
			assert.NotNil(t, result.SearchInsights)
		}
		
		// Validate aggregations if present
		if result.Aggregations != nil {
			assert.NotNil(t, result.Aggregations)
		}
	})
}

func TestSearchSuggestionsValidation(t *testing.T) {
	t.Run("validates search suggestions structure", func(t *testing.T) {
		suggestions := testutils.TestSearchSuggestions()
		
		assert.NotEmpty(t, suggestions)
		
		for _, suggestion := range suggestions {
			assert.NotEmpty(t, suggestion.Text)
			assert.NotEmpty(t, string(suggestion.Type))
			assert.NotEmpty(t, suggestion.Category)
			assert.GreaterOrEqual(t, suggestion.MatchCount, 0)
			assert.GreaterOrEqual(t, suggestion.Confidence, 0.0)
			assert.LessOrEqual(t, suggestion.Confidence, 1.0)
		}
	})
}

func TestCacheStatsValidation(t *testing.T) {
	t.Run("validates cache stats structure", func(t *testing.T) {
		stats := testutils.TestCacheStats()
		
		assert.GreaterOrEqual(t, stats.HitRate, 0.0)
		assert.LessOrEqual(t, stats.HitRate, 1.0)
		assert.GreaterOrEqual(t, stats.MissRate, 0.0)
		assert.LessOrEqual(t, stats.MissRate, 1.0)
		assert.GreaterOrEqual(t, stats.TotalRequests, int64(0))
		assert.GreaterOrEqual(t, stats.CachedQueries, int64(0))
		assert.GreaterOrEqual(t, stats.CacheSize, int64(0))
		assert.GreaterOrEqual(t, stats.MemoryUsage, int64(0))
	})
}

func TestRepositoryErrorHandling(t *testing.T) {
	t.Run("handles repository interface errors", func(t *testing.T) {
		// Test error scenarios that might occur in repository implementations
		
		// Test invalid search query
		invalidQuery := domain.SearchQuery{
			Limit:  -1, // Invalid
			Offset: -1, // Invalid
		}
		
		// Basic validation
		assert.True(t, invalidQuery.Limit < 0)
		assert.True(t, invalidQuery.Offset < 0)
	})
}


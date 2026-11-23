package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// SearchService defines the interface for search service operations
type SearchService interface {
	// Core search operations
	Search(ctx context.Context, tenantID domain.ID, query SearchQuery) (*SearchResult, error)
	SearchProperties(ctx context.Context, tenantID domain.ID, query SearchQuery) ([]PropertyResult, int64, error)
	SearchOwners(ctx context.Context, tenantID domain.ID, query SearchQuery) ([]OwnerResult, int64, error)
	SearchRenters(ctx context.Context, tenantID domain.ID, query SearchQuery) ([]RenterResult, int64, error)
	SearchByLocation(ctx context.Context, tenantID domain.ID, lat, lng, radiusKM float64, query SearchQuery) (*SearchResult, error)
	SearchByBounds(ctx context.Context, tenantID domain.ID, bbox BoundingBox, query SearchQuery) (*SearchResult, error)

	// Specialized search operations
	FullTextSearch(ctx context.Context, tenantID domain.ID, searchText string, searchTypes []SearchType, limit, offset int) (*SearchResult, error)
	SearchAdvanced(ctx context.Context, tenantID domain.ID, query SearchQuery) (*SearchResult, error)
	SearchSimilarProperties(ctx context.Context, tenantID domain.ID, propertyID domain.ID, limit int) ([]PropertyResult, error)

	// Suggestion and analytics
	GetSearchSuggestions(ctx context.Context, tenantID domain.ID, partialQuery string, suggestionTypes []SuggestionType, limit int) ([]SearchSuggestion, error)
	GetSearchAnalytics(ctx context.Context, tenantID domain.ID, dateRange DateRangeFilters) (*SearchAnalytics, error)
	GetPopularSearchTerms(ctx context.Context, tenantID domain.ID, limit int) ([]string, error)

	// Cache operations
	InvalidateSearchCache(ctx context.Context, pattern string) error
	WarmupCache(ctx context.Context, tenantID domain.ID) error
}

// SearchRepository defines the interface for advanced search operations
type SearchRepository interface {
	// Main search operations
	Search(ctx context.Context, query SearchQuery) (*SearchResult, error)
	SearchProperties(ctx context.Context, query SearchQuery) ([]PropertyResult, int64, error)
	SearchSalesListings(ctx context.Context, query SearchQuery) ([]SalesListingResult, int64, error)
	SearchRentalListings(ctx context.Context, query SearchQuery) ([]RentalListingResult, int64, error)
	SearchOwners(ctx context.Context, query SearchQuery) ([]OwnerResult, int64, error)
	SearchRenters(ctx context.Context, query SearchQuery) ([]RenterResult, int64, error)

	// Geospatial search operations
	SearchByDistance(ctx context.Context, lat, lng, radiusKM float64, query SearchQuery) (*SearchResult, error)
	SearchWithinBounds(ctx context.Context, bbox BoundingBox, query SearchQuery) (*SearchResult, error)

	// Full-text search operations
	FullTextSearch(ctx context.Context, searchText string, searchTypes []SearchType, limit, offset int) (*SearchResult, error)

	// Advanced filtering operations
	FilterByJSONB(ctx context.Context, table string, jsonbField string, filters map[string]interface{}) ([]interface{}, error)

	// Aggregation operations
	GetSearchAggregations(ctx context.Context, query SearchQuery) (map[string]interface{}, error)
	GetLocationStats(ctx context.Context, location LocationSearch) (*LocationInsights, error)
	GetPriceStats(ctx context.Context, filters FinancialFilters) (*PriceInsights, error)

	// Auto-complete and suggestions
	GetSearchSuggestions(ctx context.Context, partialQuery string, suggestionTypes []SuggestionType, limit int) ([]SearchSuggestion, error)
	GetPopularSearchTerms(ctx context.Context, tenantID domain.ID, limit int) ([]string, error)

	// Search analytics
	RecordSearchQuery(ctx context.Context, tenantID domain.ID, query SearchQuery, resultCount int64) error
	GetSearchAnalytics(ctx context.Context, tenantID domain.ID, dateRange DateRangeFilters) (*SearchAnalytics, error)
}

// SearchCacheRepository defines the interface for search result caching
type SearchCacheRepository interface {
	// Cache operations
	GetCachedSearch(ctx context.Context, cacheKey string) (*SearchResult, error)
	SetCachedSearch(ctx context.Context, cacheKey string, result *SearchResult, ttl time.Duration) error
	InvalidateSearchCache(ctx context.Context, pattern string) error

	// Cache management
	GetCacheStats(ctx context.Context) (*CacheStats, error)
	WarmupCache(ctx context.Context, popularQueries []SearchQuery) error
}

// SearchAnalytics represents search analytics data
type SearchAnalytics struct {
	TotalSearches          int64               `json:"total_searches"`
	UniqueUsers            int64               `json:"unique_users"`
	AverageResults         float64             `json:"average_results"`
	TopSearchTerms         []TermAnalytics     `json:"top_search_terms"`
	TopFilters             []FilterAnalytics   `json:"top_filters"`
	SearchTrends           []TrendData         `json:"search_trends"`
	ConversionRate         float64             `json:"conversion_rate"` // % of searches leading to property views
	PopularLocations       []LocationAnalytics `json:"popular_locations"`
	PriceRangeDistribution map[string]int64    `json:"price_range_distribution"`
}

// TermAnalytics represents analytics for search terms
type TermAnalytics struct {
	Term           string  `json:"term"`
	Count          int64   `json:"count"`
	AverageResults float64 `json:"average_results"`
	ConversionRate float64 `json:"conversion_rate"`
}

// FilterAnalytics represents analytics for filter usage
type FilterAnalytics struct {
	FilterType        string  `json:"filter_type"`
	FilterValue       string  `json:"filter_value"`
	UsageCount        int64   `json:"usage_count"`
	ResultImprovement float64 `json:"result_improvement"` // % improvement in result relevance
}

// TrendData represents search trend data over time
type TrendData struct {
	Date           time.Time `json:"date"`
	SearchCount    int64     `json:"search_count"`
	UniqueUsers    int64     `json:"unique_users"`
	AverageResults float64   `json:"average_results"`
}

// LocationAnalytics represents analytics for location searches
type LocationAnalytics struct {
	Location      string        `json:"location"`
	SearchCount   int64         `json:"search_count"`
	PropertyCount int64         `json:"property_count"`
	AveragePrice  *domain.Money `json:"average_price,omitempty"`
}

// CacheStats represents cache performance statistics
type CacheStats struct {
	HitRate             float64       `json:"hit_rate"`
	MissRate            float64       `json:"miss_rate"`
	TotalRequests       int64         `json:"total_requests"`
	CachedQueries       int64         `json:"cached_queries"`
	AverageResponseTime time.Duration `json:"average_response_time"`
	CacheSize           int64         `json:"cache_size"`   // in bytes
	MemoryUsage         int64         `json:"memory_usage"` // in bytes
}

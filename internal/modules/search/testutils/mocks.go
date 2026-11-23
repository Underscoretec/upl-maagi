package testutils

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"

	searchDomain "maagi/internal/modules/search/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// MockSearchRepository is a mock implementation of the SearchRepository interface
type MockSearchRepository struct {
	mock.Mock
}

func (m *MockSearchRepository) Search(ctx context.Context, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchRepository) SearchProperties(ctx context.Context, query searchDomain.SearchQuery) ([]searchDomain.PropertyResult, int64, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.PropertyResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchRepository) SearchOwners(ctx context.Context, query searchDomain.SearchQuery) ([]searchDomain.OwnerResult, int64, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.OwnerResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchRepository) SearchRenters(ctx context.Context, query searchDomain.SearchQuery) ([]searchDomain.RenterResult, int64, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.RenterResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchRepository) SearchByDistance(ctx context.Context, lat, lng, radiusKM float64, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, lat, lng, radiusKM, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchRepository) FullTextSearch(ctx context.Context, searchText string, searchTypes []searchDomain.SearchType, limit, offset int) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, searchText, searchTypes, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchRepository) GetSearchSuggestions(ctx context.Context, partialQuery string, suggestionTypes []searchDomain.SuggestionType, limit int) ([]searchDomain.SearchSuggestion, error) {
	args := m.Called(ctx, partialQuery, suggestionTypes, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]searchDomain.SearchSuggestion), args.Error(1)
}

func (m *MockSearchRepository) GetSearchAnalytics(ctx context.Context, tenantID sharedDomain.ID, dateRange searchDomain.DateRangeFilters) (*searchDomain.SearchAnalytics, error) {
	args := m.Called(ctx, tenantID, dateRange)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchAnalytics), args.Error(1)
}

func (m *MockSearchRepository) GetPopularSearchTerms(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]string, error) {
	args := m.Called(ctx, tenantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockSearchRepository) SearchAdvanced(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, tenantID, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchRepository) SearchSalesListings(ctx context.Context, query searchDomain.SearchQuery) ([]searchDomain.SalesListingResult, int64, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.SalesListingResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchRepository) SearchRentalListings(ctx context.Context, query searchDomain.SearchQuery) ([]searchDomain.RentalListingResult, int64, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.RentalListingResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchRepository) SearchWithinBounds(ctx context.Context, bbox searchDomain.BoundingBox, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, bbox, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchRepository) FilterByJSONB(ctx context.Context, table string, jsonbField string, filters map[string]interface{}) ([]interface{}, error) {
	args := m.Called(ctx, table, jsonbField, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]interface{}), args.Error(1)
}

func (m *MockSearchRepository) GetSearchAggregations(ctx context.Context, query searchDomain.SearchQuery) (map[string]interface{}, error) {
	args := m.Called(ctx, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]interface{}), args.Error(1)
}

func (m *MockSearchRepository) GetLocationStats(ctx context.Context, location searchDomain.LocationSearch) (*searchDomain.LocationInsights, error) {
	args := m.Called(ctx, location)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.LocationInsights), args.Error(1)
}

func (m *MockSearchRepository) GetPriceStats(ctx context.Context, filters searchDomain.FinancialFilters) (*searchDomain.PriceInsights, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.PriceInsights), args.Error(1)
}

func (m *MockSearchRepository) RecordSearchQuery(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery, totalResults int64) error {
	args := m.Called(ctx, tenantID, query, totalResults)
	return args.Error(0)
}

// MockSearchCacheRepository is a mock implementation of the SearchCacheRepository interface
type MockSearchCacheRepository struct {
	mock.Mock
}

func (m *MockSearchCacheRepository) GetCachedSearch(ctx context.Context, cacheKey string) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, cacheKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchCacheRepository) SetCachedSearch(ctx context.Context, cacheKey string, result *searchDomain.SearchResult, ttl time.Duration) error {
	args := m.Called(ctx, cacheKey, result, ttl)
	return args.Error(0)
}

func (m *MockSearchCacheRepository) Get(ctx context.Context, cacheKey string) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, cacheKey)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchCacheRepository) Set(ctx context.Context, cacheKey string, result *searchDomain.SearchResult, ttl time.Duration) error {
	args := m.Called(ctx, cacheKey, result, ttl)
	return args.Error(0)
}

func (m *MockSearchCacheRepository) Delete(ctx context.Context, cacheKey string) error {
	args := m.Called(ctx, cacheKey)
	return args.Error(0)
}

func (m *MockSearchCacheRepository) InvalidateSearchCache(ctx context.Context, pattern string) error {
	args := m.Called(ctx, pattern)
	return args.Error(0)
}

func (m *MockSearchCacheRepository) GetCacheStats(ctx context.Context) (*searchDomain.CacheStats, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.CacheStats), args.Error(1)
}

func (m *MockSearchCacheRepository) WarmupCache(ctx context.Context, popularQueries []searchDomain.SearchQuery) error {
	args := m.Called(ctx, popularQueries)
	return args.Error(0)
}

func (m *MockSearchCacheRepository) ClearAll(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// MockLogger is a mock implementation of the Logger interface
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...sharedDomain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Info(msg string, fields ...sharedDomain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Warn(msg string, fields ...sharedDomain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Error(msg string, fields ...sharedDomain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) Fatal(msg string, fields ...sharedDomain.Field) {
	args := make([]interface{}, len(fields)+1)
	args[0] = msg
	for i, field := range fields {
		args[i+1] = field
	}
	m.Called(args...)
}

func (m *MockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	args := make([]interface{}, len(fields))
	for i, field := range fields {
		args[i] = field
	}
	mockArgs := m.Called(args...)
	return mockArgs.Get(0).(sharedDomain.Logger)
}

// NoOpLogger is a no-operation logger that doesn't require mock expectations
type NoOpLogger struct{}

func (n *NoOpLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (n *NoOpLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (n *NoOpLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (n *NoOpLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (n *NoOpLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (n *NoOpLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return n
}

// MockSearchService is a mock implementation of the domain.SearchService interface
type MockSearchService struct {
	mock.Mock
}

func (m *MockSearchService) Search(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, tenantID, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchService) SearchProperties(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery) ([]searchDomain.PropertyResult, int64, error) {
	args := m.Called(ctx, tenantID, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.PropertyResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchService) SearchOwners(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery) ([]searchDomain.OwnerResult, int64, error) {
	args := m.Called(ctx, tenantID, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.OwnerResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchService) SearchRenters(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery) ([]searchDomain.RenterResult, int64, error) {
	args := m.Called(ctx, tenantID, query)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]searchDomain.RenterResult), args.Get(1).(int64), args.Error(2)
}

func (m *MockSearchService) SearchByLocation(ctx context.Context, tenantID sharedDomain.ID, lat, lng, radiusKM float64, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, tenantID, lat, lng, radiusKM, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchService) SearchByBounds(ctx context.Context, tenantID sharedDomain.ID, bbox searchDomain.BoundingBox, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, tenantID, bbox, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchService) FullTextSearch(ctx context.Context, tenantID sharedDomain.ID, searchText string, searchTypes []searchDomain.SearchType, limit, offset int) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, tenantID, searchText, searchTypes, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchService) GetSearchSuggestions(ctx context.Context, tenantID sharedDomain.ID, partialQuery string, suggestionTypes []searchDomain.SuggestionType, limit int) ([]searchDomain.SearchSuggestion, error) {
	args := m.Called(ctx, tenantID, partialQuery, suggestionTypes, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]searchDomain.SearchSuggestion), args.Error(1)
}

func (m *MockSearchService) GetSearchAnalytics(ctx context.Context, tenantID sharedDomain.ID, dateRange searchDomain.DateRangeFilters) (*searchDomain.SearchAnalytics, error) {
	args := m.Called(ctx, tenantID, dateRange)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchAnalytics), args.Error(1)
}

func (m *MockSearchService) SearchAdvanced(ctx context.Context, tenantID sharedDomain.ID, query searchDomain.SearchQuery) (*searchDomain.SearchResult, error) {
	args := m.Called(ctx, tenantID, query)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*searchDomain.SearchResult), args.Error(1)
}

func (m *MockSearchService) SearchSimilarProperties(ctx context.Context, tenantID sharedDomain.ID, propertyID sharedDomain.ID, limit int) ([]searchDomain.PropertyResult, error) {
	args := m.Called(ctx, tenantID, propertyID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]searchDomain.PropertyResult), args.Error(1)
}

func (m *MockSearchService) GetPopularSearchTerms(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]string, error) {
	args := m.Called(ctx, tenantID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]string), args.Error(1)
}

func (m *MockSearchService) InvalidateSearchCache(ctx context.Context, pattern string) error {
	args := m.Called(ctx, pattern)
	return args.Error(0)
}

func (m *MockSearchService) WarmupCache(ctx context.Context, tenantID sharedDomain.ID) error {
	args := m.Called(ctx, tenantID)
	return args.Error(0)
}
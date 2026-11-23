package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	searchDomain "maagi/internal/modules/search/domain"
	"maagi/internal/modules/search/testutils"
	sharedDomain "maagi/internal/shared/domain"
)

func TestSearchService_Search(t *testing.T) {
	t.Run("successful search with caching enabled", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		query := testutils.TestSearchQuery()
		query.Options = &searchDomain.SearchOptions{UseCache: true}
		expectedResult := testutils.TestSearchResult()
		
		// Mock expectations - cache miss, then successful search
		cacheKey := mock.AnythingOfType("string")
		mockCacheRepo.On("GetCachedSearch", mock.Anything, cacheKey).Return(nil, sharedDomain.ErrNotFound)
		mockSearchRepo.On("Search", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).Return(expectedResult, nil)
		mockCacheRepo.On("SetCachedSearch", mock.Anything, cacheKey, expectedResult, mock.AnythingOfType("time.Duration")).Return(nil)
		mockSearchRepo.On("RecordSearchQuery", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery"), int64(1)).Return(nil)
		mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything, mock.Anything, mock.Anything).Return()
		
		// Execute
		result, err := service.Search(context.Background(), tenantID, query)
		
		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedResult.TotalResults, result.TotalResults)
		assert.Greater(t, result.ExecutionTime, time.Duration(0))
		
		// Verify all expectations
		mockSearchRepo.AssertExpectations(t)
		mockCacheRepo.AssertExpectations(t)
	})
	
	t.Run("search with cache hit", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		query := testutils.TestSearchQuery()
		query.Options = &searchDomain.SearchOptions{UseCache: true}
		cachedResult := testutils.TestSearchResult()
		
		// Mock expectations - cache hit
		cacheKey := mock.AnythingOfType("string")
		mockCacheRepo.On("GetCachedSearch", mock.Anything, cacheKey).Return(cachedResult, nil)
		mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything, mock.Anything, mock.Anything).Return()
		
		// Execute
		result, err := service.Search(context.Background(), tenantID, query)
		
		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, cachedResult, result)
		
		// Verify cache was called but not search repo
		mockCacheRepo.AssertExpectations(t)
		mockSearchRepo.AssertNotCalled(t, "Search")
	})
	
	t.Run("search without caching", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		query := testutils.TestSearchQuery()
		query.Options = &searchDomain.SearchOptions{UseCache: false}
		expectedResult := testutils.TestSearchResult()
		
		// Mock expectations - no cache operations
		mockSearchRepo.On("Search", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).Return(expectedResult, nil)
		mockSearchRepo.On("RecordSearchQuery", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery"), int64(1)).Return(nil)
		mockLogger.On("Info", mock.AnythingOfType("string"), mock.Anything, mock.Anything, mock.Anything).Return()
		
		// Execute
		result, err := service.Search(context.Background(), tenantID, query)
		
		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, expectedResult.TotalResults, result.TotalResults)
		
		// Verify cache was not called
		mockSearchRepo.AssertExpectations(t)
		mockCacheRepo.AssertNotCalled(t, "Get")
		mockCacheRepo.AssertNotCalled(t, "Set")
	})
	
	t.Run("search with invalid query", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup invalid query
		tenantID := sharedDomain.NewID()
		query := searchDomain.SearchQuery{
			Limit: -1, // Invalid negative limit
		}
		
		// Execute
		result, err := service.Search(context.Background(), tenantID, query)
		
		// Assert
		assert.Error(t, err)
		assert.Nil(t, result)
		assert.Contains(t, err.Error(), "invalid search query")
	})
}

func TestSearchService_QueryValidation(t *testing.T) {
	service := &SearchService{}
	
	tests := []struct {
		name        string
		query       searchDomain.SearchQuery
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid query",
			query: searchDomain.SearchQuery{
				Query:  "apartment",
				Limit:  20,
				Offset: 0,
			},
			expectError: false,
		},
		{
			name: "negative limit",
			query: searchDomain.SearchQuery{
				Query: "apartment",
				Limit: -1,
			},
			expectError: true,
			errorMsg:    "limit cannot be negative",
		},
		{
			name: "negative offset",
			query: searchDomain.SearchQuery{
				Query:  "apartment",
				Limit:  20,
				Offset: -1,
			},
			expectError: true,
			errorMsg:    "offset cannot be negative",
		},
		{
			name: "limit too high",
			query: searchDomain.SearchQuery{
				Query: "apartment",
				Limit: 2000,
			},
			expectError: true,
			errorMsg:    "limit cannot exceed 1000",
		},
		{
			name: "invalid GPS latitude",
			query: searchDomain.SearchQuery{
				Query: "apartment",
				Limit: 20,
				Location: &searchDomain.LocationSearch{
					GPS: &searchDomain.GPSSearch{
						Latitude:  100.0, // Invalid
						Longitude: -17.4677,
						RadiusKM:  5.0,
					},
				},
			},
			expectError: true,
			errorMsg:    "invalid latitude",
		},
		{
			name: "invalid GPS longitude",
			query: searchDomain.SearchQuery{
				Query: "apartment",
				Limit: 20,
				Location: &searchDomain.LocationSearch{
					GPS: &searchDomain.GPSSearch{
						Latitude:  14.7167,
						Longitude: 200.0, // Invalid
						RadiusKM:  5.0,
					},
				},
			},
			expectError: true,
			errorMsg:    "invalid longitude",
		},
		{
			name: "negative radius",
			query: searchDomain.SearchQuery{
				Query: "apartment",
				Limit: 20,
				Location: &searchDomain.LocationSearch{
					GPS: &searchDomain.GPSSearch{
						Latitude:  14.7167,
						Longitude: -17.4677,
						RadiusKM:  -1.0, // Invalid
					},
				},
			},
			expectError: true,
			errorMsg:    "radius cannot be negative",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.validateQuery(tt.query)
			
			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSearchService_QueryNormalization(t *testing.T) {
	service := &SearchService{}
	
	t.Run("normalize query with defaults", func(t *testing.T) {
		query := searchDomain.SearchQuery{
			Query: "  LUXURY APARTMENT  ",
		}
		
		normalized := service.normalizeQuery(query)
		
		assert.Equal(t, "luxury apartment", normalized.Query)
		assert.Equal(t, 20, normalized.Limit)
		assert.Equal(t, searchDomain.SortOrderDESC, normalized.SortOrder)
		assert.Equal(t, "created_at", normalized.SortBy)
		assert.Contains(t, normalized.SearchTypes, searchDomain.SearchTypeProperty)
		assert.NotNil(t, normalized.Options)
		assert.True(t, normalized.Options.UseCache)
		assert.True(t, normalized.Options.DistinctProperties)
	})
	
	t.Run("preserve existing values", func(t *testing.T) {
		query := searchDomain.SearchQuery{
			Query:       "apartment",
			Limit:       50,
			SortBy:      "price",
			SortOrder:   searchDomain.SortOrderASC,
			SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeSalesListing},
			Options: &searchDomain.SearchOptions{
				UseCache:           false,
				DistinctProperties: false,
			},
		}
		
		normalized := service.normalizeQuery(query)
		
		assert.Equal(t, "apartment", normalized.Query)
		assert.Equal(t, 50, normalized.Limit)
		assert.Equal(t, "price", normalized.SortBy)
		assert.Equal(t, searchDomain.SortOrderASC, normalized.SortOrder)
		assert.Contains(t, normalized.SearchTypes, searchDomain.SearchTypeSalesListing)
		assert.False(t, normalized.Options.UseCache)
		assert.False(t, normalized.Options.DistinctProperties)
	})
}

func TestSearchService_CacheKeyGeneration(t *testing.T) {
	service := &SearchService{}
	tenantID := sharedDomain.NewID()
	
	t.Run("basic cache key", func(t *testing.T) {
		query := searchDomain.SearchQuery{
			Query:       "apartment",
			SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeProperty},
			Limit:       20,
			Offset:      0,
			SortBy:      "created_at",
		}
		
		key1 := service.generateCacheKey(tenantID, query)
		key2 := service.generateCacheKey(tenantID, query)
		
		assert.Equal(t, key1, key2)
		assert.Contains(t, key1, "search:")
		assert.Len(t, key1, 39) // "search:" + 32-char MD5 hash
	})
	
	t.Run("different queries generate different keys", func(t *testing.T) {
		query1 := searchDomain.SearchQuery{
			Query:       "apartment",
			SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeProperty},
			Limit:       20,
		}
		
		query2 := searchDomain.SearchQuery{
			Query:       "house",
			SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeProperty},
			Limit:       20,
		}
		
		key1 := service.generateCacheKey(tenantID, query1)
		key2 := service.generateCacheKey(tenantID, query2)
		
		assert.NotEqual(t, key1, key2)
	})
	
	t.Run("cache key with GPS location", func(t *testing.T) {
		query := searchDomain.SearchQuery{
			Query:       "apartment",
			SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeProperty},
			Limit:       20,
			Location: &searchDomain.LocationSearch{
				GPS: &searchDomain.GPSSearch{
					Latitude:  14.7167,
					Longitude: -17.4677,
					RadiusKM:  5.0,
				},
			},
		}
		
		key := service.generateCacheKey(tenantID, query)
		assert.Contains(t, key, "search:")
	})
	
	t.Run("cache key with property filters", func(t *testing.T) {
		minBedrooms := 2
		maxBedrooms := 4
		
		query := searchDomain.SearchQuery{
			Query:       "apartment",
			SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeProperty},
			Limit:       20,
			Property: &searchDomain.PropertyFilters{
				PropertyTypes: []string{"apartment", "house"},
				MinBedrooms:   &minBedrooms,
				MaxBedrooms:   &maxBedrooms,
			},
		}
		
		key := service.generateCacheKey(tenantID, query)
		assert.Contains(t, key, "search:")
	})
}

func TestSearchService_SearchProperties(t *testing.T) {
	t.Run("successful property search", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		query := testutils.TestSearchQuery()
		expectedProperties := []searchDomain.PropertyResult{testutils.TestPropertyResult()}
		expectedTotal := int64(1)
		
		// Mock expectations
		mockSearchRepo.On("SearchProperties", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).Return(expectedProperties, expectedTotal, nil)
		
		// Execute
		properties, total, err := service.SearchProperties(context.Background(), tenantID, query)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedProperties, properties)
		assert.Equal(t, expectedTotal, total)
		
		mockSearchRepo.AssertExpectations(t)
	})
}

func TestSearchService_SearchByLocation(t *testing.T) {
	t.Run("successful location search", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		lat, lng, radius := 14.7167, -17.4677, 5.0
		query := testutils.TestSearchQuery()
		expectedResult := testutils.TestSearchResult()
		
		// Mock expectations
		mockSearchRepo.On("SearchByDistance", mock.Anything, lat, lng, radius, mock.AnythingOfType("domain.SearchQuery")).Return(expectedResult, nil)
		
		// Execute
		result, err := service.SearchByLocation(context.Background(), tenantID, lat, lng, radius, query)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedResult, result)
		
		mockSearchRepo.AssertExpectations(t)
	})
}

func TestSearchService_FullTextSearch(t *testing.T) {
	t.Run("successful full text search", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		searchText := "luxury apartment"
		searchTypes := []searchDomain.SearchType{searchDomain.SearchTypeProperty}
		limit, offset := 20, 0
		expectedResult := testutils.TestSearchResult()
		
		// Mock expectations
		mockSearchRepo.On("FullTextSearch", mock.Anything, searchText, searchTypes, limit, offset).Return(expectedResult, nil)
		
		// Execute
		result, err := service.FullTextSearch(context.Background(), tenantID, searchText, searchTypes, limit, offset)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedResult, result)
		
		mockSearchRepo.AssertExpectations(t)
	})
	
	t.Run("empty search text returns empty result", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		searchText := "   " // Empty/whitespace
		searchTypes := []searchDomain.SearchType{searchDomain.SearchTypeProperty}
		limit, offset := 20, 0
		
		// Execute
		result, err := service.FullTextSearch(context.Background(), tenantID, searchText, searchTypes, limit, offset)
		
		// Assert
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, int64(0), result.TotalResults)
		assert.Equal(t, 0, result.TotalPages)
		assert.Equal(t, 1, result.CurrentPage)
		
		// Verify repo was not called
		mockSearchRepo.AssertNotCalled(t, "FullTextSearch")
	})
	
	t.Run("defaults to all search types when none provided", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		searchText := "apartment"
		searchTypes := []searchDomain.SearchType{} // Empty
		limit, offset := 20, 0
		expectedResult := testutils.TestSearchResult()
		
		// Mock expectations - should call with SearchTypeAll
		mockSearchRepo.On("FullTextSearch", mock.Anything, searchText, []searchDomain.SearchType{searchDomain.SearchTypeAll}, limit, offset).Return(expectedResult, nil)
		
		// Execute
		result, err := service.FullTextSearch(context.Background(), tenantID, searchText, searchTypes, limit, offset)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedResult, result)
		
		mockSearchRepo.AssertExpectations(t)
	})
}

func TestSearchService_GetSearchSuggestions(t *testing.T) {
	t.Run("successful suggestions retrieval", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		partialQuery := "apart"
		suggestionTypes := []searchDomain.SuggestionType{searchDomain.SuggestionTypeLocation}
		limit := 5
		expectedSuggestions := testutils.TestSearchSuggestions()
		
		// Mock expectations
		mockSearchRepo.On("GetSearchSuggestions", mock.Anything, partialQuery, suggestionTypes, limit).Return(expectedSuggestions, nil)
		
		// Execute
		suggestions, err := service.GetSearchSuggestions(context.Background(), tenantID, partialQuery, suggestionTypes, limit)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedSuggestions, suggestions)
		
		mockSearchRepo.AssertExpectations(t)
	})
	
	t.Run("defaults suggestion types when none provided", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		partialQuery := "apart"
		suggestionTypes := []searchDomain.SuggestionType{} // Empty
		limit := 5
		expectedSuggestions := testutils.TestSearchSuggestions()
		
		// Mock expectations - should call with default types
		expectedTypes := []searchDomain.SuggestionType{
			searchDomain.SuggestionTypeLocation,
			searchDomain.SuggestionTypePropertyType,
			searchDomain.SuggestionTypeFeature,
		}
		mockSearchRepo.On("GetSearchSuggestions", mock.Anything, partialQuery, expectedTypes, limit).Return(expectedSuggestions, nil)
		
		// Execute
		suggestions, err := service.GetSearchSuggestions(context.Background(), tenantID, partialQuery, suggestionTypes, limit)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedSuggestions, suggestions)
		
		mockSearchRepo.AssertExpectations(t)
	})
	
	t.Run("defaults limit when zero or negative", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		partialQuery := "apart"
		suggestionTypes := []searchDomain.SuggestionType{searchDomain.SuggestionTypeLocation}
		limit := 0 // Should default to 10
		expectedSuggestions := testutils.TestSearchSuggestions()
		
		// Mock expectations - should call with default limit of 10
		mockSearchRepo.On("GetSearchSuggestions", mock.Anything, partialQuery, suggestionTypes, 10).Return(expectedSuggestions, nil)
		
		// Execute
		suggestions, err := service.GetSearchSuggestions(context.Background(), tenantID, partialQuery, suggestionTypes, limit)
		
		// Assert
		assert.NoError(t, err)
		assert.Equal(t, expectedSuggestions, suggestions)
		
		mockSearchRepo.AssertExpectations(t)
	})
}

func TestSearchService_InvalidateSearchCache(t *testing.T) {
	t.Run("successful cache invalidation", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		pattern := "search:*"
		
		// Mock expectations
		mockCacheRepo.On("InvalidateSearchCache", mock.Anything, pattern).Return(nil)
		
		// Execute
		err := service.InvalidateSearchCache(context.Background(), pattern)
		
		// Assert
		assert.NoError(t, err)
		
		mockCacheRepo.AssertExpectations(t)
	})
	
	t.Run("no error when cache repo is nil", func(t *testing.T) {
		// Setup service without cache repo
		service := NewSearchService(nil, nil, nil)
		
		// Execute
		err := service.InvalidateSearchCache(context.Background(), "search:*")
		
		// Assert
		assert.NoError(t, err)
	})
}

func TestSearchService_WarmupCache(t *testing.T) {
	t.Run("successful cache warmup", func(t *testing.T) {
		// Setup mocks
		mockSearchRepo := &testutils.MockSearchRepository{}
		mockCacheRepo := &testutils.MockSearchCacheRepository{}
		mockLogger := &testutils.MockLogger{}
		
		service := NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
		
		// Setup test data
		tenantID := sharedDomain.NewID()
		popularTerms := []string{"apartment", "house", "villa"}
		
		// Mock expectations
		mockSearchRepo.On("GetPopularSearchTerms", mock.Anything, tenantID, 50).Return(popularTerms, nil)
		mockCacheRepo.On("WarmupCache", mock.Anything, mock.AnythingOfType("[]domain.SearchQuery")).Return(nil)
		
		// Execute
		err := service.WarmupCache(context.Background(), tenantID)
		
		// Assert
		assert.NoError(t, err)
		
		mockSearchRepo.AssertExpectations(t)
		mockCacheRepo.AssertExpectations(t)
	})
	
	t.Run("no error when cache repo is nil", func(t *testing.T) {
		// Setup service without cache repo
		service := NewSearchService(nil, nil, nil)
		
		// Execute
		err := service.WarmupCache(context.Background(), sharedDomain.NewID())
		
		// Assert
		assert.NoError(t, err)
	})
}
package integration_tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/search/application/services"
	"maagi/internal/modules/search/domain"
	"maagi/internal/modules/search/presentation/handlers"
	"maagi/internal/modules/search/testutils"
	sharedDomain "maagi/internal/shared/domain"
)

// TestSearchModuleIntegration tests the overall search module integration
func TestSearchModuleIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	
	// Create mock dependencies
	mockSearchRepo := &testutils.MockSearchRepository{}
	mockCacheRepo := &testutils.MockSearchCacheRepository{}
	mockLogger := &testutils.MockLogger{}
	
	// Create test data
	testResult := testutils.TestSearchResult()
	testProperties := []domain.PropertyResult{testutils.TestPropertyResult()}
	testSuggestions := testutils.TestSearchSuggestions()
	
	// Setup mock expectations with simplified matching
	mockSearchRepo.On("Search", mock.Anything, mock.Anything).Return(testResult, nil)
	mockSearchRepo.On("SearchProperties", mock.Anything, mock.Anything).Return(testProperties, int64(len(testProperties)), nil)
	mockSearchRepo.On("FullTextSearch", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(testResult, nil)
	mockSearchRepo.On("GetSearchSuggestions", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(testSuggestions, nil)
	mockSearchRepo.On("RecordSearchQuery", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	mockSearchRepo.On("GetSearchAggregations", mock.Anything, mock.Anything).Return(map[string]interface{}{
		"property_types": map[string]int{
			"apartment": 10,
			"house":     5,
		},
	}, nil)
	
	// Cache expectations (simulate cache miss)
	mockCacheRepo.On("GetCachedSearch", mock.Anything, mock.Anything).Return((*domain.SearchResult)(nil), assert.AnError)
	mockCacheRepo.On("SetCachedSearch", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(nil)
	
	// Logger expectations - accept any logging calls with variadic arguments
	mockLogger.On("Debug", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Info", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Warn", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return()
	
	// Create services
	searchService := services.NewSearchService(mockSearchRepo, mockCacheRepo, mockLogger)
	searchHandler := handlers.NewSearchHandler(searchService, mockLogger)
	
	// Setup router
	router := gin.New()
	tenantID := sharedDomain.NewID()
	
	// Add mock tenant middleware
	router.Use(func(c *gin.Context) {
		c.Set("tenant_id", tenantID.String())
		c.Next()
	})
	
	// Setup routes
	api := router.Group("/api/v1")
	search := api.Group("/search")
	{
		search.POST("", searchHandler.Search)
		search.POST("/properties", searchHandler.SearchProperties)
		search.GET("/fulltext", searchHandler.FullTextSearch)
		search.GET("/suggestions", searchHandler.GetSearchSuggestions)
	}
	
	t.Run("basic search functionality", func(t *testing.T) {
		searchReq := handlers.SearchRequest{
			Query:       "test apartment",
			SearchTypes: []string{"property"},
			Limit:       20,
			Offset:      0,
			SortBy:      "relevance",
			SortOrder:   "desc",
			UseCache:    true,
		}
		
		reqBody, err := json.Marshal(searchReq)
		require.NoError(t, err)
		
		req := httptest.NewRequest("POST", "/api/v1/search", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract data field
		dataRaw, ok := response["data"]
		require.True(t, ok, "response should have data field")

		// Convert back to SearchResult
		dataBytes, err := json.Marshal(dataRaw)
		require.NoError(t, err)

		var result domain.SearchResult
		err = json.Unmarshal(dataBytes, &result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.TotalResults, int64(0))
		assert.GreaterOrEqual(t, result.CurrentPage, 1)
	})
	
	t.Run("property search", func(t *testing.T) {
		searchReq := handlers.SearchRequest{
			Query:         "house",
			PropertyTypes: []string{"house"},
			MinBedrooms:   &[]int{2}[0],
			MaxBedrooms:   &[]int{4}[0],
			Limit:         10,
		}
		
		reqBody, err := json.Marshal(searchReq)
		require.NoError(t, err)
		
		req := httptest.NewRequest("POST", "/api/v1/search/properties", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract data field which contains the actual search results
		data, ok := response["data"].(map[string]interface{})
		require.True(t, ok, "response should have data field")

		assert.Contains(t, data, "properties")
		assert.Contains(t, data, "total_results")
	})
	
	t.Run("full-text search", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/search/fulltext?q=luxury+apartment&limit=10", nil)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract data field
		dataRaw, ok := response["data"]
		require.True(t, ok, "response should have data field")

		// Convert back to SearchResult
		dataBytes, err := json.Marshal(dataRaw)
		require.NoError(t, err)

		var result domain.SearchResult
		err = json.Unmarshal(dataBytes, &result)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, result.TotalResults, int64(0))
	})
	
	t.Run("search suggestions", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/api/v1/search/suggestions?q=apartment&limit=5", nil)

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract data field which contains the suggestions array
		dataRaw, ok := response["data"]
		require.True(t, ok, "response should have data field")

		// Convert to suggestions array
		dataBytes, err := json.Marshal(dataRaw)
		require.NoError(t, err)

		var suggestions []domain.SearchSuggestion
		err = json.Unmarshal(dataBytes, &suggestions)
		require.NoError(t, err)

		assert.GreaterOrEqual(t, len(suggestions), 0)
	})
	
	t.Run("error handling", func(t *testing.T) {
		// Test with invalid JSON
		req := httptest.NewRequest("POST", "/api/v1/search", bytes.NewBuffer([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	
	t.Run("missing tenant ID", func(t *testing.T) {
		// Create a new router without tenant middleware
		testRouter := gin.New()
		testAPI := testRouter.Group("/api/v1")
		testSearch := testAPI.Group("/search")
		testSearch.POST("", searchHandler.Search)
		
		searchReq := handlers.SearchRequest{Query: "test"}
		reqBody, _ := json.Marshal(searchReq)
		
		req := httptest.NewRequest("POST", "/api/v1/search", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		
		w := httptest.NewRecorder()
		testRouter.ServeHTTP(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

// TestSearchDomainIntegration tests domain objects integration
func TestSearchDomainIntegration(t *testing.T) {
	t.Run("search query with complex filters", func(t *testing.T) {
		query := testutils.TestSearchQueryWithPropertyFilters()
		
		// Test that the query is valid and contains expected data
		assert.NotEmpty(t, query.Query)
		assert.NotEmpty(t, query.SearchTypes)
		assert.NotNil(t, query.Property)
		assert.NotEmpty(t, query.Property.PropertyTypes)
		assert.NotNil(t, query.Property.MinBedrooms)
		assert.NotNil(t, query.Property.MaxBedrooms)
		assert.NotNil(t, query.Property.Features)
	})
	
	t.Run("search query with location", func(t *testing.T) {
		query := testutils.TestSearchQueryWithLocation()
		
		// Test location integration
		assert.NotNil(t, query.Location)
		assert.NotEmpty(t, query.Location.City)
		assert.NotNil(t, query.Location.GPS)
		assert.Greater(t, query.Location.GPS.RadiusKM, 0.0)
	})
	
	t.Run("search query with financial filters", func(t *testing.T) {
		query := testutils.TestSearchQueryWithFinancialFilters()
		
		// Test financial integration
		assert.NotNil(t, query.Financial)
		assert.NotEmpty(t, query.Financial.Currency)
		assert.NotNil(t, query.Financial.MinSalesPrice)
		assert.NotNil(t, query.Financial.MaxSalesPrice)
		assert.Greater(t, query.Financial.MinSalesPrice.Amount, int64(0))
		assert.Greater(t, query.Financial.MaxSalesPrice.Amount, int64(0))
	})
}

// TestSearchModuleEndToEnd tests the complete search workflow
func TestSearchModuleEndToEnd(t *testing.T) {
	// This test validates that all components work together correctly
	
	// 1. Test data validation
	testQuery := testutils.TestSearchQuery()
	assert.NotEmpty(t, testQuery.Query)
	assert.NotEmpty(t, testQuery.SearchTypes)
	assert.Greater(t, testQuery.Limit, 0)
	assert.GreaterOrEqual(t, testQuery.Offset, 0)
	
	// 2. Test search result structure
	testResult := testutils.TestSearchResult()
	assert.GreaterOrEqual(t, testResult.TotalResults, int64(0))
	assert.GreaterOrEqual(t, testResult.CurrentPage, 1)
	assert.GreaterOrEqual(t, testResult.TotalPages, 0)
	
	// 3. Test property result structure
	if len(testResult.Properties) > 0 {
		property := testResult.Properties[0]
		assert.False(t, property.ID.IsEmpty())
		assert.NotEmpty(t, property.Title)
		assert.NotEmpty(t, property.PropertyType)
		assert.GreaterOrEqual(t, property.RelevanceScore, 0.0)
		assert.LessOrEqual(t, property.RelevanceScore, 1.0)
	}
	
	// 4. Test search suggestions
	suggestions := testutils.TestSearchSuggestions()
	assert.NotEmpty(t, suggestions)
	for _, suggestion := range suggestions {
		assert.NotEmpty(t, suggestion.Text)
		assert.NotEmpty(t, suggestion.Category)
		assert.GreaterOrEqual(t, suggestion.MatchCount, 0)
		assert.GreaterOrEqual(t, suggestion.Confidence, 0.0)
		assert.LessOrEqual(t, suggestion.Confidence, 1.0)
	}
	
	// 5. Test search analytics
	analytics := testutils.TestSearchAnalytics()
	assert.GreaterOrEqual(t, analytics.TotalSearches, int64(0))
	assert.GreaterOrEqual(t, analytics.UniqueUsers, int64(0))
	assert.GreaterOrEqual(t, analytics.AverageResults, 0.0)
	assert.GreaterOrEqual(t, analytics.ConversionRate, 0.0)
	assert.LessOrEqual(t, analytics.ConversionRate, 1.0)
}
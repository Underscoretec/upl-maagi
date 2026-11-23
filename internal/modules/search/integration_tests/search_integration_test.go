package integration_tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"maagi/internal/modules/search/application/services"
	"maagi/internal/modules/search/domain"
	"maagi/internal/modules/search/presentation/handlers"
	"maagi/internal/modules/search/testutils"
	sharedDomain "maagi/internal/shared/domain"
)

// SearchIntegrationTestSuite holds the test environment
type SearchIntegrationTestSuite struct {
	suite.Suite
	Router        *gin.Engine
	Logger        sharedDomain.Logger
	SearchService *services.SearchService
	SearchHandler *handlers.SearchHandler
	TenantID      sharedDomain.ID
	UserID        sharedDomain.ID

	// Test data
	TestPropertyID      sharedDomain.ID
	TestSalesListingID  sharedDomain.ID
	TestRentalListingID sharedDomain.ID
}

// SetupSuite initializes the integration test environment
func (suite *SearchIntegrationTestSuite) SetupSuite() {
	// Use NoOpLogger for simpler testing without mock expectations
	suite.Logger = &testutils.NoOpLogger{}

	// Initialize test database connection
	// For integration tests, we would normally use a test database
	// Here we'll create mock repositories since we don't have a real DB setup
	suite.setupMockEnvironment()

	// Setup test data
	suite.setupTestData()
}

// setupMockEnvironment creates mock services for integration testing
func (suite *SearchIntegrationTestSuite) setupMockEnvironment() {
	// Create mock repositories
	mockSearchRepo := &testutils.MockSearchRepository{}
	mockCacheRepo := &testutils.MockSearchCacheRepository{}

	// Setup mock expectations for basic operations
	suite.setupMockExpectations(mockSearchRepo, mockCacheRepo)

	// Create search service
	suite.SearchService = services.NewSearchService(mockSearchRepo, mockCacheRepo, suite.Logger)

	// Create search handler
	suite.SearchHandler = handlers.NewSearchHandler(suite.SearchService, suite.Logger)

	// Setup Gin router
	gin.SetMode(gin.TestMode)
	suite.Router = gin.New()
	suite.setupRoutes()
}

// setupMockExpectations configures mock repository expectations
func (suite *SearchIntegrationTestSuite) setupMockExpectations(searchRepo *testutils.MockSearchRepository, cacheRepo *testutils.MockSearchCacheRepository) {
	// Setup basic search expectations
	testResult := testutils.TestSearchResult()
	testProperties := []domain.PropertyResult{testutils.TestPropertyResult()}
	testSuggestions := testutils.TestSearchSuggestions()
	testAnalytics := testutils.TestSearchAnalytics()

	// Search operations
	searchRepo.On("Search", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return(testResult, nil)
	searchRepo.On("SearchProperties", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return(testProperties, int64(len(testProperties)), nil)
	searchRepo.On("SearchByDistance", mock.Anything, mock.AnythingOfType("float64"), mock.AnythingOfType("float64"), mock.AnythingOfType("float64"), mock.AnythingOfType("domain.SearchQuery")).
		Return(testResult, nil)
	searchRepo.On("FullTextSearch", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("[]domain.SearchType"), mock.AnythingOfType("int"), mock.AnythingOfType("int")).
		Return(testResult, nil)
	searchRepo.On("GetSearchSuggestions", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("[]domain.SuggestionType"), mock.AnythingOfType("int")).
		Return(testSuggestions, nil)
	searchRepo.On("GetSearchAnalytics", mock.Anything, mock.Anything, mock.AnythingOfType("domain.DateRangeFilters")).
		Return(testAnalytics, nil)
	searchRepo.On("RecordSearchQuery", mock.Anything, mock.Anything, mock.AnythingOfType("domain.SearchQuery"), mock.AnythingOfType("int64")).
		Return(nil)
	searchRepo.On("GetSearchAggregations", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return(map[string]interface{}{
			"property_types": map[string]int{
				"apartment": 15,
				"house":     8,
			},
		}, nil)
	searchRepo.On("GetLocationStats", mock.Anything, mock.AnythingOfType("domain.LocationSearch")).
		Return(&domain.LocationInsights{
			CoveredAreas:    []string{"Dakar", "Plateau"},
			PropertyDensity: 25.5,
		}, nil)
	searchRepo.On("GetPriceStats", mock.Anything, mock.AnythingOfType("domain.FinancialFilters")).
		Return(&domain.PriceInsights{
			AveragePrice: &sharedDomain.Money{Amount: 50000000, Currency: "XOF"},
			PriceRange: &domain.PriceRange{
				MinPrice: &sharedDomain.Money{Amount: 30000000, Currency: "XOF"},
				MaxPrice: &sharedDomain.Money{Amount: 70000000, Currency: "XOF"},
				Currency: "XOF",
			},
		}, nil)

	// Cache operations
	cacheRepo.On("GetCachedSearch", mock.Anything, mock.AnythingOfType("string")).
		Return((*domain.SearchResult)(nil), fmt.Errorf("cache miss"))
	cacheRepo.On("SetCachedSearch", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("*domain.SearchResult"), mock.AnythingOfType("time.Duration")).
		Return(nil)
	cacheRepo.On("InvalidateSearchCache", mock.Anything, mock.AnythingOfType("string")).
		Return(nil)
}

// setupRoutes configures the test routes
func (suite *SearchIntegrationTestSuite) setupRoutes() {
	api := suite.Router.Group("/api/v1")

	// Add mock tenant middleware
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", suite.TenantID.String())
		c.Next()
	})

	// Search routes
	search := api.Group("/search")
	{
		search.POST("", suite.SearchHandler.Search)
		search.POST("/properties", suite.SearchHandler.SearchProperties)
		search.POST("/location", suite.SearchHandler.SearchByLocation)
		search.GET("/fulltext", suite.SearchHandler.FullTextSearch)
		search.GET("/suggestions", suite.SearchHandler.GetSearchSuggestions)
		search.GET("/analytics", suite.SearchHandler.GetSearchAnalytics)
		search.POST("/advanced", suite.SearchHandler.SearchAdvanced)
	}
}

// setupTestData creates test entities
func (suite *SearchIntegrationTestSuite) setupTestData() {
	suite.TenantID = sharedDomain.NewID()
	suite.UserID = sharedDomain.NewID()
	suite.TestPropertyID = sharedDomain.NewID()
	suite.TestSalesListingID = sharedDomain.NewID()
	suite.TestRentalListingID = sharedDomain.NewID()
}

// TearDownSuite cleans up after all tests
func (suite *SearchIntegrationTestSuite) TearDownSuite() {
	// Mock-based suite — no real DB handle to close.
}

// Test comprehensive search functionality
func (suite *SearchIntegrationTestSuite) TestSearchEndToEnd() {
	searchReq := handlers.SearchRequest{
		Query:       "luxury apartment",
		SearchTypes: []string{"property"},
		Limit:       20,
		Offset:      0,
		SortBy:      "relevance",
		SortOrder:   "desc",
		City:        "Dakar",
		UseCache:    true,
	}

	reqBody, err := json.Marshal(searchReq)
	require.NoError(suite.T(), err)

	req := httptest.NewRequest("POST", "/api/v1/search", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert back to SearchResult
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var result domain.SearchResult
	err = json.Unmarshal(dataBytes, &result)
	require.NoError(suite.T(), err)

	assert.GreaterOrEqual(suite.T(), result.TotalResults, int64(0))
	assert.GreaterOrEqual(suite.T(), result.CurrentPage, 1)
	assert.Greater(suite.T(), result.ExecutionTime, time.Duration(0))
}

// Test property-specific search
func (suite *SearchIntegrationTestSuite) TestSearchProperties() {
	searchReq := handlers.SearchRequest{
		Query:         "3 bedroom house",
		PropertyTypes: []string{"house"},
		MinBedrooms:   &[]int{3}[0],
		MaxBedrooms:   &[]int{5}[0],
		HasPool:       &[]bool{true}[0],
		Limit:         10,
	}

	reqBody, err := json.Marshal(searchReq)
	require.NoError(suite.T(), err)

	req := httptest.NewRequest("POST", "/api/v1/search/properties", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	data, ok := response["data"].(map[string]interface{})
	require.True(suite.T(), ok, "response should have data field")

	assert.Contains(suite.T(), data, "properties")
	assert.Contains(suite.T(), data, "total_results")
	assert.Contains(suite.T(), data, "limit")
	assert.Contains(suite.T(), data, "offset")
}

// Test location-based search
func (suite *SearchIntegrationTestSuite) TestSearchByLocation() {
	req := httptest.NewRequest("POST", "/api/v1/search/location?lat=14.7167&lng=-17.4677&radius_km=5.0",
		bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert back to SearchResult
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var result domain.SearchResult
	err = json.Unmarshal(dataBytes, &result)
	require.NoError(suite.T(), err)

	assert.GreaterOrEqual(suite.T(), result.TotalResults, int64(0))
}

// Test full-text search
func (suite *SearchIntegrationTestSuite) TestFullTextSearch() {
	req := httptest.NewRequest("GET", "/api/v1/search/fulltext?q=luxury+apartment&search_types=property&limit=20", nil)

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert back to SearchResult
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var result domain.SearchResult
	err = json.Unmarshal(dataBytes, &result)
	require.NoError(suite.T(), err)

	assert.GreaterOrEqual(suite.T(), result.TotalResults, int64(0))
}

// Test search suggestions
func (suite *SearchIntegrationTestSuite) TestSearchSuggestions() {
	req := httptest.NewRequest("GET", "/api/v1/search/suggestions?q=lux&limit=10", nil)

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert to suggestions array
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var suggestions []domain.SearchSuggestion
	err = json.Unmarshal(dataBytes, &suggestions)
	require.NoError(suite.T(), err)

	assert.GreaterOrEqual(suite.T(), len(suggestions), 0)

	if len(suggestions) > 0 {
		suggestion := suggestions[0]
		assert.NotEmpty(suite.T(), suggestion.Text)
		assert.NotEmpty(suite.T(), suggestion.Category)
		assert.GreaterOrEqual(suite.T(), suggestion.MatchCount, 0)
		assert.GreaterOrEqual(suite.T(), suggestion.Confidence, 0.0)
		assert.LessOrEqual(suite.T(), suggestion.Confidence, 1.0)
	}
}

// Test search analytics
func (suite *SearchIntegrationTestSuite) TestSearchAnalytics() {
	req := httptest.NewRequest("GET", "/api/v1/search/analytics?date_from=2024-01-01&date_to=2024-12-31", nil)

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert back to SearchAnalytics
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var analytics domain.SearchAnalytics
	err = json.Unmarshal(dataBytes, &analytics)
	require.NoError(suite.T(), err)

	assert.GreaterOrEqual(suite.T(), analytics.TotalSearches, int64(0))
	assert.GreaterOrEqual(suite.T(), analytics.UniqueUsers, int64(0))
	assert.GreaterOrEqual(suite.T(), analytics.AverageResults, 0.0)
	assert.GreaterOrEqual(suite.T(), analytics.ConversionRate, 0.0)
	assert.LessOrEqual(suite.T(), analytics.ConversionRate, 1.0)
}

// Test advanced search with all features
func (suite *SearchIntegrationTestSuite) TestAdvancedSearch() {
	searchReq := handlers.SearchRequest{
		Query:               "luxury penthouse with pool",
		PropertyTypes:       []string{"apartment", "penthouse"},
		MinBedrooms:         &[]int{3}[0],
		MaxBedrooms:         &[]int{5}[0],
		MinSalesPrice:       &[]float64{500000.0}[0],
		MaxSalesPrice:       &[]float64{2000000.0}[0],
		Currency:            "XOF",
		HasPool:             &[]bool{true}[0],
		HasBalcony:          &[]bool{true}[0],
		City:                "Dakar",
		UseCache:            true,
		IncludeAggregations: true,
		FullTextSearch:      true,
		FuzzyMatching:       true,
		Limit:               10,
	}

	reqBody, err := json.Marshal(searchReq)
	require.NoError(suite.T(), err)

	req := httptest.NewRequest("POST", "/api/v1/search/advanced", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert back to SearchResult
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var result domain.SearchResult
	err = json.Unmarshal(dataBytes, &result)
	require.NoError(suite.T(), err)

	assert.GreaterOrEqual(suite.T(), result.TotalResults, int64(0))
	assert.NotNil(suite.T(), result.SearchInsights)
	assert.NotNil(suite.T(), result.Aggregations)
}

// Test error handling scenarios
func (suite *SearchIntegrationTestSuite) TestErrorHandling() {
	// Test missing tenant ID (simulate middleware failure)
	suite.Router.GET("/test-no-tenant", func(c *gin.Context) {
		// Don't set tenant_id
		suite.SearchHandler.Search(c)
	})

	req := httptest.NewRequest("GET", "/test-no-tenant", nil)
	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
}

// Test search query validation
func (suite *SearchIntegrationTestSuite) TestSearchQueryValidation() {
	// Test invalid GPS coordinates
	req := httptest.NewRequest("POST", "/api/v1/search/location?lat=invalid&lng=-17.4677&radius_km=5.0",
		bytes.NewBuffer([]byte("{}")))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
}

// Test search performance and response structure
func (suite *SearchIntegrationTestSuite) TestSearchPerformanceAndStructure() {
	searchReq := handlers.SearchRequest{
		Query:       "apartment",
		SearchTypes: []string{"property"},
		Limit:       50,
		UseCache:    true,
	}

	reqBody, err := json.Marshal(searchReq)
	require.NoError(suite.T(), err)

	start := time.Now()

	req := httptest.NewRequest("POST", "/api/v1/search", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)

	elapsed := time.Since(start)

	// Response should be reasonably fast (under 1 second for mocked services)
	assert.Less(suite.T(), elapsed, 1*time.Second)
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	// Unwrap the response from presentation.SendSuccessResponse
	var response map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(suite.T(), err)

	// Extract data field
	dataRaw, ok := response["data"]
	require.True(suite.T(), ok, "response should have data field")

	// Convert back to SearchResult
	dataBytes, err := json.Marshal(dataRaw)
	require.NoError(suite.T(), err)

	var result domain.SearchResult
	err = json.Unmarshal(dataBytes, &result)
	require.NoError(suite.T(), err)

	// Verify response structure
	assert.GreaterOrEqual(suite.T(), result.TotalResults, int64(0))
	assert.GreaterOrEqual(suite.T(), result.TotalPages, 0)
	assert.GreaterOrEqual(suite.T(), result.CurrentPage, 1)
	assert.Greater(suite.T(), result.ExecutionTime, time.Duration(0))

	// If there are properties, verify their structure
	for _, property := range result.Properties {
		assert.False(suite.T(), property.ID.IsEmpty())
		assert.NotEmpty(suite.T(), property.Title)
		assert.NotEmpty(suite.T(), property.PropertyType)
		assert.GreaterOrEqual(suite.T(), property.RelevanceScore, 0.0)
		assert.LessOrEqual(suite.T(), property.RelevanceScore, 1.0)
	}
}

// Run the integration test suite
func TestSearchIntegrationSuite(t *testing.T) {
	suite.Run(t, new(SearchIntegrationTestSuite))
}

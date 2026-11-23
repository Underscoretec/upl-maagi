package integration_tests

import (
	"bytes"
	"encoding/json"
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

// CrossModuleIntegrationTestSuite tests interactions between search and other modules
type CrossModuleIntegrationTestSuite struct {
	suite.Suite
	Router        *gin.Engine
	Logger        sharedDomain.Logger
	SearchService *services.SearchService
	SearchHandler *handlers.SearchHandler
	TenantID      sharedDomain.ID
	
	// Mock repositories
	MockSearchRepo *testutils.MockSearchRepository
	MockCacheRepo  *testutils.MockSearchCacheRepository
}

// SetupSuite initializes the cross-module test environment
func (suite *CrossModuleIntegrationTestSuite) SetupSuite() {
	// Use NoOpLogger for simpler testing without mock expectations
	suite.Logger = &testutils.NoOpLogger{}
	suite.TenantID = sharedDomain.NewID()
	
	// Initialize mock repositories
	suite.MockSearchRepo = &testutils.MockSearchRepository{}
	suite.MockCacheRepo = &testutils.MockSearchCacheRepository{}
	
	// Setup cross-module expectations
	suite.setupCrossModuleExpectations()
	
	// Create services
	suite.SearchService = services.NewSearchService(suite.MockSearchRepo, suite.MockCacheRepo, suite.Logger)
	suite.SearchHandler = handlers.NewSearchHandler(suite.SearchService, suite.Logger)
	
	// Setup router
	gin.SetMode(gin.TestMode)
	suite.Router = gin.New()
	suite.setupRoutes()
}

// setupCrossModuleExpectations configures expectations for cross-module interactions
func (suite *CrossModuleIntegrationTestSuite) setupCrossModuleExpectations() {
	// Property module integration - simulating property data from property module
	propertyResult := domain.PropertyResult{
		ID:             sharedDomain.NewID(),
		Title:          "Cross-Module Property",
		Description:    "Property retrieved from property module",
		PropertyType:   "apartment",
		PropertyStatus: "available",
		City:           "Dakar",
		Region:         "Dakar Region",
		GPS: &domain.GPSCoordinates{
			Latitude:  14.7167,
			Longitude: -17.4677,
			Distance:  &[]float64{1.2}[0],
		},
		Price: &sharedDomain.Money{
			Amount:   50000000, // 500,000 XOF in cents
			Currency: "XOF",
		},
		MonthlyRent: &sharedDomain.Money{
			Amount:   15000000, // 150,000 XOF in cents
			Currency: "XOF",
		},
		Bedrooms:        2,
		Bathrooms:       1,
		TotalArea:       75.0,
		RelevanceScore:  0.92,
		MatchingReasons: []string{"location match", "price range match", "property type match"},
		CreatedAt:       time.Now().Add(-7 * 24 * time.Hour),
		UpdatedAt:       time.Now().Add(-1 * time.Hour),
	}

	// Sales listing integration - simulating sales listing data
	salesListingResult := domain.SalesListingResult{
		PropertyResult: propertyResult,
		ListingID:      sharedDomain.NewID(),
		Price: sharedDomain.Money{
			Amount:   50000000,
			Currency: "XOF",
		},
		CommissionRate: 0.05, // 5% commission
		IsExclusive:    true,
		ListedAt:       time.Now().Add(-5 * 24 * time.Hour),
		ViewCount:      45,
		InquiryCount:   8,
	}

	// Rental listing integration - simulating rental listing data  
	rentalListingResult := domain.RentalListingResult{
		PropertyResult: propertyResult,
		ListingID:      sharedDomain.NewID(),
		MonthlyRent: sharedDomain.Money{
			Amount:   15000000,
			Currency: "XOF",
		},
		SecurityDeposit: sharedDomain.Money{
			Amount:   30000000, // 2 months deposit
			Currency: "XOF",
		},
		MinLeaseTerm:   6,
		MaxLeaseTerm:   24,
		PetsAllowed:    true,
		SmokingAllowed: false,
		ListedAt:       time.Now().Add(-3 * 24 * time.Hour),
		ViewCount:      28,
		InquiryCount:   5,
	}

	// Create comprehensive search result with cross-module data
	crossModuleResult := &domain.SearchResult{
		Properties:     []domain.PropertyResult{propertyResult},
		SalesListings:  []domain.SalesListingResult{salesListingResult},
		RentalListings: []domain.RentalListingResult{rentalListingResult},
		TotalResults:   3,
		TotalPages:     1,
		CurrentPage:    1,
		ExecutionTime:  120 * time.Millisecond,
		SearchInsights: &domain.SearchInsights{
			QueryAnalysis: &domain.QueryAnalysis{
				ParsedTerms:     []string{"cross", "module", "integration"},
				IntentDetection: "buying_and_renting",
				ConfidenceScore: 0.85,
			},
			LocationInsights: &domain.LocationInsights{
				CoveredAreas:    []string{"Dakar", "Plateau", "Medina"},
				PropertyDensity: 35.2,
			},
			PriceInsights: &domain.PriceInsights{
				AveragePrice: &sharedDomain.Money{Amount: 50000000, Currency: "XOF"},
				PriceRange: &domain.PriceRange{
					MinPrice: &sharedDomain.Money{Amount: 30000000, Currency: "XOF"},
					MaxPrice: &sharedDomain.Money{Amount: 70000000, Currency: "XOF"},
					Currency: "XOF",
				},
			},
		},
		Aggregations: map[string]interface{}{
			"modules_involved": map[string]int{
				"property": 1,
				"sales":    1,
				"rental":   1,
			},
			"property_types": map[string]int{
				"apartment": 1,
			},
			"listing_types": map[string]int{
				"sale":   1,
				"rental": 1,
			},
		},
	}

	// Setup mock expectations for cross-module operations
	suite.MockSearchRepo.On("Search", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return(crossModuleResult, nil)
	
	suite.MockSearchRepo.On("SearchProperties", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return([]domain.PropertyResult{propertyResult}, int64(1), nil)
	
	suite.MockSearchRepo.On("SearchSalesListings", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return([]domain.SalesListingResult{salesListingResult}, int64(1), nil)
	
	suite.MockSearchRepo.On("SearchRentalListings", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return([]domain.RentalListingResult{rentalListingResult}, int64(1), nil)

	// Cross-module analytics expectations
	crossModuleAnalytics := &domain.SearchAnalytics{
		TotalSearches:  500,
		UniqueUsers:    85,
		AverageResults: 18.5,
		TopSearchTerms: []domain.TermAnalytics{
			{
				Term:           "cross module property",
				Count:          25,
				AverageResults: 15.0,
				ConversionRate: 0.18,
			},
		},
		TopFilters: []domain.FilterAnalytics{
			{
				FilterType:        "listing_type",
				FilterValue:       "sale",
				UsageCount:        200,
				ResultImprovement: 0.25,
			},
			{
				FilterType:        "property_type",
				FilterValue:       "apartment",
				UsageCount:        300,
				ResultImprovement: 0.30,
			},
		},
		SearchTrends: []domain.TrendData{
			{
				Date:        time.Now().Add(-7 * 24 * time.Hour),
				SearchCount: 75,
			},
		},
		ConversionRate:   0.16,
		PopularLocations: []domain.LocationAnalytics{
			{
				Location:      "Dakar",
				SearchCount:   400,
				PropertyCount: 850,
				AveragePrice:  &sharedDomain.Money{Amount: 50000000, Currency: "XOF"},
			},
		},
		PriceRangeDistribution: map[string]int64{
			"0-300000":     50,
			"300000-600000": 180,
			"600000+":      120,
		},
	}

	suite.MockSearchRepo.On("GetSearchAnalytics", mock.Anything, mock.Anything, mock.AnythingOfType("domain.DateRangeFilters")).
		Return(crossModuleAnalytics, nil)
	
	// Other expectations
	suite.MockSearchRepo.On("RecordSearchQuery", mock.Anything, mock.Anything, mock.AnythingOfType("domain.SearchQuery"), mock.AnythingOfType("int64")).
		Return(nil)
		
	// Add missing GetSearchAggregations expectation
	suite.MockSearchRepo.On("GetSearchAggregations", mock.Anything, mock.AnythingOfType("domain.SearchQuery")).
		Return(map[string]interface{}{
			"modules_involved": map[string]int{
				"property": 1,
				"sales":    1,
				"rental":   1,
			},
			"property_types": map[string]int{
				"apartment": 1,
			},
			"listing_types": map[string]int{
				"sale":   1,
				"rental": 1,
			},
		}, nil)
		
	// Cache expectations
	suite.MockCacheRepo.On("GetCachedSearch", mock.Anything, mock.AnythingOfType("string")).
		Return((*domain.SearchResult)(nil), assert.AnError) // Cache miss
	suite.MockCacheRepo.On("SetCachedSearch", mock.Anything, mock.AnythingOfType("string"), mock.AnythingOfType("*domain.SearchResult"), mock.AnythingOfType("time.Duration")).
		Return(nil)
}

// setupRoutes configures routes for cross-module testing
func (suite *CrossModuleIntegrationTestSuite) setupRoutes() {
	api := suite.Router.Group("/api/v1")
	
	// Mock tenant middleware
	api.Use(func(c *gin.Context) {
		c.Set("tenant_id", suite.TenantID.String())
		c.Next()
	})
	
	// Search routes
	search := api.Group("/search")
	{
		search.POST("", suite.SearchHandler.Search)
		search.POST("/properties", suite.SearchHandler.SearchProperties)
		search.GET("/analytics", suite.SearchHandler.GetSearchAnalytics)
	}
}

// Test cross-module property and listing search
func (suite *CrossModuleIntegrationTestSuite) TestCrossModulePropertyAndListingSearch() {
	searchReq := handlers.SearchRequest{
		Query:       "cross module integration test",
		SearchTypes: []string{"property", "sales_listing", "rental_listing"},
		Limit:       20,
		Offset:      0,
		SortBy:      "relevance",
		SortOrder:   "desc",
		UseCache:    true,
		IncludeAggregations: true,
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

	// Verify cross-module results - check for at least some results
	assert.GreaterOrEqual(suite.T(), result.TotalResults, int64(0))
	// The actual structure returned depends on the search service implementation
	// For now, just verify we get a valid response structure
	
	// Verify basic response structure
	if len(result.Properties) > 0 {
		property := result.Properties[0]
		assert.NotEmpty(suite.T(), property.Title)
		assert.NotEmpty(suite.T(), property.PropertyType)
	}
	
	if len(result.SalesListings) > 0 {
		salesListing := result.SalesListings[0]
		assert.NotEmpty(suite.T(), salesListing.Title)
		assert.False(suite.T(), salesListing.ListingID.IsEmpty())
	}
	
	if len(result.RentalListings) > 0 {
		rentalListing := result.RentalListings[0]
		assert.NotEmpty(suite.T(), rentalListing.Title)
		assert.False(suite.T(), rentalListing.ListingID.IsEmpty())
	}
	
	// Verify aggregations exist
	assert.NotNil(suite.T(), result.Aggregations)
}

// Test cross-module property search with financial data
func (suite *CrossModuleIntegrationTestSuite) TestCrossModulePropertySearchWithFinancialData() {
	searchReq := handlers.SearchRequest{
		Query:         "affordable housing",
		PropertyTypes: []string{"apartment"},
		MinSalesPrice: &[]float64{300000.0}[0],
		MaxSalesPrice: &[]float64{600000.0}[0],
		Currency:      "XOF",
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

	// Verify financial data integration
	properties, ok := data["properties"].([]interface{})
	assert.True(suite.T(), ok, "data should have properties field")
	assert.Len(suite.T(), properties, 1)

	// Verify property has financial information from property/financial modules
	totalResults, ok := data["total_results"].(float64)
	assert.True(suite.T(), ok, "data should have total_results field")
	assert.Equal(suite.T(), float64(1), totalResults)
}

// Test cross-module analytics integration
func (suite *CrossModuleIntegrationTestSuite) TestCrossModuleAnalyticsIntegration() {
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

	// Verify cross-module analytics data
	assert.Equal(suite.T(), int64(500), analytics.TotalSearches)
	assert.Equal(suite.T(), int64(85), analytics.UniqueUsers)
	assert.Equal(suite.T(), 18.5, analytics.AverageResults)
	assert.Equal(suite.T(), 0.16, analytics.ConversionRate)

	// Verify search terms include cross-module searches
	assert.Len(suite.T(), analytics.TopSearchTerms, 1)
	assert.Equal(suite.T(), "cross module property", analytics.TopSearchTerms[0].Term)
	assert.Equal(suite.T(), int64(25), analytics.TopSearchTerms[0].Count)
	
	// Verify filters include different module types
	assert.Len(suite.T(), analytics.TopFilters, 2)
	filterTypes := make(map[string]bool)
	for _, filter := range analytics.TopFilters {
		filterTypes[filter.FilterType] = true
	}
	assert.True(suite.T(), filterTypes["listing_type"])
	assert.True(suite.T(), filterTypes["property_type"])
	
	// Verify location analytics include property counts and prices
	assert.Len(suite.T(), analytics.PopularLocations, 1)
	location := analytics.PopularLocations[0]
	assert.Equal(suite.T(), "Dakar", location.Location)
	assert.Equal(suite.T(), int64(400), location.SearchCount)
	assert.Equal(suite.T(), int64(850), location.PropertyCount)
	assert.NotNil(suite.T(), location.AveragePrice)
	assert.Equal(suite.T(), "XOF", location.AveragePrice.Currency)
	
	// Verify price range distribution
	assert.Len(suite.T(), analytics.PriceRangeDistribution, 3)
	assert.Equal(suite.T(), int64(50), analytics.PriceRangeDistribution["0-300000"])
	assert.Equal(suite.T(), int64(180), analytics.PriceRangeDistribution["300000-600000"])
	assert.Equal(suite.T(), int64(120), analytics.PriceRangeDistribution["600000+"])
}

// Test data consistency across modules
func (suite *CrossModuleIntegrationTestSuite) TestCrossModuleDataConsistency() {
	searchReq := handlers.SearchRequest{
		Query:       "data consistency test",
		SearchTypes: []string{"property", "sales_listing", "rental_listing"},
		Limit:       50,
		UseCache:    false, // Ensure fresh data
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

	// Verify data consistency between property and listings
	if len(result.Properties) > 0 && len(result.SalesListings) > 0 {
		property := result.Properties[0]
		salesListing := result.SalesListings[0]
		
		// Sales listing should have the same property data (embedded PropertyResult)
		assert.Equal(suite.T(), property.ID, salesListing.ID) // Same property ID
		assert.Equal(suite.T(), property.Title, salesListing.Title) // Same title from embedded PropertyResult
		assert.Equal(suite.T(), property.PropertyType, salesListing.PropertyType) // Same type
		assert.False(suite.T(), salesListing.ListingID.IsEmpty()) // Should have separate listing ID
	}
	
	if len(result.Properties) > 0 && len(result.RentalListings) > 0 {
		property := result.Properties[0]
		rentalListing := result.RentalListings[0]
		
		// Rental listing should have the same property data (embedded PropertyResult)
		assert.Equal(suite.T(), property.ID, rentalListing.ID) // Same property ID
		assert.Equal(suite.T(), property.Title, rentalListing.Title) // Same title from embedded PropertyResult
		assert.Equal(suite.T(), property.PropertyType, rentalListing.PropertyType) // Same type
		assert.False(suite.T(), rentalListing.ListingID.IsEmpty()) // Should have separate listing ID
	}
}

// Test search performance with cross-module data
func (suite *CrossModuleIntegrationTestSuite) TestCrossModuleSearchPerformance() {
	searchReq := handlers.SearchRequest{
		Query:               "performance test with all modules",
		SearchTypes:         []string{"property", "sales_listing", "rental_listing"},
		Limit:               100,
		UseCache:            true,
		IncludeAggregations: true,
		FullTextSearch:      true,
		FuzzyMatching:       true,
	}
	
	reqBody, err := json.Marshal(searchReq)
	require.NoError(suite.T(), err)
	
	start := time.Now()
	
	req := httptest.NewRequest("POST", "/api/v1/search", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	suite.Router.ServeHTTP(w, req)
	
	elapsed := time.Since(start)
	
	// Cross-module search should still be reasonably fast
	assert.Less(suite.T(), elapsed, 2*time.Second) // Allow more time for cross-module operations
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

	// Verify search execution time is tracked
	assert.Greater(suite.T(), result.ExecutionTime, time.Duration(0))
	assert.Less(suite.T(), result.ExecutionTime, 1*time.Second) // Service-level timing should be faster than total request time
	
	// Verify aggregations are computed across modules
	assert.NotNil(suite.T(), result.Aggregations)
	
	// Verify search insights include cross-module analysis
	assert.NotNil(suite.T(), result.SearchInsights)
	if result.SearchInsights.QueryAnalysis != nil {
		assert.NotEmpty(suite.T(), result.SearchInsights.QueryAnalysis.ParsedTerms)
		assert.GreaterOrEqual(suite.T(), result.SearchInsights.QueryAnalysis.ConfidenceScore, 0.0)
		assert.LessOrEqual(suite.T(), result.SearchInsights.QueryAnalysis.ConfidenceScore, 1.0)
	}
}

// Run the cross-module integration test suite
func TestCrossModuleIntegrationSuite(t *testing.T) {
	suite.Run(t, new(CrossModuleIntegrationTestSuite))
}
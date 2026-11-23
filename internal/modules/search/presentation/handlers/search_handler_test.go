package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/search/domain"
	"maagi/internal/modules/search/testutils"
	sharedDomain "maagi/internal/shared/domain"
)

func TestNewSearchHandler(t *testing.T) {
	t.Run("creates handler successfully", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}

		handler := NewSearchHandler(mockService, mockLogger)

		assert.NotNil(t, handler)
		assert.Equal(t, mockService, handler.searchService)
		assert.Equal(t, mockLogger, handler.logger)
	})
}

func TestSearchHandler_Search(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful search", func(t *testing.T) {
		// Setup
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedResult := testutils.TestSearchResult()

		// Mock expectations
		mockService.On("Search", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery")).
			Return(expectedResult, nil)

		// Create request
		searchReq := SearchRequest{
			Query:       "test property",
			SearchTypes: []string{"property"},
			Limit:       20,
			Offset:      0,
			SortBy:      "relevance",
			SortOrder:   "desc",
		}
		reqBody, _ := json.Marshal(searchReq)

		// Setup Gin context
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search", bytes.NewBuffer(reqBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		// Execute
		handler.Search(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract the data field which contains the actual result
		data, ok := response["data"].(map[string]interface{})
		require.True(t, ok, "response should have data field")

		totalResults, ok := data["total_results"].(float64)
		require.True(t, ok, "data should have total_results field")
		assert.Equal(t, float64(expectedResult.TotalResults), totalResults)

		mockService.AssertExpectations(t)
	})

	t.Run("missing tenant ID", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search", bytes.NewBuffer([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		// No tenant_id set

		handler.Search(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid tenant ID format", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search", bytes.NewBuffer([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", 123) // Invalid type

		handler.Search(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid JSON request", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		// Mock logger expectations
		mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything).Return()

		tenantID := sharedDomain.NewID()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search", bytes.NewBuffer([]byte("invalid json")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		handler.Search(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("search service error", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		// Mock expectations
		mockService.On("Search", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery")).
			Return((*domain.SearchResult)(nil), assert.AnError)
		mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything, mock.Anything).Return()

		searchReq := SearchRequest{Query: "test"}
		reqBody, _ := json.Marshal(searchReq)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search", bytes.NewBuffer(reqBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		handler.Search(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestSearchHandler_SearchProperties(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful property search", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedProperties := []domain.PropertyResult{testutils.TestPropertyResult()}
		expectedTotal := int64(1)

		// Mock expectations
		mockService.On("SearchProperties", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery")).
			Return(expectedProperties, expectedTotal, nil)

		searchReq := SearchRequest{
			Query: "test property",
			Limit: 20,
		}
		reqBody, _ := json.Marshal(searchReq)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search/properties", bytes.NewBuffer(reqBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		handler.SearchProperties(c)

		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract the data field which contains the actual result
		data, ok := response["data"].(map[string]interface{})
		require.True(t, ok, "response should have data field")

		totalResults, ok := data["total_results"].(float64)
		require.True(t, ok, "data should have total_results field")
		assert.Equal(t, float64(expectedTotal), totalResults)

		properties, ok := data["properties"]
		require.True(t, ok, "data should have properties field")
		assert.NotNil(t, properties)

		mockService.AssertExpectations(t)
	})

	t.Run("property search service error", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		// Mock expectations
		mockService.On("SearchProperties", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery")).
			Return(([]domain.PropertyResult)(nil), int64(0), assert.AnError)
		mockLogger.On("Error", mock.AnythingOfType("string"), mock.Anything, mock.Anything).Return()

		searchReq := SearchRequest{Query: "test"}
		reqBody, _ := json.Marshal(searchReq)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search/properties", bytes.NewBuffer(reqBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		handler.SearchProperties(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestSearchHandler_SearchByLocation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful location search", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedResult := testutils.TestSearchResult()

		lat := 40.7128
		lng := -74.0060
		radiusKM := 5.0

		// Mock expectations
		mockService.On("SearchByLocation", mock.Anything, tenantID, lat, lng, radiusKM, mock.AnythingOfType("domain.SearchQuery")).
			Return(expectedResult, nil)

		// Create URL with query parameters
		u, _ := url.Parse("/search/location")
		q := u.Query()
		q.Set("lat", strconv.FormatFloat(lat, 'f', -1, 64))
		q.Set("lng", strconv.FormatFloat(lng, 'f', -1, 64))
		q.Set("radius_km", strconv.FormatFloat(radiusKM, 'f', -1, 64))
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", u.String(), bytes.NewBuffer([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		// Set query parameters on context
		c.Request.URL = u

		handler.SearchByLocation(c)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("missing GPS parameters", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search/location", bytes.NewBuffer([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		handler.SearchByLocation(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid latitude", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		u, _ := url.Parse("/search/location")
		q := u.Query()
		q.Set("lat", "invalid")
		q.Set("lng", "-74.0060")
		q.Set("radius_km", "5.0")
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", u.String(), bytes.NewBuffer([]byte("{}")))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())
		c.Request.URL = u

		handler.SearchByLocation(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestSearchHandler_FullTextSearch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful full-text search", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedResult := testutils.TestSearchResult()

		searchText := "luxury apartment"
		searchTypes := []domain.SearchType{domain.SearchTypeProperty}
		limit := 20
		offset := 0

		// Mock expectations
		mockService.On("FullTextSearch", mock.Anything, tenantID, searchText, searchTypes, limit, offset).
			Return(expectedResult, nil)

		u, _ := url.Parse("/search/fulltext")
		q := u.Query()
		q.Set("q", searchText)
		q.Add("search_types", "property")
		q.Set("limit", strconv.Itoa(limit))
		q.Set("offset", strconv.Itoa(offset))
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", u.String(), nil)
		c.Set("tenant_id", tenantID.String())
		c.Request.URL = u

		handler.FullTextSearch(c)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("missing search query", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/search/fulltext", nil)
		c.Set("tenant_id", tenantID.String())

		handler.FullTextSearch(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("empty search query", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		u, _ := url.Parse("/search/fulltext")
		q := u.Query()
		q.Set("q", "   ") // Empty/whitespace query
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", u.String(), nil)
		c.Set("tenant_id", tenantID.String())
		c.Request.URL = u

		handler.FullTextSearch(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestSearchHandler_GetSearchSuggestions(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful search suggestions", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedSuggestions := testutils.TestSearchSuggestions()

		partialQuery := "lux"
		suggestionTypes := []domain.SuggestionType{
			domain.SuggestionTypeLocation,
			domain.SuggestionTypePropertyType,
			domain.SuggestionTypeFeature,
		}
		limit := 10

		// Mock expectations
		mockService.On("GetSearchSuggestions", mock.Anything, tenantID, partialQuery, suggestionTypes, limit).
			Return(expectedSuggestions, nil)

		u, _ := url.Parse("/search/suggestions")
		q := u.Query()
		q.Set("q", partialQuery)
		q.Set("limit", strconv.Itoa(limit))
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", u.String(), nil)
		c.Set("tenant_id", tenantID.String())
		c.Request.URL = u

		handler.GetSearchSuggestions(c)

		assert.Equal(t, http.StatusOK, w.Code)

		// Unwrap the response from presentation.SendSuccessResponse
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		// Extract the data field which contains the actual suggestions array
		dataRaw, ok := response["data"]
		require.True(t, ok, "response should have data field")

		// The data field should be an array of suggestions
		dataArray, ok := dataRaw.([]interface{})
		require.True(t, ok, "data should be an array")
		assert.Len(t, dataArray, len(expectedSuggestions))

		mockService.AssertExpectations(t)
	})

	t.Run("empty query returns empty suggestions", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()

		u, _ := url.Parse("/search/suggestions")
		q := u.Query()
		q.Set("q", "")
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", u.String(), nil)
		c.Set("tenant_id", tenantID.String())
		c.Request.URL = u

		handler.GetSearchSuggestions(c)

		assert.Equal(t, http.StatusOK, w.Code)

		// Response should be wrapped in standard format with empty suggestions array
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		dataRaw, ok := response["data"]
		require.True(t, ok, "response should have data field")

		dataArray, ok := dataRaw.([]interface{})
		require.True(t, ok, "data should be an array")
		assert.Len(t, dataArray, 0, "should return empty suggestions for empty query")
	})
}

func TestSearchHandler_GetSearchAnalytics(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful search analytics", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedAnalytics := testutils.TestSearchAnalytics()

		// Mock expectations
		mockService.On("GetSearchAnalytics", mock.Anything, tenantID, mock.AnythingOfType("domain.DateRangeFilters")).
			Return(expectedAnalytics, nil)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/search/analytics", nil)
		c.Set("tenant_id", tenantID.String())

		handler.GetSearchAnalytics(c)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})

	t.Run("analytics with date range", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedAnalytics := testutils.TestSearchAnalytics()

		// Mock expectations
		mockService.On("GetSearchAnalytics", mock.Anything, tenantID, mock.AnythingOfType("domain.DateRangeFilters")).
			Return(expectedAnalytics, nil)

		u, _ := url.Parse("/search/analytics")
		q := u.Query()
		q.Set("date_from", "2024-01-01")
		q.Set("date_to", "2024-12-31")
		u.RawQuery = q.Encode()

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", u.String(), nil)
		c.Set("tenant_id", tenantID.String())
		c.Request.URL = u

		handler.GetSearchAnalytics(c)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestSearchHandler_SearchAdvanced(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful advanced search", func(t *testing.T) {
		mockService := &testutils.MockSearchService{}
		mockLogger := &testutils.MockLogger{}
		handler := NewSearchHandler(mockService, mockLogger)

		tenantID := sharedDomain.NewID()
		expectedResult := testutils.TestSearchResult()

		// Mock expectations
		mockService.On("SearchAdvanced", mock.Anything, tenantID, mock.AnythingOfType("domain.SearchQuery")).
			Return(expectedResult, nil)

		searchReq := SearchRequest{
			Query: "luxury penthouse",
			Limit: 10,
		}
		reqBody, _ := json.Marshal(searchReq)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/search/advanced", bytes.NewBuffer(reqBody))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Set("tenant_id", tenantID.String())

		handler.SearchAdvanced(c)

		assert.Equal(t, http.StatusOK, w.Code)
		mockService.AssertExpectations(t)
	})
}

func TestSearchHandler_buildSearchQuery(t *testing.T) {
	t.Run("builds basic search query", func(t *testing.T) {
		handler := &SearchHandler{}

		req := SearchRequest{
			Query:       "test property",
			SearchTypes: []string{"property", "sales_listing"},
			Limit:       20,
			Offset:      10,
			SortBy:      "relevance",
			SortOrder:   "desc",
		}

		query := handler.buildSearchQuery(req)

		assert.Equal(t, "test property", query.Query)
		assert.Equal(t, 20, query.Limit)
		assert.Equal(t, 10, query.Offset)
		assert.Equal(t, "relevance", query.SortBy)
		assert.Equal(t, domain.SortOrder("desc"), query.SortOrder)
		assert.Len(t, query.SearchTypes, 2)
	})

	t.Run("builds query with location", func(t *testing.T) {
		handler := &SearchHandler{}

		lat := 40.7128
		lng := -74.0060
		radius := 5.0

		req := SearchRequest{
			Query:     "apartment",
			City:      "New York",
			Latitude:  &lat,
			Longitude: &lng,
			RadiusKM:  &radius,
		}

		query := handler.buildSearchQuery(req)

		assert.NotNil(t, query.Location)
		assert.Equal(t, "New York", query.Location.City)
		assert.NotNil(t, query.Location.GPS)
		assert.Equal(t, lat, query.Location.GPS.Latitude)
		assert.Equal(t, lng, query.Location.GPS.Longitude)
		assert.Equal(t, radius, query.Location.GPS.RadiusKM)
	})

	t.Run("builds query with property filters", func(t *testing.T) {
		handler := &SearchHandler{}

		minBedrooms := 2
		maxBedrooms := 4
		hasPool := true

		req := SearchRequest{
			Query:           "house",
			PropertyTypes:   []string{"house", "condo"},
			MinBedrooms:     &minBedrooms,
			MaxBedrooms:     &maxBedrooms,
			HasPool:         &hasPool,
		}

		query := handler.buildSearchQuery(req)

		assert.NotNil(t, query.Property)
		assert.Equal(t, []string{"house", "condo"}, query.Property.PropertyTypes)
		assert.Equal(t, &minBedrooms, query.Property.MinBedrooms)
		assert.Equal(t, &maxBedrooms, query.Property.MaxBedrooms)
		assert.NotNil(t, query.Property.Features)
		assert.Equal(t, &hasPool, query.Property.Features.HasPool)
	})

	t.Run("builds query with financial filters", func(t *testing.T) {
		handler := &SearchHandler{}

		minPrice := 500000.0
		maxPrice := 1000000.0

		req := SearchRequest{
			Query:         "luxury home",
			MinSalesPrice: &minPrice,
			MaxSalesPrice: &maxPrice,
			Currency:      "USD",
		}

		query := handler.buildSearchQuery(req)

		assert.NotNil(t, query.Financial)
		assert.Equal(t, "USD", query.Financial.Currency)
		assert.NotNil(t, query.Financial.MinSalesPrice)
		assert.Equal(t, int64(minPrice*100), query.Financial.MinSalesPrice.Amount)
		assert.NotNil(t, query.Financial.MaxSalesPrice)
		assert.Equal(t, int64(maxPrice*100), query.Financial.MaxSalesPrice.Amount)
	})

	t.Run("builds query with options", func(t *testing.T) {
		handler := &SearchHandler{}

		req := SearchRequest{
			Query:               "search",
			UseCache:            true,
			IncludeAggregations: true,
			FullTextSearch:      true,
			FuzzyMatching:       true,
		}

		query := handler.buildSearchQuery(req)

		assert.NotNil(t, query.Options)
		assert.True(t, query.Options.UseCache)
		assert.True(t, query.Options.IncludeAggregations)
		assert.True(t, query.Options.FullTextSearch)
		assert.True(t, query.Options.FuzzyMatching)
	})
}
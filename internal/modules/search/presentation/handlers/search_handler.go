package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/search/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// SearchHandler handles HTTP requests for search operations
type SearchHandler struct {
	searchService domain.SearchService
	logger        sharedDomain.Logger
}

// NewSearchHandler creates a new search handler
func NewSearchHandler(searchService domain.SearchService, logger sharedDomain.Logger) *SearchHandler {
	return &SearchHandler{
		searchService: searchService,
		logger:        logger,
	}
}

// SearchRequest represents the request payload for search operations
type SearchRequest struct {
	// General Search Parameters
	Query       string   `json:"query" form:"q"`
	SearchTypes []string `json:"search_types" form:"search_types"`
	Limit       int      `json:"limit" form:"limit"`
	Offset      int      `json:"offset" form:"offset"`
	SortBy      string   `json:"sort_by" form:"sort_by"`
	SortOrder   string   `json:"sort_order" form:"sort_order"`

	// Location-based Search
	City         string `json:"city" form:"city"`
	Region       string `json:"region" form:"region"`
	Country      string `json:"country" form:"country"`
	Neighborhood string `json:"neighborhood" form:"neighborhood"`
	PostalCode   string `json:"postal_code" form:"postal_code"`

	// GPS-based search
	Latitude  *float64 `json:"latitude" form:"lat"`
	Longitude *float64 `json:"longitude" form:"lng"`
	RadiusKM  *float64 `json:"radius_km" form:"radius_km"`

	// Bounding box search
	NorthLat *float64 `json:"north_lat" form:"north_lat"`
	SouthLat *float64 `json:"south_lat" form:"south_lat"`
	EastLng  *float64 `json:"east_lng" form:"east_lng"`
	WestLng  *float64 `json:"west_lng" form:"west_lng"`

	// Property Filters
	PropertyTypes  []string `json:"property_types" form:"property_types"`
	PropertyStatus []string `json:"property_status" form:"property_status"`
	MinBedrooms    *int     `json:"min_bedrooms" form:"min_bedrooms"`
	MaxBedrooms    *int     `json:"max_bedrooms" form:"max_bedrooms"`
	MinBathrooms   *int     `json:"min_bathrooms" form:"min_bathrooms"`
	MaxBathrooms   *int     `json:"max_bathrooms" form:"max_bathrooms"`
	MinArea        *float64 `json:"min_area" form:"min_area"`
	MaxArea        *float64 `json:"max_area" form:"max_area"`

	// Property Features
	HasGarden   *bool `json:"has_garden" form:"has_garden"`
	HasPool     *bool `json:"has_pool" form:"has_pool"`
	HasBalcony  *bool `json:"has_balcony" form:"has_balcony"`
	HasElevator *bool `json:"has_elevator" form:"has_elevator"`
	HasSecurity *bool `json:"has_security" form:"has_security"`
	HasAirCon   *bool `json:"has_air_conditioning" form:"has_air_conditioning"`
	PetFriendly *bool `json:"pet_friendly" form:"pet_friendly"`

	// Financial Filters
	MinSalesPrice  *float64 `json:"min_sales_price" form:"min_sales_price"`
	MaxSalesPrice  *float64 `json:"max_sales_price" form:"max_sales_price"`
	MinMonthlyRent *float64 `json:"min_monthly_rent" form:"min_monthly_rent"`
	MaxMonthlyRent *float64 `json:"max_monthly_rent" form:"max_monthly_rent"`
	Currency       string   `json:"currency" form:"currency"`

	// Listing Filters
	ListingTypes  []string `json:"listing_types" form:"listing_types"`
	ListingStatus []string `json:"listing_status" form:"listing_status"`
	IsExclusive   *bool    `json:"is_exclusive" form:"is_exclusive"`
	IsFeatured    *bool    `json:"is_featured" form:"is_featured"`

	// Owner Search Filters
	OwnerFirstName     string   `json:"owner_first_name" form:"owner_first_name"`
	OwnerLastName      string   `json:"owner_last_name" form:"owner_last_name"`
	OwnerEmail         string   `json:"owner_email" form:"owner_email"`
	OwnerPhone         string   `json:"owner_phone" form:"owner_phone"`
	OwnerStatus        []string `json:"owner_status" form:"owner_status"`
	OwnerType          []string `json:"owner_type" form:"owner_type"`
	MinPropertiesOwned *int     `json:"min_properties_owned" form:"min_properties_owned"`
	MaxPropertiesOwned *int     `json:"max_properties_owned" form:"max_properties_owned"`
	HasActiveListings  *bool    `json:"has_active_listings" form:"has_active_listings"`
	OwnerCompanyName   string   `json:"owner_company_name" form:"owner_company_name"`

	// Renter Search Filters
	RenterFirstName     string   `json:"renter_first_name" form:"renter_first_name"`
	RenterLastName      string   `json:"renter_last_name" form:"renter_last_name"`
	RenterEmail         string   `json:"renter_email" form:"renter_email"`
	RenterPhone         string   `json:"renter_phone" form:"renter_phone"`
	RenterStatus        []string `json:"renter_status" form:"renter_status"`
	RenterType          []string `json:"renter_type" form:"renter_type"`
	HasActiveLease      *bool    `json:"has_active_lease" form:"has_active_lease"`
	MinCreditScore      *int     `json:"min_credit_score" form:"min_credit_score"`
	MinRenterIncome     *float64 `json:"min_renter_income" form:"min_renter_income"`
	MaxRenterIncome     *float64 `json:"max_renter_income" form:"max_renter_income"`
	RenterOccupantCount *int     `json:"renter_occupant_count" form:"renter_occupant_count"`
	RenterHasChildren   *bool    `json:"renter_has_children" form:"renter_has_children"`
	RenterPetOwner      *bool    `json:"renter_pet_owner" form:"renter_pet_owner"`
	RenterHasEvictions  *bool    `json:"renter_has_evictions" form:"renter_has_evictions"`
	ApplicationStatus   []string `json:"application_status" form:"application_status"`
	VettingStatus       []string `json:"vetting_status" form:"vetting_status"`

	// Advanced Options
	UseCache            bool `json:"use_cache" form:"use_cache"`
	IncludeAggregations bool `json:"include_aggregations" form:"include_aggregations"`
	FullTextSearch      bool `json:"full_text_search" form:"full_text_search"`
	FuzzyMatching       bool `json:"fuzzy_matching" form:"fuzzy_matching"`
	DistinctProperties  bool `json:"distinct_properties" form:"distinct_properties"`
}

// Search performs a comprehensive search across all entity types
// @Summary Comprehensive search
// @Description Perform advanced search across properties, sales listings, and rental listings
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param request body SearchRequest false "Search parameters"
// @Success 200 {object} domain.SearchResult
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search [post]
func (h *SearchHandler) Search(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind search request", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Convert request to domain search query
	query := h.buildSearchQuery(req)

	// Perform search
	result, err := h.searchService.Search(c.Request.Context(), tenantID, query)
	if err != nil {
		h.logger.Error("Search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Search failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Search completed successfully", result)
}

// SearchProperties searches specifically for properties
// @Summary Search properties
// @Description Search for properties with advanced filtering
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param request body SearchRequest false "Search parameters"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/properties [post]
func (h *SearchHandler) SearchProperties(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Force search type to properties only
	req.SearchTypes = []string{"property"}
	query := h.buildSearchQuery(req)

	properties, total, err := h.searchService.SearchProperties(c, tenantID, query)
	if err != nil {
		h.logger.Error("Property search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Property search failed", err)
		return
	}

	response := map[string]interface{}{
		"properties":    properties,
		"total_results": total,
		"limit":         query.Limit,
		"offset":        query.Offset,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property search completed successfully", response)
}

// SearchOwners searches for property owners with filtering
// @Summary Search property owners
// @Description Search for property owners with advanced filtering capabilities
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param request body SearchRequest false "Search parameters"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/owners [post]
func (h *SearchHandler) SearchOwners(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")

	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind owner search request", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Convert request to domain search query
	query := h.buildSearchQuery(req)
	query.SearchTypes = []domain.SearchType{domain.SearchTypeOwner}

	// Perform owner search
	owners, total, err := h.searchService.SearchOwners(c, tenantID, query)
	if err != nil {
		h.logger.Error("Owner search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Owner search failed", err)
		return
	}

	response := map[string]interface{}{
		"owners":        owners,
		"total_results": total,
		"limit":         query.Limit,
		"offset":        query.Offset,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner search completed successfully", response)
}

// SearchRenters searches for renters/tenants with filtering
// @Summary Search renters/tenants
// @Description Search for renters and tenants with advanced filtering capabilities
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param request body SearchRequest false "Search parameters"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/renters [post]
func (h *SearchHandler) SearchRenters(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Failed to bind renter search request", sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Convert request to domain search query
	query := h.buildSearchQuery(req)
	query.SearchTypes = []domain.SearchType{domain.SearchTypeRenter}

	// Perform renter search
	renters, total, err := h.searchService.SearchRenters(c, tenantID, query)
	if err != nil {
		h.logger.Error("Renter search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Renter search failed", err)
		return
	}

	response := map[string]interface{}{
		"renters":       renters,
		"total_results": total,
		"limit":         query.Limit,
		"offset":        query.Offset,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renter search completed successfully", response)
}

// SearchByLocation performs location-based search with GPS coordinates
// @Summary Location-based search
// @Description Search for properties near specific GPS coordinates
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param lat query number true "Latitude"
// @Param lng query number true "Longitude"
// @Param radius_km query number true "Search radius in kilometers"
// @Param request body SearchRequest false "Additional search parameters"
// @Success 200 {object} domain.SearchResult
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/location [post]
func (h *SearchHandler) SearchByLocation(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get required GPS parameters
	latStr := c.Query("lat")
	lngStr := c.Query("lng")
	radiusStr := c.Query("radius_km")

	if latStr == "" || lngStr == "" || radiusStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Missing required parameters: lat, lng, radius_km", nil)
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid latitude", err)
		return
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid longitude", err)
		return
	}

	radiusKM, err := strconv.ParseFloat(radiusStr, 64)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid radius", err)
		return
	}

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// Allow empty body for location-only search
		req = SearchRequest{}
	}

	query := h.buildSearchQuery(req)

	result, err := h.searchService.SearchByLocation(c.Request.Context(), tenantID, lat, lng, radiusKM, query)
	if err != nil {
		h.logger.Error("Location search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "lat", Value: lat},
			sharedDomain.Field{Key: "lng", Value: lng},
			sharedDomain.Field{Key: "radius_km", Value: radiusKM},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Location search failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Location search completed successfully", result)
}

// FullTextSearch performs full-text search across multiple entity types
// @Summary Full-text search
// @Description Perform full-text search across properties and listings
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param q query string true "Search query"
// @Param search_types query []string false "Search types (property, sales_listing, rental_listing)"
// @Param limit query int false "Limit results (default: 20)"
// @Param offset query int false "Offset for pagination (default: 0)"
// @Success 200 {object} domain.SearchResult
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/fulltext [get]
func (h *SearchHandler) FullTextSearch(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	searchText := c.Query("q")
	if strings.TrimSpace(searchText) == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Search query 'q' parameter is required", nil)
		return
	}

	// Parse search types
	searchTypesStr := c.QueryArray("search_types")
	var searchTypes []domain.SearchType
	if len(searchTypesStr) == 0 {
		searchTypes = []domain.SearchType{domain.SearchTypeAll}
	} else {
		for _, typeStr := range searchTypesStr {
			searchTypes = append(searchTypes, domain.SearchType(typeStr))
		}
	}

	// Parse pagination
	limit := 20
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	offset := 0
	if offsetStr := c.Query("offset"); offsetStr != "" {
		if parsedOffset, err := strconv.Atoi(offsetStr); err == nil && parsedOffset >= 0 {
			offset = parsedOffset
		}
	}

	result, err := h.searchService.FullTextSearch(c.Request.Context(), tenantID, searchText, searchTypes, limit, offset)
	if err != nil {
		h.logger.Error("Full-text search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "query", Value: searchText},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Full-text search failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Full-text search completed successfully", result)
}

// GetSearchSuggestions provides auto-complete suggestions
// @Summary Get search suggestions
// @Description Get auto-complete suggestions for search queries
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param q query string true "Partial search query"
// @Param suggestion_types query []string false "Suggestion types (location, property_type, feature)"
// @Param limit query int false "Limit suggestions (default: 10)"
// @Success 200 {object} []domain.SearchSuggestion
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/suggestions [get]
func (h *SearchHandler) GetSearchSuggestions(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	partialQuery := c.Query("q")
	if strings.TrimSpace(partialQuery) == "" {
		presentation.SendSuccessResponse(c, http.StatusOK, "No suggestions found", []domain.SearchSuggestion{})
		return
	}

	// Parse suggestion types
	suggestionTypesStr := c.QueryArray("suggestion_types")
	var suggestionTypes []domain.SuggestionType
	if len(suggestionTypesStr) == 0 {
		suggestionTypes = []domain.SuggestionType{
			domain.SuggestionTypeLocation,
			domain.SuggestionTypePropertyType,
			domain.SuggestionTypeFeature,
		}
	} else {
		for _, typeStr := range suggestionTypesStr {
			suggestionTypes = append(suggestionTypes, domain.SuggestionType(typeStr))
		}
	}

	// Parse limit
	limit := 10
	if limitStr := c.Query("limit"); limitStr != "" {
		if parsedLimit, err := strconv.Atoi(limitStr); err == nil && parsedLimit > 0 {
			limit = parsedLimit
		}
	}

	suggestions, err := h.searchService.GetSearchSuggestions(c.Request.Context(), tenantID, partialQuery, suggestionTypes, limit)
	if err != nil {
		h.logger.Error("Search suggestions failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "query", Value: partialQuery},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Search suggestions failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Search suggestions retrieved successfully", suggestions)
}

// GetSearchAnalytics returns search analytics for a tenant
// @Summary Get search analytics
// @Description Get search analytics and insights for a tenant
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param date_from query string false "Start date (YYYY-MM-DD)"
// @Param date_to query string false "End date (YYYY-MM-DD)"
// @Success 200 {object} domain.SearchAnalytics
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/analytics [get]
func (h *SearchHandler) GetSearchAnalytics(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var dateRange domain.DateRangeFilters

	if dateFromStr := c.Query("date_from"); dateFromStr != "" {
		if dateFrom, err := time.Parse("2006-01-02", dateFromStr); err == nil {
			dateRange.CreatedAfter = &dateFrom
		}
	}

	if dateToStr := c.Query("date_to"); dateToStr != "" {
		if dateTo, err := time.Parse("2006-01-02", dateToStr); err == nil {
			dateRange.CreatedBefore = &dateTo
		}
	}

	analytics, err := h.searchService.GetSearchAnalytics(c.Request.Context(), tenantID, dateRange)
	if err != nil {
		h.logger.Error("Search analytics failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Search analytics failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Search analytics retrieved successfully", analytics)
}

// SearchAdvanced performs advanced search with all features enabled
// @Summary Advanced search
// @Description Perform advanced search with full-text, fuzzy matching, and aggregations
// @Tags search
// @Accept json
// @Produce json
// @Param tenant_id header string true "Tenant ID"
// @Param request body SearchRequest false "Search parameters"
// @Success 200 {object} domain.SearchResult
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /search/advanced [post]
func (h *SearchHandler) SearchAdvanced(c *gin.Context) {
	tenantIDRaw, _ := c.Get("tenant_id")
	if tenantIDRaw == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID required", nil)
		return
	}

	tenantIDStr, ok := tenantIDRaw.(string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	tenantID, err := sharedDomain.ParseID(tenantIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Force advanced features
	req.FullTextSearch = true
	req.FuzzyMatching = true
	req.IncludeAggregations = true
	req.UseCache = true

	query := h.buildSearchQuery(req)

	result, err := h.searchService.SearchAdvanced(c.Request.Context(), tenantID, query)
	if err != nil {
		h.logger.Error("Advanced search failed",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Advanced search failed", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Advanced search completed successfully", result)
}

// Helper method to build domain search query from request
func (h *SearchHandler) buildSearchQuery(req SearchRequest) domain.SearchQuery {
	query := domain.SearchQuery{
		Query:     req.Query,
		Limit:     req.Limit,
		Offset:    req.Offset,
		SortBy:    req.SortBy,
		SortOrder: domain.SortOrder(req.SortOrder),
	}

	// Convert search types
	for _, typeStr := range req.SearchTypes {
		query.SearchTypes = append(query.SearchTypes, domain.SearchType(typeStr))
	}

	// Location search
	if req.City != "" || req.Region != "" || req.Country != "" || req.Neighborhood != "" || req.PostalCode != "" ||
		req.Latitude != nil || req.Longitude != nil || req.RadiusKM != nil ||
		req.NorthLat != nil || req.SouthLat != nil || req.EastLng != nil || req.WestLng != nil {

		query.Location = &domain.LocationSearch{
			City:         req.City,
			Region:       req.Region,
			Country:      req.Country,
			Neighborhood: req.Neighborhood,
			PostalCode:   req.PostalCode,
		}

		// GPS search
		if req.Latitude != nil && req.Longitude != nil && req.RadiusKM != nil {
			query.Location.GPS = &domain.GPSSearch{
				Latitude:  *req.Latitude,
				Longitude: *req.Longitude,
				RadiusKM:  *req.RadiusKM,
			}
		}

		// Bounding box search
		if req.NorthLat != nil && req.SouthLat != nil && req.EastLng != nil && req.WestLng != nil {
			query.Location.BoundingBox = &domain.BoundingBox{
				NorthLat: *req.NorthLat,
				SouthLat: *req.SouthLat,
				EastLng:  *req.EastLng,
				WestLng:  *req.WestLng,
			}
		}
	}

	// Property filters
	if len(req.PropertyTypes) > 0 || len(req.PropertyStatus) > 0 || req.MinBedrooms != nil || req.MaxBedrooms != nil ||
		req.MinBathrooms != nil || req.MaxBathrooms != nil || req.MinArea != nil || req.MaxArea != nil ||
		req.HasGarden != nil || req.HasPool != nil || req.HasBalcony != nil || req.HasElevator != nil ||
		req.HasSecurity != nil || req.HasAirCon != nil || req.PetFriendly != nil {

		query.Property = &domain.PropertyFilters{
			PropertyTypes:  req.PropertyTypes,
			PropertyStatus: req.PropertyStatus,
			MinBedrooms:    req.MinBedrooms,
			MaxBedrooms:    req.MaxBedrooms,
			MinBathrooms:   req.MinBathrooms,
			MaxBathrooms:   req.MaxBathrooms,
			MinArea:        req.MinArea,
			MaxArea:        req.MaxArea,
		}

		// Feature filters
		if req.HasGarden != nil || req.HasPool != nil || req.HasBalcony != nil || req.HasElevator != nil ||
			req.HasSecurity != nil || req.HasAirCon != nil || req.PetFriendly != nil {

			query.Property.Features = &domain.FeatureFilters{
				HasGarden:   req.HasGarden,
				HasPool:     req.HasPool,
				HasBalcony:  req.HasBalcony,
				HasElevator: req.HasElevator,
				HasSecurity: req.HasSecurity,
				HasAirCon:   req.HasAirCon,
				PetFriendly: req.PetFriendly,
			}
		}
	}

	// Financial filters
	if req.MinSalesPrice != nil || req.MaxSalesPrice != nil || req.MinMonthlyRent != nil || req.MaxMonthlyRent != nil || req.Currency != "" {
		query.Financial = &domain.FinancialFilters{
			Currency: req.Currency,
		}

		// sharedDomain.NewMoney handles the major→minor conversion using the
		// ISO 4217 exponent of the request's Currency — XOF stays as-is, USD
		// scales by 100, KWD by 1000. The previous hardcoded ×100 shifted
		// XOF filter thresholds by 100× and silently returned empty result
		// sets for CI tenants. NewMoney doesn't error today; ignore for the
		// mapping layer.
		if req.MinSalesPrice != nil {
			m, _ := sharedDomain.NewMoney(*req.MinSalesPrice, req.Currency)
			query.Financial.MinSalesPrice = &m
		}

		if req.MaxSalesPrice != nil {
			m, _ := sharedDomain.NewMoney(*req.MaxSalesPrice, req.Currency)
			query.Financial.MaxSalesPrice = &m
		}

		if req.MinMonthlyRent != nil {
			m, _ := sharedDomain.NewMoney(*req.MinMonthlyRent, req.Currency)
			query.Financial.MinMonthlyRent = &m
		}

		if req.MaxMonthlyRent != nil {
			m, _ := sharedDomain.NewMoney(*req.MaxMonthlyRent, req.Currency)
			query.Financial.MaxMonthlyRent = &m
		}
	}

	// Listing filters
	if len(req.ListingTypes) > 0 || len(req.ListingStatus) > 0 || req.IsExclusive != nil || req.IsFeatured != nil {
		query.Listing = &domain.ListingFilters{
			ListingTypes:  req.ListingTypes,
			ListingStatus: req.ListingStatus,
			IsExclusive:   req.IsExclusive,
			IsFeatured:    req.IsFeatured,
		}
	}

	// Owner filters
	if req.OwnerFirstName != "" || req.OwnerLastName != "" || req.OwnerEmail != "" || req.OwnerPhone != "" ||
		len(req.OwnerStatus) > 0 || len(req.OwnerType) > 0 || req.MinPropertiesOwned != nil || req.MaxPropertiesOwned != nil ||
		req.HasActiveListings != nil || req.OwnerCompanyName != "" {

		query.Owner = &domain.OwnerFilters{
			FirstName:          req.OwnerFirstName,
			LastName:           req.OwnerLastName,
			Email:              req.OwnerEmail,
			Phone:              req.OwnerPhone,
			OwnerStatus:        req.OwnerStatus,
			OwnerType:          req.OwnerType,
			MinPropertiesOwned: req.MinPropertiesOwned,
			MaxPropertiesOwned: req.MaxPropertiesOwned,
			HasActiveListings:  req.HasActiveListings,
			CompanyName:        req.OwnerCompanyName,
		}
	}

	// Renter filters
	if req.RenterFirstName != "" || req.RenterLastName != "" || req.RenterEmail != "" || req.RenterPhone != "" ||
		len(req.RenterStatus) > 0 || len(req.RenterType) > 0 || req.HasActiveLease != nil || req.MinCreditScore != nil ||
		req.MinRenterIncome != nil || req.MaxRenterIncome != nil || req.RenterOccupantCount != nil ||
		req.RenterHasChildren != nil || req.RenterPetOwner != nil || req.RenterHasEvictions != nil ||
		len(req.ApplicationStatus) > 0 || len(req.VettingStatus) > 0 {

		query.Renter = &domain.RenterFilters{
			FirstName:         req.RenterFirstName,
			LastName:          req.RenterLastName,
			Email:             req.RenterEmail,
			Phone:             req.RenterPhone,
			RenterStatus:      req.RenterStatus,
			RenterType:        req.RenterType,
			HasActiveLease:    req.HasActiveLease,
			CreditScore:       req.MinCreditScore,
			OccupantCount:     req.RenterOccupantCount,
			HasChildren:       req.RenterHasChildren,
			PetOwner:          req.RenterPetOwner,
			HasEvictions:      req.RenterHasEvictions,
			ApplicationStatus: req.ApplicationStatus,
			VettingStatus:     req.VettingStatus,
		}

		// Set income filters — same currency-aware conversion as the
		// financial filters above.
		if req.MinRenterIncome != nil {
			m, _ := sharedDomain.NewMoney(*req.MinRenterIncome, req.Currency)
			query.Renter.MinIncome = &m
		}

		if req.MaxRenterIncome != nil {
			m, _ := sharedDomain.NewMoney(*req.MaxRenterIncome, req.Currency)
			query.Renter.MaxIncome = &m
		}
	}

	// Search options
	query.Options = &domain.SearchOptions{
		UseCache:            req.UseCache,
		IncludeAggregations: req.IncludeAggregations,
		FullTextSearch:      req.FullTextSearch,
		FuzzyMatching:       req.FuzzyMatching,
		DistinctProperties:  req.DistinctProperties,
	}

	return query
}

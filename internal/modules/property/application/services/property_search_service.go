package services

import (
	"context"
	"fmt"
	"strings"

	"maagi/internal/modules/property/application/interfaces"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// PropertySearchService handles advanced property search operations
type PropertySearchService struct {
	propertyRepo interfaces.PropertyRepository
	logger       domain.Logger
}

// NewPropertySearchService creates a new property search service
func NewPropertySearchService(propertyRepo interfaces.PropertyRepository, logger domain.Logger) *PropertySearchService {
	return &PropertySearchService{
		propertyRepo: propertyRepo,
		logger:       logger,
	}
}

// PropertySearchRequest represents an advanced search request
type PropertySearchRequest struct {
	// Basic filters
	PropertyTypes []propertyDomain.PropertyType   `json:"property_types,omitempty"`
	Statuses      []propertyDomain.PropertyStatus `json:"statuses,omitempty"`
	
	// Price range
	MinPrice *domain.Money `json:"min_price,omitempty"`
	MaxPrice *domain.Money `json:"max_price,omitempty"`
	
	// Area filters
	MinTotalArea  *float64 `json:"min_total_area,omitempty"`
	MaxTotalArea  *float64 `json:"max_total_area,omitempty"`
	MinLivingArea *float64 `json:"min_living_area,omitempty"`
	MaxLivingArea *float64 `json:"max_living_area,omitempty"`
	MinLandArea   *float64 `json:"min_land_area,omitempty"`
	MaxLandArea   *float64 `json:"max_land_area,omitempty"`
	
	// Room filters
	MinBedrooms   *int `json:"min_bedrooms,omitempty"`
	MaxBedrooms   *int `json:"max_bedrooms,omitempty"`
	MinBathrooms  *int `json:"min_bathrooms,omitempty"`
	MaxBathrooms  *int `json:"max_bathrooms,omitempty"`
	MinFloors     *int `json:"min_floors,omitempty"`
	MaxFloors     *int `json:"max_floors,omitempty"`
	ParkingSpaces *int `json:"parking_spaces,omitempty"`
	
	// Location filters
	Cities        []string `json:"cities,omitempty"`
	Neighborhoods []string `json:"neighborhoods,omitempty"`
	Regions       []string `json:"regions,omitempty"`
	
	// Geospatial filters
	NearLatitude  *float64 `json:"near_latitude,omitempty"`
	NearLongitude *float64 `json:"near_longitude,omitempty"`
	RadiusKm      *int     `json:"radius_km,omitempty"`
	
	// Feature filters
	HasGarden       *bool `json:"has_garden,omitempty"`
	HasPool         *bool `json:"has_pool,omitempty"`
	HasBalcony      *bool `json:"has_balcony,omitempty"`
	HasTerrace      *bool `json:"has_terrace,omitempty"`
	HasElevator     *bool `json:"has_elevator,omitempty"`
	HasSecurity     *bool `json:"has_security,omitempty"`
	HasAirCon       *bool `json:"has_air_conditioning,omitempty"`
	HasCentralHeat  *bool `json:"has_central_heating,omitempty"`
	HasFireplace    *bool `json:"has_fireplace,omitempty"`
	HasStorage      *bool `json:"has_storage,omitempty"`
	PetFriendly     *bool `json:"pet_friendly,omitempty"`
	AccessibleDesign *bool `json:"accessible_design,omitempty"`
	
	// Condition and furnishing
	Conditions   []propertyDomain.PropertyCondition `json:"conditions,omitempty"`
	Furnishings  []propertyDomain.FurnishingType    `json:"furnishings,omitempty"`
	
	// Age filters
	MinYearBuilt *int `json:"min_year_built,omitempty"`
	MaxYearBuilt *int `json:"max_year_built,omitempty"`
	
	// Utility filters
	RequireElectricity     *bool `json:"require_electricity,omitempty"`
	RequireWater           *bool `json:"require_water,omitempty"`
	RequireGas             *bool `json:"require_gas,omitempty"`
	RequireInternet        *bool `json:"require_internet,omitempty"`
	RequireCableTV         *bool `json:"require_cable_tv,omitempty"`
	RequireWasteCollection *bool `json:"require_waste_collection,omitempty"`
	
	// Owner filter
	OwnerIDs []domain.ID `json:"owner_ids,omitempty"`
	
	// Text search
	Keywords    *string `json:"keywords,omitempty"`
	SearchTitle *bool   `json:"search_title,omitempty"`
	SearchDesc  *bool   `json:"search_description,omitempty"`
	
	// Sorting and pagination
	SortBy     string `json:"sort_by,omitempty"`     // price, area, created_at, updated_at, bedrooms, etc.
	SortOrder  string `json:"sort_order,omitempty"`  // asc, desc
	Page       int    `json:"page,omitempty"`
	PageSize   int    `json:"page_size,omitempty"`
}

// PropertySearchResponse represents the search results
type PropertySearchResponse struct {
	Properties []*propertyDomain.Property `json:"properties"`
	Total      int64                      `json:"total"`
	Page       int                        `json:"page"`
	PageSize   int                        `json:"page_size"`
	TotalPages int                        `json:"total_pages"`
	Facets     PropertySearchFacets       `json:"facets,omitempty"`
}

// PropertySearchFacets provides aggregated data for refining search
type PropertySearchFacets struct {
	PropertyTypes map[propertyDomain.PropertyType]int64   `json:"property_types"`
	Statuses      map[propertyDomain.PropertyStatus]int64 `json:"statuses"`
	Cities        map[string]int64                        `json:"cities"`
	Neighborhoods map[string]int64                        `json:"neighborhoods"`
	Conditions    map[propertyDomain.PropertyCondition]int64 `json:"conditions"`
	Furnishings   map[propertyDomain.FurnishingType]int64 `json:"furnishings"`
	BedroomCounts map[int]int64                          `json:"bedroom_counts"`
	BathroomCounts map[int]int64                         `json:"bathroom_counts"`
	PriceRanges   map[string]int64                       `json:"price_ranges"`
	AreaRanges    map[string]int64                       `json:"area_ranges"`
}

// SearchProperties performs advanced property search
func (s *PropertySearchService) SearchProperties(ctx context.Context, req PropertySearchRequest, tenantID domain.ID) (*PropertySearchResponse, error) {
	// Build search criteria
	criteria := s.buildSearchCriteria(req, tenantID)
	
	if s.logger != nil {
		s.logger.Info("Performing property search",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "criteria", Value: fmt.Sprintf("%+v", criteria)})
	}
	
	// Execute search
	properties, total, err := s.propertyRepo.SearchProperties(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to search properties: %w", err)
	}
	
	// Calculate pagination
	page := req.Page
	if page <= 0 {
		page = 1
	}
	
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	
	response := &PropertySearchResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
	
	// Generate facets if requested (simplified implementation)
	if total > 0 {
		facets, err := s.generateFacets(ctx, criteria, tenantID)
		if err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to generate search facets",
					domain.Field{Key: "error", Value: err.Error()})
			}
		} else {
			response.Facets = *facets
		}
	}
	
	if s.logger != nil {
		s.logger.Info("Property search completed",
			domain.Field{Key: "total", Value: total},
			domain.Field{Key: "results", Value: len(properties)})
	}
	
	return response, nil
}

// SearchNearbyProperties finds properties near a specific location
func (s *PropertySearchService) SearchNearbyProperties(ctx context.Context, latitude, longitude float64, radiusKm int, tenantID domain.ID, limit, offset int) (*PropertiesResponse, error) {
	// TODO: Implement FindNearby method in repository
	// For now, return empty results
	properties := make([]*propertyDomain.Property, 0)
	total := int64(0)
	
	/*
	properties, total, err := s.propertyRepo.FindNearby(ctx, latitude, longitude, radiusKm, tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to search nearby properties: %w", err)
	}
	*/
	
	page := (offset / limit) + 1
	if limit == 0 {
		page = 1
	}
	
	if s.logger != nil {
		s.logger.Info("Nearby property search completed",
			domain.Field{Key: "latitude", Value: latitude},
			domain.Field{Key: "longitude", Value: longitude},
			domain.Field{Key: "radius_km", Value: radiusKm},
			domain.Field{Key: "total", Value: total})
	}
	
	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       page,
		PageSize:   limit,
	}, nil
}

// GetPropertyRecommendations gets recommended properties based on search history or preferences
func (s *PropertySearchService) GetPropertyRecommendations(ctx context.Context, userID, tenantID domain.ID, limit int) (*PropertiesResponse, error) {
	// This is a simplified implementation
	// In a real system, you would analyze user search history and preferences
	criteria := propertyDomain.PropertySearchCriteria{
		TenantID:  tenantID,
		Status:    &[]propertyDomain.PropertyStatus{propertyDomain.PropertyStatusAvailable}[0],
		Limit:     limit,
		Offset:    0,
		SortBy:    "created_at",
		SortOrder: "desc",
	}
	
	properties, total, err := s.propertyRepo.SearchProperties(ctx, criteria)
	if err != nil {
		return nil, fmt.Errorf("failed to get property recommendations: %w", err)
	}
	
	return &PropertiesResponse{
		Properties: properties,
		Total:      total,
		Page:       1,
		PageSize:   limit,
	}, nil
}

// buildSearchCriteria converts PropertySearchRequest to PropertySearchCriteria
func (s *PropertySearchService) buildSearchCriteria(req PropertySearchRequest, tenantID domain.ID) propertyDomain.PropertySearchCriteria {
	criteria := propertyDomain.PropertySearchCriteria{
		TenantID: tenantID,
		Limit:    req.PageSize,
		Offset:   (req.Page - 1) * req.PageSize,
		SortBy:   req.SortBy,
		SortOrder: req.SortOrder,
	}
	
	// Set default pagination
	if criteria.Limit <= 0 {
		criteria.Limit = 20
	}
	if criteria.Offset < 0 {
		criteria.Offset = 0
	}
	if criteria.SortBy == "" {
		criteria.SortBy = "created_at"
	}
	if criteria.SortOrder == "" {
		criteria.SortOrder = "desc"
	}
	
	// Property type filter
	if len(req.PropertyTypes) >= 1 {
		criteria.PropertyType = &req.PropertyTypes[0]
	}
	
	// Status filter
	if len(req.Statuses) >= 1 {
		criteria.Status = &req.Statuses[0]
	}
	
	// Price range
	if req.MinPrice != nil {
		criteria.MinPrice = req.MinPrice
	}
	if req.MaxPrice != nil {
		criteria.MaxPrice = req.MaxPrice
	}
	
	// Room filters
	if req.MinBedrooms != nil {
		criteria.MinBedrooms = req.MinBedrooms
	}
	if req.MaxBedrooms != nil {
		criteria.MaxBedrooms = req.MaxBedrooms
	}
	if req.MinBathrooms != nil {
		criteria.MinBathrooms = req.MinBathrooms
	}
	if req.MaxBathrooms != nil {
		criteria.MaxBathrooms = req.MaxBathrooms
	}
	
	// Area filters
	if req.MinTotalArea != nil {
		criteria.MinArea = req.MinTotalArea
	}
	if req.MaxTotalArea != nil {
		criteria.MaxArea = req.MaxTotalArea
	}
	
	// Location filters
	if len(req.Cities) >= 1 {
		criteria.City = &req.Cities[0]
	}
	if len(req.Neighborhoods) >= 1 {
		criteria.Neighborhood = &req.Neighborhoods[0]
	}
	
	// Text search
	if req.Keywords != nil {
		criteria.Keywords = req.Keywords
	}
	
	// Owner filter
	if len(req.OwnerIDs) >= 1 {
		criteria.OwnerID = &req.OwnerIDs[0]
	}
	
	return criteria
}

// generateFacets generates search facets for result filtering
func (s *PropertySearchService) generateFacets(ctx context.Context, criteria propertyDomain.PropertySearchCriteria, tenantID domain.ID) (*PropertySearchFacets, error) {
	// This is a simplified implementation
	// In a real system, you would run aggregation queries to generate facets
	facets := &PropertySearchFacets{
		PropertyTypes:  make(map[propertyDomain.PropertyType]int64),
		Statuses:       make(map[propertyDomain.PropertyStatus]int64),
		Cities:         make(map[string]int64),
		Neighborhoods:  make(map[string]int64),
		Conditions:     make(map[propertyDomain.PropertyCondition]int64),
		Furnishings:    make(map[propertyDomain.FurnishingType]int64),
		BedroomCounts:  make(map[int]int64),
		BathroomCounts: make(map[int]int64),
		PriceRanges:    make(map[string]int64),
		AreaRanges:     make(map[string]int64),
	}
	
	// In a real implementation, you would populate these with actual data
	// from aggregation queries
	
	return facets, nil
}

// ValidateSearchRequest validates the search request parameters
func (s *PropertySearchService) ValidateSearchRequest(req PropertySearchRequest) error {
	// Price validation
	if req.MinPrice != nil && req.MaxPrice != nil {
		if req.MinPrice.Amount > req.MaxPrice.Amount {
			return domain.NewValidationError("price_range", "minimum price cannot be greater than maximum price")
		}
	}
	
	// Area validation
	if req.MinTotalArea != nil && req.MaxTotalArea != nil {
		if *req.MinTotalArea > *req.MaxTotalArea {
			return domain.NewValidationError("area_range", "minimum area cannot be greater than maximum area")
		}
	}
	
	// Room validation
	if req.MinBedrooms != nil && req.MaxBedrooms != nil {
		if *req.MinBedrooms > *req.MaxBedrooms {
			return domain.NewValidationError("bedroom_range", "minimum bedrooms cannot be greater than maximum bedrooms")
		}
	}
	
	if req.MinBathrooms != nil && req.MaxBathrooms != nil {
		if *req.MinBathrooms > *req.MaxBathrooms {
			return domain.NewValidationError("bathroom_range", "minimum bathrooms cannot be greater than maximum bathrooms")
		}
	}
	
	// Year validation
	if req.MinYearBuilt != nil && req.MaxYearBuilt != nil {
		if *req.MinYearBuilt > *req.MaxYearBuilt {
			return domain.NewValidationError("year_range", "minimum year cannot be greater than maximum year")
		}
	}
	
	// Geospatial validation
	if (req.NearLatitude != nil || req.NearLongitude != nil || req.RadiusKm != nil) {
		if req.NearLatitude == nil || req.NearLongitude == nil {
			return domain.NewValidationError("geospatial", "both latitude and longitude are required for location search")
		}
		if *req.NearLatitude < -90 || *req.NearLatitude > 90 {
			return domain.NewValidationError("latitude", "latitude must be between -90 and 90")
		}
		if *req.NearLongitude < -180 || *req.NearLongitude > 180 {
			return domain.NewValidationError("longitude", "longitude must be between -180 and 180")
		}
		if req.RadiusKm != nil && *req.RadiusKm <= 0 {
			return domain.NewValidationError("radius", "radius must be greater than 0")
		}
	}
	
	// Pagination validation
	if req.Page < 0 {
		return domain.NewValidationError("page", "page number cannot be negative")
	}
	if req.PageSize < 0 {
		return domain.NewValidationError("page_size", "page size cannot be negative")
	}
	if req.PageSize > 100 {
		return domain.NewValidationError("page_size", "page size cannot exceed 100")
	}
	
	// Sort validation
	if req.SortBy != "" {
		validSortFields := []string{"price", "area", "created_at", "updated_at", "bedrooms", "bathrooms", "title"}
		valid := false
		for _, field := range validSortFields {
			if req.SortBy == field {
				valid = true
				break
			}
		}
		if !valid {
			return domain.NewValidationError("sort_by", "invalid sort field")
		}
	}
	
	if req.SortOrder != "" {
		req.SortOrder = strings.ToLower(req.SortOrder)
		if req.SortOrder != "asc" && req.SortOrder != "desc" {
			return domain.NewValidationError("sort_order", "sort order must be 'asc' or 'desc'")
		}
	}
	
	return nil
}
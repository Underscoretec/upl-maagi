package services

import (
	"testing"

	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

func TestPropertySearchService_ValidateSearchRequest(t *testing.T) {
	service := &PropertySearchService{}

	minPrice := &domain.Money{Amount: 100000, Currency: "XOF"}
	maxPrice := &domain.Money{Amount: 50000, Currency: "XOF"} // Lower than min - should fail

	tests := []struct {
		name     string
		req      PropertySearchRequest
		wantErr  bool
		errField string
	}{
		{
			name: "Valid request",
			req: PropertySearchRequest{
				MinBedrooms: intPtr(2),
				MaxBedrooms: intPtr(4),
				Page:        1,
				PageSize:    20,
				SortBy:      "price",
				SortOrder:   "asc",
			},
			wantErr: false,
		},
		{
			name: "Invalid price range - min > max",
			req: PropertySearchRequest{
				MinPrice: minPrice,
				MaxPrice: maxPrice,
			},
			wantErr:  true,
			errField: "price_range",
		},
		{
			name: "Invalid bedroom range",
			req: PropertySearchRequest{
				MinBedrooms: intPtr(5),
				MaxBedrooms: intPtr(2),
			},
			wantErr:  true,
			errField: "bedroom_range",
		},
		{
			name: "Invalid bathroom range",
			req: PropertySearchRequest{
				MinBathrooms: intPtr(3),
				MaxBathrooms: intPtr(1),
			},
			wantErr:  true,
			errField: "bathroom_range",
		},
		{
			name: "Invalid area range",
			req: PropertySearchRequest{
				MinTotalArea: float64Ptr(200.0),
				MaxTotalArea: float64Ptr(100.0),
			},
			wantErr:  true,
			errField: "area_range",
		},
		{
			name: "Invalid year range",
			req: PropertySearchRequest{
				MinYearBuilt: intPtr(2020),
				MaxYearBuilt: intPtr(2010),
			},
			wantErr:  true,
			errField: "year_range",
		},
		{
			name: "Invalid latitude - too high",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(95.0),
				NearLongitude: float64Ptr(0.0),
			},
			wantErr:  true,
			errField: "latitude",
		},
		{
			name: "Invalid latitude - too low",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(-95.0),
				NearLongitude: float64Ptr(0.0),
			},
			wantErr:  true,
			errField: "latitude",
		},
		{
			name: "Invalid longitude - too high",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(0.0),
				NearLongitude: float64Ptr(185.0),
			},
			wantErr:  true,
			errField: "longitude",
		},
		{
			name: "Invalid longitude - too low",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(0.0),
				NearLongitude: float64Ptr(-185.0),
			},
			wantErr:  true,
			errField: "longitude",
		},
		{
			name: "Incomplete geospatial - missing longitude",
			req: PropertySearchRequest{
				NearLatitude: float64Ptr(14.7167), // Dakar latitude
			},
			wantErr:  true,
			errField: "geospatial",
		},
		{
			name: "Incomplete geospatial - missing latitude",
			req: PropertySearchRequest{
				NearLongitude: float64Ptr(-17.4677), // Dakar longitude
			},
			wantErr:  true,
			errField: "geospatial",
		},
		{
			name: "Invalid radius - negative",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(14.7167),
				NearLongitude: float64Ptr(-17.4677),
				RadiusKm:      intPtr(-5),
			},
			wantErr:  true,
			errField: "radius",
		},
		{
			name: "Invalid radius - zero",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(14.7167),
				NearLongitude: float64Ptr(-17.4677),
				RadiusKm:      intPtr(0),
			},
			wantErr:  true,
			errField: "radius",
		},
		{
			name: "Valid geospatial search",
			req: PropertySearchRequest{
				NearLatitude:  float64Ptr(14.7167),
				NearLongitude: float64Ptr(-17.4677),
				RadiusKm:      intPtr(10),
			},
			wantErr: false,
		},
		{
			name: "Negative page",
			req: PropertySearchRequest{
				Page: -1,
			},
			wantErr:  true,
			errField: "page",
		},
		{
			name: "Negative page size",
			req: PropertySearchRequest{
				PageSize: -10,
			},
			wantErr:  true,
			errField: "page_size",
		},
		{
			name: "Page size too large",
			req: PropertySearchRequest{
				PageSize: 150,
			},
			wantErr:  true,
			errField: "page_size",
		},
		{
			name: "Invalid sort field",
			req: PropertySearchRequest{
				SortBy: "invalid_field",
			},
			wantErr:  true,
			errField: "sort_by",
		},
		{
			name: "Valid sort field",
			req: PropertySearchRequest{
				SortBy: "price",
			},
			wantErr: false,
		},
		{
			name: "Invalid sort order",
			req: PropertySearchRequest{
				SortOrder: "invalid",
			},
			wantErr:  true,
			errField: "sort_order",
		},
		{
			name: "Valid sort order - asc",
			req: PropertySearchRequest{
				SortOrder: "asc",
			},
			wantErr: false,
		},
		{
			name: "Valid sort order - desc",
			req: PropertySearchRequest{
				SortOrder: "desc",
			},
			wantErr: false,
		},
		{
			name: "Valid sort order - case insensitive",
			req: PropertySearchRequest{
				SortOrder: "DESC",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateSearchRequest(tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidateSearchRequest() expected error but got none")
					return
				}

				if validationErr, ok := err.(*domain.ValidationError); ok {
					if validationErr.Field != tt.errField {
						t.Errorf("ValidateSearchRequest() error field = %v, want %v", validationErr.Field, tt.errField)
					}
				} else {
					t.Errorf("ValidateSearchRequest() expected ValidationError, got %T", err)
				}
				return
			}

			if err != nil {
				t.Errorf("ValidateSearchRequest() unexpected error = %v", err)
			}
		})
	}
}

func TestPropertySearchService_buildSearchCriteria(t *testing.T) {
	service := &PropertySearchService{}
	tenantID := domain.NewID()

	minPrice := &domain.Money{Amount: 100000, Currency: "XOF"}
	maxPrice := &domain.Money{Amount: 500000, Currency: "XOF"}

	req := PropertySearchRequest{
		PropertyTypes: []propertyDomain.PropertyType{propertyDomain.PropertyTypeHouse},
		Statuses:      []propertyDomain.PropertyStatus{propertyDomain.PropertyStatusAvailable},
		MinPrice:      minPrice,
		MaxPrice:      maxPrice,
		MinBedrooms:   intPtr(2),
		MaxBedrooms:   intPtr(4),
		MinBathrooms:  intPtr(1),
		MaxBathrooms:  intPtr(3),
		MinTotalArea:  float64Ptr(100.0),
		MaxTotalArea:  float64Ptr(300.0),
		Cities:        []string{"Dakar"},
		Neighborhoods: []string{"Plateau"},
		Keywords:      stringPtrSearch("modern villa"),
		Page:          2,
		PageSize:      10,
		SortBy:        "price",
		SortOrder:     "desc",
	}

	criteria := service.buildSearchCriteria(req, tenantID)

	// Check basic fields
	if criteria.TenantID != tenantID {
		t.Errorf("criteria.TenantID = %v, want %v", criteria.TenantID, tenantID)
	}

	if criteria.Limit != 10 {
		t.Errorf("criteria.Limit = %v, want %v", criteria.Limit, 10)
	}

	if criteria.Offset != 10 { // (page-1) * pageSize = (2-1) * 10 = 10
		t.Errorf("criteria.Offset = %v, want %v", criteria.Offset, 10)
	}

	if criteria.SortBy != "price" {
		t.Errorf("criteria.SortBy = %v, want %v", criteria.SortBy, "price")
	}

	if criteria.SortOrder != "desc" {
		t.Errorf("criteria.SortOrder = %v, want %v", criteria.SortOrder, "desc")
	}

	// Check single-value filters
	if criteria.PropertyType == nil || *criteria.PropertyType != propertyDomain.PropertyTypeHouse {
		t.Errorf("criteria.PropertyType = %v, want %v", criteria.PropertyType, propertyDomain.PropertyTypeHouse)
	}

	if criteria.Status == nil || *criteria.Status != propertyDomain.PropertyStatusAvailable {
		t.Errorf("criteria.Status = %v, want %v", criteria.Status, propertyDomain.PropertyStatusAvailable)
	}

	if criteria.City == nil || *criteria.City != "Dakar" {
		t.Errorf("criteria.City = %v, want %v", criteria.City, "Dakar")
	}

	if criteria.Neighborhood == nil || *criteria.Neighborhood != "Plateau" {
		t.Errorf("criteria.Neighborhood = %v, want %v", criteria.Neighborhood, "Plateau")
	}

	// Check range filters
	if criteria.MinPrice == nil || criteria.MinPrice.Amount != minPrice.Amount {
		t.Errorf("criteria.MinPrice = %v, want %v", criteria.MinPrice, minPrice)
	}

	if criteria.MaxPrice == nil || criteria.MaxPrice.Amount != maxPrice.Amount {
		t.Errorf("criteria.MaxPrice = %v, want %v", criteria.MaxPrice, maxPrice)
	}

	if criteria.MinBedrooms == nil || *criteria.MinBedrooms != 2 {
		t.Errorf("criteria.MinBedrooms = %v, want %v", criteria.MinBedrooms, 2)
	}

	if criteria.MaxBedrooms == nil || *criteria.MaxBedrooms != 4 {
		t.Errorf("criteria.MaxBedrooms = %v, want %v", criteria.MaxBedrooms, 4)
	}

	if criteria.MinArea == nil || *criteria.MinArea != 100.0 {
		t.Errorf("criteria.MinArea = %v, want %v", criteria.MinArea, 100.0)
	}

	if criteria.MaxArea == nil || *criteria.MaxArea != 300.0 {
		t.Errorf("criteria.MaxArea = %v, want %v", criteria.MaxArea, 300.0)
	}

	if criteria.Keywords == nil || *criteria.Keywords != "modern villa" {
		t.Errorf("criteria.Keywords = %v, want %v", criteria.Keywords, "modern villa")
	}
}

func TestPropertySearchService_buildSearchCriteria_Defaults(t *testing.T) {
	service := &PropertySearchService{}
	tenantID := domain.NewID()

	// Empty request should get defaults
	req := PropertySearchRequest{}

	criteria := service.buildSearchCriteria(req, tenantID)

	// Check defaults
	if criteria.Limit != 20 {
		t.Errorf("criteria.Limit = %v, want default %v", criteria.Limit, 20)
	}

	if criteria.Offset != 0 {
		t.Errorf("criteria.Offset = %v, want default %v", criteria.Offset, 0)
	}

	if criteria.SortBy != "created_at" {
		t.Errorf("criteria.SortBy = %v, want default %v", criteria.SortBy, "created_at")
	}

	if criteria.SortOrder != "desc" {
		t.Errorf("criteria.SortOrder = %v, want default %v", criteria.SortOrder, "desc")
	}

	// Test with zero page (should default to page 1)
	req.Page = 0
	req.PageSize = 10

	criteria = service.buildSearchCriteria(req, tenantID)

	if criteria.Offset != 0 { // (1-1) * 10 = 0
		t.Errorf("criteria.Offset = %v, want %v for page 0", criteria.Offset, 0)
	}
}

func TestPropertySearchService_buildSearchCriteria_MultipleValues(t *testing.T) {
	service := &PropertySearchService{}
	tenantID := domain.NewID()

	// Request with multiple values for single-value fields
	// Should only use the first value
	req := PropertySearchRequest{
		PropertyTypes: []propertyDomain.PropertyType{
			propertyDomain.PropertyTypeHouse,
			propertyDomain.PropertyTypeApartment,
		},
		Cities: []string{"Dakar", "Thiès", "Saint-Louis"},
		Neighborhoods: []string{"Plateau", "Almadies", "Yoff"},
	}

	criteria := service.buildSearchCriteria(req, tenantID)

	// Should only use first values
	if criteria.PropertyType == nil || *criteria.PropertyType != propertyDomain.PropertyTypeHouse {
		t.Errorf("criteria.PropertyType = %v, want first value %v", 
			criteria.PropertyType, propertyDomain.PropertyTypeHouse)
	}

	if criteria.City == nil || *criteria.City != "Dakar" {
		t.Errorf("criteria.City = %v, want first value %v", criteria.City, "Dakar")
	}

	if criteria.Neighborhood == nil || *criteria.Neighborhood != "Plateau" {
		t.Errorf("criteria.Neighborhood = %v, want first value %v", criteria.Neighborhood, "Plateau")
	}
}

// Helper functions

func intPtr(i int) *int {
	return &i
}

func float64Ptr(f float64) *float64 {
	return &f
}

func stringPtrSearch(s string) *string {
	return &s
}
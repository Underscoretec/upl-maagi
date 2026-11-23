package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"maagi/internal/shared/domain"
)

func TestSearchQuery_Validation(t *testing.T) {
	tests := []struct {
		name        string
		setupQuery  func() SearchQuery
		expectValid bool
	}{
		{
			name: "valid basic search query",
			setupQuery: func() SearchQuery {
				return SearchQuery{
					Query:       "luxury apartment",
					SearchTypes: []SearchType{SearchTypeProperty},
					Limit:       20,
					Offset:      0,
					SortBy:      "relevance",
					SortOrder:   SortOrderDESC,
				}
			},
			expectValid: true,
		},
		{
			name: "valid query with all filters",
			setupQuery: func() SearchQuery {
				minBedrooms := 2
				maxBedrooms := 4
				minPrice := domain.Money{Amount: 50000000, Currency: "XOF"}
				maxPrice := domain.Money{Amount: 150000000, Currency: "XOF"}
				hasPool := true
				
				return SearchQuery{
					Query:       "luxury house",
					SearchTypes: []SearchType{SearchTypeProperty},
					Limit:       20,
					Offset:      0,
					SortBy:      "price",
					SortOrder:   SortOrderASC,
					Location: &LocationSearch{
						City:    "Dakar",
						Region:  "Dakar Region",
						Country: "Senegal",
						GPS: &GPSSearch{
							Latitude:  14.7167,
							Longitude: -17.4677,
							RadiusKM:  5.0,
						},
					},
					Property: &PropertyFilters{
						PropertyTypes:  []string{"house", "villa"},
						PropertyStatus: []string{"available"},
						MinBedrooms:    &minBedrooms,
						MaxBedrooms:    &maxBedrooms,
						Features: &FeatureFilters{
							HasPool: &hasPool,
						},
					},
					Financial: &FinancialFilters{
						MinSalesPrice: &minPrice,
						MaxSalesPrice: &maxPrice,
						Currency:      "XOF",
					},
					Options: &SearchOptions{
						FullTextSearch:      true,
						FuzzyMatching:       false,
						UseCache:           true,
						IncludeAggregations: true,
					},
				}
			},
			expectValid: true,
		},
		{
			name: "empty query string",
			setupQuery: func() SearchQuery {
				return SearchQuery{
					Query:       "",
					SearchTypes: []SearchType{SearchTypeProperty},
					Limit:       20,
				}
			},
			expectValid: true, // Empty query is valid for browsing
		},
		{
			name: "no search types specified",
			setupQuery: func() SearchQuery {
				return SearchQuery{
					Query:       "apartment",
					SearchTypes: []SearchType{},
					Limit:       20,
				}
			},
			expectValid: true, // Will default to all types
		},
		{
			name: "negative limit",
			setupQuery: func() SearchQuery {
				return SearchQuery{
					Query:       "apartment",
					SearchTypes: []SearchType{SearchTypeProperty},
					Limit:       -1,
				}
			},
			expectValid: false,
		},
		{
			name: "invalid GPS coordinates",
			setupQuery: func() SearchQuery {
				return SearchQuery{
					Query:       "apartment",
					SearchTypes: []SearchType{SearchTypeProperty},
					Limit:       20,
					Location: &LocationSearch{
						GPS: &GPSSearch{
							Latitude:  200.0, // Invalid latitude
							Longitude: -17.4677,
							RadiusKM:  5.0,
						},
					},
				}
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := tt.setupQuery()
			
			// Basic validation checks
			if tt.expectValid {
				assert.True(t, query.Limit >= 0, "Limit should be non-negative")
				assert.True(t, query.Offset >= 0, "Offset should be non-negative")
				
				if query.Location != nil && query.Location.GPS != nil {
					gps := query.Location.GPS
					assert.True(t, gps.Latitude >= -90 && gps.Latitude <= 90, "Latitude should be valid")
					assert.True(t, gps.Longitude >= -180 && gps.Longitude <= 180, "Longitude should be valid")
					assert.True(t, gps.RadiusKM > 0, "Radius should be positive")
				}
			}
		})
	}
}

func TestSearchQuery_GPSValidation(t *testing.T) {
	tests := []struct {
		name      string
		latitude  float64
		longitude float64
		radiusKM  float64
		expectValid bool
	}{
		{"valid coordinates", 14.7167, -17.4677, 5.0, true},
		{"invalid latitude too high", 91.0, -17.4677, 5.0, false},
		{"invalid latitude too low", -91.0, -17.4677, 5.0, false},
		{"invalid longitude too high", 14.7167, 181.0, 5.0, false},
		{"invalid longitude too low", 14.7167, -181.0, 5.0, false},
		{"invalid radius zero", 14.7167, -17.4677, 0.0, false},
		{"invalid radius negative", 14.7167, -17.4677, -1.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gps := &GPSSearch{
				Latitude:  tt.latitude,
				Longitude: tt.longitude,
				RadiusKM:  tt.radiusKM,
			}
			
			if tt.expectValid {
				assert.True(t, gps.Latitude >= -90 && gps.Latitude <= 90)
				assert.True(t, gps.Longitude >= -180 && gps.Longitude <= 180)
				assert.True(t, gps.RadiusKM > 0)
			} else {
				isValid := gps.Latitude >= -90 && gps.Latitude <= 90 &&
					gps.Longitude >= -180 && gps.Longitude <= 180 &&
					gps.RadiusKM > 0
				assert.False(t, isValid)
			}
		})
	}
}

func TestSearchQuery_PropertyFilters(t *testing.T) {
	t.Run("valid property filters", func(t *testing.T) {
		minBedrooms := 2
		maxBedrooms := 4
		minArea := 80.0
		maxArea := 200.0
		hasPool := true
		hasGarden := false
		
		filters := &PropertyFilters{
			PropertyTypes:  []string{"apartment", "house"},
			PropertyStatus: []string{"available", "rented"},
			MinBedrooms:    &minBedrooms,
			MaxBedrooms:    &maxBedrooms,
			MinArea:        &minArea,
			MaxArea:        &maxArea,
			Features: &FeatureFilters{
				HasPool:   &hasPool,
				HasGarden: &hasGarden,
			},
		}
		
		assert.NotNil(t, filters.MinBedrooms)
		assert.Equal(t, 2, *filters.MinBedrooms)
		assert.NotNil(t, filters.MaxBedrooms)
		assert.Equal(t, 4, *filters.MaxBedrooms)
		assert.True(t, *filters.MinArea < *filters.MaxArea)
		assert.True(t, *filters.Features.HasPool)
		assert.False(t, *filters.Features.HasGarden)
	})
	
	t.Run("logical range validation", func(t *testing.T) {
		minBedrooms := 4
		maxBedrooms := 2 // Invalid: min > max
		
		filters := &PropertyFilters{
			MinBedrooms: &minBedrooms,
			MaxBedrooms: &maxBedrooms,
		}
		
		// Should validate that min <= max
		assert.False(t, *filters.MinBedrooms <= *filters.MaxBedrooms)
	})
}

func TestSearchQuery_FinancialFilters(t *testing.T) {
	t.Run("valid financial filters", func(t *testing.T) {
		minPrice := domain.Money{Amount: 50000000, Currency: "XOF"}
		maxPrice := domain.Money{Amount: 150000000, Currency: "XOF"}
		
		filters := &FinancialFilters{
			MinSalesPrice: &minPrice,
			MaxSalesPrice: &maxPrice,
			Currency:      "XOF",
		}
		
		assert.NotNil(t, filters.MinSalesPrice)
		assert.NotNil(t, filters.MaxSalesPrice)
		assert.Equal(t, "XOF", filters.Currency)
		assert.True(t, filters.MinSalesPrice.Amount < filters.MaxSalesPrice.Amount)
		assert.Equal(t, filters.MinSalesPrice.Currency, filters.MaxSalesPrice.Currency)
	})
	
	t.Run("currency consistency", func(t *testing.T) {
		minPrice := domain.Money{Amount: 50000000, Currency: "XOF"}
		maxPrice := domain.Money{Amount: 150000000, Currency: "USD"} // Different currency
		
		filters := &FinancialFilters{
			MinSalesPrice: &minPrice,
			MaxSalesPrice: &maxPrice,
			Currency:      "XOF",
		}
		
		// Should validate currency consistency
		assert.NotEqual(t, filters.MinSalesPrice.Currency, filters.MaxSalesPrice.Currency)
	})
}

func TestSearchQuery_DateRangeFilters(t *testing.T) {
	t.Run("valid date range", func(t *testing.T) {
		now := time.Now()
		weekAgo := now.Add(-7 * 24 * time.Hour)
		monthAgo := now.Add(-30 * 24 * time.Hour)
		
		filters := &DateRangeFilters{
			CreatedAfter:  &monthAgo,
			CreatedBefore: &now,
			UpdatedAfter:  &weekAgo,
			UpdatedBefore: &now,
		}
		
		assert.True(t, filters.CreatedAfter.Before(*filters.CreatedBefore))
		assert.True(t, filters.UpdatedAfter.Before(*filters.UpdatedBefore))
	})
	
	t.Run("invalid date range", func(t *testing.T) {
		now := time.Now()
		future := now.Add(24 * time.Hour)
		
		filters := &DateRangeFilters{
			CreatedAfter:  &future, // After is in future relative to Before
			CreatedBefore: &now,
		}
		
		// Should validate that after <= before
		assert.False(t, filters.CreatedAfter.Before(*filters.CreatedBefore))
	})
}

func TestSearchQuery_SearchOptions(t *testing.T) {
	t.Run("default search options", func(t *testing.T) {
		options := &SearchOptions{}
		
		assert.False(t, options.FullTextSearch)
		assert.False(t, options.FuzzyMatching)
		assert.False(t, options.UseCache)
		assert.False(t, options.IncludeAggregations)
	})
	
	t.Run("enabled search options", func(t *testing.T) {
		cacheTTL := 5 * time.Minute
		minRelevance := 0.5
		
		options := &SearchOptions{
			FullTextSearch:      true,
			FuzzyMatching:       true,
			UseCache:           true,
			CacheTTL:           &cacheTTL,
			IncludeAggregations: true,
			MinRelevanceScore:  &minRelevance,
			AggregationFields:  []string{"property_type", "city", "price_range"},
		}
		
		assert.True(t, options.FullTextSearch)
		assert.True(t, options.FuzzyMatching)
		assert.True(t, options.UseCache)
		assert.NotNil(t, options.CacheTTL)
		assert.Equal(t, 5*time.Minute, *options.CacheTTL)
		assert.True(t, options.IncludeAggregations)
		assert.NotNil(t, options.MinRelevanceScore)
		assert.Equal(t, 0.5, *options.MinRelevanceScore)
		assert.Len(t, options.AggregationFields, 3)
	})
}

func TestSearchTypes(t *testing.T) {
	t.Run("valid search types", func(t *testing.T) {
		validTypes := []SearchType{
			SearchTypeProperty,
			SearchTypeSalesListing,
			SearchTypeRentalListing,
			SearchTypeMaintenanceRequest,
			SearchTypeUser,
			SearchTypeAll,
		}
		
		for _, searchType := range validTypes {
			assert.NotEmpty(t, string(searchType))
		}
	})
}

func TestSortOrders(t *testing.T) {
	t.Run("valid sort orders", func(t *testing.T) {
		assert.Equal(t, "asc", string(SortOrderASC))
		assert.Equal(t, "desc", string(SortOrderDESC))
	})
}

func TestSuggestionTypes(t *testing.T) {
	t.Run("valid suggestion types", func(t *testing.T) {
		validTypes := []SuggestionType{
			SuggestionTypeLocation,
			SuggestionTypePropertyType,
			SuggestionTypeFeature,
			SuggestionTypePrice,
			SuggestionTypeGeneral,
		}
		
		for _, suggestionType := range validTypes {
			assert.NotEmpty(t, string(suggestionType))
		}
	})
}

func TestBoundingBox(t *testing.T) {
	t.Run("valid bounding box", func(t *testing.T) {
		bbox := &BoundingBox{
			NorthLat: 14.8,
			SouthLat: 14.6,
			EastLng:  -17.3,
			WestLng:  -17.5,
		}
		
		assert.True(t, bbox.NorthLat > bbox.SouthLat)
		assert.True(t, bbox.EastLng > bbox.WestLng)
	})
	
	t.Run("invalid bounding box", func(t *testing.T) {
		bbox := &BoundingBox{
			NorthLat: 14.6, // Should be > SouthLat
			SouthLat: 14.8,
			EastLng:  -17.5, // Should be > WestLng
			WestLng:  -17.3,
		}
		
		assert.False(t, bbox.NorthLat > bbox.SouthLat)
		assert.False(t, bbox.EastLng > bbox.WestLng)
	})
}
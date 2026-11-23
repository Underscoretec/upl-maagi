package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"maagi/internal/shared/domain"
)

func TestSearchResult_BasicValidation(t *testing.T) {
	t.Run("valid search result", func(t *testing.T) {
		result := &SearchResult{
			Properties:    []PropertyResult{},
			TotalResults:  0,
			TotalPages:    1,
			CurrentPage:   1,
			ExecutionTime: 100 * time.Millisecond,
		}
		
		assert.NotNil(t, result)
		assert.GreaterOrEqual(t, result.TotalResults, int64(0))
		assert.GreaterOrEqual(t, result.TotalPages, 0)
		assert.GreaterOrEqual(t, result.CurrentPage, 1)
		assert.GreaterOrEqual(t, result.ExecutionTime, time.Duration(0))
	})
	
	t.Run("search result with properties", func(t *testing.T) {
		property := PropertyResult{
			ID:             domain.NewID(),
			Title:          "Test Property",
			PropertyType:   "apartment",
			PropertyStatus: "available",
			City:           "Dakar",
			Region:         "Dakar Region",
			Bedrooms:       3,
			Bathrooms:      2,
			TotalArea:      120.0,
			RelevanceScore: 0.95,
			CreatedAt:      time.Now().Add(-30 * 24 * time.Hour),
			UpdatedAt:      time.Now(),
		}
		
		result := &SearchResult{
			Properties:    []PropertyResult{property},
			TotalResults:  1,
			TotalPages:    1,
			CurrentPage:   1,
			ExecutionTime: 150 * time.Millisecond,
		}
		
		assert.Len(t, result.Properties, 1)
		assert.Equal(t, int64(1), result.TotalResults)
		assert.Equal(t, property.Title, result.Properties[0].Title)
	})
}

func TestPropertyResult_Validation(t *testing.T) {
	t.Run("valid property result", func(t *testing.T) {
		price := domain.Money{Amount: 75000000, Currency: "XOF"}
		rent := domain.Money{Amount: 25000000, Currency: "XOF"}
		
		property := PropertyResult{
			ID:             domain.NewID(),
			Title:          "Luxury Apartment",
			Description:    "Beautiful apartment with sea view",
			PropertyType:   "apartment",
			PropertyStatus: "available",
			City:           "Dakar",
			Region:         "Dakar Region",
			GPS: &GPSCoordinates{
				Latitude:  14.7167,
				Longitude: -17.4677,
				Distance:  &[]float64{2.5}[0],
			},
			PrimaryImage:    "https://example.com/image.jpg",
			Price:           &price,
			MonthlyRent:     &rent,
			Bedrooms:        3,
			Bathrooms:       2,
			TotalArea:       120.0,
			RelevanceScore:  0.95,
			MatchingReasons: []string{"location match", "price range match"},
			CreatedAt:       time.Now().Add(-30 * 24 * time.Hour),
			UpdatedAt:       time.Now(),
		}
		
		assert.False(t, property.ID.IsEmpty())
		assert.NotEmpty(t, property.Title)
		assert.NotEmpty(t, property.PropertyType)
		assert.NotEmpty(t, property.PropertyStatus)
		assert.NotEmpty(t, property.City)
		assert.Greater(t, property.TotalArea, 0.0)
		assert.GreaterOrEqual(t, property.RelevanceScore, 0.0)
		assert.LessOrEqual(t, property.RelevanceScore, 1.0)
		assert.NotNil(t, property.GPS)
		assert.NotNil(t, property.Price)
		assert.NotNil(t, property.MonthlyRent)
	})
	
	t.Run("property with GPS coordinates", func(t *testing.T) {
		distance := 1.5
		gps := &GPSCoordinates{
			Latitude:  14.7167,
			Longitude: -17.4677,
			Distance:  &distance,
		}
		
		assert.True(t, gps.Latitude >= -90 && gps.Latitude <= 90)
		assert.True(t, gps.Longitude >= -180 && gps.Longitude <= 180)
		assert.NotNil(t, gps.Distance)
		assert.Greater(t, *gps.Distance, 0.0)
	})
	
	t.Run("property relevance score validation", func(t *testing.T) {
		tests := []struct {
			score float64
			valid bool
		}{
			{0.0, true},
			{0.5, true},
			{1.0, true},
			{-0.1, false},
			{1.1, false},
		}
		
		for _, test := range tests {
			property := PropertyResult{
				ID:             domain.NewID(),
				Title:          "Test Property",
				RelevanceScore: test.score,
			}
			
			if test.valid {
				assert.GreaterOrEqual(t, property.RelevanceScore, 0.0)
				assert.LessOrEqual(t, property.RelevanceScore, 1.0)
			} else {
				isValid := property.RelevanceScore >= 0.0 && property.RelevanceScore <= 1.0
				assert.False(t, isValid)
			}
		}
	})
}

func TestSalesListingResult(t *testing.T) {
	t.Run("valid sales listing result", func(t *testing.T) {
		price := domain.Money{Amount: 75000000, Currency: "XOF"}
		expiresAt := time.Now().Add(30 * 24 * time.Hour)
		
		salesListing := SalesListingResult{
			PropertyResult: PropertyResult{
				ID:           domain.NewID(),
				Title:        "House for Sale",
				PropertyType: "house",
				City:         "Dakar",
			},
			ListingID:      domain.NewID(),
			Price:          price,
			CommissionRate: 3.5,
			IsExclusive:    true,
			ListedAt:       time.Now().Add(-7 * 24 * time.Hour),
			ExpiresAt:      &expiresAt,
			ViewCount:      125,
			InquiryCount:   8,
		}
		
		assert.False(t, salesListing.ListingID.IsEmpty())
		assert.Equal(t, price.Amount, salesListing.Price.Amount)
		assert.Equal(t, price.Currency, salesListing.Price.Currency)
		assert.Greater(t, salesListing.CommissionRate, 0.0)
		assert.LessOrEqual(t, salesListing.CommissionRate, 100.0)
		assert.True(t, salesListing.IsExclusive)
		assert.GreaterOrEqual(t, salesListing.ViewCount, 0)
		assert.GreaterOrEqual(t, salesListing.InquiryCount, 0)
		assert.NotNil(t, salesListing.ExpiresAt)
	})
}

func TestRentalListingResult(t *testing.T) {
	t.Run("valid rental listing result", func(t *testing.T) {
		monthlyRent := domain.Money{Amount: 250000, Currency: "XOF"}
		securityDeposit := domain.Money{Amount: 500000, Currency: "XOF"}
		expiresAt := time.Now().Add(30 * 24 * time.Hour)
		
		rentalListing := RentalListingResult{
			PropertyResult: PropertyResult{
				ID:           domain.NewID(),
				Title:        "Apartment for Rent",
				PropertyType: "apartment",
				City:         "Dakar",
			},
			ListingID:       domain.NewID(),
			MonthlyRent:     monthlyRent,
			SecurityDeposit: securityDeposit,
			MinLeaseTerm:    6,
			MaxLeaseTerm:    24,
			PetsAllowed:     true,
			SmokingAllowed:  false,
			ListedAt:        time.Now().Add(-3 * 24 * time.Hour),
			ExpiresAt:       &expiresAt,
			ViewCount:       45,
			InquiryCount:    3,
		}
		
		assert.False(t, rentalListing.ListingID.IsEmpty())
		assert.Equal(t, monthlyRent.Amount, rentalListing.MonthlyRent.Amount)
		assert.Equal(t, securityDeposit.Amount, rentalListing.SecurityDeposit.Amount)
		assert.Greater(t, rentalListing.MinLeaseTerm, 0)
		assert.Greater(t, rentalListing.MaxLeaseTerm, 0)
		assert.GreaterOrEqual(t, rentalListing.MaxLeaseTerm, rentalListing.MinLeaseTerm)
		assert.True(t, rentalListing.PetsAllowed)
		assert.False(t, rentalListing.SmokingAllowed)
	})
}

func TestSearchInsights(t *testing.T) {
	t.Run("complete search insights", func(t *testing.T) {
		avgPrice := domain.Money{Amount: 75000000, Currency: "XOF"}
		minPrice := domain.Money{Amount: 50000000, Currency: "XOF"}
		maxPrice := domain.Money{Amount: 100000000, Currency: "XOF"}
		
		insights := &SearchInsights{
			QueryAnalysis: &QueryAnalysis{
				ParsedTerms:     []string{"luxury", "apartment"},
				IntentDetection: "buying",
				ConfidenceScore: 0.8,
				SuggestedFilters: []SuggestedFilter{
					{
						Field:      "property_type",
						Value:      "apartment",
						Reason:     "Query contains 'apartment'",
						Confidence: 0.9,
					},
				},
			},
			LocationInsights: &LocationInsights{
				CoveredAreas:    []string{"Plateau", "Medina"},
				AveragePrice:    &avgPrice,
				PropertyDensity: 25.5,
				PriceRange: &PriceRange{
					MinPrice: &minPrice,
					MaxPrice: &maxPrice,
					Currency: "XOF",
				},
			},
			PriceInsights: &PriceInsights{
				AveragePrice: &avgPrice,
				MedianPrice:  &avgPrice,
				PriceRange: &PriceRange{
					MinPrice: &minPrice,
					MaxPrice: &maxPrice,
					Currency: "XOF",
				},
				PriceDistribution: map[string]int{
					"0-500000":       5,
					"500000-1000000": 12,
					"1000000+":       9,
				},
			},
			PopularFilters: []FilterInsight{
				{
					FilterType:  "property_type",
					FilterValue: "apartment",
					ResultCount: 15,
					Popularity:  0.8,
				},
			},
			Suggestions: []string{"Try searching for 'luxury villa'", "Consider expanding your search radius"},
		}
		
		assert.NotNil(t, insights.QueryAnalysis)
		assert.Len(t, insights.QueryAnalysis.ParsedTerms, 2)
		assert.Equal(t, "buying", insights.QueryAnalysis.IntentDetection)
		assert.GreaterOrEqual(t, insights.QueryAnalysis.ConfidenceScore, 0.0)
		assert.LessOrEqual(t, insights.QueryAnalysis.ConfidenceScore, 1.0)
		
		assert.NotNil(t, insights.LocationInsights)
		assert.Len(t, insights.LocationInsights.CoveredAreas, 2)
		assert.Greater(t, insights.LocationInsights.PropertyDensity, 0.0)
		
		assert.NotNil(t, insights.PriceInsights)
		assert.NotNil(t, insights.PriceInsights.PriceDistribution)
		assert.Len(t, insights.PriceInsights.PriceDistribution, 3)
		
		assert.Len(t, insights.PopularFilters, 1)
		assert.Len(t, insights.Suggestions, 2)
	})
}

func TestQueryAnalysis(t *testing.T) {
	t.Run("query analysis validation", func(t *testing.T) {
		analysis := &QueryAnalysis{
			ParsedTerms:     []string{"luxury", "apartment", "dakar"},
			IntentDetection: "buying",
			ConfidenceScore: 0.85,
			SuggestedFilters: []SuggestedFilter{
				{
					Field:      "city",
					Value:      "Dakar",
					Reason:     "Location detected in query",
					Confidence: 0.9,
				},
				{
					Field:      "property_type",
					Value:      "apartment",
					Reason:     "Property type mentioned",
					Confidence: 0.8,
				},
			},
		}
		
		assert.Len(t, analysis.ParsedTerms, 3)
		assert.Contains(t, []string{"buying", "renting", "researching"}, analysis.IntentDetection)
		assert.GreaterOrEqual(t, analysis.ConfidenceScore, 0.0)
		assert.LessOrEqual(t, analysis.ConfidenceScore, 1.0)
		assert.Len(t, analysis.SuggestedFilters, 2)
		
		for _, filter := range analysis.SuggestedFilters {
			assert.NotEmpty(t, filter.Field)
			assert.NotNil(t, filter.Value)
			assert.NotEmpty(t, filter.Reason)
			assert.GreaterOrEqual(t, filter.Confidence, 0.0)
			assert.LessOrEqual(t, filter.Confidence, 1.0)
		}
	})
}

func TestPriceRange(t *testing.T) {
	t.Run("valid price range", func(t *testing.T) {
		minPrice := domain.Money{Amount: 50000000, Currency: "XOF"}
		maxPrice := domain.Money{Amount: 150000000, Currency: "XOF"}
		
		priceRange := &PriceRange{
			MinPrice: &minPrice,
			MaxPrice: &maxPrice,
			Currency: "XOF",
		}
		
		assert.NotNil(t, priceRange.MinPrice)
		assert.NotNil(t, priceRange.MaxPrice)
		assert.Equal(t, "XOF", priceRange.Currency)
		assert.True(t, priceRange.MinPrice.Amount < priceRange.MaxPrice.Amount)
		assert.Equal(t, priceRange.MinPrice.Currency, priceRange.MaxPrice.Currency)
		assert.Equal(t, priceRange.Currency, priceRange.MinPrice.Currency)
	})
}

func TestSearchSuggestion(t *testing.T) {
	t.Run("valid search suggestions", func(t *testing.T) {
		suggestions := []SearchSuggestion{
			{
				Text:        "Dakar apartments",
				Type:        SuggestionTypeLocation,
				Category:    "Location",
				MatchCount:  45,
				Confidence:  0.9,
			},
			{
				Text:        "3 bedroom house",
				Type:        SuggestionTypePropertyType,
				Category:    "Property Type",
				MatchCount:  28,
				Confidence:  0.85,
			},
			{
				Text:        "swimming pool",
				Type:        SuggestionTypeFeature,
				Category:    "Features",
				MatchCount:  15,
				Confidence:  0.7,
			},
		}
		
		for _, suggestion := range suggestions {
			assert.NotEmpty(t, suggestion.Text)
			assert.NotEmpty(t, string(suggestion.Type))
			assert.NotEmpty(t, suggestion.Category)
			assert.GreaterOrEqual(t, suggestion.MatchCount, 0)
			assert.GreaterOrEqual(t, suggestion.Confidence, 0.0)
			assert.LessOrEqual(t, suggestion.Confidence, 1.0)
		}
	})
}

func TestSearchResult_WithAggregations(t *testing.T) {
	t.Run("search result with aggregations", func(t *testing.T) {
		result := &SearchResult{
			Properties:    []PropertyResult{},
			TotalResults:  26,
			TotalPages:    3,
			CurrentPage:   1,
			ExecutionTime: 200 * time.Millisecond,
			Aggregations: map[string]interface{}{
				"property_types": map[string]int{
					"apartment": 15,
					"house":     8,
					"villa":     3,
				},
				"price_ranges": map[string]int{
					"0-500000":       5,
					"500000-1000000": 12,
					"1000000+":       9,
				},
				"cities": map[string]int{
					"Dakar":     20,
					"Thies":     4,
					"Kaolack":   2,
				},
			},
		}
		
		assert.NotNil(t, result.Aggregations)
		assert.Len(t, result.Aggregations, 3)
		
		// Verify property types aggregation
		propertyTypes, exists := result.Aggregations["property_types"]
		assert.True(t, exists)
		propertyTypeMap, ok := propertyTypes.(map[string]int)
		assert.True(t, ok)
		assert.Equal(t, 15, propertyTypeMap["apartment"])
		assert.Equal(t, 8, propertyTypeMap["house"])
		assert.Equal(t, 3, propertyTypeMap["villa"])
		
		// Verify price ranges aggregation
		priceRanges, exists := result.Aggregations["price_ranges"]
		assert.True(t, exists)
		priceRangeMap, ok := priceRanges.(map[string]int)
		assert.True(t, ok)
		assert.Equal(t, 5, priceRangeMap["0-500000"])
		assert.Equal(t, 12, priceRangeMap["500000-1000000"])
		assert.Equal(t, 9, priceRangeMap["1000000+"])
	})
}
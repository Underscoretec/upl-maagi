package testutils

import (
	"time"

	searchDomain "maagi/internal/modules/search/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestSearchQuery creates a sample search query for testing
func TestSearchQuery() searchDomain.SearchQuery {
	return searchDomain.SearchQuery{
		Query:       "luxury apartment",
		SearchTypes: []searchDomain.SearchType{searchDomain.SearchTypeProperty},
		Limit:       20,
		Offset:      0,
		SortBy:      "relevance",
		SortOrder:   searchDomain.SortOrderDESC,
		Options: &searchDomain.SearchOptions{
			FullTextSearch:      true,
			FuzzyMatching:       false,
			UseCache:           true,
			IncludeAggregations: true,
		},
	}
}

// TestSearchQueryWithLocation creates a search query with location filters
func TestSearchQueryWithLocation() searchDomain.SearchQuery {
	query := TestSearchQuery()
	query.Location = &searchDomain.LocationSearch{
		City:    "Dakar",
		Region:  "Dakar Region",
		Country: "Senegal",
		GPS: &searchDomain.GPSSearch{
			Latitude:  14.7167,
			Longitude: -17.4677,
			RadiusKM:  5.0,
		},
	}
	return query
}

// TestSearchQueryWithPropertyFilters creates a search query with property filters
func TestSearchQueryWithPropertyFilters() searchDomain.SearchQuery {
	query := TestSearchQuery()
	minBedrooms := 2
	maxBedrooms := 4
	minArea := 80.0
	maxArea := 200.0
	hasPool := true
	
	query.Property = &searchDomain.PropertyFilters{
		PropertyTypes:  []string{"apartment", "house"},
		PropertyStatus: []string{"available"},
		MinBedrooms:    &minBedrooms,
		MaxBedrooms:    &maxBedrooms,
		MinArea:        &minArea,
		MaxArea:        &maxArea,
		Features: &searchDomain.FeatureFilters{
			HasPool: &hasPool,
		},
	}
	return query
}

// TestSearchQueryWithFinancialFilters creates a search query with financial filters
func TestSearchQueryWithFinancialFilters() searchDomain.SearchQuery {
	query := TestSearchQuery()
	minPrice := sharedDomain.Money{Amount: 50000000, Currency: "XOF"} // 500,000 XOF in cents
	maxPrice := sharedDomain.Money{Amount: 150000000, Currency: "XOF"} // 1,500,000 XOF in cents
	
	query.Financial = &searchDomain.FinancialFilters{
		MinSalesPrice: &minPrice,
		MaxSalesPrice: &maxPrice,
		Currency:      "XOF",
	}
	return query
}

// TestPropertyResult creates a sample property result for testing
func TestPropertyResult() searchDomain.PropertyResult {
	price := sharedDomain.Money{Amount: 75000000, Currency: "XOF"}
	rent := sharedDomain.Money{Amount: 25000000, Currency: "XOF"}
	
	return searchDomain.PropertyResult{
		ID:             sharedDomain.NewID(),
		Title:          "Luxury Apartment in Plateau",
		Description:    "Beautiful 3-bedroom apartment with sea view",
		PropertyType:   "apartment",
		PropertyStatus: "available",
		City:           "Dakar",
		Region:         "Dakar Region",
		GPS: &searchDomain.GPSCoordinates{
			Latitude:  14.7167,
			Longitude: -17.4677,
			Distance:  &[]float64{2.5}[0],
		},
		PrimaryImage:    "https://example.com/image1.jpg",
		Price:           &price,
		MonthlyRent:     &rent,
		Bedrooms:        3,
		Bathrooms:       2,
		TotalArea:       120.0,
		RelevanceScore:  0.95,
		MatchingReasons: []string{"location match", "price range match"},
		CreatedAt:       time.Now().Add(-30 * 24 * time.Hour),
		UpdatedAt:       time.Now().Add(-1 * time.Hour),
	}
}

// TestSearchResult creates a sample search result for testing
func TestSearchResult() *searchDomain.SearchResult {
	property := TestPropertyResult()
	
	return &searchDomain.SearchResult{
		Properties:    []searchDomain.PropertyResult{property},
		TotalResults:  1,
		TotalPages:    1,
		CurrentPage:   1,
		ExecutionTime: 150 * time.Millisecond,
		SearchInsights: &searchDomain.SearchInsights{
			QueryAnalysis: &searchDomain.QueryAnalysis{
				ParsedTerms:     []string{"luxury", "apartment"},
				IntentDetection: "buying",
				ConfidenceScore: 0.8,
			},
			LocationInsights: &searchDomain.LocationInsights{
				CoveredAreas:    []string{"Plateau", "Medina"},
				PropertyDensity: 25.5,
			},
			PriceInsights: &searchDomain.PriceInsights{
				AveragePrice: &sharedDomain.Money{Amount: 75000000, Currency: "XOF"},
				PriceRange: &searchDomain.PriceRange{
					MinPrice: &sharedDomain.Money{Amount: 50000000, Currency: "XOF"},
					MaxPrice: &sharedDomain.Money{Amount: 100000000, Currency: "XOF"},
					Currency: "XOF",
				},
			},
		},
		Aggregations: map[string]interface{}{
			"property_types": map[string]int{
				"apartment": 15,
				"house":     8,
				"villa":     3,
			},
			"price_ranges": map[string]int{
				"0-500000":    5,
				"500000-1000000": 12,
				"1000000+":    9,
			},
		},
	}
}

// TestSearchSuggestions creates sample search suggestions for testing
func TestSearchSuggestions() []searchDomain.SearchSuggestion {
	return []searchDomain.SearchSuggestion{
		{
			Text:        "Dakar apartments",
			Type:        searchDomain.SuggestionTypeLocation,
			Category:    "Location",
			MatchCount:  45,
			Confidence:  0.9,
		},
		{
			Text:        "3 bedroom house",
			Type:        searchDomain.SuggestionTypePropertyType,
			Category:    "Property Type",
			MatchCount:  28,
			Confidence:  0.85,
		},
		{
			Text:        "swimming pool",
			Type:        searchDomain.SuggestionTypeFeature,
			Category:    "Features",
			MatchCount:  15,
			Confidence:  0.7,
		},
	}
}

// TestCacheStats creates sample cache statistics for testing
func TestCacheStats() *searchDomain.CacheStats {
	return &searchDomain.CacheStats{
		HitRate:             0.75,
		MissRate:            0.25,
		TotalRequests:       1000,
		CachedQueries:       250,
		AverageResponseTime: 45 * time.Millisecond,
		CacheSize:           1024000,
		MemoryUsage:         1024000,
	}
}

// TestDateRangeFilters creates sample date range filters for testing
func TestDateRangeFilters() searchDomain.DateRangeFilters {
	now := time.Now()
	weekAgo := now.Add(-7 * 24 * time.Hour)
	monthAgo := now.Add(-30 * 24 * time.Hour)
	
	return searchDomain.DateRangeFilters{
		CreatedAfter:  &monthAgo,
		CreatedBefore: &now,
		UpdatedAfter:  &weekAgo,
		UpdatedBefore: &now,
	}
}

// AssertPropertyResultEqual compares two PropertyResult objects for testing
func AssertPropertyResultEqual(expected, actual searchDomain.PropertyResult) bool {
	return expected.ID == actual.ID &&
		expected.Title == actual.Title &&
		expected.PropertyType == actual.PropertyType &&
		expected.City == actual.City &&
		expected.Bedrooms == actual.Bedrooms &&
		expected.Bathrooms == actual.Bathrooms
}

// AssertSearchResultValid validates that a SearchResult has required fields
func AssertSearchResultValid(result *searchDomain.SearchResult) bool {
	if result == nil {
		return false
	}
	
	// Must have total results count
	if result.TotalResults < 0 {
		return false
	}
	
	// If there are properties, validate the first one
	if len(result.Properties) > 0 {
		prop := result.Properties[0]
		if prop.ID.IsEmpty() || prop.Title == "" {
			return false
		}
	}
	
	// Execution time should be positive
	if result.ExecutionTime < 0 {
		return false
	}
	
	return true
}

// TestSearchAnalytics creates sample search analytics for testing
func TestSearchAnalytics() *searchDomain.SearchAnalytics {
	return &searchDomain.SearchAnalytics{
		TotalSearches:    1000,
		UniqueUsers:      150,
		AverageResults:   22.5,
		TopSearchTerms: []searchDomain.TermAnalytics{
			{
				Term:           "apartment Dakar",
				Count:          85,
				AverageResults: 25.0,
				ConversionRate: 0.15,
			},
			{
				Term:           "house with pool",
				Count:          42,
				AverageResults: 12.0,
				ConversionRate: 0.22,
			},
		},
		TopFilters: []searchDomain.FilterAnalytics{
			{
				FilterType:        "property_type",
				FilterValue:       "apartment",
				UsageCount:        450,
				ResultImprovement: 0.35,
			},
			{
				FilterType:        "location",
				FilterValue:       "Dakar",
				UsageCount:        400,
				ResultImprovement: 0.42,
			},
		},
		SearchTrends: []searchDomain.TrendData{
			{
				Date:        time.Now().Add(-7 * 24 * time.Hour),
				SearchCount: 150,
			},
			{
				Date:        time.Now().Add(-14 * 24 * time.Hour),
				SearchCount: 125,
			},
		},
		ConversionRate: 0.18,
		PopularLocations: []searchDomain.LocationAnalytics{
			{
				Location:      "Dakar",
				SearchCount:   400,
				PropertyCount: 1250,
				AveragePrice:  &sharedDomain.Money{Amount: 75000000, Currency: "XOF"},
			},
			{
				Location:      "Thiès",
				SearchCount:   200,
				PropertyCount: 650,
				AveragePrice:  &sharedDomain.Money{Amount: 45000000, Currency: "XOF"},
			},
		},
		PriceRangeDistribution: map[string]int64{
			"0-500000":    120,
			"500000-1000000": 280,
			"1000000+":    150,
		},
	}
}

// GenerateCacheKey creates a cache key for testing
func GenerateCacheKey(tenantID sharedDomain.ID, query searchDomain.SearchQuery) string {
	return "search:" + tenantID.String() + ":" + query.Query
}
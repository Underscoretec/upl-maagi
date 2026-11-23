package services

import (
	"context"
	"crypto/md5"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/search/domain"
	shared "maagi/internal/shared/domain"
)

// SearchService provides advanced search capabilities
type SearchService struct {
	searchRepo domain.SearchRepository
	cacheRepo  domain.SearchCacheRepository
	logger     shared.Logger
}

// NewSearchService creates a new search service
func NewSearchService(
	searchRepo domain.SearchRepository,
	cacheRepo domain.SearchCacheRepository,
	logger shared.Logger,
) *SearchService {
	return &SearchService{
		searchRepo: searchRepo,
		cacheRepo:  cacheRepo,
		logger:     logger,
	}
}

// Search performs a comprehensive search with caching and analytics
func (s *SearchService) Search(ctx context.Context, tenantID shared.ID, query domain.SearchQuery) (*domain.SearchResult, error) {
	startTime := time.Now()

	// Validate and normalize query
	if err := s.validateQuery(query); err != nil {
		return nil, fmt.Errorf("invalid search query: %w", err)
	}

	query = s.normalizeQuery(query)

	// Check cache if enabled
	var result *domain.SearchResult
	var err error

	if query.Options != nil && query.Options.UseCache {
		cacheKey := s.generateCacheKey(tenantID, query)
		if cachedResult, cacheErr := s.cacheRepo.GetCachedSearch(ctx, cacheKey); cacheErr == nil {
			s.logger.Info("Search cache hit",
				shared.Field{Key: "tenant_id", Value: tenantID},
				shared.Field{Key: "cache_key", Value: cacheKey})
			return cachedResult, nil
		}
	}

	// Perform the search
	result, err = s.searchRepo.Search(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Add execution time and search insights
	result.ExecutionTime = time.Since(startTime)
	result = s.enhanceSearchResult(ctx, query, result)

	// Cache results if enabled
	if query.Options != nil && query.Options.UseCache && s.cacheRepo != nil {
		cacheKey := s.generateCacheKey(tenantID, query)
		cacheTTL := time.Hour // default
		if query.Options.CacheTTL != nil {
			cacheTTL = *query.Options.CacheTTL
		}

		if cacheErr := s.cacheRepo.SetCachedSearch(ctx, cacheKey, result, cacheTTL); cacheErr != nil {
			s.logger.Warn("Failed to cache search result",
				shared.Field{Key: "error", Value: cacheErr.Error()})
		}
	}

	// Record search analytics
	if err := s.searchRepo.RecordSearchQuery(ctx, tenantID, query, result.TotalResults); err != nil {
		s.logger.Warn("Failed to record search analytics",
			shared.Field{Key: "error", Value: err.Error()})
	}

	s.logger.Info("Search completed",
		shared.Field{Key: "tenant_id", Value: tenantID},
		shared.Field{Key: "results", Value: result.TotalResults},
		shared.Field{Key: "execution_time", Value: result.ExecutionTime})

	return result, nil
}

// SearchProperties searches for properties with advanced filtering
func (s *SearchService) SearchProperties(ctx context.Context, tenantID shared.ID, query domain.SearchQuery) ([]domain.PropertyResult, int64, error) {
	query.SearchTypes = []domain.SearchType{domain.SearchTypeProperty}

	properties, total, err := s.searchRepo.SearchProperties(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("property search failed: %w", err)
	}

	return properties, total, nil
}

// SearchOwners searches for property owners with advanced filtering
func (s *SearchService) SearchOwners(ctx context.Context, tenantID shared.ID, query domain.SearchQuery) ([]domain.OwnerResult, int64, error) {
	query.SearchTypes = []domain.SearchType{domain.SearchTypeOwner}

	owners, total, err := s.searchRepo.SearchOwners(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("owner search failed: %w", err)
	}

	return owners, total, nil
}

// SearchRenters searches for renters/tenants with advanced filtering
func (s *SearchService) SearchRenters(ctx context.Context, tenantID shared.ID, query domain.SearchQuery) ([]domain.RenterResult, int64, error) {
	query.SearchTypes = []domain.SearchType{domain.SearchTypeRenter}

	renters, total, err := s.searchRepo.SearchRenters(ctx, query)
	if err != nil {
		return nil, 0, fmt.Errorf("renter search failed: %w", err)
	}

	return renters, total, nil
}

// SearchByLocation performs location-based search with GPS coordinates
func (s *SearchService) SearchByLocation(ctx context.Context, tenantID shared.ID, lat, lng, radiusKM float64, query domain.SearchQuery) (*domain.SearchResult, error) {
	// Add GPS search to query
	if query.Location == nil {
		query.Location = &domain.LocationSearch{}
	}

	query.Location.GPS = &domain.GPSSearch{
		Latitude:  lat,
		Longitude: lng,
		RadiusKM:  radiusKM,
	}

	return s.searchRepo.SearchByDistance(ctx, lat, lng, radiusKM, query)
}

// SearchByBounds performs search within geographic bounds
func (s *SearchService) SearchByBounds(ctx context.Context, tenantID shared.ID, bbox domain.BoundingBox, query domain.SearchQuery) (*domain.SearchResult, error) {
	// Add bounding box to query
	if query.Location == nil {
		query.Location = &domain.LocationSearch{}
	}

	query.Location.BoundingBox = &bbox

	return s.searchRepo.SearchWithinBounds(ctx, bbox, query)
}

// FullTextSearch performs full-text search across multiple entity types
func (s *SearchService) FullTextSearch(ctx context.Context, tenantID shared.ID, searchText string, searchTypes []domain.SearchType, limit, offset int) (*domain.SearchResult, error) {
	if strings.TrimSpace(searchText) == "" {
		return &domain.SearchResult{
			TotalResults:  0,
			TotalPages:    0,
			CurrentPage:   1,
			ExecutionTime: 0,
		}, nil
	}

	if len(searchTypes) == 0 {
		searchTypes = []domain.SearchType{domain.SearchTypeAll}
	}

	return s.searchRepo.FullTextSearch(ctx, searchText, searchTypes, limit, offset)
}

// GetSearchSuggestions provides auto-complete suggestions
func (s *SearchService) GetSearchSuggestions(ctx context.Context, tenantID shared.ID, partialQuery string, suggestionTypes []domain.SuggestionType, limit int) ([]domain.SearchSuggestion, error) {
	if len(suggestionTypes) == 0 {
		suggestionTypes = []domain.SuggestionType{
			domain.SuggestionTypeLocation,
			domain.SuggestionTypePropertyType,
			domain.SuggestionTypeFeature,
		}
	}

	if limit <= 0 {
		limit = 10
	}

	return s.searchRepo.GetSearchSuggestions(ctx, partialQuery, suggestionTypes, limit)
}

// GetSearchAnalytics returns search analytics for a tenant
func (s *SearchService) GetSearchAnalytics(ctx context.Context, tenantID shared.ID, dateRange domain.DateRangeFilters) (*domain.SearchAnalytics, error) {
	return s.searchRepo.GetSearchAnalytics(ctx, tenantID, dateRange)
}

// SearchAdvanced performs advanced search with JSONB filtering
func (s *SearchService) SearchAdvanced(ctx context.Context, tenantID shared.ID, query domain.SearchQuery) (*domain.SearchResult, error) {
	// Enable advanced features
	if query.Options == nil {
		query.Options = &domain.SearchOptions{}
	}

	query.Options.FullTextSearch = true
	query.Options.FuzzyMatching = true
	query.Options.IncludeAggregations = true

	return s.Search(ctx, tenantID, query)
}

// SearchSimilarProperties finds properties similar to a given property
func (s *SearchService) SearchSimilarProperties(ctx context.Context, tenantID shared.ID, propertyID shared.ID, limit int) ([]domain.PropertyResult, error) {
	// First, get the property details to build similarity query
	// This would typically involve getting property details from property service
	// For now, we'll create a basic similar search

	query := domain.SearchQuery{
		SearchTypes: []domain.SearchType{domain.SearchTypeProperty},
		Limit:       limit,
		Offset:      0,
		SortBy:      "relevance_score",
		SortOrder:   domain.SortOrderDESC,
		Options: &domain.SearchOptions{
			DistinctProperties: true,
			UseCache:           true,
		},
	}

	properties, _, err := s.searchRepo.SearchProperties(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("similar properties search failed: %w", err)
	}

	return properties, nil
}

// GetPopularSearchTerms returns popular search terms for a tenant
func (s *SearchService) GetPopularSearchTerms(ctx context.Context, tenantID shared.ID, limit int) ([]string, error) {
	if limit <= 0 {
		limit = 20
	}

	return s.searchRepo.GetPopularSearchTerms(ctx, tenantID, limit)
}

// InvalidateSearchCache invalidates cached search results
func (s *SearchService) InvalidateSearchCache(ctx context.Context, pattern string) error {
	if s.cacheRepo == nil {
		return nil
	}

	return s.cacheRepo.InvalidateSearchCache(ctx, pattern)
}

// WarmupCache pre-loads popular searches into cache
func (s *SearchService) WarmupCache(ctx context.Context, tenantID shared.ID) error {
	if s.cacheRepo == nil {
		return nil
	}

	// Get popular search terms and create queries for them
	popularTerms, err := s.GetPopularSearchTerms(ctx, tenantID, 50)
	if err != nil {
		return fmt.Errorf("failed to get popular terms: %w", err)
	}

	var popularQueries []domain.SearchQuery
	for _, term := range popularTerms {
		query := domain.SearchQuery{
			Query:       term,
			SearchTypes: []domain.SearchType{domain.SearchTypeAll},
			Limit:       20,
			Offset:      0,
			Options: &domain.SearchOptions{
				UseCache:            true,
				IncludeAggregations: true,
			},
		}
		popularQueries = append(popularQueries, query)
	}

	return s.cacheRepo.WarmupCache(ctx, popularQueries)
}

// Private helper methods

func (s *SearchService) validateQuery(query domain.SearchQuery) error {
	if query.Limit < 0 {
		return fmt.Errorf("limit cannot be negative")
	}

	if query.Offset < 0 {
		return fmt.Errorf("offset cannot be negative")
	}

	if query.Limit > 1000 {
		return fmt.Errorf("limit cannot exceed 1000")
	}

	// Validate location search
	if query.Location != nil && query.Location.GPS != nil {
		gps := query.Location.GPS
		if gps.Latitude < -90 || gps.Latitude > 90 {
			return fmt.Errorf("invalid latitude: %f", gps.Latitude)
		}
		if gps.Longitude < -180 || gps.Longitude > 180 {
			return fmt.Errorf("invalid longitude: %f", gps.Longitude)
		}
		if gps.RadiusKM < 0 {
			return fmt.Errorf("radius cannot be negative")
		}
	}

	return nil
}

func (s *SearchService) normalizeQuery(query domain.SearchQuery) domain.SearchQuery {
	// Set defaults
	if query.Limit == 0 {
		query.Limit = 20
	}

	if query.SortOrder == "" {
		query.SortOrder = domain.SortOrderDESC
	}

	if query.SortBy == "" {
		query.SortBy = "created_at"
	}

	if len(query.SearchTypes) == 0 {
		query.SearchTypes = []domain.SearchType{domain.SearchTypeProperty}
	}

	// Normalize text queries
	if query.Query != "" {
		query.Query = strings.TrimSpace(strings.ToLower(query.Query))
	}

	// Set default options if not provided
	if query.Options == nil {
		query.Options = &domain.SearchOptions{
			UseCache:            true,
			DistinctProperties:  true,
			IncludeAggregations: false,
		}
	}

	return query
}

func (s *SearchService) generateCacheKey(tenantID shared.ID, query domain.SearchQuery) string {
	// Create a hash of the query for cache key
	queryStr := fmt.Sprintf("%s-%v-%s-%s-%d-%d",
		tenantID,
		query.SearchTypes,
		query.Query,
		query.SortBy,
		query.Limit,
		query.Offset)

	// Add location to cache key if present
	if query.Location != nil && query.Location.GPS != nil {
		queryStr += fmt.Sprintf("-lat%f-lng%f-r%f",
			query.Location.GPS.Latitude,
			query.Location.GPS.Longitude,
			query.Location.GPS.RadiusKM)
	}

	// Add filters to cache key
	if query.Property != nil {
		if len(query.Property.PropertyTypes) > 0 {
			queryStr += fmt.Sprintf("-types%v", query.Property.PropertyTypes)
		}
		if query.Property.MinBedrooms != nil {
			queryStr += fmt.Sprintf("-minbed%d", *query.Property.MinBedrooms)
		}
		if query.Property.MaxBedrooms != nil {
			queryStr += fmt.Sprintf("-maxbed%d", *query.Property.MaxBedrooms)
		}
	}

	if query.Financial != nil {
		if query.Financial.MinSalesPrice != nil {
			queryStr += fmt.Sprintf("-minprice%s", query.Financial.MinSalesPrice.String())
		}
		if query.Financial.MaxSalesPrice != nil {
			queryStr += fmt.Sprintf("-maxprice%s", query.Financial.MaxSalesPrice.String())
		}
	}

	// Generate MD5 hash
	hash := md5.Sum([]byte(queryStr))
	return fmt.Sprintf("search:%x", hash)
}

func (s *SearchService) enhanceSearchResult(ctx context.Context, query domain.SearchQuery, result *domain.SearchResult) *domain.SearchResult {
	// Calculate pagination
	if query.Limit > 0 {
		result.TotalPages = int((result.TotalResults + int64(query.Limit) - 1) / int64(query.Limit))
		result.CurrentPage = (query.Offset / query.Limit) + 1
	}

	// Add search insights if requested
	if query.Options != nil && query.Options.IncludeAggregations {
		if aggregations, err := s.searchRepo.GetSearchAggregations(ctx, query); err == nil {
			result.Aggregations = aggregations
		}

		// Add location insights
		if query.Location != nil {
			if locationInsights, err := s.searchRepo.GetLocationStats(ctx, *query.Location); err == nil {
				if result.SearchInsights == nil {
					result.SearchInsights = &domain.SearchInsights{}
				}
				result.SearchInsights.LocationInsights = locationInsights
			}
		}

		// Add price insights
		if query.Financial != nil {
			if priceInsights, err := s.searchRepo.GetPriceStats(ctx, *query.Financial); err == nil {
				if result.SearchInsights == nil {
					result.SearchInsights = &domain.SearchInsights{}
				}
				result.SearchInsights.PriceInsights = priceInsights
			}
		}
	}

	// Add matching reasons to results
	s.addMatchingReasons(query, result)

	return result
}

func (s *SearchService) addMatchingReasons(query domain.SearchQuery, result *domain.SearchResult) {
	for i := range result.Properties {
		var reasons []string

		// Add reasons based on what filters matched
		if query.Query != "" {
			reasons = append(reasons, "Text match")
		}

		if query.Location != nil {
			if query.Location.City != "" {
				reasons = append(reasons, "Location match")
			}
			if query.Location.GPS != nil {
				reasons = append(reasons, fmt.Sprintf("Within %.1f km", query.Location.GPS.RadiusKM))
			}
		}

		if query.Property != nil {
			if len(query.Property.PropertyTypes) > 0 {
				reasons = append(reasons, "Property type match")
			}
			if query.Property.MinBedrooms != nil || query.Property.MaxBedrooms != nil {
				reasons = append(reasons, "Bedroom criteria")
			}
		}

		if query.Financial != nil {
			if query.Financial.MinSalesPrice != nil || query.Financial.MaxSalesPrice != nil {
				reasons = append(reasons, "Price range match")
			}
		}

		result.Properties[i].MatchingReasons = reasons
	}
}

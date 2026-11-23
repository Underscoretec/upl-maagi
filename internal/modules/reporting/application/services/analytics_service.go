package services

import (
	"context"
	"fmt"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// AnalyticsService handles business intelligence and analytics operations
type AnalyticsService struct {
	aggregator reportingDomain.DataAggregatorRepository
	cacheRepo  reportingDomain.CacheRepository
}

// NewAnalyticsService creates a new analytics service instance
func NewAnalyticsService(
	aggregator reportingDomain.DataAggregatorRepository,
	cacheRepo reportingDomain.CacheRepository,
) *AnalyticsService {
	return &AnalyticsService{
		aggregator: aggregator,
		cacheRepo:  cacheRepo,
	}
}

// GetFinancialMetrics retrieves financial analytics for a tenant
func (s *AnalyticsService) GetFinancialMetrics(ctx context.Context, cmd GetFinancialMetricsCommand) (*reportingDomain.FinancialMetrics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid financial metrics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:financial:%s:%s-%s", 
		cmd.TenantID.String(), 
		cmd.DateRange.StartDate.Format("2006-01-02"), 
		cmd.DateRange.EndDate.Format("2006-01-02"))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if metrics, ok := cached.(*reportingDomain.FinancialMetrics); ok {
				return metrics, nil
			}
		}
	}

	// Get metrics from aggregator
	metrics, err := s.aggregator.GetFinancialMetrics(ctx, cmd.TenantID, cmd.DateRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get financial metrics: %w", err)
	}

	// Calculate derived metrics
	metrics.CalculateProfitMargin()
	metrics.ReportingPeriod = cmd.DateRange

	// Cache result
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, metrics, cmd.CacheDuration)
	}

	return metrics, nil
}

// GetPropertyMetrics retrieves property analytics for a tenant
func (s *AnalyticsService) GetPropertyMetrics(ctx context.Context, cmd GetPropertyMetricsCommand) (*reportingDomain.PropertyMetrics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid property metrics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:property:%s:%s", cmd.TenantID.String(), s.hashFilters(cmd.Filters))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if metrics, ok := cached.(*reportingDomain.PropertyMetrics); ok {
				return metrics, nil
			}
		}
	}

	// Get metrics from aggregator
	metrics, err := s.aggregator.GetPropertyMetrics(ctx, cmd.TenantID, cmd.Filters)
	if err != nil {
		return nil, fmt.Errorf("failed to get property metrics: %w", err)
	}

	// Calculate derived metrics
	metrics.CalculateOccupancyRate()
	if cmd.Filters.DateRange != nil {
		metrics.ReportingPeriod = *cmd.Filters.DateRange
	}

	// Cache result
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, metrics, cmd.CacheDuration)
	}

	return metrics, nil
}

// GetListingMetrics retrieves listing analytics for a tenant
func (s *AnalyticsService) GetListingMetrics(ctx context.Context, cmd GetListingMetricsCommand) (*reportingDomain.ListingMetrics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid listing metrics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:listing:%s:%s-%s", 
		cmd.TenantID.String(), 
		cmd.DateRange.StartDate.Format("2006-01-02"), 
		cmd.DateRange.EndDate.Format("2006-01-02"))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if metrics, ok := cached.(*reportingDomain.ListingMetrics); ok {
				return metrics, nil
			}
		}
	}

	// Get metrics from aggregator
	metrics, err := s.aggregator.GetListingMetrics(ctx, cmd.TenantID, cmd.DateRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get listing metrics: %w", err)
	}

	// Calculate derived metrics
	metrics.CalculateConversionRate()
	metrics.ReportingPeriod = cmd.DateRange

	// Cache result
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, metrics, cmd.CacheDuration)
	}

	return metrics, nil
}

// GetRentalMetrics retrieves rental analytics for a tenant
func (s *AnalyticsService) GetRentalMetrics(ctx context.Context, cmd GetRentalMetricsCommand) (*reportingDomain.RentalMetrics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid rental metrics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:rental:%s:%s-%s", 
		cmd.TenantID.String(), 
		cmd.DateRange.StartDate.Format("2006-01-02"), 
		cmd.DateRange.EndDate.Format("2006-01-02"))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if metrics, ok := cached.(*reportingDomain.RentalMetrics); ok {
				return metrics, nil
			}
		}
	}

	// Get metrics from aggregator
	metrics, err := s.aggregator.GetRentalMetrics(ctx, cmd.TenantID, cmd.DateRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get rental metrics: %w", err)
	}

	// Set reporting period
	metrics.ReportingPeriod = cmd.DateRange

	// Cache result
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, metrics, cmd.CacheDuration)
	}

	return metrics, nil
}

// GetMaintenanceMetrics retrieves maintenance analytics for a tenant
func (s *AnalyticsService) GetMaintenanceMetrics(ctx context.Context, cmd GetMaintenanceMetricsCommand) (*reportingDomain.MaintenanceMetrics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid maintenance metrics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:maintenance:%s:%s-%s", 
		cmd.TenantID.String(), 
		cmd.DateRange.StartDate.Format("2006-01-02"), 
		cmd.DateRange.EndDate.Format("2006-01-02"))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if metrics, ok := cached.(*reportingDomain.MaintenanceMetrics); ok {
				return metrics, nil
			}
		}
	}

	// Get metrics from aggregator
	metrics, err := s.aggregator.GetMaintenanceMetrics(ctx, cmd.TenantID, cmd.DateRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get maintenance metrics: %w", err)
	}

	// Calculate derived metrics
	metrics.CalculateCompletionRate()
	metrics.ReportingPeriod = cmd.DateRange

	// Cache result
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, metrics, cmd.CacheDuration)
	}

	return metrics, nil
}

// GetUserMetrics retrieves user analytics for a tenant
func (s *AnalyticsService) GetUserMetrics(ctx context.Context, cmd GetUserMetricsCommand) (*reportingDomain.UserMetrics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid user metrics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:user:%s:%s-%s", 
		cmd.TenantID.String(), 
		cmd.DateRange.StartDate.Format("2006-01-02"), 
		cmd.DateRange.EndDate.Format("2006-01-02"))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if metrics, ok := cached.(*reportingDomain.UserMetrics); ok {
				return metrics, nil
			}
		}
	}

	// Get metrics from aggregator
	metrics, err := s.aggregator.GetUserMetrics(ctx, cmd.TenantID, cmd.DateRange)
	if err != nil {
		return nil, fmt.Errorf("failed to get user metrics: %w", err)
	}

	// Set reporting period
	metrics.ReportingPeriod = cmd.DateRange

	// Cache result
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, metrics, cmd.CacheDuration)
	}

	return metrics, nil
}

// GetComprehensiveAnalytics retrieves all analytics for a tenant
func (s *AnalyticsService) GetComprehensiveAnalytics(ctx context.Context, cmd GetComprehensiveAnalyticsCommand) (*reportingDomain.Analytics, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid comprehensive analytics command: %w", err)
	}

	// Check cache first
	cacheKey := fmt.Sprintf("analytics:comprehensive:%s:%s-%s", 
		cmd.TenantID.String(), 
		cmd.DateRange.StartDate.Format("2006-01-02"), 
		cmd.DateRange.EndDate.Format("2006-01-02"))
	
	if cmd.UseCache {
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if analytics, ok := cached.(*reportingDomain.Analytics); ok {
				return analytics, nil
			}
		}
	}

	analytics := &reportingDomain.Analytics{}

	// Get financial metrics
	if cmd.IncludeFinancial {
		financial, err := s.GetFinancialMetrics(ctx, GetFinancialMetricsCommand{
			TenantID:      cmd.TenantID,
			DateRange:     cmd.DateRange,
			UseCache:      cmd.UseCache,
			CacheDuration: cmd.CacheDuration,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get financial metrics: %w", err)
		}
		analytics.FinancialMetrics = financial
	}

	// Get property metrics
	if cmd.IncludeProperty {
		property, err := s.GetPropertyMetrics(ctx, GetPropertyMetricsCommand{
			TenantID: cmd.TenantID,
			Filters: reportingDomain.PropertyMetricsFilters{
				TenantID:  cmd.TenantID,
				DateRange: &cmd.DateRange,
			},
			UseCache:      cmd.UseCache,
			CacheDuration: cmd.CacheDuration,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get property metrics: %w", err)
		}
		analytics.PropertyMetrics = property
	}

	// Get listing metrics
	if cmd.IncludeListing {
		listing, err := s.GetListingMetrics(ctx, GetListingMetricsCommand{
			TenantID:      cmd.TenantID,
			DateRange:     cmd.DateRange,
			UseCache:      cmd.UseCache,
			CacheDuration: cmd.CacheDuration,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get listing metrics: %w", err)
		}
		analytics.ListingMetrics = listing
	}

	// Get rental metrics
	if cmd.IncludeRental {
		rental, err := s.GetRentalMetrics(ctx, GetRentalMetricsCommand{
			TenantID:      cmd.TenantID,
			DateRange:     cmd.DateRange,
			UseCache:      cmd.UseCache,
			CacheDuration: cmd.CacheDuration,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get rental metrics: %w", err)
		}
		analytics.RentalMetrics = rental
	}

	// Get maintenance metrics
	if cmd.IncludeMaintenance {
		maintenance, err := s.GetMaintenanceMetrics(ctx, GetMaintenanceMetricsCommand{
			TenantID:      cmd.TenantID,
			DateRange:     cmd.DateRange,
			UseCache:      cmd.UseCache,
			CacheDuration: cmd.CacheDuration,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get maintenance metrics: %w", err)
		}
		analytics.MaintenanceMetrics = maintenance
	}

	// Get user metrics
	if cmd.IncludeUser {
		user, err := s.GetUserMetrics(ctx, GetUserMetricsCommand{
			TenantID:      cmd.TenantID,
			DateRange:     cmd.DateRange,
			UseCache:      cmd.UseCache,
			CacheDuration: cmd.CacheDuration,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get user metrics: %w", err)
		}
		analytics.UserMetrics = user
	}

	// Cache comprehensive analytics
	if cmd.UseCache {
		s.cacheRepo.Set(ctx, cacheKey, analytics, cmd.CacheDuration)
	}

	return analytics, nil
}

// ExecuteCustomAggregation executes a custom data aggregation
func (s *AnalyticsService) ExecuteCustomAggregation(ctx context.Context, cmd ExecuteAggregationCommand) (*reportingDomain.AggregationResult, error) {
	// Validate command
	if err := cmd.Validate(); err != nil {
		return nil, fmt.Errorf("invalid aggregation command: %w", err)
	}

	// Validate aggregation
	if !cmd.Aggregation.IsValid() {
		return nil, fmt.Errorf("invalid aggregation configuration")
	}

	// Check cache first if enabled
	if cmd.UseCache {
		cacheKey := s.generateAggregationCacheKey(cmd.Aggregation)
		if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
			if result, ok := cached.(*reportingDomain.AggregationResult); ok {
				result.CacheHit = true
				return result, nil
			}
		}
	}

	// Execute aggregation
	result, err := s.aggregator.Aggregate(ctx, cmd.Aggregation)
	if err != nil {
		return nil, fmt.Errorf("failed to execute aggregation: %w", err)
	}

	result.CacheHit = false

	// Cache result if enabled
	if cmd.UseCache {
		cacheKey := s.generateAggregationCacheKey(cmd.Aggregation)
		s.cacheRepo.Set(ctx, cacheKey, result, cmd.CacheDuration)
	}

	return result, nil
}

// GetDataSources retrieves available data sources for a tenant
func (s *AnalyticsService) GetDataSources(ctx context.Context, tenantID domain.ID) ([]reportingDomain.DataSource, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("datasources:%s", tenantID.String())
	if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
		if sources, ok := cached.([]reportingDomain.DataSource); ok {
			return sources, nil
		}
	}

	// Get from aggregator
	sources, err := s.aggregator.GetAvailableDataSources(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get data sources: %w", err)
	}

	// Cache result for 1 hour
	s.cacheRepo.Set(ctx, cacheKey, sources, time.Hour)

	return sources, nil
}

// GetDataSourceFields retrieves fields for a specific data source
func (s *AnalyticsService) GetDataSourceFields(ctx context.Context, source string) ([]reportingDomain.DataSourceField, error) {
	// Check cache first
	cacheKey := fmt.Sprintf("datasource_fields:%s", source)
	if cached, err := s.cacheRepo.Get(ctx, cacheKey); err == nil {
		if fields, ok := cached.([]reportingDomain.DataSourceField); ok {
			return fields, nil
		}
	}

	// Get from aggregator
	fields, err := s.aggregator.GetDataSourceFields(ctx, source)
	if err != nil {
		return nil, fmt.Errorf("failed to get data source fields: %w", err)
	}

	// Cache result for 1 hour
	s.cacheRepo.Set(ctx, cacheKey, fields, time.Hour)

	return fields, nil
}

// ValidateDataSource validates if a data source is accessible
func (s *AnalyticsService) ValidateDataSource(ctx context.Context, source string) error {
	return s.aggregator.ValidateDataSource(ctx, source)
}

// ClearAnalyticsCache clears all analytics cache for a tenant
func (s *AnalyticsService) ClearAnalyticsCache(ctx context.Context, tenantID domain.ID) error {
	pattern := fmt.Sprintf("analytics:*:%s:*", tenantID.String())
	return s.cacheRepo.DeletePattern(ctx, pattern)
}

// GetAnalyticsPerformance retrieves performance metrics for analytics
func (s *AnalyticsService) GetAnalyticsPerformance(ctx context.Context, tenantID domain.ID) (*AnalyticsPerformance, error) {
	// Get cache statistics
	cacheStats, err := s.cacheRepo.GetStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get cache stats: %w", err)
	}

	performance := &AnalyticsPerformance{
		TenantID:    tenantID,
		CacheStats:  cacheStats,
		GeneratedAt: time.Now(),
	}

	return performance, nil
}

// Private helper methods

func (s *AnalyticsService) hashFilters(filters reportingDomain.PropertyMetricsFilters) string {
	// Simple hash of filters for cache key
	// In a real implementation, you would use a proper hashing function
	return fmt.Sprintf("%v", filters)
}

func (s *AnalyticsService) generateAggregationCacheKey(aggregation reportingDomain.DataAggregation) string {
	// Generate a unique cache key for the aggregation
	// In a real implementation, you would hash the aggregation configuration
	return fmt.Sprintf("aggregation:%s:%d", aggregation.Source, len(aggregation.Fields))
}

// AnalyticsPerformance represents performance metrics for analytics
type AnalyticsPerformance struct {
	TenantID    domain.ID           `json:"tenant_id"`
	CacheStats  *reportingDomain.CacheStats  `json:"cache_stats"`
	GeneratedAt time.Time           `json:"generated_at"`
}
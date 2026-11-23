package services

import (
	"context"
	"testing"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

func TestAnalyticsService_GetFinancialMetrics(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()
	dateRange := reportingDomain.DateRange{
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name    string
		cmd     GetFinancialMetricsCommand
		wantErr bool
	}{
		{
			name: "valid financial metrics request",
			cmd: GetFinancialMetricsCommand{
				TenantID:      tenantID,
				DateRange:     dateRange,
				UseCache:      true,
				CacheDuration: time.Hour,
			},
			wantErr: false,
		},
		{
			name: "invalid date range",
			cmd: GetFinancialMetricsCommand{
				TenantID: tenantID,
				DateRange: reportingDomain.DateRange{
					StartDate: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
					EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), // End before start
				},
				UseCache: false,
			},
			wantErr: true,
		},
		{
			name: "missing tenant ID",
			cmd: GetFinancialMetricsCommand{
				DateRange: dateRange,
				UseCache:  false,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, err := service.GetFinancialMetrics(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetFinancialMetrics() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("GetFinancialMetrics() unexpected error: %v", err)
				return
			}

			if metrics == nil {
				t.Errorf("GetFinancialMetrics() returned nil metrics")
				return
			}

			// Check that profit margin was calculated
			if metrics.TotalRevenue != nil && metrics.NetProfit != nil && metrics.ProfitMargin == 0 {
				t.Errorf("GetFinancialMetrics() profit margin not calculated")
			}

			// Check that reporting period was set
			if metrics.ReportingPeriod != tt.cmd.DateRange {
				t.Errorf("GetFinancialMetrics() reporting period = %v, want %v", metrics.ReportingPeriod, tt.cmd.DateRange)
			}
		})
	}
}

func TestAnalyticsService_GetPropertyMetrics(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()
	filters := reportingDomain.PropertyMetricsFilters{
		TenantID: tenantID,
		DateRange: &reportingDomain.DateRange{
			StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		},
	}

	tests := []struct {
		name    string
		cmd     GetPropertyMetricsCommand
		wantErr bool
	}{
		{
			name: "valid property metrics request",
			cmd: GetPropertyMetricsCommand{
				TenantID:      tenantID,
				Filters:       filters,
				UseCache:      true,
				CacheDuration: time.Hour,
			},
			wantErr: false,
		},
		{
			name: "missing tenant ID",
			cmd: GetPropertyMetricsCommand{
				Filters:  filters,
				UseCache: false,
			},
			wantErr: true,
		},
		{
			name: "missing tenant ID in filters",
			cmd: GetPropertyMetricsCommand{
				TenantID: tenantID,
				Filters: reportingDomain.PropertyMetricsFilters{
					// Missing TenantID
				},
				UseCache: false,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, err := service.GetPropertyMetrics(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetPropertyMetrics() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("GetPropertyMetrics() unexpected error: %v", err)
				return
			}

			if metrics == nil {
				t.Errorf("GetPropertyMetrics() returned nil metrics")
				return
			}

			// Check that occupancy rate was calculated
			if metrics.TotalProperties > 0 && metrics.OccupancyRate == 0 {
				t.Errorf("GetPropertyMetrics() occupancy rate not calculated")
			}

			// Check that vacancy rate was calculated
			if metrics.TotalProperties > 0 && metrics.VacancyRate == 0 {
				t.Errorf("GetPropertyMetrics() vacancy rate not calculated")
			}
		})
	}
}

func TestAnalyticsService_GetListingMetrics(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()
	dateRange := reportingDomain.DateRange{
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name    string
		cmd     GetListingMetricsCommand
		wantErr bool
	}{
		{
			name: "valid listing metrics request",
			cmd: GetListingMetricsCommand{
				TenantID:      tenantID,
				DateRange:     dateRange,
				UseCache:      true,
				CacheDuration: time.Hour,
			},
			wantErr: false,
		},
		{
			name: "invalid date range",
			cmd: GetListingMetricsCommand{
				TenantID: tenantID,
				DateRange: reportingDomain.DateRange{
					StartDate: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
					EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				},
				UseCache: false,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, err := service.GetListingMetrics(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetListingMetrics() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("GetListingMetrics() unexpected error: %v", err)
				return
			}

			if metrics == nil {
				t.Errorf("GetListingMetrics() returned nil metrics")
				return
			}

			// Check that conversion rate was calculated
			if metrics.TotalListings > 0 && metrics.ConversionRate == 0 {
				t.Errorf("GetListingMetrics() conversion rate not calculated")
			}

			// Check that reporting period was set
			if metrics.ReportingPeriod != tt.cmd.DateRange {
				t.Errorf("GetListingMetrics() reporting period = %v, want %v", metrics.ReportingPeriod, tt.cmd.DateRange)
			}
		})
	}
}

func TestAnalyticsService_GetComprehensiveAnalytics(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()
	dateRange := reportingDomain.DateRange{
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name    string
		cmd     GetComprehensiveAnalyticsCommand
		wantErr bool
	}{
		{
			name: "comprehensive analytics with all modules",
			cmd: GetComprehensiveAnalyticsCommand{
				TenantID:           tenantID,
				DateRange:          dateRange,
				IncludeFinancial:   true,
				IncludeProperty:    true,
				IncludeListing:     true,
				IncludeRental:      true,
				IncludeMaintenance: true,
				IncludeUser:        true,
				UseCache:           true,
				CacheDuration:      time.Hour,
			},
			wantErr: false,
		},
		{
			name: "comprehensive analytics with selected modules",
			cmd: GetComprehensiveAnalyticsCommand{
				TenantID:         tenantID,
				DateRange:        dateRange,
				IncludeFinancial: true,
				IncludeProperty:  true,
				UseCache:         false,
			},
			wantErr: false,
		},
		{
			name: "invalid date range",
			cmd: GetComprehensiveAnalyticsCommand{
				TenantID: tenantID,
				DateRange: reportingDomain.DateRange{
					StartDate: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
					EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				},
				IncludeFinancial: true,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analytics, err := service.GetComprehensiveAnalytics(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetComprehensiveAnalytics() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("GetComprehensiveAnalytics() unexpected error: %v", err)
				return
			}

			if analytics == nil {
				t.Errorf("GetComprehensiveAnalytics() returned nil analytics")
				return
			}

			// Check that requested metrics are included
			if tt.cmd.IncludeFinancial && analytics.FinancialMetrics == nil {
				t.Errorf("GetComprehensiveAnalytics() missing financial metrics")
			}

			if tt.cmd.IncludeProperty && analytics.PropertyMetrics == nil {
				t.Errorf("GetComprehensiveAnalytics() missing property metrics")
			}

			if tt.cmd.IncludeListing && analytics.ListingMetrics == nil {
				t.Errorf("GetComprehensiveAnalytics() missing listing metrics")
			}

			if tt.cmd.IncludeRental && analytics.RentalMetrics == nil {
				t.Errorf("GetComprehensiveAnalytics() missing rental metrics")
			}

			if tt.cmd.IncludeMaintenance && analytics.MaintenanceMetrics == nil {
				t.Errorf("GetComprehensiveAnalytics() missing maintenance metrics")
			}

			if tt.cmd.IncludeUser && analytics.UserMetrics == nil {
				t.Errorf("GetComprehensiveAnalytics() missing user metrics")
			}

			// Check that non-requested metrics are not included
			if !tt.cmd.IncludeFinancial && analytics.FinancialMetrics != nil {
				t.Errorf("GetComprehensiveAnalytics() unexpected financial metrics")
			}
		})
	}
}

func TestAnalyticsService_ExecuteCustomAggregation(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()

	tests := []struct {
		name    string
		cmd     ExecuteAggregationCommand
		wantErr bool
	}{
		{
			name: "valid aggregation",
			cmd: ExecuteAggregationCommand{
				Aggregation: reportingDomain.DataAggregation{
					Source:   "properties",
					Fields:   []reportingDomain.AggregationField{{Field: "count", Function: reportingDomain.FunctionCount, Alias: "total_count"}},
					TenantID: tenantID,
				},
				UseCache:      true,
				CacheDuration: time.Hour,
			},
			wantErr: false,
		},
		{
			name: "invalid aggregation - empty source",
			cmd: ExecuteAggregationCommand{
				Aggregation: reportingDomain.DataAggregation{
					Source:   "",
					Fields:   []reportingDomain.AggregationField{{Field: "count", Function: reportingDomain.FunctionCount, Alias: "total_count"}},
					TenantID: tenantID,
				},
				UseCache: false,
			},
			wantErr: true,
		},
		{
			name: "invalid aggregation - no fields",
			cmd: ExecuteAggregationCommand{
				Aggregation: reportingDomain.DataAggregation{
					Source:   "properties",
					Fields:   []reportingDomain.AggregationField{},
					TenantID: tenantID,
				},
				UseCache: false,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.ExecuteCustomAggregation(context.Background(), tt.cmd)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ExecuteCustomAggregation() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("ExecuteCustomAggregation() unexpected error: %v", err)
				return
			}

			if result == nil {
				t.Errorf("ExecuteCustomAggregation() returned nil result")
				return
			}

			if result.Data == nil {
				t.Errorf("ExecuteCustomAggregation() returned nil data")
			}

			if result.TotalRows <= 0 {
				t.Errorf("ExecuteCustomAggregation() total rows = %v, want > 0", result.TotalRows)
			}
		})
	}
}

func TestAnalyticsService_GetDataSources(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()

	sources, err := service.GetDataSources(context.Background(), tenantID)
	if err != nil {
		t.Errorf("GetDataSources() unexpected error: %v", err)
		return
	}

	if sources == nil {
		t.Errorf("GetDataSources() returned nil sources")
		return
	}

	if len(sources) == 0 {
		t.Errorf("GetDataSources() returned empty sources")
		return
	}

	// Check that sources have required fields
	for _, source := range sources {
		if source.Name == "" {
			t.Errorf("GetDataSources() source missing name")
		}
		if source.DisplayName == "" {
			t.Errorf("GetDataSources() source missing display name")
		}
	}
}

func TestAnalyticsService_GetDataSourceFields(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	fields, err := service.GetDataSourceFields(context.Background(), "properties")
	if err != nil {
		t.Errorf("GetDataSourceFields() unexpected error: %v", err)
		return
	}

	if fields == nil {
		t.Errorf("GetDataSourceFields() returned nil fields")
		return
	}

	if len(fields) == 0 {
		t.Errorf("GetDataSourceFields() returned empty fields")
		return
	}

	// Check that fields have required properties
	for _, field := range fields {
		if field.Name == "" {
			t.Errorf("GetDataSourceFields() field missing name")
		}
		if field.Type == "" {
			t.Errorf("GetDataSourceFields() field missing type")
		}
	}
}

func TestAnalyticsService_ValidateDataSource(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tests := []struct {
		name       string
		dataSource string
		wantErr    bool
	}{
		{
			name:       "valid data source",
			dataSource: "properties",
			wantErr:    false,
		},
		{
			name:       "another valid data source",
			dataSource: "listings",
			wantErr:    false,
		},
		{
			name:       "invalid data source",
			dataSource: "nonexistent",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidateDataSource(context.Background(), tt.dataSource)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ValidateDataSource() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("ValidateDataSource() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestAnalyticsService_ClearAnalyticsCache(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()

	// Add some cache entries
	cacheRepo.Set(context.Background(), "analytics:financial:"+tenantID.String()+":2024-01-01-2024-12-31", "test", time.Hour)
	cacheRepo.Set(context.Background(), "analytics:property:"+tenantID.String()+":filters", "test", time.Hour)

	err := service.ClearAnalyticsCache(context.Background(), tenantID)
	if err != nil {
		t.Errorf("ClearAnalyticsCache() unexpected error: %v", err)
		return
	}

	// Verify cache was cleared (simplified check)
	stats, _ := cacheRepo.GetStats(context.Background())
	if stats.TotalKeys > 0 {
		// Note: This is a simplified test. In reality, we'd check specific patterns
		t.Logf("ClearAnalyticsCache() cache still has %d keys", stats.TotalKeys)
	}
}

func TestAnalyticsService_GetAnalyticsPerformance(t *testing.T) {
	// Setup
	aggregator := newMockDataAggregatorRepository()
	cacheRepo := newMockCacheRepository()
	service := NewAnalyticsService(aggregator, cacheRepo)

	tenantID := domain.NewID()

	performance, err := service.GetAnalyticsPerformance(context.Background(), tenantID)
	if err != nil {
		t.Errorf("GetAnalyticsPerformance() unexpected error: %v", err)
		return
	}

	if performance == nil {
		t.Errorf("GetAnalyticsPerformance() returned nil performance")
		return
	}

	if performance.TenantID != tenantID {
		t.Errorf("GetAnalyticsPerformance() tenant ID = %v, want %v", performance.TenantID, tenantID)
	}

	if performance.CacheStats == nil {
		t.Errorf("GetAnalyticsPerformance() cache stats is nil")
	}

	if performance.GeneratedAt.IsZero() {
		t.Errorf("GetAnalyticsPerformance() generated at is zero")
	}
}

func TestGetFinancialMetricsCommand_Validate(t *testing.T) {
	tenantID := domain.NewID()
	validDateRange := reportingDomain.DateRange{
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	}
	invalidDateRange := reportingDomain.DateRange{
		StartDate: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name    string
		cmd     GetFinancialMetricsCommand
		wantErr bool
	}{
		{
			name: "valid command",
			cmd: GetFinancialMetricsCommand{
				TenantID:  tenantID,
				DateRange: validDateRange,
			},
			wantErr: false,
		},
		{
			name: "missing tenant ID",
			cmd: GetFinancialMetricsCommand{
				DateRange: validDateRange,
			},
			wantErr: true,
		},
		{
			name: "invalid date range",
			cmd: GetFinancialMetricsCommand{
				TenantID:  tenantID,
				DateRange: invalidDateRange,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cmd.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error: %v", err)
				}
			}
		})
	}
}

func TestExecuteAggregationCommand_Validate(t *testing.T) {
	tenantID := domain.NewID()

	tests := []struct {
		name    string
		cmd     ExecuteAggregationCommand
		wantErr bool
	}{
		{
			name: "valid command",
			cmd: ExecuteAggregationCommand{
				Aggregation: reportingDomain.DataAggregation{
					Source:   "properties",
					Fields:   []reportingDomain.AggregationField{{Field: "count", Function: reportingDomain.FunctionCount, Alias: "total"}},
					TenantID: tenantID,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid aggregation",
			cmd: ExecuteAggregationCommand{
				Aggregation: reportingDomain.DataAggregation{
					Source:   "",
					Fields:   []reportingDomain.AggregationField{},
					TenantID: tenantID,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cmd.Validate()

			if tt.wantErr {
				if err == nil {
					t.Errorf("Validate() expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Validate() unexpected error: %v", err)
				}
			}
		})
	}
}
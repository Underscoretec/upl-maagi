package services

import (
	"context"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// Shared test mocks (mockCacheRepository, mockDataAggregatorRepository) used by
// analytics_service_test.go. Previously defined in report_service_test.go, which
// was removed with the dormant report-builder feature.

type mockCacheRepository struct {
	cache map[string]interface{}
}

func newMockCacheRepository() *mockCacheRepository {
	return &mockCacheRepository{
		cache: make(map[string]interface{}),
	}
}

func (m *mockCacheRepository) Get(ctx context.Context, key string) (interface{}, error) {
	if value, exists := m.cache[key]; exists {
		return value, nil
	}
	return nil, domain.NewDomainError("not_found", "cache key not found")
}

func (m *mockCacheRepository) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	m.cache[key] = value
	return nil
}

func (m *mockCacheRepository) Delete(ctx context.Context, key string) error {
	delete(m.cache, key)
	return nil
}

func (m *mockCacheRepository) DeletePattern(ctx context.Context, pattern string) error {
	// Simple pattern matching for tests
	for key := range m.cache {
		delete(m.cache, key)
	}
	return nil
}

func (m *mockCacheRepository) GetStats(ctx context.Context) (*reportingDomain.CacheStats, error) {
	return &reportingDomain.CacheStats{
		TotalKeys: int64(len(m.cache)),
		HitCount:  100,
		MissCount: 10,
		HitRate:   90.0,
	}, nil
}

func (m *mockCacheRepository) WarmupReportCache(ctx context.Context, reportID domain.ID) error {
	return nil
}

func (m *mockCacheRepository) WarmupDashboardCache(ctx context.Context, dashboardID domain.ID) error {
	return nil
}

type mockDataAggregatorRepository struct {
	sources []reportingDomain.DataSource
}

func newMockDataAggregatorRepository() *mockDataAggregatorRepository {
	return &mockDataAggregatorRepository{
		sources: []reportingDomain.DataSource{
			{
				Name:        "properties",
				DisplayName: "Properties",
				Type:        reportingDomain.DataSourceTypeTable,
			},
			{
				Name:        "listings",
				DisplayName: "Listings",
				Type:        reportingDomain.DataSourceTypeTable,
			},
		},
	}
}

func (m *mockDataAggregatorRepository) Aggregate(ctx context.Context, aggregation reportingDomain.DataAggregation) (*reportingDomain.AggregationResult, error) {
	return &reportingDomain.AggregationResult{
		Data:          []map[string]interface{}{{"count": 10, "total": 1000}},
		TotalRows:     1,
		ExecutionTime: time.Millisecond * 100,
		CacheHit:      false,
	}, nil
}

func (m *mockDataAggregatorRepository) GetFinancialMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.FinancialMetrics, error) {
	return &reportingDomain.FinancialMetrics{
		TotalRevenue: &domain.Money{Amount: 100000, Currency: "USD"},
		NetProfit:    &domain.Money{Amount: 20000, Currency: "USD"},
		Currency:     "USD",
	}, nil
}

func (m *mockDataAggregatorRepository) GetPropertyMetrics(ctx context.Context, tenantID domain.ID, filters reportingDomain.PropertyMetricsFilters) (*reportingDomain.PropertyMetrics, error) {
	return &reportingDomain.PropertyMetrics{
		TotalProperties:  100,
		ActiveProperties: 90,
		RentedProperties: 75,
	}, nil
}

func (m *mockDataAggregatorRepository) GetListingMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.ListingMetrics, error) {
	return &reportingDomain.ListingMetrics{
		TotalListings: 50,
		SoldListings:  10,
	}, nil
}

func (m *mockDataAggregatorRepository) GetRentalMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.RentalMetrics, error) {
	return &reportingDomain.RentalMetrics{
		TotalLeases: 75,
		ActiveLeases: 70,
	}, nil
}

func (m *mockDataAggregatorRepository) GetMaintenanceMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.MaintenanceMetrics, error) {
	return &reportingDomain.MaintenanceMetrics{
		TotalRequests:     100,
		CompletedRequests: 85,
	}, nil
}

func (m *mockDataAggregatorRepository) GetUserMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.UserMetrics, error) {
	return &reportingDomain.UserMetrics{
		TotalUsers:  25,
		ActiveUsers: 20,
	}, nil
}

func (m *mockDataAggregatorRepository) GetAvailableDataSources(ctx context.Context, tenantID domain.ID) ([]reportingDomain.DataSource, error) {
	return m.sources, nil
}

func (m *mockDataAggregatorRepository) GetDataSourceFields(ctx context.Context, source string) ([]reportingDomain.DataSourceField, error) {
	return []reportingDomain.DataSourceField{
		{
			Name: "id",
			Type: reportingDomain.FieldTypeUUID,
		},
		{
			Name: "name",
			Type: reportingDomain.FieldTypeString,
		},
	}, nil
}

func (m *mockDataAggregatorRepository) ValidateDataSource(ctx context.Context, source string) error {
	for _, s := range m.sources {
		if s.Name == source {
			return nil
		}
	}
	return domain.NewDomainError("not_found", "data source not found")
}

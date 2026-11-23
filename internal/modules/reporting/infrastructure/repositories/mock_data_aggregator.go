package repositories

import (
	"context"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// MockDataAggregator provides a mock implementation of DataAggregatorRepository for testing
type MockDataAggregator struct {
	sources []reportingDomain.DataSource
}

// NewMockDataAggregator creates a new mock data aggregator repository
func NewMockDataAggregator() *MockDataAggregator {
	return &MockDataAggregator{
		sources: []reportingDomain.DataSource{
			{
				Entity: domain.Entity{
					ID: domain.NewID(),
				},
				Name:        "properties",
				DisplayName: "Properties",
				Type:        reportingDomain.DataSourceTypeTable,
				Description: "Property listings and details",
				Fields: []reportingDomain.DataSourceField{
					{
						Entity: domain.Entity{
							ID: domain.NewID(),
						},
						Name:         "id",
						Type:         reportingDomain.FieldTypeUUID,
						DisplayName:  "ID",
						Description:  "Property ID",
						IsNullable:   false,
						IsPrimaryKey: true,
					},
					{
						Entity: domain.Entity{
							ID: domain.NewID(),
						},
						Name:        "price",
						Type:        reportingDomain.FieldTypeMoney,
						DisplayName: "Price",
						Description: "Property price",
						IsNullable:  false,
					},
				},
			},
			{
				Entity: domain.Entity{
					ID: domain.NewID(),
				},
				Name:        "listings",
				DisplayName: "Listings",
				Type:        reportingDomain.DataSourceTypeTable,
				Description: "Sales and rental listings",
			},
		},
	}
}

// Aggregate executes a data aggregation query
func (m *MockDataAggregator) Aggregate(ctx context.Context, aggregation reportingDomain.DataAggregation) (*reportingDomain.AggregationResult, error) {
	// Mock aggregation result
	return &reportingDomain.AggregationResult{
		Data: []map[string]interface{}{
			{
				"total_revenue": 100000.0,
				"count":         50,
			},
		},
		TotalRows:     1,
		ExecutionTime: 100 * time.Millisecond,
		CacheHit:      false,
	}, nil
}

// GetFinancialMetrics returns mock financial metrics
func (m *MockDataAggregator) GetFinancialMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.FinancialMetrics, error) {
	totalRevenue := &domain.Money{Amount: 250000, Currency: "USD"}
	totalExpenses := &domain.Money{Amount: 180000, Currency: "USD"}
	netProfit := &domain.Money{Amount: 70000, Currency: "USD"}
	commissionRevenue := &domain.Money{Amount: 25000, Currency: "USD"}
	avgInvoiceAmount := &domain.Money{Amount: 3500, Currency: "USD"}
	avgPaymentAmount := &domain.Money{Amount: 3200, Currency: "USD"}
	
	return &reportingDomain.FinancialMetrics{
		TotalRevenue:       totalRevenue,
		CommissionRevenue:  commissionRevenue,
		RentalRevenue:      &domain.Money{Amount: 50000, Currency: "USD"},
		MaintenanceRevenue: &domain.Money{Amount: 10000, Currency: "USD"},
		TotalExpenses:      totalExpenses,
		NetProfit:          netProfit,
		ProfitMargin:       0.28,
		InvoiceCount:       150,
		AvgInvoiceAmount:   avgInvoiceAmount,
		PaidInvoiceCount:   130,
		OverdueCount:       5,
		PaymentCount:       140,
		AvgPaymentAmount:   avgPaymentAmount,
		RevenueGrowthRate:  0.15,
		Currency:           "USD",
		ReportingPeriod: reportingDomain.DateRange{
			StartDate: dateRange.StartDate,
			EndDate:   dateRange.EndDate,
		},
	}, nil
}

// GetPropertyMetrics returns mock property metrics
func (m *MockDataAggregator) GetPropertyMetrics(ctx context.Context, tenantID domain.ID, filters reportingDomain.PropertyMetricsFilters) (*reportingDomain.PropertyMetrics, error) {
	dateRange := reportingDomain.DateRange{
		StartDate: time.Now().AddDate(-1, 0, 0),
		EndDate:   time.Now(),
	}
	if filters.DateRange != nil {
		dateRange = *filters.DateRange
	}
	
	return &reportingDomain.PropertyMetrics{
		TotalProperties:    150,
		ActiveProperties:   120,
		SoldProperties:     50,
		RentedProperties:   70,
		AvgPropertyValue:   &domain.Money{Amount: 350000, Currency: "USD"},
		AvgSalePrice:       &domain.Money{Amount: 375000, Currency: "USD"},
		AvgRentPrice:       &domain.Money{Amount: 2800, Currency: "USD"},
		AvgArea:            1850.5,
		AvgBedrooms:        3.2,
		AvgBathrooms:       2.5,
		PropertyTypes: map[string]int64{
			"house":     80,
			"apartment": 50,
			"condo":     20,
		},
		PropertyConditions: map[string]int64{
			"excellent": 40,
			"good":      80,
			"fair":      25,
			"poor":      5,
		},
		LocationDistribution: map[string]int64{
			"downtown":  50,
			"suburbs":   70,
			"outskirts": 30,
		},
		OccupancyRate:   0.85,
		VacancyRate:     0.15,
		ReportingPeriod: dateRange,
	}, nil
}

// GetListingMetrics returns mock listing metrics
func (m *MockDataAggregator) GetListingMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.ListingMetrics, error) {
	return &reportingDomain.ListingMetrics{
		TotalListings:          200,
		ActiveListings:         75,
		SoldListings:           100,
		ExpiredListings:        25,
		AvgDaysOnMarket:        45.5,
		AvgViewsPerListing:     125.3,
		AvgInquiriesPerListing: 8.7,
		ConversionRate:         0.50,
		ViewToInquiryRate:      0.07,
		InquiryToSaleRate:      0.35,
		SalesListingCount:      150,
		RentalListingCount:     50,
		ReportingPeriod:        dateRange,
	}, nil
}

// GetRentalMetrics returns mock rental metrics
func (m *MockDataAggregator) GetRentalMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.RentalMetrics, error) {
	return &reportingDomain.RentalMetrics{
		TotalLeases:         80,
		ActiveLeases:        65,
		ExpiredLeases:       10,
		TerminatedLeases:    5,
		AvgLeaseTermMonths:  12.5,
		AvgMonthlyRent:      &domain.Money{Amount: 2500, Currency: "USD"},
		TotalRentCollected:  &domain.Money{Amount: 162500, Currency: "USD"},
		OccupancyRate:       0.85,
		TenantRetentionRate: 0.92,
		TurnoverRate:        0.08,
		CollectionRate:      0.96,
		OverduePayments:     3,
		ReportingPeriod:     dateRange,
	}, nil
}

// GetMaintenanceMetrics returns mock maintenance metrics
func (m *MockDataAggregator) GetMaintenanceMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.MaintenanceMetrics, error) {
	return &reportingDomain.MaintenanceMetrics{
		TotalRequests:      25,
		PendingRequests:    3,
		CompletedRequests:  20,
		CancelledRequests:  2,
		AvgResolutionTime:  72.0, // 72 hours
		AvgCost:            &domain.Money{Amount: 600, Currency: "USD"},
		TotalCosts:         &domain.Money{Amount: 15000, Currency: "USD"},
		EmergencyRequests:  5,
		PreventiveWork:     8,
		ContractorCount:    12,
		AvgContractorRating: 4.5,
		CategoryBreakdown: map[string]int64{
			"plumbing":    8,
			"electrical":  6,
			"heating":     5,
			"general":     6,
		},
		PriorityBreakdown: map[string]int64{
			"emergency": 5,
			"high":      8,
			"medium":    7,
			"low":       5,
		},
		CompletionRate:    0.80,
		SatisfactionScore: 4.2,
		ReportingPeriod:   dateRange,
	}, nil
}

// GetUserMetrics returns mock user metrics
func (m *MockDataAggregator) GetUserMetrics(ctx context.Context, tenantID domain.ID, dateRange reportingDomain.DateRange) (*reportingDomain.UserMetrics, error) {
	return &reportingDomain.UserMetrics{
		TotalUsers:         50,
		ActiveUsers:        42,
		AgentCount:         30,
		AdminCount:         5,
		AvgLoginFrequency:  4.5,
		AvgSessionDuration: 45.5, // minutes
		PropertyViews:      2500,
		SearchQueries:      1200,
		ReportGenerations:  85,
		TopAgentsByListings: []reportingDomain.UserRanking{
			{
				UserID:   domain.NewID(),
				UserName: "John Doe",
				Value:    25.0,
				Rank:     1,
			},
		},
		TopAgentsBySales: []reportingDomain.UserRanking{
			{
				UserID:   domain.NewID(),
				UserName: "Jane Smith",
				Value:    15.0,
				Rank:     1,
			},
		},
		TopAgentsByCommissions: []reportingDomain.UserRanking{
			{
				UserID:   domain.NewID(),
				UserName: "Bob Wilson",
				Value:    12500.0,
				Rank:     1,
			},
		},
		UserEngagementScore: 7.8,
		ReportingPeriod:     dateRange,
	}, nil
}

// GetAvailableDataSources returns available data sources
func (m *MockDataAggregator) GetAvailableDataSources(ctx context.Context, tenantID domain.ID) ([]reportingDomain.DataSource, error) {
	return m.sources, nil
}

// GetDataSourceFields returns fields for a data source
func (m *MockDataAggregator) GetDataSourceFields(ctx context.Context, source string) ([]reportingDomain.DataSourceField, error) {
	for _, dataSource := range m.sources {
		if dataSource.Name == source {
			return dataSource.Fields, nil
		}
	}
	return nil, domain.NewDomainError("not_found", "Data source not found")
}

// ValidateDataSource validates if a data source is available
func (m *MockDataAggregator) ValidateDataSource(ctx context.Context, source string) error {
	for _, dataSource := range m.sources {
		if dataSource.Name == source {
			return nil
		}
	}
	return domain.NewDomainError("not_found", "Data source not found")
}
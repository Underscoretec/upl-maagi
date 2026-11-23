package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestDataAggregation_IsValid(t *testing.T) {
	tests := []struct {
		name        string
		aggregation *DataAggregation
		expected    bool
	}{
		{
			name: "valid aggregation",
			aggregation: &DataAggregation{
				Source: "properties",
				Fields: []AggregationField{
					{Field: "price", Function: FunctionAvg, Alias: "avg_price"},
				},
				Filters: []AggregationFilter{
					{Field: "status", Operator: OperatorEqual, Value: "active"},
				},
			},
			expected: true,
		},
		{
			name: "empty source",
			aggregation: &DataAggregation{
				Source: "",
				Fields: []AggregationField{
					{Field: "price", Function: FunctionAvg, Alias: "avg_price"},
				},
			},
			expected: false,
		},
		{
			name: "no fields",
			aggregation: &DataAggregation{
				Source: "properties",
				Fields: []AggregationField{},
			},
			expected: false,
		},
		{
			name: "invalid function",
			aggregation: &DataAggregation{
				Source: "properties",
				Fields: []AggregationField{
					{Field: "price", Function: AggregationFunction("invalid"), Alias: "avg_price"},
				},
			},
			expected: false,
		},
		{
			name: "invalid filter operator",
			aggregation: &DataAggregation{
				Source: "properties",
				Fields: []AggregationField{
					{Field: "price", Function: FunctionAvg, Alias: "avg_price"},
				},
				Filters: []AggregationFilter{
					{Field: "status", Operator: FilterOperator("invalid"), Value: "active"},
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.aggregation.IsValid()
			if result != tt.expected {
				t.Errorf("IsValid() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDataAggregation_HasDateRange(t *testing.T) {
	tests := []struct {
		name        string
		aggregation *DataAggregation
		expected    bool
	}{
		{
			name: "has valid date range",
			aggregation: &DataAggregation{
				DateRange: &DateRange{
					StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				},
			},
			expected: true,
		},
		{
			name: "no date range",
			aggregation: &DataAggregation{
				DateRange: nil,
			},
			expected: false,
		},
		{
			name: "date range with zero start date",
			aggregation: &DataAggregation{
				DateRange: &DateRange{
					StartDate: time.Time{},
					EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				},
			},
			expected: false,
		},
		{
			name: "date range with zero end date",
			aggregation: &DataAggregation{
				DateRange: &DateRange{
					StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
					EndDate:   time.Time{},
				},
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.aggregation.HasDateRange()
			if result != tt.expected {
				t.Errorf("HasDateRange() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDateRange_IsValidDateRange(t *testing.T) {
	tests := []struct {
		name      string
		dateRange *DateRange
		expected  bool
	}{
		{
			name: "valid date range",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			},
			expected: true,
		},
		{
			name: "same start and end date",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expected: true,
		},
		{
			name:      "nil date range",
			dateRange: nil,
			expected:  false,
		},
		{
			name: "zero start date",
			dateRange: &DateRange{
				StartDate: time.Time{},
				EndDate:   time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			},
			expected: false,
		},
		{
			name: "zero end date",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Time{},
			},
			expected: false,
		},
		{
			name: "end date before start date",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.dateRange.IsValidDateRange()
			if result != tt.expected {
				t.Errorf("IsValidDateRange() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDateRange_Duration(t *testing.T) {
	tests := []struct {
		name      string
		dateRange *DateRange
		expected  time.Duration
	}{
		{
			name: "one day duration",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			},
			expected: 24 * time.Hour,
		},
		{
			name: "zero duration for same dates",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expected: 0,
		},
		{
			name: "invalid date range returns zero",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.dateRange.Duration()
			if result != tt.expected {
				t.Errorf("Duration() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDateRange_DaysCount(t *testing.T) {
	tests := []struct {
		name      string
		dateRange *DateRange
		expected  int
	}{
		{
			name: "one day",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
			},
			expected: 1,
		},
		{
			name: "zero days for same dates",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			expected: 0,
		},
		{
			name: "thirty days",
			dateRange: &DateRange{
				StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			},
			expected: 30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.dateRange.DaysCount()
			if result != tt.expected {
				t.Errorf("DaysCount() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDateRange_ContainsDate(t *testing.T) {
	dateRange := &DateRange{
		StartDate: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
	}

	tests := []struct {
		name     string
		date     time.Time
		expected bool
	}{
		{
			name:     "date within range",
			date:     time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "start date",
			date:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "end date",
			date:     time.Date(2024, 1, 31, 0, 0, 0, 0, time.UTC),
			expected: true,
		},
		{
			name:     "date before range",
			date:     time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC),
			expected: false,
		},
		{
			name:     "date after range",
			date:     time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := dateRange.ContainsDate(tt.date)
			if result != tt.expected {
				t.Errorf("ContainsDate(%v) = %v, want %v", tt.date, result, tt.expected)
			}
		})
	}
}

func TestFinancialMetrics_CalculateProfitMargin(t *testing.T) {
	tests := []struct {
		name     string
		metrics  *FinancialMetrics
		expected float64
	}{
		{
			name: "positive profit margin",
			metrics: &FinancialMetrics{
				TotalRevenue: &domain.Money{Amount: 1000, Currency: "USD"},
				NetProfit:    &domain.Money{Amount: 200, Currency: "USD"},
			},
			expected: 20.0,
		},
		{
			name: "zero profit margin",
			metrics: &FinancialMetrics{
				TotalRevenue: &domain.Money{Amount: 1000, Currency: "USD"},
				NetProfit:    &domain.Money{Amount: 0, Currency: "USD"},
			},
			expected: 0.0,
		},
		{
			name: "negative profit margin",
			metrics: &FinancialMetrics{
				TotalRevenue: &domain.Money{Amount: 1000, Currency: "USD"},
				NetProfit:    &domain.Money{Amount: -100, Currency: "USD"},
			},
			expected: -10.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.metrics.CalculateProfitMargin()
			if tt.metrics.ProfitMargin != tt.expected {
				t.Errorf("ProfitMargin = %v, want %v", tt.metrics.ProfitMargin, tt.expected)
			}
		})
	}
}

func TestPropertyMetrics_CalculateOccupancyRate(t *testing.T) {
	tests := []struct {
		name     string
		metrics  *PropertyMetrics
		expected struct {
			occupancyRate float64
			vacancyRate   float64
		}
	}{
		{
			name: "50% occupancy",
			metrics: &PropertyMetrics{
				TotalProperties:  100,
				RentedProperties: 50,
			},
			expected: struct {
				occupancyRate float64
				vacancyRate   float64
			}{50.0, 50.0},
		},
		{
			name: "100% occupancy",
			metrics: &PropertyMetrics{
				TotalProperties:  100,
				RentedProperties: 100,
			},
			expected: struct {
				occupancyRate float64
				vacancyRate   float64
			}{100.0, 0.0},
		},
		{
			name: "0% occupancy",
			metrics: &PropertyMetrics{
				TotalProperties:  100,
				RentedProperties: 0,
			},
			expected: struct {
				occupancyRate float64
				vacancyRate   float64
			}{0.0, 100.0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.metrics.CalculateOccupancyRate()
			if tt.metrics.OccupancyRate != tt.expected.occupancyRate {
				t.Errorf("OccupancyRate = %v, want %v", tt.metrics.OccupancyRate, tt.expected.occupancyRate)
			}
			if tt.metrics.VacancyRate != tt.expected.vacancyRate {
				t.Errorf("VacancyRate = %v, want %v", tt.metrics.VacancyRate, tt.expected.vacancyRate)
			}
		})
	}
}

func TestListingMetrics_CalculateConversionRate(t *testing.T) {
	tests := []struct {
		name     string
		metrics  *ListingMetrics
		expected float64
	}{
		{
			name: "25% conversion rate",
			metrics: &ListingMetrics{
				TotalListings: 100,
				SoldListings:  25,
			},
			expected: 25.0,
		},
		{
			name: "zero conversion rate",
			metrics: &ListingMetrics{
				TotalListings: 100,
				SoldListings:  0,
			},
			expected: 0.0,
		},
		{
			name: "100% conversion rate",
			metrics: &ListingMetrics{
				TotalListings: 50,
				SoldListings:  50,
			},
			expected: 100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.metrics.CalculateConversionRate()
			if tt.metrics.ConversionRate != tt.expected {
				t.Errorf("ConversionRate = %v, want %v", tt.metrics.ConversionRate, tt.expected)
			}
		})
	}
}

func TestMaintenanceMetrics_CalculateCompletionRate(t *testing.T) {
	tests := []struct {
		name     string
		metrics  *MaintenanceMetrics
		expected float64
	}{
		{
			name: "80% completion rate",
			metrics: &MaintenanceMetrics{
				TotalRequests:     100,
				CompletedRequests: 80,
			},
			expected: 80.0,
		},
		{
			name: "zero completion rate",
			metrics: &MaintenanceMetrics{
				TotalRequests:     100,
				CompletedRequests: 0,
			},
			expected: 0.0,
		},
		{
			name: "100% completion rate",
			metrics: &MaintenanceMetrics{
				TotalRequests:     50,
				CompletedRequests: 50,
			},
			expected: 100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.metrics.CalculateCompletionRate()
			if tt.metrics.CompletionRate != tt.expected {
				t.Errorf("CompletionRate = %v, want %v", tt.metrics.CompletionRate, tt.expected)
			}
		})
	}
}

func TestValidateAggregationFunction(t *testing.T) {
	tests := []struct {
		name     string
		function AggregationFunction
		expected bool
	}{
		{"valid sum", FunctionSum, true},
		{"valid count", FunctionCount, true},
		{"valid avg", FunctionAvg, true},
		{"valid min", FunctionMin, true},
		{"valid max", FunctionMax, true},
		{"valid count_distinct", FunctionCountDistinct, true},
		{"valid stddev", FunctionStdDev, true},
		{"valid median", FunctionMedian, true},
		{"invalid function", AggregationFunction("invalid"), false},
		{"empty function", AggregationFunction(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateAggregationFunction(tt.function)
			if result != tt.expected {
				t.Errorf("ValidateAggregationFunction(%v) = %v, want %v", tt.function, result, tt.expected)
			}
		})
	}
}

func TestValidateFilterOperator(t *testing.T) {
	tests := []struct {
		name     string
		operator FilterOperator
		expected bool
	}{
		{"valid eq", OperatorEqual, true},
		{"valid ne", OperatorNotEqual, true},
		{"valid gt", OperatorGreaterThan, true},
		{"valid gte", OperatorGreaterThanOrEqual, true},
		{"valid lt", OperatorLessThan, true},
		{"valid lte", OperatorLessThanOrEqual, true},
		{"valid in", OperatorIn, true},
		{"valid not_in", OperatorNotIn, true},
		{"valid like", OperatorLike, true},
		{"valid not_like", OperatorNotLike, true},
		{"valid is_null", OperatorIsNull, true},
		{"valid is_not_null", OperatorIsNotNull, true},
		{"valid between", OperatorBetween, true},
		{"invalid operator", FilterOperator("invalid"), false},
		{"empty operator", FilterOperator(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateFilterOperator(tt.operator)
			if result != tt.expected {
				t.Errorf("ValidateFilterOperator(%v) = %v, want %v", tt.operator, result, tt.expected)
			}
		})
	}
}

func TestValidateSortDirection(t *testing.T) {
	tests := []struct {
		name      string
		direction SortDirection
		expected  bool
	}{
		{"valid asc", SortDirectionAsc, true},
		{"valid desc", SortDirectionDesc, true},
		{"invalid direction", SortDirection("invalid"), false},
		{"empty direction", SortDirection(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ValidateSortDirection(tt.direction)
			if result != tt.expected {
				t.Errorf("ValidateSortDirection(%v) = %v, want %v", tt.direction, result, tt.expected)
			}
		})
	}
}
package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// DataAggregation represents a data aggregation request
type DataAggregation struct {
	Source      string                `json:"source"`            // table/view name
	Fields      []AggregationField    `json:"fields"`
	GroupBy     []string              `json:"group_by"`
	Filters     []AggregationFilter   `json:"filters"`
	Sorting     []SortCriteria        `json:"sorting"`
	Limit       int                   `json:"limit"`
	DateRange   *DateRange            `json:"date_range,omitempty"`
	TenantID    domain.ID             `json:"tenant_id"`
}

// AggregationField represents a field in the aggregation
type AggregationField struct {
	Field      string               `json:"field"`
	Function   AggregationFunction  `json:"function"`
	Alias      string               `json:"alias"`
}

// AggregationFunction defines available aggregation functions
type AggregationFunction string

const (
	FunctionSum           AggregationFunction = "sum"
	FunctionCount         AggregationFunction = "count"
	FunctionAvg           AggregationFunction = "avg"
	FunctionMin           AggregationFunction = "min"
	FunctionMax           AggregationFunction = "max"
	FunctionCountDistinct AggregationFunction = "count_distinct"
	FunctionStdDev        AggregationFunction = "stddev"
	FunctionMedian        AggregationFunction = "median"
)

// AggregationFilter represents a filter condition
type AggregationFilter struct {
	Field    string      `json:"field"`
	Operator FilterOperator `json:"operator"`
	Value    interface{} `json:"value"`
}

// FilterOperator defines filter operators
type FilterOperator string

const (
	OperatorEqual              FilterOperator = "eq"
	OperatorNotEqual           FilterOperator = "ne"
	OperatorGreaterThan        FilterOperator = "gt"
	OperatorGreaterThanOrEqual FilterOperator = "gte"
	OperatorLessThan           FilterOperator = "lt"
	OperatorLessThanOrEqual    FilterOperator = "lte"
	OperatorIn                 FilterOperator = "in"
	OperatorNotIn              FilterOperator = "not_in"
	OperatorLike               FilterOperator = "like"
	OperatorNotLike            FilterOperator = "not_like"
	OperatorIsNull             FilterOperator = "is_null"
	OperatorIsNotNull          FilterOperator = "is_not_null"
	OperatorBetween            FilterOperator = "between"
)

// SortCriteria represents sorting criteria
type SortCriteria struct {
	Field     string        `json:"field"`
	Direction SortDirection `json:"direction"`
}

// SortDirection defines sort directions
type SortDirection string

const (
	SortDirectionAsc  SortDirection = "asc"
	SortDirectionDesc SortDirection = "desc"
)

// DateRange represents a date range filter
type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// AggregationResult represents the result of a data aggregation
type AggregationResult struct {
	Data         []map[string]interface{} `json:"data"`
	TotalRows    int64                    `json:"total_rows"`
	ExecutionTime time.Duration           `json:"execution_time"`
	Query        string                   `json:"query,omitempty"`
	CacheHit     bool                     `json:"cache_hit"`
}

// Analytics represents various analytics metrics
type Analytics struct {
	FinancialMetrics   *FinancialMetrics   `json:"financial_metrics,omitempty"`
	PropertyMetrics    *PropertyMetrics    `json:"property_metrics,omitempty"`
	ListingMetrics     *ListingMetrics     `json:"listing_metrics,omitempty"`
	RentalMetrics      *RentalMetrics      `json:"rental_metrics,omitempty"`
	MaintenanceMetrics *MaintenanceMetrics `json:"maintenance_metrics,omitempty"`
	UserMetrics        *UserMetrics        `json:"user_metrics,omitempty"`
}

// FinancialMetrics represents financial analytics
type FinancialMetrics struct {
	TotalRevenue       *domain.Money `json:"total_revenue"`
	CommissionRevenue  *domain.Money `json:"commission_revenue"`
	RentalRevenue      *domain.Money `json:"rental_revenue"`
	MaintenanceRevenue *domain.Money `json:"maintenance_revenue"`
	
	TotalExpenses      *domain.Money `json:"total_expenses"`
	NetProfit          *domain.Money `json:"net_profit"`
	ProfitMargin       float64       `json:"profit_margin"`
	
	InvoiceCount       int64         `json:"invoice_count"`
	AvgInvoiceAmount   *domain.Money `json:"avg_invoice_amount"`
	PaidInvoiceCount   int64         `json:"paid_invoice_count"`
	OverdueCount       int64         `json:"overdue_count"`
	
	PaymentCount       int64         `json:"payment_count"`
	AvgPaymentAmount   *domain.Money `json:"avg_payment_amount"`
	
	RevenueGrowthRate  float64       `json:"revenue_growth_rate"`
	Currency           string        `json:"currency"`
	ReportingPeriod    DateRange     `json:"reporting_period"`
}

// PropertyMetrics represents property analytics
type PropertyMetrics struct {
	TotalProperties    int64   `json:"total_properties"`
	ActiveProperties   int64   `json:"active_properties"`
	SoldProperties     int64   `json:"sold_properties"`
	RentedProperties   int64   `json:"rented_properties"`
	
	AvgPropertyValue   *domain.Money `json:"avg_property_value"`
	AvgSalePrice       *domain.Money `json:"avg_sale_price"`
	AvgRentPrice       *domain.Money `json:"avg_rent_price"`
	
	AvgArea            float64 `json:"avg_area"`
	AvgBedrooms        float64 `json:"avg_bedrooms"`
	AvgBathrooms       float64 `json:"avg_bathrooms"`
	
	PropertyTypes      map[string]int64 `json:"property_types"`
	PropertyConditions map[string]int64 `json:"property_conditions"`
	LocationDistribution map[string]int64 `json:"location_distribution"`
	
	OccupancyRate      float64 `json:"occupancy_rate"`
	VacancyRate        float64 `json:"vacancy_rate"`
	ReportingPeriod    DateRange `json:"reporting_period"`
}

// ListingMetrics represents listing analytics
type ListingMetrics struct {
	TotalListings      int64   `json:"total_listings"`
	ActiveListings     int64   `json:"active_listings"`
	SoldListings       int64   `json:"sold_listings"`
	ExpiredListings    int64   `json:"expired_listings"`
	
	AvgDaysOnMarket    float64 `json:"avg_days_on_market"`
	AvgViewsPerListing float64 `json:"avg_views_per_listing"`
	AvgInquiriesPerListing float64 `json:"avg_inquiries_per_listing"`
	
	ConversionRate     float64 `json:"conversion_rate"`
	ViewToInquiryRate  float64 `json:"view_to_inquiry_rate"`
	InquiryToSaleRate  float64 `json:"inquiry_to_sale_rate"`
	
	SalesListingCount  int64   `json:"sales_listing_count"`
	RentalListingCount int64   `json:"rental_listing_count"`
	
	AvgCommissionRate  float64 `json:"avg_commission_rate"`
	TotalCommissions   *domain.Money `json:"total_commissions"`
	
	MarketingChannels  map[string]int64 `json:"marketing_channels"`
	ReportingPeriod    DateRange `json:"reporting_period"`
}

// RentalMetrics represents rental analytics
type RentalMetrics struct {
	TotalLeases        int64   `json:"total_leases"`
	ActiveLeases       int64   `json:"active_leases"`
	ExpiredLeases      int64   `json:"expired_leases"`
	TerminatedLeases   int64   `json:"terminated_leases"`
	
	AvgLeaseTermMonths float64 `json:"avg_lease_term_months"`
	AvgMonthlyRent     *domain.Money `json:"avg_monthly_rent"`
	TotalRentCollected *domain.Money `json:"total_rent_collected"`
	
	OccupancyRate      float64 `json:"occupancy_rate"`
	TenantRetentionRate float64 `json:"tenant_retention_rate"`
	TurnoverRate       float64 `json:"turnover_rate"`
	
	CollectionRate     float64 `json:"collection_rate"`
	OverduePayments    int64   `json:"overdue_payments"`
	AvgCollectionTime  float64 `json:"avg_collection_time"`
	
	TenantCount        int64   `json:"tenant_count"`
	AvgTenantRating    float64 `json:"avg_tenant_rating"`
	
	RentIncreaseCount  int64   `json:"rent_increase_count"`
	AvgRentIncrease    float64 `json:"avg_rent_increase"`
	
	ReportingPeriod    DateRange `json:"reporting_period"`
}

// MaintenanceMetrics represents maintenance analytics
type MaintenanceMetrics struct {
	TotalRequests      int64   `json:"total_requests"`
	PendingRequests    int64   `json:"pending_requests"`
	CompletedRequests  int64   `json:"completed_requests"`
	CancelledRequests  int64   `json:"cancelled_requests"`
	
	AvgResolutionTime  float64 `json:"avg_resolution_time"` // hours
	AvgCost            *domain.Money `json:"avg_cost"`
	TotalCosts         *domain.Money `json:"total_costs"`
	
	EmergencyRequests  int64   `json:"emergency_requests"`
	PreventiveWork     int64   `json:"preventive_work"`
	
	ContractorCount    int64   `json:"contractor_count"`
	AvgContractorRating float64 `json:"avg_contractor_rating"`
	
	CategoryBreakdown  map[string]int64 `json:"category_breakdown"`
	PriorityBreakdown  map[string]int64 `json:"priority_breakdown"`
	
	CompletionRate     float64 `json:"completion_rate"`
	SatisfactionScore  float64 `json:"satisfaction_score"`
	
	ReportingPeriod    DateRange `json:"reporting_period"`
}

// UserMetrics represents user activity analytics
type UserMetrics struct {
	TotalUsers         int64   `json:"total_users"`
	ActiveUsers        int64   `json:"active_users"`
	AgentCount         int64   `json:"agent_count"`
	AdminCount         int64   `json:"admin_count"`
	
	AvgLoginFrequency  float64 `json:"avg_login_frequency"`
	AvgSessionDuration float64 `json:"avg_session_duration"` // minutes
	
	PropertyViews      int64   `json:"property_views"`
	SearchQueries      int64   `json:"search_queries"`
	ReportGenerations  int64   `json:"report_generations"`
	
	TopAgentsByListings    []UserRanking `json:"top_agents_by_listings"`
	TopAgentsBySales       []UserRanking `json:"top_agents_by_sales"`
	TopAgentsByCommissions []UserRanking `json:"top_agents_by_commissions"`
	
	UserEngagementScore    float64 `json:"user_engagement_score"`
	
	ReportingPeriod    DateRange `json:"reporting_period"`
}

// UserRanking represents a user ranking entry
type UserRanking struct {
	UserID    domain.ID `json:"user_id"`
	UserName  string    `json:"user_name"`
	Value     float64   `json:"value"`
	Rank      int       `json:"rank"`
}

// Business Methods

// IsValid validates the aggregation configuration
func (da *DataAggregation) IsValid() bool {
	if da.Source == "" {
		return false
	}
	
	if len(da.Fields) == 0 {
		return false
	}
	
	for _, field := range da.Fields {
		if !ValidateAggregationFunction(field.Function) {
			return false
		}
	}
	
	for _, filter := range da.Filters {
		if !ValidateFilterOperator(filter.Operator) {
			return false
		}
	}
	
	return true
}

// HasDateRange returns true if a date range is specified
func (da *DataAggregation) HasDateRange() bool {
	return da.DateRange != nil && !da.DateRange.StartDate.IsZero() && !da.DateRange.EndDate.IsZero()
}

// IsValidDateRange checks if the date range is valid
func (dr *DateRange) IsValidDateRange() bool {
	if dr == nil {
		return false
	}
	
	if dr.StartDate.IsZero() || dr.EndDate.IsZero() {
		return false
	}
	
	return dr.StartDate.Before(dr.EndDate) || dr.StartDate.Equal(dr.EndDate)
}

// Duration returns the duration of the date range
func (dr *DateRange) Duration() time.Duration {
	if !dr.IsValidDateRange() {
		return 0
	}
	return dr.EndDate.Sub(dr.StartDate)
}

// DaysCount returns the number of days in the date range
func (dr *DateRange) DaysCount() int {
	if !dr.IsValidDateRange() {
		return 0
	}
	duration := dr.Duration()
	return int(duration.Hours() / 24)
}

// ContainsDate checks if the given date is within the range
func (dr *DateRange) ContainsDate(date time.Time) bool {
	if !dr.IsValidDateRange() {
		return false
	}
	return (date.Equal(dr.StartDate) || date.After(dr.StartDate)) && 
		   (date.Equal(dr.EndDate) || date.Before(dr.EndDate))
}

// CalculateProfitMargin calculates profit margin from revenue and expenses
func (fm *FinancialMetrics) CalculateProfitMargin() {
	if fm.TotalRevenue != nil && fm.TotalRevenue.Amount > 0 && fm.NetProfit != nil {
		fm.ProfitMargin = (float64(fm.NetProfit.Amount) / float64(fm.TotalRevenue.Amount)) * 100
	}
}

// CalculateOccupancyRate calculates occupancy rate for properties
func (pm *PropertyMetrics) CalculateOccupancyRate() {
	if pm.TotalProperties > 0 {
		pm.OccupancyRate = (float64(pm.RentedProperties) / float64(pm.TotalProperties)) * 100
		pm.VacancyRate = 100 - pm.OccupancyRate
	}
}

// CalculateConversionRate calculates listing conversion rate
func (lm *ListingMetrics) CalculateConversionRate() {
	if lm.TotalListings > 0 {
		lm.ConversionRate = (float64(lm.SoldListings) / float64(lm.TotalListings)) * 100
	}
}

// CalculateCompletionRate calculates maintenance completion rate
func (mm *MaintenanceMetrics) CalculateCompletionRate() {
	if mm.TotalRequests > 0 {
		mm.CompletionRate = (float64(mm.CompletedRequests) / float64(mm.TotalRequests)) * 100
	}
}

// Validation

// ValidateAggregationFunction checks if the aggregation function is valid
func ValidateAggregationFunction(function AggregationFunction) bool {
	switch function {
	case FunctionSum, FunctionCount, FunctionAvg, FunctionMin, FunctionMax, FunctionCountDistinct, FunctionStdDev, FunctionMedian:
		return true
	default:
		return false
	}
}

// ValidateFilterOperator checks if the filter operator is valid
func ValidateFilterOperator(operator FilterOperator) bool {
	switch operator {
	case OperatorEqual, OperatorNotEqual, OperatorGreaterThan, OperatorGreaterThanOrEqual,
		 OperatorLessThan, OperatorLessThanOrEqual, OperatorIn, OperatorNotIn,
		 OperatorLike, OperatorNotLike, OperatorIsNull, OperatorIsNotNull, OperatorBetween:
		return true
	default:
		return false
	}
}

// ValidateSortDirection checks if the sort direction is valid
func ValidateSortDirection(direction SortDirection) bool {
	switch direction {
	case SortDirectionAsc, SortDirectionDesc:
		return true
	default:
		return false
	}
}
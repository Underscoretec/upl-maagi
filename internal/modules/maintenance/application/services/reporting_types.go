package services

import (
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	"maagi/internal/shared/domain"
)

// Report Types and Enums

// ReportType defines the type of maintenance report
type ReportType string

const (
	ReportTypeComprehensive  ReportType = "comprehensive"
	ReportTypeFinancial      ReportType = "financial"
	ReportTypePerformance    ReportType = "performance"
	ReportTypePropertyBased  ReportType = "property_based"
	ReportTypeContractorBased ReportType = "contractor_based"
)

// ExportFormat defines the export format for reports
type ExportFormat string

const (
	ExportFormatPDF   ExportFormat = "pdf"
	ExportFormatExcel ExportFormat = "excel"
	ExportFormatCSV   ExportFormat = "csv"
	ExportFormatJSON  ExportFormat = "json"
)

// Request DTOs

// GenerateReportRequest represents a request to generate a maintenance report
type GenerateReportRequest struct {
	ReportType     ReportType    `json:"report_type" binding:"required"`
	StartDate      time.Time     `json:"start_date" binding:"required"`
	EndDate        time.Time     `json:"end_date" binding:"required"`
	PropertyIDs    []domain.ID   `json:"property_ids,omitempty"`
	ContractorIDs  []domain.ID   `json:"contractor_ids,omitempty"`
	Categories     []maintenanceDomain.MaintenanceCategory `json:"categories,omitempty"`
	IncludeCosts   bool          `json:"include_costs"`
	IncludePhotos  bool          `json:"include_photos"`
	GeneratedBy    domain.ID     `json:"generated_by" binding:"required"`
}

// AnalyticsRequest represents a request for maintenance analytics
type AnalyticsRequest struct {
	StartDate     time.Time               `json:"start_date" binding:"required"`
	EndDate       time.Time               `json:"end_date" binding:"required"`
	PropertyIDs   []domain.ID             `json:"property_ids,omitempty"`
	Categories    []maintenanceDomain.MaintenanceCategory `json:"categories,omitempty"`
	Granularity   string                  `json:"granularity"` // "daily", "weekly", "monthly"
}

// Response DTOs

// MaintenanceReport represents a comprehensive maintenance report
type MaintenanceReport struct {
	ReportID              domain.ID                `json:"report_id"`
	TenantID              domain.ID                `json:"tenant_id"`
	ReportType            ReportType               `json:"report_type"`
	StartDate             time.Time                `json:"start_date"`
	EndDate               time.Time                `json:"end_date"`
	GeneratedAt           time.Time                `json:"generated_at"`
	GeneratedBy           domain.ID                `json:"generated_by"`
	Summary               ReportSummary            `json:"summary"`
	RequestBreakdown      interface{}              `json:"request_breakdown,omitempty"`
	CostAnalysis          interface{}              `json:"cost_analysis,omitempty"`
	PerformanceMetrics    interface{}              `json:"performance_metrics,omitempty"`
	ContractorPerformance interface{}              `json:"contractor_performance,omitempty"`
	PropertyAnalysis      interface{}              `json:"property_analysis,omitempty"`
	TrendAnalysis         TrendAnalysis            `json:"trend_analysis"`
	BudgetAnalysis        interface{}              `json:"budget_analysis,omitempty"`
	CostTrends            interface{}              `json:"cost_trends,omitempty"`
	EfficiencyAnalysis    interface{}              `json:"efficiency_analysis,omitempty"`
	Recommendations       interface{}              `json:"recommendations,omitempty"`
}

// ReportSummary provides high-level summary statistics
type ReportSummary struct {
	TotalRequests         int           `json:"total_requests"`
	TotalWorkOrders       int           `json:"total_work_orders"`
	TotalCost             domain.Money  `json:"total_cost"`
	AverageResolutionTime time.Duration `json:"average_resolution_time"`
	CompletionRate        float64       `json:"completion_rate"`
	SatisfactionRating    float64       `json:"satisfaction_rating"`
}

// MaintenanceAnalytics provides real-time analytics data
type MaintenanceAnalytics struct {
	TenantID           domain.ID            `json:"tenant_id"`
	DateRange          DateRange            `json:"date_range"`
	GeneratedAt        time.Time            `json:"generated_at"`
	RequestMetrics     RequestMetrics       `json:"request_metrics"`
	CostMetrics        CostMetrics          `json:"cost_metrics"`
	PerformanceMetrics PerformanceMetrics   `json:"performance_metrics"`
	TrendAnalysis      TrendAnalysis        `json:"trend_analysis"`
	CategoryBreakdown  CategoryBreakdown    `json:"category_breakdown"`
	ContractorMetrics  ContractorMetrics    `json:"contractor_metrics"`
}

// DateRange represents a date range for analytics
type DateRange struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// RequestMetrics provides metrics about maintenance requests
type RequestMetrics struct {
	TotalRequests          int `json:"total_requests"`
	PendingRequests        int `json:"pending_requests"`
	InProgressRequests     int `json:"in_progress_requests"`
	CompletedRequests      int `json:"completed_requests"`
	CancelledRequests      int `json:"cancelled_requests"`
	CriticalRequests       int `json:"critical_requests"`
	HighPriorityRequests   int `json:"high_priority_requests"`
	MediumPriorityRequests int `json:"medium_priority_requests"`
	LowPriorityRequests    int `json:"low_priority_requests"`
	EmergencyRequests      int `json:"emergency_requests"`
}

// CostMetrics provides financial metrics
type CostMetrics struct {
	TotalEstimatedCost     domain.Money `json:"total_estimated_cost"`
	TotalActualCost        domain.Money `json:"total_actual_cost"`
	AverageEstimatedCost   domain.Money `json:"average_estimated_cost"`
	AverageActualCost      domain.Money `json:"average_actual_cost"`
	CostVariancePercentage float64      `json:"cost_variance_percentage"`
	BudgetUtilization      float64      `json:"budget_utilization"`
}

// PerformanceMetrics provides performance-related metrics
type PerformanceMetrics struct {
	AverageResolutionTime  time.Duration `json:"average_resolution_time"`
	MedianResolutionTime   time.Duration `json:"median_resolution_time"`
	CompletionRate         float64       `json:"completion_rate"`
	OnTimeCompletionRate   float64       `json:"on_time_completion_rate"`
	FirstTimeFixRate       float64       `json:"first_time_fix_rate"`
	ReworkRate             float64       `json:"rework_rate"`
	SatisfactionRating     float64       `json:"satisfaction_rating"`
}

// TrendAnalysis provides trend analysis data
type TrendAnalysis struct {
	MonthlyTrends       []MonthlyTrend       `json:"monthly_trends"`
	WeeklyTrends        []WeeklyTrend        `json:"weekly_trends"`
	SeasonalPatterns    []SeasonalPattern    `json:"seasonal_patterns"`
	YearOverYearGrowth  float64              `json:"year_over_year_growth"`
	RequestTrend        string               `json:"request_trend"` // "increasing", "decreasing", "stable"
	CostTrend           string               `json:"cost_trend"`
}

// MonthlyTrend represents monthly trend data
type MonthlyTrend struct {
	Month          string       `json:"month"`
	RequestCount   int          `json:"request_count"`
	WorkOrderCount int          `json:"work_order_count"`
	TotalCost      domain.Money `json:"total_cost"`
	CompletionRate float64      `json:"completion_rate"`
}

// WeeklyTrend represents weekly trend data
type WeeklyTrend struct {
	Week           string       `json:"week"`
	RequestCount   int          `json:"request_count"`
	WorkOrderCount int          `json:"work_order_count"`
	TotalCost      domain.Money `json:"total_cost"`
}

// SeasonalPattern represents seasonal patterns in maintenance
type SeasonalPattern struct {
	Season         string       `json:"season"`
	AverageRequests float64     `json:"average_requests"`
	AverageCost    domain.Money `json:"average_cost"`
	CommonCategories []string   `json:"common_categories"`
}

// CategoryBreakdown provides breakdown by maintenance categories
type CategoryBreakdown struct {
	Categories []CategoryMetrics `json:"categories"`
}

// CategoryMetrics provides metrics for a specific category
type CategoryMetrics struct {
	Category        maintenanceDomain.MaintenanceCategory `json:"category"`
	RequestCount    int                                   `json:"request_count"`
	WorkOrderCount  int                                   `json:"work_order_count"`
	TotalCost       domain.Money                          `json:"total_cost"`
	AverageCost     domain.Money                          `json:"average_cost"`
	CompletionRate  float64                               `json:"completion_rate"`
	AverageTime     time.Duration                         `json:"average_time"`
}

// ContractorMetrics provides contractor-related metrics
type ContractorMetrics struct {
	TotalContractors      int                            `json:"total_contractors"`
	ActiveContractors     int                            `json:"active_contractors"`
	ContractorPerformance []ContractorPerformanceMetrics `json:"contractor_performance"`
	TopPerformers         []domain.ID                    `json:"top_performers"`
	UnderPerformers       []domain.ID                    `json:"under_performers"`
}

// ContractorPerformanceMetrics provides performance metrics for contractors
type ContractorPerformanceMetrics struct {
	ContractorID         domain.ID     `json:"contractor_id"`
	ContractorName       string        `json:"contractor_name"`
	TotalWorkOrders      int           `json:"total_work_orders"`
	CompletedWorkOrders  int           `json:"completed_work_orders"`
	CompletionRate       float64       `json:"completion_rate"`
	AverageRating        float64       `json:"average_rating"`
	TotalCost            domain.Money  `json:"total_cost"`
	AverageCost          domain.Money  `json:"average_cost"`
	OnTimeRate           float64       `json:"on_time_rate"`
	AverageResolutionTime time.Duration `json:"average_resolution_time"`
}

// Dashboard DTOs

// MaintenanceDashboard provides dashboard overview data
type MaintenanceDashboard struct {
	TenantID          domain.ID                `json:"tenant_id"`
	GeneratedAt       time.Time                `json:"generated_at"`
	CurrentMonth      DashboardPeriod          `json:"current_month"`
	YearToDate        DashboardPeriod          `json:"year_to_date"`
	RecentActivities  []RecentActivity         `json:"recent_activities"`
	UpcomingScheduled []UpcomingMaintenance    `json:"upcoming_scheduled"`
	AlertsAndWarnings []MaintenanceAlert       `json:"alerts_and_warnings"`
	QuickStats        QuickStats               `json:"quick_stats"`
	CategoryBreakdown []DashboardCategoryItem  `json:"category_breakdown"`
}

// DashboardCategoryItem provides category breakdown for dashboard charts
type DashboardCategoryItem struct {
	Category   string  `json:"category"`
	Count      int     `json:"count"`
	Percentage float64 `json:"percentage"`
}

// DashboardPeriod represents metrics for a specific period
type DashboardPeriod struct {
	StartDate time.Time        `json:"start_date"`
	EndDate   time.Time        `json:"end_date"`
	Metrics   DashboardMetrics `json:"metrics"`
}

// DashboardMetrics provides key metrics for dashboard
type DashboardMetrics struct {
	TotalRequests       int          `json:"total_requests"`
	TotalWorkOrders     int          `json:"total_work_orders"`
	TotalCost           domain.Money `json:"total_cost"`
	CompletionRate      float64      `json:"completion_rate"`
	AverageRating       float64      `json:"average_rating"`
	EmergencyRequests   int          `json:"emergency_requests"`
	OverdueRequests     int          `json:"overdue_requests"`
}

// RecentActivity represents recent maintenance activity
type RecentActivity struct {
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Timestamp   time.Time `json:"timestamp"`
	Priority    string    `json:"priority,omitempty"`
	PropertyID  *domain.ID `json:"property_id,omitempty"`
}

// UpcomingMaintenance represents upcoming scheduled maintenance
type UpcomingMaintenance struct {
	ID               domain.ID                             `json:"id"`
	Title            string                                `json:"title"`
	Category         maintenanceDomain.MaintenanceCategory `json:"category"`
	ScheduledDate    time.Time                             `json:"scheduled_date"`
	PropertyID       domain.ID                             `json:"property_id"`
	PropertyTitle    string                                `json:"property_title"`
	ContractorID     *domain.ID                            `json:"contractor_id,omitempty"`
	ContractorName   string                                `json:"contractor_name,omitempty"`
	EstimatedCost    domain.Money                          `json:"estimated_cost"`
	Type             string                                `json:"type"` // "preventive", "scheduled", "recurring"
}

// MaintenanceAlert represents alerts and warnings
type MaintenanceAlert struct {
	Type        string    `json:"type"`
	Severity    string    `json:"severity"`
	Message     string    `json:"message"`
	Count       int       `json:"count"`
	Timestamp   time.Time `json:"timestamp"`
	ActionUrl   string    `json:"action_url,omitempty"`
}

// QuickStats provides quick statistics for dashboard
type QuickStats struct {
	// Request counts by status
	OpenRequests         int          `json:"open_requests"`
	InProgressRequests   int          `json:"in_progress_requests"`
	CompletedThisMonth   int          `json:"completed_this_month"`
	// Work order counts
	ActiveWorkOrders     int          `json:"active_work_orders"`
	PendingRequests      int          `json:"pending_requests"`
	OverdueItems         int          `json:"overdue_items"`
	// Other stats
	MonthlySpend         domain.Money `json:"monthly_spend"`
	AvailableContractors int          `json:"available_contractors"`
	UpcomingInspections  int          `json:"upcoming_inspections"`
}

// Export DTOs

// ExportedReport represents an exported report
type ExportedReport struct {
	ReportID     domain.ID    `json:"report_id"`
	Format       ExportFormat `json:"format"`
	FileName     string       `json:"file_name"`
	FileSize     int64        `json:"file_size"`
	GeneratedAt  time.Time    `json:"generated_at"`
	DownloadURL  string       `json:"download_url"`
	ExpiresAt    time.Time    `json:"expires_at"`
}

// Specialized Report DTOs

// FinancialReport represents a financial-focused report
type FinancialReport struct {
	TotalSpend           domain.Money              `json:"total_spend"`
	MonthlySpend         []MonthlySpend            `json:"monthly_spend"`
	CategorySpend        []CategorySpend           `json:"category_spend"`
	PropertySpend        []PropertySpend           `json:"property_spend"`
	ContractorSpend      []ContractorSpend         `json:"contractor_spend"`
	BudgetVariance       []BudgetVariance          `json:"budget_variance"`
	CostPredictions      []CostPrediction          `json:"cost_predictions"`
	ROIAnalysis          ROIAnalysis               `json:"roi_analysis"`
}

// MonthlySpend represents monthly spending data
type MonthlySpend struct {
	Month         string       `json:"month"`
	PlannedSpend  domain.Money `json:"planned_spend"`
	ActualSpend   domain.Money `json:"actual_spend"`
	Variance      float64      `json:"variance_percentage"`
}

// CategorySpend represents spending by category
type CategorySpend struct {
	Category    maintenanceDomain.MaintenanceCategory `json:"category"`
	Amount      domain.Money                          `json:"amount"`
	Percentage  float64                               `json:"percentage"`
	Count       int                                   `json:"count"`
}

// PropertySpend represents spending by property
type PropertySpend struct {
	PropertyID    domain.ID    `json:"property_id"`
	PropertyTitle string       `json:"property_title"`
	Amount        domain.Money `json:"amount"`
	Count         int          `json:"count"`
}

// ContractorSpend represents spending by contractor
type ContractorSpend struct {
	ContractorID   domain.ID    `json:"contractor_id"`
	ContractorName string       `json:"contractor_name"`
	Amount         domain.Money `json:"amount"`
	Count          int          `json:"count"`
}

// BudgetVariance represents budget variance analysis
type BudgetVariance struct {
	Period          string       `json:"period"`
	BudgetedAmount  domain.Money `json:"budgeted_amount"`
	ActualAmount    domain.Money `json:"actual_amount"`
	Variance        domain.Money `json:"variance"`
	VariancePercent float64      `json:"variance_percent"`
}

// CostPrediction represents cost predictions
type CostPrediction struct {
	Period          string       `json:"period"`
	PredictedCost   domain.Money `json:"predicted_cost"`
	ConfidenceLevel float64      `json:"confidence_level"`
	Factors         []string     `json:"factors"`
}

// ROIAnalysis represents return on investment analysis
type ROIAnalysis struct {
	TotalInvestment       domain.Money `json:"total_investment"`
	PropertyValueIncrease domain.Money `json:"property_value_increase"`
	CostSavings           domain.Money `json:"cost_savings"`
	ROIPercentage         float64      `json:"roi_percentage"`
	PaybackPeriod         string       `json:"payback_period"`
}

// PerformanceReport represents a performance-focused report
type PerformanceReport struct {
	OverallMetrics       OverallPerformanceMetrics    `json:"overall_metrics"`
	ContractorMetrics    []ContractorPerformanceMetrics `json:"contractor_metrics"`
	CategoryPerformance  []CategoryPerformanceMetrics `json:"category_performance"`
	PropertyPerformance  []PropertyPerformanceMetrics `json:"property_performance"`
	TimeAnalysis         TimePerformanceAnalysis      `json:"time_analysis"`
	QualityMetrics       QualityMetrics               `json:"quality_metrics"`
	EfficiencyMetrics    EfficiencyMetrics            `json:"efficiency_metrics"`
}

// OverallPerformanceMetrics represents overall performance metrics
type OverallPerformanceMetrics struct {
	AverageResolutionTime    time.Duration `json:"average_resolution_time"`
	MedianResolutionTime     time.Duration `json:"median_resolution_time"`
	OnTimeCompletionRate     float64       `json:"on_time_completion_rate"`
	FirstTimeFixRate         float64       `json:"first_time_fix_rate"`
	CustomerSatisfactionRate float64       `json:"customer_satisfaction_rate"`
	ReworkRate               float64       `json:"rework_rate"`
}

// CategoryPerformanceMetrics represents performance by category
type CategoryPerformanceMetrics struct {
	Category                maintenanceDomain.MaintenanceCategory `json:"category"`
	AverageResolutionTime   time.Duration                         `json:"average_resolution_time"`
	CompletionRate          float64                               `json:"completion_rate"`
	SatisfactionRating      float64                               `json:"satisfaction_rating"`
	FirstTimeFixRate        float64                               `json:"first_time_fix_rate"`
}

// PropertyPerformanceMetrics represents performance by property
type PropertyPerformanceMetrics struct {
	PropertyID            domain.ID     `json:"property_id"`
	PropertyTitle         string        `json:"property_title"`
	AverageResolutionTime time.Duration `json:"average_resolution_time"`
	RequestFrequency      float64       `json:"request_frequency"`
	SatisfactionRating    float64       `json:"satisfaction_rating"`
	MaintenanceScore      float64       `json:"maintenance_score"`
}

// TimePerformanceAnalysis represents time-based performance analysis
type TimePerformanceAnalysis struct {
	HourlyDistribution []HourlyMetrics `json:"hourly_distribution"`
	DailyDistribution  []DailyMetrics  `json:"daily_distribution"`
	ResponseTimes      ResponseTimeMetrics `json:"response_times"`
}

// HourlyMetrics represents metrics by hour of day
type HourlyMetrics struct {
	Hour            int           `json:"hour"`
	RequestCount    int           `json:"request_count"`
	AverageResponse time.Duration `json:"average_response"`
}

// DailyMetrics represents metrics by day of week
type DailyMetrics struct {
	DayOfWeek       string        `json:"day_of_week"`
	RequestCount    int           `json:"request_count"`
	AverageResponse time.Duration `json:"average_response"`
}

// ResponseTimeMetrics represents response time metrics
type ResponseTimeMetrics struct {
	AverageResponseTime    time.Duration `json:"average_response_time"`
	MedianResponseTime     time.Duration `json:"median_response_time"`
	NinetyPercentileTime   time.Duration `json:"ninety_percentile_time"`
	EmergencyResponseTime  time.Duration `json:"emergency_response_time"`
}

// QualityMetrics represents quality-related metrics
type QualityMetrics struct {
	AverageRating           float64 `json:"average_rating"`
	RatingDistribution      map[int]int `json:"rating_distribution"`
	ComplaintRate           float64 `json:"complaint_rate"`
	ReworkRate              float64 `json:"rework_rate"`
	WarrantyClaimRate       float64 `json:"warranty_claim_rate"`
}

// EfficiencyMetrics represents efficiency metrics
type EfficiencyMetrics struct {
	ResourceUtilization     float64 `json:"resource_utilization"`
	CostPerRequest          domain.Money `json:"cost_per_request"`
	CostPerWorkOrder        domain.Money `json:"cost_per_work_order"`
	ContractorEfficiency    float64 `json:"contractor_efficiency"`
	SchedulingEfficiency    float64 `json:"scheduling_efficiency"`
}
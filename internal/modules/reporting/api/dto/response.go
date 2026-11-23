package dto

import (
	"encoding/json"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// Report Response DTOs

type ReportResponse struct {
	ID          string                           `json:"id"`
	TenantID    string                           `json:"tenant_id"`
	Name        string                           `json:"name"`
	Description string                           `json:"description"`
	Type        reportingDomain.ReportType       `json:"type"`
	Category    reportingDomain.ReportCategory   `json:"category"`
	Parameters  json.RawMessage                  `json:"parameters,omitempty"`
	Filters     json.RawMessage                  `json:"filters,omitempty"`
	Columns     json.RawMessage                  `json:"columns,omitempty"`
	Sorting     json.RawMessage                  `json:"sorting,omitempty"`
	DataSources json.RawMessage                  `json:"data_sources,omitempty"`
	IsScheduled bool                             `json:"is_scheduled"`
	Schedule    json.RawMessage                  `json:"schedule,omitempty"`
	Visibility  reportingDomain.ReportVisibility `json:"visibility"`
	SharedWith  json.RawMessage                  `json:"shared_with,omitempty"`
	CreatedBy   string                           `json:"created_by"`
	MaxRows     int                              `json:"max_rows"`
	TimeoutSecs int                              `json:"timeout_seconds"`
	CreatedAt   time.Time                        `json:"created_at"`
	UpdatedAt   time.Time                        `json:"updated_at"`
	Version     int64                            `json:"version"`
}

type ReportExecutionResponse struct {
	ID           string                          `json:"id"`
	ReportID     string                          `json:"report_id"`
	ExecutedBy   string                          `json:"executed_by"`
	Status       reportingDomain.ExecutionStatus `json:"status"`
	StartedAt    time.Time                       `json:"started_at"`
	CompletedAt  *time.Time                      `json:"completed_at,omitempty"`
	Parameters   json.RawMessage                 `json:"parameters,omitempty"`
	Filters      json.RawMessage                 `json:"filters,omitempty"`
	ResultData   json.RawMessage                 `json:"result_data,omitempty"`
	ResultCount  int64                           `json:"result_count"`
	OutputFormat reportingDomain.ExportFormat    `json:"output_format"`
	OutputPath   string                          `json:"output_path,omitempty"`
	OutputURL    string                          `json:"output_url,omitempty"`
	QueryTime    int64                           `json:"query_time_ns"`
	ProcessTime  int64                           `json:"process_time_ns"`
	ExportTime   int64                           `json:"export_time_ns"`
	ErrorMessage string                          `json:"error_message,omitempty"`
	ErrorDetails json.RawMessage                 `json:"error_details,omitempty"`
}

type ListReportsResponse struct {
	Reports []ReportResponse `json:"reports"`
	Total   int64            `json:"total"`
	Page    int              `json:"page"`
	Limit   int              `json:"limit"`
	Pages   int              `json:"pages"`
}

type ListExecutionsResponse struct {
	Executions []ReportExecutionResponse `json:"executions"`
	Total      int64                     `json:"total"`
	Page       int                       `json:"page"`
	Limit      int                       `json:"limit"`
	Pages      int                       `json:"pages"`
}

// Dashboard Response DTOs

type DashboardResponse struct {
	ID              string          `json:"id"`
	TenantID        string          `json:"tenant_id"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	Layout          json.RawMessage `json:"layout,omitempty"`
	RefreshInterval int64           `json:"refresh_interval"`
	IsPublic        bool            `json:"is_public"`
	SharedWith      json.RawMessage `json:"shared_with,omitempty"`
	CreatedBy       string          `json:"created_by"`
	ViewCount       int64           `json:"view_count"`
	LastViewed      *time.Time      `json:"last_viewed,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	Version         int64           `json:"version"`
}

type DashboardWidgetResponse struct {
	ID             string                     `json:"id"`
	DashboardID    string                     `json:"dashboard_id"`
	Name           string                     `json:"name"`
	Type           reportingDomain.WidgetType `json:"type"`
	Position       json.RawMessage            `json:"position"`
	Size           json.RawMessage            `json:"size"`
	DataSource     string                     `json:"data_source"`
	Query          json.RawMessage            `json:"query"`
	Filters        json.RawMessage            `json:"filters,omitempty"`
	ChartConfig    json.RawMessage            `json:"chart_config,omitempty"`
	DisplayOptions json.RawMessage            `json:"display_options,omitempty"`
	CacheEnabled   bool                       `json:"cache_enabled"`
	CacheDuration  int64                      `json:"cache_duration"`
	LastRefresh    *time.Time                 `json:"last_refresh,omitempty"`
	CreatedAt      time.Time                  `json:"created_at"`
	UpdatedAt      time.Time                  `json:"updated_at"`
}

type DashboardWithWidgetsResponse struct {
	Dashboard DashboardResponse         `json:"dashboard"`
	Widgets   []DashboardWidgetResponse `json:"widgets"`
}

type ListDashboardsResponse struct {
	Dashboards []DashboardResponse `json:"dashboards"`
	Total      int64               `json:"total"`
	Page       int                 `json:"page"`
	Limit      int                 `json:"limit"`
	Pages      int                 `json:"pages"`
}

type WidgetDataResponse struct {
	WidgetID    string      `json:"widget_id"`
	Data        interface{} `json:"data"`
	LastRefresh time.Time   `json:"last_refresh"`
	CacheHit    bool        `json:"cache_hit"`
	QueryTime   int64       `json:"query_time_ns"`
}

// Analytics Response DTOs

type FinancialMetricsResponse struct {
	TotalRevenue    *MoneyResponse    `json:"total_revenue"`
	NetProfit       *MoneyResponse    `json:"net_profit"`
	TotalExpenses   *MoneyResponse    `json:"total_expenses"`
	OperatingIncome *MoneyResponse    `json:"operating_income"`
	ProfitMargin    float64           `json:"profit_margin"`
	Currency        string            `json:"currency"`
	ReportingPeriod DateRangeResponse `json:"reporting_period"`
	GeneratedAt     time.Time         `json:"generated_at"`
}

type PropertyMetricsResponse struct {
	TotalProperties  int64              `json:"total_properties"`
	ActiveProperties int64              `json:"active_properties"`
	RentedProperties int64              `json:"rented_properties"`
	VacantProperties int64              `json:"vacant_properties"`
	OccupancyRate    float64            `json:"occupancy_rate"`
	VacancyRate      float64            `json:"vacancy_rate"`
	AverageRent      *MoneyResponse     `json:"average_rent,omitempty"`
	TotalRentValue   *MoneyResponse     `json:"total_rent_value,omitempty"`
	ReportingPeriod  *DateRangeResponse `json:"reporting_period,omitempty"`
	GeneratedAt      time.Time          `json:"generated_at"`
}

type ListingMetricsResponse struct {
	TotalListings   int64             `json:"total_listings"`
	ActiveListings  int64             `json:"active_listings"`
	SoldListings    int64             `json:"sold_listings"`
	PendingListings int64             `json:"pending_listings"`
	ConversionRate  float64           `json:"conversion_rate"`
	AveragePrice    *MoneyResponse    `json:"average_price,omitempty"`
	TotalValue      *MoneyResponse    `json:"total_value,omitempty"`
	ReportingPeriod DateRangeResponse `json:"reporting_period"`
	GeneratedAt     time.Time         `json:"generated_at"`
}

type RentalMetricsResponse struct {
	TotalLeases     int64             `json:"total_leases"`
	ActiveLeases    int64             `json:"active_leases"`
	ExpiredLeases   int64             `json:"expired_leases"`
	PendingLeases   int64             `json:"pending_leases"`
	AverageRent     *MoneyResponse    `json:"average_rent,omitempty"`
	TotalRentIncome *MoneyResponse    `json:"total_rent_income,omitempty"`
	ReportingPeriod DateRangeResponse `json:"reporting_period"`
	GeneratedAt     time.Time         `json:"generated_at"`
}

type MaintenanceMetricsResponse struct {
	TotalRequests         int64             `json:"total_requests"`
	CompletedRequests     int64             `json:"completed_requests"`
	PendingRequests       int64             `json:"pending_requests"`
	InProgressRequests    int64             `json:"in_progress_requests"`
	CompletionRate        float64           `json:"completion_rate"`
	AverageResolutionTime int64             `json:"average_resolution_time_hours"`
	TotalCost             *MoneyResponse    `json:"total_cost,omitempty"`
	ReportingPeriod       DateRangeResponse `json:"reporting_period"`
	GeneratedAt           time.Time         `json:"generated_at"`
}

type UserMetricsResponse struct {
	TotalUsers      int64             `json:"total_users"`
	ActiveUsers     int64             `json:"active_users"`
	NewUsers        int64             `json:"new_users"`
	InactiveUsers   int64             `json:"inactive_users"`
	ReportingPeriod DateRangeResponse `json:"reporting_period"`
	GeneratedAt     time.Time         `json:"generated_at"`
}

type ComprehensiveAnalyticsResponse struct {
	FinancialMetrics   *FinancialMetricsResponse   `json:"financial_metrics,omitempty"`
	PropertyMetrics    *PropertyMetricsResponse    `json:"property_metrics,omitempty"`
	ListingMetrics     *ListingMetricsResponse     `json:"listing_metrics,omitempty"`
	RentalMetrics      *RentalMetricsResponse      `json:"rental_metrics,omitempty"`
	MaintenanceMetrics *MaintenanceMetricsResponse `json:"maintenance_metrics,omitempty"`
	UserMetrics        *UserMetricsResponse        `json:"user_metrics,omitempty"`
	GeneratedAt        time.Time                   `json:"generated_at"`
}

type AggregationResultResponse struct {
	Data          []map[string]interface{} `json:"data"`
	TotalRows     int64                    `json:"total_rows"`
	ExecutionTime int64                    `json:"execution_time_ns"`
	CacheHit      bool                     `json:"cache_hit"`
	Metadata      map[string]interface{}   `json:"metadata,omitempty"`
}

type DataSourceResponse struct {
	Name        string                         `json:"name"`
	DisplayName string                         `json:"display_name"`
	Type        reportingDomain.DataSourceType `json:"type"`
	Description string                         `json:"description,omitempty"`
	Schema      string                         `json:"schema,omitempty"`
	Table       string                         `json:"table,omitempty"`
	Fields      []DataSourceFieldResponse      `json:"fields,omitempty"`
}

type DataSourceFieldResponse struct {
	Name         string                    `json:"name"`
	Type         reportingDomain.FieldType `json:"type"`
	DisplayName  string                    `json:"display_name,omitempty"`
	Description  string                    `json:"description,omitempty"`
	IsNullable   bool                      `json:"is_nullable"`
	IsPrimaryKey bool                      `json:"is_primary_key"`
	IsIndex      bool                      `json:"is_index"`
}

// Common Response DTOs

type MoneyResponse struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type DateRangeResponse struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    *APIMeta    `json:"meta,omitempty"`
}

type APIError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

type APIMeta struct {
	RequestID string    `json:"request_id,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version,omitempty"`
}

type PaginatedResponse struct {
	Data  interface{} `json:"data"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
	Pages int         `json:"pages"`
}

// Helper functions to convert domain objects to response DTOs

func ToReportResponse(report *reportingDomain.Report) ReportResponse {
	return ReportResponse{
		ID:          report.ID.String(),
		TenantID:    report.TenantID.String(),
		Name:        report.Name,
		Description: report.Description,
		Type:        report.Type,
		Category:    report.Category,
		Parameters:  report.Parameters,
		Filters:     report.Filters,
		Columns:     report.Columns,
		Sorting:     report.Sorting,
		DataSources: report.DataSources,
		IsScheduled: report.IsScheduled,
		Schedule:    report.Schedule,
		Visibility:  report.Visibility,
		SharedWith:  report.SharedWith,
		CreatedBy:   report.CreatedBy.String(),
		MaxRows:     report.MaxRows,
		TimeoutSecs: report.TimeoutSecs,
		CreatedAt:   report.CreatedAt,
		UpdatedAt:   report.UpdatedAt,
		Version:     int64(report.Version),
	}
}

func ToReportExecutionResponse(execution *reportingDomain.ReportExecution) ReportExecutionResponse {
	reportIDStr := ""
	if execution.ReportID != nil {
		reportIDStr = execution.ReportID.String()
	}
	return ReportExecutionResponse{
		ID:           execution.ID.String(),
		ReportID:     reportIDStr,
		ExecutedBy:   execution.ExecutedBy.String(),
		Status:       execution.Status,
		StartedAt:    execution.StartedAt,
		CompletedAt:  execution.CompletedAt,
		Parameters:   execution.Parameters,
		Filters:      execution.Filters,
		ResultData:   execution.ResultData,
		ResultCount:  execution.ResultCount,
		OutputFormat: execution.OutputFormat,
		OutputPath:   execution.OutputPath,
		OutputURL:    execution.OutputURL,
		QueryTime:    execution.QueryTime,
		ProcessTime:  execution.ProcessTime,
		ExportTime:   execution.ExportTime,
		ErrorMessage: execution.ErrorMessage,
		ErrorDetails: execution.ErrorDetails,
	}
}

func ToDashboardResponse(dashboard *reportingDomain.Dashboard) DashboardResponse {
	return DashboardResponse{
		ID:              dashboard.ID.String(),
		TenantID:        dashboard.TenantID.String(),
		Name:            dashboard.Name,
		Description:     dashboard.Description,
		Layout:          dashboard.Layout,
		RefreshInterval: dashboard.RefreshInterval,
		IsPublic:        dashboard.IsPublic,
		SharedWith:      dashboard.SharedWith,
		CreatedBy:       dashboard.CreatedBy.String(),
		ViewCount:       dashboard.ViewCount,
		LastViewed:      nil, // LastViewed field doesn't exist in domain, setting to nil
		CreatedAt:       dashboard.CreatedAt,
		UpdatedAt:       dashboard.UpdatedAt,
		Version:         int64(dashboard.Version),
	}
}

func ToDashboardWidgetResponse(widget *reportingDomain.DashboardWidget) DashboardWidgetResponse {
	return DashboardWidgetResponse{
		ID:             widget.ID.String(),
		DashboardID:    widget.DashboardID.String(),
		Name:           widget.Name,
		Type:           widget.Type,
		Position:       widget.Position,
		Size:           widget.Size,
		DataSource:     widget.DataSource,
		Query:          widget.Query,
		Filters:        widget.Filters,
		ChartConfig:    widget.ChartConfig,
		DisplayOptions: widget.DisplayOptions,
		CacheEnabled:   widget.CacheEnabled,
		CacheDuration:  widget.CacheDuration,
		LastRefresh:    widget.LastRefresh,
		CreatedAt:      widget.CreatedAt,
		UpdatedAt:      widget.UpdatedAt,
	}
}

func ToMoneyResponse(money *domain.Money) *MoneyResponse {
	if money == nil {
		return nil
	}
	return &MoneyResponse{
		Amount:   money.Amount,
		Currency: money.Currency,
	}
}

func ToDateRangeResponse(dateRange reportingDomain.DateRange) DateRangeResponse {
	return DateRangeResponse{
		StartDate: dateRange.StartDate,
		EndDate:   dateRange.EndDate,
	}
}

func ToFinancialMetricsResponse(metrics *reportingDomain.FinancialMetrics) *FinancialMetricsResponse {
	if metrics == nil {
		return nil
	}
	return &FinancialMetricsResponse{
		TotalRevenue:    ToMoneyResponse(metrics.TotalRevenue),
		NetProfit:       ToMoneyResponse(metrics.NetProfit),
		TotalExpenses:   ToMoneyResponse(metrics.TotalExpenses),
		OperatingIncome: nil, // OperatingIncome field doesn't exist in domain
		ProfitMargin:    metrics.ProfitMargin,
		Currency:        metrics.Currency,
		ReportingPeriod: ToDateRangeResponse(metrics.ReportingPeriod),
		GeneratedAt:     time.Now(),
	}
}

func ToPropertyMetricsResponse(metrics *reportingDomain.PropertyMetrics) *PropertyMetricsResponse {
	if metrics == nil {
		return nil
	}

	var reportingPeriod *DateRangeResponse
	if !metrics.ReportingPeriod.StartDate.IsZero() || !metrics.ReportingPeriod.EndDate.IsZero() {
		period := ToDateRangeResponse(metrics.ReportingPeriod)
		reportingPeriod = &period
	}

	return &PropertyMetricsResponse{
		TotalProperties:  metrics.TotalProperties,
		ActiveProperties: metrics.ActiveProperties,
		RentedProperties: metrics.RentedProperties,
		VacantProperties: metrics.TotalProperties - metrics.RentedProperties, // Calculate vacant properties
		OccupancyRate:    metrics.OccupancyRate,
		VacancyRate:      metrics.VacancyRate,
		AverageRent:      nil, // AverageRent field doesn't exist in domain
		TotalRentValue:   nil, // TotalRentValue field doesn't exist in domain
		ReportingPeriod:  reportingPeriod,
		GeneratedAt:      time.Now(),
	}
}

func NewAPIResponse(data interface{}) APIResponse {
	return APIResponse{
		Success: true,
		Data:    data,
		Meta: &APIMeta{
			Timestamp: time.Now(),
		},
	}
}

func NewAPIError(code, message string) APIResponse {
	return APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
		Meta: &APIMeta{
			Timestamp: time.Now(),
		},
	}
}

func NewAPIErrorWithDetails(code, message string, details interface{}) APIResponse {
	return APIResponse{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
			Details: details,
		},
		Meta: &APIMeta{
			Timestamp: time.Now(),
		},
	}
}

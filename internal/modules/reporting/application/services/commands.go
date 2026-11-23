package services

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// Report Commands

// CreateReportCommand represents a command to create a new report
type CreateReportCommand struct {
	TenantID    domain.ID                        `json:"tenant_id"`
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
	CreatedBy   domain.ID                        `json:"created_by"`
	MaxRows     int                              `json:"max_rows"`
	TimeoutSecs int                              `json:"timeout_seconds"`
}

func (c CreateReportCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if c.Type == "" {
		return fmt.Errorf("type is required")
	}
	if c.Category == "" {
		return fmt.Errorf("category is required")
	}
	if c.CreatedBy.IsEmpty() {
		return fmt.Errorf("created_by is required")
	}
	if c.MaxRows < 0 {
		return fmt.Errorf("max_rows cannot be negative")
	}
	if c.TimeoutSecs < 0 {
		return fmt.Errorf("timeout_seconds cannot be negative")
	}
	return nil
}

// UpdateReportCommand represents a command to update an existing report
type UpdateReportCommand struct {
	ID          domain.ID                        `json:"id"`
	Name        string                           `json:"name,omitempty"`
	Description string                           `json:"description,omitempty"`
	Type        reportingDomain.ReportType       `json:"type,omitempty"`
	Category    reportingDomain.ReportCategory   `json:"category,omitempty"`
	Parameters  json.RawMessage                  `json:"parameters,omitempty"`
	Filters     json.RawMessage                  `json:"filters,omitempty"`
	Columns     json.RawMessage                  `json:"columns,omitempty"`
	Sorting     json.RawMessage                  `json:"sorting,omitempty"`
	DataSources json.RawMessage                  `json:"data_sources,omitempty"`
	IsScheduled *bool                            `json:"is_scheduled,omitempty"`
	Schedule    json.RawMessage                  `json:"schedule,omitempty"`
	Visibility  reportingDomain.ReportVisibility `json:"visibility,omitempty"`
	SharedWith  json.RawMessage                  `json:"shared_with,omitempty"`
	UpdatedBy   domain.ID                        `json:"updated_by"`
	UserRole    string                           `json:"user_role"`
	MaxRows     int                              `json:"max_rows,omitempty"`
	TimeoutSecs int                              `json:"timeout_seconds,omitempty"`
}

func (c UpdateReportCommand) Validate() error {
	if c.ID.IsEmpty() {
		return fmt.Errorf("id is required")
	}
	if c.UpdatedBy.IsEmpty() {
		return fmt.Errorf("updated_by is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.MaxRows < 0 {
		return fmt.Errorf("max_rows cannot be negative")
	}
	if c.TimeoutSecs < 0 {
		return fmt.Errorf("timeout_seconds cannot be negative")
	}
	return nil
}

// ExecuteReportCommand represents a command to execute a report
type ExecuteReportCommand struct {
	ReportID     domain.ID                    `json:"report_id"`
	ExecutedBy   domain.ID                    `json:"executed_by"`
	UserRole     string                       `json:"user_role"`
	Parameters   json.RawMessage              `json:"parameters,omitempty"`
	Filters      json.RawMessage              `json:"filters,omitempty"`
	OutputFormat reportingDomain.ExportFormat `json:"output_format"`
}

func (c ExecuteReportCommand) Validate() error {
	if c.ReportID.IsEmpty() {
		return fmt.Errorf("report_id is required")
	}
	if c.ExecutedBy.IsEmpty() {
		return fmt.Errorf("executed_by is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.OutputFormat == "" {
		return fmt.Errorf("output_format is required")
	}
	if !reportingDomain.ValidateExportFormat(c.OutputFormat) {
		return fmt.Errorf("invalid output_format: %s", c.OutputFormat)
	}
	return nil
}

// ListReportsCommand represents a command to list reports
type ListReportsCommand struct {
	UserID   domain.ID                     `json:"user_id"`
	UserRole string                        `json:"user_role"`
	Filters  reportingDomain.ReportFilters `json:"filters"`
}

func (c ListReportsCommand) Validate() error {
	if c.UserID.IsEmpty() {
		return fmt.Errorf("user_id is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.Filters.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required in filters")
	}
	return nil
}

// CreateFromTemplateCommand represents a command to create a report from template
type CreateFromTemplateCommand struct {
	TemplateID  domain.ID                        `json:"template_id"`
	TenantID    domain.ID                        `json:"tenant_id"`
	Name        string                           `json:"name"`
	Description string                           `json:"description"`
	Filters     json.RawMessage                  `json:"filters,omitempty"`
	Columns     json.RawMessage                  `json:"columns,omitempty"`
	DataSources json.RawMessage                  `json:"data_sources,omitempty"`
	Visibility  reportingDomain.ReportVisibility `json:"visibility"`
	CreatedBy   domain.ID                        `json:"created_by"`
	UserRole    string                           `json:"user_role"`
	MaxRows     int                              `json:"max_rows"`
	TimeoutSecs int                              `json:"timeout_seconds"`
}

func (c CreateFromTemplateCommand) Validate() error {
	if c.TemplateID.IsEmpty() {
		return fmt.Errorf("template_id is required")
	}
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if c.CreatedBy.IsEmpty() {
		return fmt.Errorf("created_by is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	return nil
}

// Dashboard Commands

// CreateDashboardCommand represents a command to create a new dashboard
type CreateDashboardCommand struct {
	TenantID        domain.ID       `json:"tenant_id"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	Layout          json.RawMessage `json:"layout,omitempty"`
	RefreshInterval int64           `json:"refresh_interval"`
	IsPublic        bool            `json:"is_public"`
	SharedWith      json.RawMessage `json:"shared_with,omitempty"`
	CreatedBy       domain.ID       `json:"created_by"`
}

func (c CreateDashboardCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if c.CreatedBy.IsEmpty() {
		return fmt.Errorf("created_by is required")
	}
	if c.RefreshInterval < 0 {
		return fmt.Errorf("refresh_interval cannot be negative")
	}
	return nil
}

// UpdateDashboardCommand represents a command to update an existing dashboard
type UpdateDashboardCommand struct {
	ID              domain.ID       `json:"id"`
	Name            string          `json:"name,omitempty"`
	Description     string          `json:"description,omitempty"`
	Layout          json.RawMessage `json:"layout,omitempty"`
	RefreshInterval int64           `json:"refresh_interval,omitempty"`
	IsPublic        *bool           `json:"is_public,omitempty"`
	SharedWith      json.RawMessage `json:"shared_with,omitempty"`
	UpdatedBy       domain.ID       `json:"updated_by"`
	UserRole        string          `json:"user_role"`
}

func (c UpdateDashboardCommand) Validate() error {
	if c.ID.IsEmpty() {
		return fmt.Errorf("id is required")
	}
	if c.UpdatedBy.IsEmpty() {
		return fmt.Errorf("updated_by is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.RefreshInterval < 0 {
		return fmt.Errorf("refresh_interval cannot be negative")
	}
	return nil
}

// ListDashboardsCommand represents a command to list dashboards
type ListDashboardsCommand struct {
	UserID   domain.ID                        `json:"user_id"`
	UserRole string                           `json:"user_role"`
	Filters  reportingDomain.DashboardFilters `json:"filters"`
}

func (c ListDashboardsCommand) Validate() error {
	if c.UserID.IsEmpty() {
		return fmt.Errorf("user_id is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.Filters.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required in filters")
	}
	return nil
}

// CreateWidgetCommand represents a command to create a new widget
type CreateWidgetCommand struct {
	DashboardID    domain.ID                  `json:"dashboard_id"`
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
	CreatedBy      domain.ID                  `json:"created_by"`
	UserRole       string                     `json:"user_role"`
}

func (c CreateWidgetCommand) Validate() error {
	if c.DashboardID.IsEmpty() {
		return fmt.Errorf("dashboard_id is required")
	}
	if strings.TrimSpace(c.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if c.Type == "" {
		return fmt.Errorf("type is required")
	}
	if strings.TrimSpace(c.DataSource) == "" {
		return fmt.Errorf("data_source is required")
	}
	if c.CreatedBy.IsEmpty() {
		return fmt.Errorf("created_by is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.CacheDuration < 0 {
		return fmt.Errorf("cache_duration cannot be negative")
	}
	return nil
}

// UpdateWidgetCommand represents a command to update an existing widget
type UpdateWidgetCommand struct {
	ID             domain.ID                  `json:"id"`
	Name           string                     `json:"name,omitempty"`
	Type           reportingDomain.WidgetType `json:"type,omitempty"`
	Position       json.RawMessage            `json:"position,omitempty"`
	Size           json.RawMessage            `json:"size,omitempty"`
	DataSource     string                     `json:"data_source,omitempty"`
	Query          json.RawMessage            `json:"query,omitempty"`
	Filters        json.RawMessage            `json:"filters,omitempty"`
	ChartConfig    json.RawMessage            `json:"chart_config,omitempty"`
	DisplayOptions json.RawMessage            `json:"display_options,omitempty"`
	CacheEnabled   *bool                      `json:"cache_enabled,omitempty"`
	CacheDuration  int64                      `json:"cache_duration,omitempty"`
	UpdatedBy      domain.ID                  `json:"updated_by"`
	UserRole       string                     `json:"user_role"`
}

func (c UpdateWidgetCommand) Validate() error {
	if c.ID.IsEmpty() {
		return fmt.Errorf("id is required")
	}
	if c.UpdatedBy.IsEmpty() {
		return fmt.Errorf("updated_by is required")
	}
	if c.UserRole == "" {
		return fmt.Errorf("user_role is required")
	}
	if c.CacheDuration < 0 {
		return fmt.Errorf("cache_duration cannot be negative")
	}
	return nil
}

// Analytics Commands

// GetFinancialMetricsCommand represents a command to get financial metrics
type GetFinancialMetricsCommand struct {
	TenantID      domain.ID                 `json:"tenant_id"`
	DateRange     reportingDomain.DateRange `json:"date_range"`
	UseCache      bool                      `json:"use_cache"`
	CacheDuration time.Duration             `json:"cache_duration"`
}

func (c GetFinancialMetricsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if !c.DateRange.IsValidDateRange() {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// GetPropertyMetricsCommand represents a command to get property metrics
type GetPropertyMetricsCommand struct {
	TenantID      domain.ID                              `json:"tenant_id"`
	Filters       reportingDomain.PropertyMetricsFilters `json:"filters"`
	UseCache      bool                                   `json:"use_cache"`
	CacheDuration time.Duration                          `json:"cache_duration"`
}

func (c GetPropertyMetricsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if c.Filters.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required in filters")
	}
	return nil
}

// GetListingMetricsCommand represents a command to get listing metrics
type GetListingMetricsCommand struct {
	TenantID      domain.ID                 `json:"tenant_id"`
	DateRange     reportingDomain.DateRange `json:"date_range"`
	UseCache      bool                      `json:"use_cache"`
	CacheDuration time.Duration             `json:"cache_duration"`
}

func (c GetListingMetricsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if !c.DateRange.IsValidDateRange() {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// GetRentalMetricsCommand represents a command to get rental metrics
type GetRentalMetricsCommand struct {
	TenantID      domain.ID                 `json:"tenant_id"`
	DateRange     reportingDomain.DateRange `json:"date_range"`
	UseCache      bool                      `json:"use_cache"`
	CacheDuration time.Duration             `json:"cache_duration"`
}

func (c GetRentalMetricsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if !c.DateRange.IsValidDateRange() {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// GetMaintenanceMetricsCommand represents a command to get maintenance metrics
type GetMaintenanceMetricsCommand struct {
	TenantID      domain.ID                 `json:"tenant_id"`
	DateRange     reportingDomain.DateRange `json:"date_range"`
	UseCache      bool                      `json:"use_cache"`
	CacheDuration time.Duration             `json:"cache_duration"`
}

func (c GetMaintenanceMetricsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if !c.DateRange.IsValidDateRange() {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// GetUserMetricsCommand represents a command to get user metrics
type GetUserMetricsCommand struct {
	TenantID      domain.ID                 `json:"tenant_id"`
	DateRange     reportingDomain.DateRange `json:"date_range"`
	UseCache      bool                      `json:"use_cache"`
	CacheDuration time.Duration             `json:"cache_duration"`
}

func (c GetUserMetricsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if !c.DateRange.IsValidDateRange() {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// GetComprehensiveAnalyticsCommand represents a command to get all analytics
type GetComprehensiveAnalyticsCommand struct {
	TenantID           domain.ID                 `json:"tenant_id"`
	DateRange          reportingDomain.DateRange `json:"date_range"`
	IncludeFinancial   bool                      `json:"include_financial"`
	IncludeProperty    bool                      `json:"include_property"`
	IncludeListing     bool                      `json:"include_listing"`
	IncludeRental      bool                      `json:"include_rental"`
	IncludeMaintenance bool                      `json:"include_maintenance"`
	IncludeUser        bool                      `json:"include_user"`
	UseCache           bool                      `json:"use_cache"`
	CacheDuration      time.Duration             `json:"cache_duration"`
}

func (c GetComprehensiveAnalyticsCommand) Validate() error {
	if c.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}
	if !c.DateRange.IsValidDateRange() {
		return fmt.Errorf("invalid date range")
	}
	return nil
}

// ExecuteAggregationCommand represents a command to execute custom aggregation
type ExecuteAggregationCommand struct {
	Aggregation   reportingDomain.DataAggregation `json:"aggregation"`
	UseCache      bool                            `json:"use_cache"`
	CacheDuration time.Duration                   `json:"cache_duration"`
}

func (c ExecuteAggregationCommand) Validate() error {
	if !c.Aggregation.IsValid() {
		return fmt.Errorf("invalid aggregation configuration")
	}
	return nil
}

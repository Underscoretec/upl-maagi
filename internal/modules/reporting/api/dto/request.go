package dto

import (
	"encoding/json"
	"time"

	reportingDomain "maagi/internal/modules/reporting/domain"
)

// Report Request DTOs

type CreateReportRequest struct {
	Name        string                           `json:"name" validate:"required,min=1,max=255"`
	Description string                           `json:"description,omitempty" validate:"max=1000"`
	Type        reportingDomain.ReportType       `json:"type" validate:"required"`
	Category    reportingDomain.ReportCategory   `json:"category" validate:"required"`
	Parameters  json.RawMessage                  `json:"parameters,omitempty"`
	Filters     json.RawMessage                  `json:"filters,omitempty"`
	Columns     json.RawMessage                  `json:"columns,omitempty"`
	Sorting     json.RawMessage                  `json:"sorting,omitempty"`
	DataSources json.RawMessage                  `json:"data_sources,omitempty"`
	IsScheduled bool                             `json:"is_scheduled"`
	Schedule    json.RawMessage                  `json:"schedule,omitempty"`
	Visibility  reportingDomain.ReportVisibility `json:"visibility" validate:"required"`
	SharedWith  json.RawMessage                  `json:"shared_with,omitempty"`
	MaxRows     int                              `json:"max_rows" validate:"min=0,max=1000000"`
	TimeoutSecs int                              `json:"timeout_seconds" validate:"min=0,max=3600"`
}

type UpdateReportRequest struct {
	Name        string                           `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description string                           `json:"description,omitempty" validate:"max=1000"`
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
	MaxRows     int                              `json:"max_rows,omitempty" validate:"min=0,max=1000000"`
	TimeoutSecs int                              `json:"timeout_seconds,omitempty" validate:"min=0,max=3600"`
}

type ExecuteReportRequest struct {
	Parameters   json.RawMessage              `json:"parameters,omitempty"`
	Filters      json.RawMessage              `json:"filters,omitempty"`
	OutputFormat reportingDomain.ExportFormat `json:"output_format" validate:"required"`
}

type ListReportsRequest struct {
	Page       int                              `json:"page" validate:"min=1" form:"page"`
	Limit      int                              `json:"limit" validate:"min=1,max=100" form:"limit"`
	Search     string                           `json:"search,omitempty" form:"search"`
	Category   reportingDomain.ReportCategory   `json:"category,omitempty" form:"category"`
	Type       reportingDomain.ReportType       `json:"type,omitempty" form:"type"`
	Visibility reportingDomain.ReportVisibility `json:"visibility,omitempty" form:"visibility"`
	CreatedBy  string                           `json:"created_by,omitempty" form:"created_by"`
	SortBy     string                           `json:"sort_by,omitempty" form:"sort_by"`
	SortOrder  string                           `json:"sort_order,omitempty" form:"sort_order"`
}

// Dashboard Request DTOs

type CreateDashboardRequest struct {
	Name            string          `json:"name" validate:"required,min=1,max=255"`
	Description     string          `json:"description,omitempty" validate:"max=1000"`
	Layout          json.RawMessage `json:"layout,omitempty"`
	RefreshInterval int64           `json:"refresh_interval" validate:"min=0"`
	IsPublic        bool            `json:"is_public"`
	SharedWith      json.RawMessage `json:"shared_with,omitempty"`
}

type UpdateDashboardRequest struct {
	Name            string          `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Description     string          `json:"description,omitempty" validate:"max=1000"`
	Layout          json.RawMessage `json:"layout,omitempty"`
	RefreshInterval int64           `json:"refresh_interval,omitempty" validate:"min=0"`
	IsPublic        *bool           `json:"is_public,omitempty"`
	SharedWith      json.RawMessage `json:"shared_with,omitempty"`
}

type ListDashboardsRequest struct {
	Page      int    `json:"page" validate:"min=1" form:"page"`
	Limit     int    `json:"limit" validate:"min=1,max=100" form:"limit"`
	Search    string `json:"search,omitempty" form:"search"`
	IsPublic  *bool  `json:"is_public,omitempty" form:"is_public"`
	CreatedBy string `json:"created_by,omitempty" form:"created_by"`
	SortBy    string `json:"sort_by,omitempty" form:"sort_by"`
	SortOrder string `json:"sort_order,omitempty" form:"sort_order"`
}

// Widget Request DTOs

type CreateWidgetRequest struct {
	Name           string                     `json:"name" validate:"required,min=1,max=255"`
	Type           reportingDomain.WidgetType `json:"type" validate:"required"`
	Position       json.RawMessage            `json:"position" validate:"required"`
	Size           json.RawMessage            `json:"size" validate:"required"`
	DataSource     string                     `json:"data_source" validate:"required"`
	Query          json.RawMessage            `json:"query" validate:"required"`
	Filters        json.RawMessage            `json:"filters,omitempty"`
	ChartConfig    json.RawMessage            `json:"chart_config,omitempty"`
	DisplayOptions json.RawMessage            `json:"display_options,omitempty"`
	CacheEnabled   bool                       `json:"cache_enabled"`
	CacheDuration  int64                      `json:"cache_duration" validate:"min=0"`
}

type UpdateWidgetRequest struct {
	Name           string                     `json:"name,omitempty" validate:"omitempty,min=1,max=255"`
	Type           reportingDomain.WidgetType `json:"type,omitempty"`
	Position       json.RawMessage            `json:"position,omitempty"`
	Size           json.RawMessage            `json:"size,omitempty"`
	DataSource     string                     `json:"data_source,omitempty"`
	Query          json.RawMessage            `json:"query,omitempty"`
	Filters        json.RawMessage            `json:"filters,omitempty"`
	ChartConfig    json.RawMessage            `json:"chart_config,omitempty"`
	DisplayOptions json.RawMessage            `json:"display_options,omitempty"`
	CacheEnabled   *bool                      `json:"cache_enabled,omitempty"`
	CacheDuration  int64                      `json:"cache_duration,omitempty" validate:"min=0"`
}

// Analytics Request DTOs

type GetFinancialMetricsRequest struct {
	StartDate     time.Time     `json:"start_date" validate:"required" form:"start_date"`
	EndDate       time.Time     `json:"end_date" validate:"required" form:"end_date"`
	UseCache      bool          `json:"use_cache" form:"use_cache"`
	CacheDuration time.Duration `json:"cache_duration,omitempty" form:"cache_duration"`
}

type GetPropertyMetricsRequest struct {
	StartDate     *time.Time    `json:"start_date,omitempty" form:"start_date"`
	EndDate       *time.Time    `json:"end_date,omitempty" form:"end_date"`
	PropertyType  string        `json:"property_type,omitempty" form:"property_type"`
	Location      string        `json:"location,omitempty" form:"location"`
	UseCache      bool          `json:"use_cache" form:"use_cache"`
	CacheDuration time.Duration `json:"cache_duration,omitempty" form:"cache_duration"`
}

type GetListingMetricsRequest struct {
	StartDate     time.Time     `json:"start_date" validate:"required" form:"start_date"`
	EndDate       time.Time     `json:"end_date" validate:"required" form:"end_date"`
	UseCache      bool          `json:"use_cache" form:"use_cache"`
	CacheDuration time.Duration `json:"cache_duration,omitempty" form:"cache_duration"`
}

type GetComprehensiveAnalyticsRequest struct {
	StartDate          time.Time     `json:"start_date" validate:"required" form:"start_date"`
	EndDate            time.Time     `json:"end_date" validate:"required" form:"end_date"`
	IncludeFinancial   bool          `json:"include_financial" form:"include_financial"`
	IncludeProperty    bool          `json:"include_property" form:"include_property"`
	IncludeListing     bool          `json:"include_listing" form:"include_listing"`
	IncludeRental      bool          `json:"include_rental" form:"include_rental"`
	IncludeMaintenance bool          `json:"include_maintenance" form:"include_maintenance"`
	IncludeUser        bool          `json:"include_user" form:"include_user"`
	UseCache           bool          `json:"use_cache" form:"use_cache"`
	CacheDuration      time.Duration `json:"cache_duration,omitempty" form:"cache_duration"`
}

type ExecuteAggregationRequest struct {
	DataSource   string                 `json:"data_source" validate:"required"`
	Aggregations map[string]interface{} `json:"aggregations" validate:"required"`
	Filters      map[string]interface{} `json:"filters,omitempty"`
	GroupBy      []string               `json:"group_by,omitempty"`
	Having       map[string]interface{} `json:"having,omitempty"`
	Sorting      map[string]interface{} `json:"sorting,omitempty"`
	Limit        int                    `json:"limit" validate:"min=0,max=10000"`
	CacheEnabled bool                   `json:"cache_enabled"`
	CacheTTL     int64                  `json:"cache_ttl,omitempty"`
}

// Template Request DTOs

type CreateFromTemplateRequest struct {
	Name        string                           `json:"name" validate:"required,min=1,max=255"`
	Description string                           `json:"description,omitempty" validate:"max=1000"`
	Filters     json.RawMessage                  `json:"filters,omitempty"`
	Columns     json.RawMessage                  `json:"columns,omitempty"`
	DataSources json.RawMessage                  `json:"data_sources,omitempty"`
	Visibility  reportingDomain.ReportVisibility `json:"visibility" validate:"required"`
	MaxRows     int                              `json:"max_rows" validate:"min=0,max=1000000"`
	TimeoutSecs int                              `json:"timeout_seconds" validate:"min=0,max=3600"`
}

// Common Query Parameters

type PaginationRequest struct {
	Page  int `json:"page" validate:"min=1" form:"page"`
	Limit int `json:"limit" validate:"min=1,max=100" form:"limit"`
}

func (p *PaginationRequest) SetDefaults() {
	if p.Page <= 0 {
		p.Page = 1
	}
	if p.Limit <= 0 {
		p.Limit = 20
	}
	if p.Limit > 100 {
		p.Limit = 100
	}
}

func (p *PaginationRequest) GetOffset() int {
	return (p.Page - 1) * p.Limit
}

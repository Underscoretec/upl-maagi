package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// ReportRepository defines the interface for report data operations
type ReportRepository interface {
	// Report CRUD operations
	Create(ctx context.Context, report *Report) error
	GetByID(ctx context.Context, id domain.ID) (*Report, error)
	Update(ctx context.Context, report *Report) error
	Delete(ctx context.Context, id domain.ID) error

	// Report listing and filtering
	List(ctx context.Context, filters ReportFilters) ([]*Report, int64, error)
	ListByCreator(ctx context.Context, creatorID domain.ID, filters ReportFilters) ([]*Report, int64, error)
	ListByCategory(ctx context.Context, category ReportCategory, filters ReportFilters) ([]*Report, int64, error)
	ListScheduled(ctx context.Context, filters ReportFilters) ([]*Report, int64, error)

	// Report sharing and access
	ListSharedWithUser(ctx context.Context, userID domain.ID, filters ReportFilters) ([]*Report, int64, error)
	ListPublic(ctx context.Context, filters ReportFilters) ([]*Report, int64, error)

	// Report execution tracking
	CreateExecution(ctx context.Context, execution *ReportExecution) error
	GetExecution(ctx context.Context, id domain.ID) (*ReportExecution, error)
	UpdateExecution(ctx context.Context, execution *ReportExecution) error
	ListExecutions(ctx context.Context, reportID domain.ID, filters ExecutionFilters) ([]*ReportExecution, int64, error)
	ListUserExecutions(ctx context.Context, userID domain.ID, filters ExecutionFilters) ([]*ReportExecution, int64, error)

	// Report statistics
	GetReportStats(ctx context.Context, reportID domain.ID) (*ReportStats, error)
	GetTenantReportStats(ctx context.Context, tenantID domain.ID) (*TenantReportStats, error)
}

// DashboardRepository defines the interface for dashboard data operations
type DashboardRepository interface {
	// Dashboard CRUD operations
	Create(ctx context.Context, dashboard *Dashboard) error
	GetByID(ctx context.Context, id domain.ID) (*Dashboard, error)
	Update(ctx context.Context, dashboard *Dashboard) error
	Delete(ctx context.Context, id domain.ID) error

	// Dashboard listing
	List(ctx context.Context, filters DashboardFilters) ([]*Dashboard, int64, error)
	ListByCreator(ctx context.Context, creatorID domain.ID, filters DashboardFilters) ([]*Dashboard, int64, error)
	ListPublic(ctx context.Context, filters DashboardFilters) ([]*Dashboard, int64, error)

	// Widget management
	CreateWidget(ctx context.Context, widget *DashboardWidget) error
	GetWidget(ctx context.Context, id domain.ID) (*DashboardWidget, error)
	UpdateWidget(ctx context.Context, widget *DashboardWidget) error
	DeleteWidget(ctx context.Context, id domain.ID) error
	ListWidgets(ctx context.Context, dashboardID domain.ID) ([]*DashboardWidget, error)

	// Dashboard statistics
	IncrementViewCount(ctx context.Context, dashboardID domain.ID) error
	UpdateLastViewed(ctx context.Context, dashboardID domain.ID) error
}

// ReportTemplateRepository defines the interface for report template operations
type ReportTemplateRepository interface {
	// Template CRUD operations
	Create(ctx context.Context, template *ReportTemplate) error
	GetByID(ctx context.Context, id domain.ID) (*ReportTemplate, error)
	Update(ctx context.Context, template *ReportTemplate) error
	Delete(ctx context.Context, id domain.ID) error

	// Template listing
	List(ctx context.Context, filters TemplateFilters) ([]*ReportTemplate, int64, error)
	ListByCategory(ctx context.Context, category ReportCategory, filters TemplateFilters) ([]*ReportTemplate, int64, error)
	ListPublic(ctx context.Context, filters TemplateFilters) ([]*ReportTemplate, int64, error)

	// Template usage tracking
	IncrementUsage(ctx context.Context, templateID domain.ID) error
	GetMostUsed(ctx context.Context, limit int) ([]*ReportTemplate, error)
}

// DataAggregatorRepository defines the interface for data aggregation operations
type DataAggregatorRepository interface {
	// Data aggregation
	Aggregate(ctx context.Context, aggregation DataAggregation) (*AggregationResult, error)

	// Analytics methods
	GetFinancialMetrics(ctx context.Context, tenantID domain.ID, dateRange DateRange) (*FinancialMetrics, error)
	GetPropertyMetrics(ctx context.Context, tenantID domain.ID, filters PropertyMetricsFilters) (*PropertyMetrics, error)
	GetListingMetrics(ctx context.Context, tenantID domain.ID, dateRange DateRange) (*ListingMetrics, error)
	GetRentalMetrics(ctx context.Context, tenantID domain.ID, dateRange DateRange) (*RentalMetrics, error)
	GetMaintenanceMetrics(ctx context.Context, tenantID domain.ID, dateRange DateRange) (*MaintenanceMetrics, error)
	GetUserMetrics(ctx context.Context, tenantID domain.ID, dateRange DateRange) (*UserMetrics, error)

	// Data source information
	GetAvailableDataSources(ctx context.Context, tenantID domain.ID) ([]DataSource, error)
	GetDataSourceFields(ctx context.Context, source string) ([]DataSourceField, error)
	ValidateDataSource(ctx context.Context, source string) error
}

// CacheRepository defines the interface for caching operations
type CacheRepository interface {
	// Cache operations
	Get(ctx context.Context, key string) (interface{}, error)
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	DeletePattern(ctx context.Context, pattern string) error

	// Cache statistics
	GetStats(ctx context.Context) (*CacheStats, error)

	// Cache warming
	WarmupReportCache(ctx context.Context, reportID domain.ID) error
	WarmupDashboardCache(ctx context.Context, dashboardID domain.ID) error
}

// Filter Structures

// ReportFilters represents filters for report queries
type ReportFilters struct {
	TenantID      domain.ID         `json:"tenant_id"`
	Name          string            `json:"name,omitempty"`
	Type          *ReportType       `json:"type,omitempty"`
	Category      *ReportCategory   `json:"category,omitempty"`
	Visibility    *ReportVisibility `json:"visibility,omitempty"`
	CreatedBy     *domain.ID        `json:"created_by,omitempty"`
	IsScheduled   *bool             `json:"is_scheduled,omitempty"`
	CreatedAfter  *time.Time        `json:"created_after,omitempty"`
	CreatedBefore *time.Time        `json:"created_before,omitempty"`

	// Pagination
	Limit  int `json:"limit"`
	Offset int `json:"offset"`

	// Sorting
	SortBy    string        `json:"sort_by"`
	SortOrder SortDirection `json:"sort_order"`
}

// ExecutionFilters represents filters for execution queries
type ExecutionFilters struct {
	TenantID      domain.ID        `json:"tenant_id"`
	ReportID      *domain.ID       `json:"report_id,omitempty"`
	ExecutedBy    *domain.ID       `json:"executed_by,omitempty"`
	Status        *ExecutionStatus `json:"status,omitempty"`
	OutputFormat  *ExportFormat    `json:"output_format,omitempty"`
	StartedAfter  *time.Time       `json:"started_after,omitempty"`
	StartedBefore *time.Time       `json:"started_before,omitempty"`

	// Pagination
	Limit  int `json:"limit"`
	Offset int `json:"offset"`

	// Sorting
	SortBy    string        `json:"sort_by"`
	SortOrder SortDirection `json:"sort_order"`
}

// DashboardFilters represents filters for dashboard queries
type DashboardFilters struct {
	TenantID      domain.ID  `json:"tenant_id"`
	Name          string     `json:"name,omitempty"`
	CreatedBy     *domain.ID `json:"created_by,omitempty"`
	IsPublic      *bool      `json:"is_public,omitempty"`
	CreatedAfter  *time.Time `json:"created_after,omitempty"`
	CreatedBefore *time.Time `json:"created_before,omitempty"`

	// Pagination
	Limit  int `json:"limit"`
	Offset int `json:"offset"`

	// Sorting
	SortBy    string        `json:"sort_by"`
	SortOrder SortDirection `json:"sort_order"`
}

// TemplateFilters represents filters for template queries
type TemplateFilters struct {
	TenantID      domain.ID       `json:"tenant_id"`
	Name          string          `json:"name,omitempty"`
	Category      *ReportCategory `json:"category,omitempty"`
	IsPublic      *bool           `json:"is_public,omitempty"`
	CreatedBy     *domain.ID      `json:"created_by,omitempty"`
	CreatedAfter  *time.Time      `json:"created_after,omitempty"`
	CreatedBefore *time.Time      `json:"created_before,omitempty"`

	// Pagination
	Limit  int `json:"limit"`
	Offset int `json:"offset"`

	// Sorting
	SortBy    string        `json:"sort_by"`
	SortOrder SortDirection `json:"sort_order"`
}

// PropertyMetricsFilters represents filters for property metrics
type PropertyMetricsFilters struct {
	TenantID      domain.ID  `json:"tenant_id"`
	PropertyTypes []string   `json:"property_types,omitempty"`
	Locations     []string   `json:"locations,omitempty"`
	DateRange     *DateRange `json:"date_range,omitempty"`
	OwnerID       *domain.ID `json:"owner_id,omitempty"`
	ManagerID     *domain.ID `json:"manager_id,omitempty"`
}

// Statistics Structures

// ReportStats represents statistics for a specific report
type ReportStats struct {
	ReportID             domain.ID  `json:"report_id"`
	TotalExecutions      int64      `json:"total_executions"`
	SuccessfulExecutions int64      `json:"successful_executions"`
	FailedExecutions     int64      `json:"failed_executions"`
	AvgExecutionTime     float64    `json:"avg_execution_time"` // seconds
	LastExecutedAt       *time.Time `json:"last_executed_at,omitempty"`
	TotalResultRows      int64      `json:"total_result_rows"`
	AvgResultRows        float64    `json:"avg_result_rows"`
	MostCommonError      string     `json:"most_common_error,omitempty"`
}

// TenantReportStats represents aggregated statistics for a tenant
type TenantReportStats struct {
	TenantID        domain.ID `json:"tenant_id"`
	TotalReports    int64     `json:"total_reports"`
	TotalExecutions int64     `json:"total_executions"`
	TotalDashboards int64     `json:"total_dashboards"`
	TotalTemplates  int64     `json:"total_templates"`

	ActiveUsers       int64   `json:"active_users"`
	AvgReportsPerUser float64 `json:"avg_reports_per_user"`

	ExecutionsThisMonth int64   `json:"executions_this_month"`
	ExecutionsLastMonth int64   `json:"executions_last_month"`
	GrowthRate          float64 `json:"growth_rate"`

	MostUsedCategory ReportCategory `json:"most_used_category"`
	MostActiveUser   domain.ID      `json:"most_active_user"`

	SuccessRate      float64 `json:"success_rate"`
	AvgExecutionTime float64 `json:"avg_execution_time"`
}

// CacheStats represents cache performance statistics
type CacheStats struct {
	HitCount    int64         `json:"hit_count"`
	MissCount   int64         `json:"miss_count"`
	HitRate     float64       `json:"hit_rate"`
	TotalKeys   int64         `json:"total_keys"`
	MemoryUsage int64         `json:"memory_usage"` // bytes
	EvictedKeys int64         `json:"evicted_keys"`
	AvgTTL      time.Duration `json:"avg_ttl"`
	LastClearAt *time.Time    `json:"last_clear_at,omitempty"`
}

// Data Source Structures

// DataSource represents an available data source
type DataSource struct {
	domain.Entity
	Name          string                   `json:"name"`
	DisplayName   string                   `json:"display_name"`
	Description   string                   `json:"description"`
	Type          DataSourceType           `json:"type"`
	Fields        []DataSourceField        `json:"fields"`
	Relationships []DataSourceRelationship `json:"relationships,omitempty"`
	Permissions   []string                 `json:"permissions"`
	LastUpdated   time.Time                `json:"last_updated"`
}

// DataSourceType defines the type of data source
type DataSourceType string

const (
	DataSourceTypeTable DataSourceType = "table"
	DataSourceTypeView  DataSourceType = "view"
	DataSourceTypeQuery DataSourceType = "query"
)

// DataSourceField represents a field in a data source
type DataSourceField struct {
	domain.Entity
	DataSourceID domain.ID         `json:"data_source_id"`
	Name         string            `json:"name"`
	DisplayName  string            `json:"display_name"`
	Type         FieldType         `json:"type"`
	Description  string            `json:"description"`
	IsNullable   bool              `json:"is_nullable"`
	IsPrimaryKey bool              `json:"is_primary_key"`
	IsForeignKey bool              `json:"is_foreign_key"`
	ForeignTable string            `json:"foreign_table,omitempty"`
	DefaultValue interface{}       `json:"default_value,omitempty"`
	Constraints  []FieldConstraint `json:"constraints,omitempty"`
}

// FieldType defines the data type of a field
type FieldType string

const (
	FieldTypeString   FieldType = "string"
	FieldTypeNumber   FieldType = "number"
	FieldTypeInteger  FieldType = "integer"
	FieldTypeBoolean  FieldType = "boolean"
	FieldTypeDate     FieldType = "date"
	FieldTypeDateTime FieldType = "datetime"
	FieldTypeTime     FieldType = "time"
	FieldTypeMoney    FieldType = "money"
	FieldTypeUUID     FieldType = "uuid"
	FieldTypeJSON     FieldType = "json"
	FieldTypeArray    FieldType = "array"
)

// FieldConstraint represents a constraint on a field
type FieldConstraint struct {
	Type  ConstraintType `json:"type"`
	Value interface{}    `json:"value,omitempty"`
}

// ConstraintType defines the type of constraint
type ConstraintType string

const (
	ConstraintTypeMinLength ConstraintType = "min_length"
	ConstraintTypeMaxLength ConstraintType = "max_length"
	ConstraintTypeMinValue  ConstraintType = "min_value"
	ConstraintTypeMaxValue  ConstraintType = "max_value"
	ConstraintTypePattern   ConstraintType = "pattern"
	ConstraintTypeEnum      ConstraintType = "enum"
)

// DataSourceRelationship represents a relationship between data sources
type DataSourceRelationship struct {
	Type         RelationshipType `json:"type"`
	TargetSource string           `json:"target_source"`
	LocalField   string           `json:"local_field"`
	ForeignField string           `json:"foreign_field"`
	Description  string           `json:"description"`
}

// RelationshipType defines the type of relationship
type RelationshipType string

const (
	RelationshipTypeOneToOne   RelationshipType = "one_to_one"
	RelationshipTypeOneToMany  RelationshipType = "one_to_many"
	RelationshipTypeManyToOne  RelationshipType = "many_to_one"
	RelationshipTypeManyToMany RelationshipType = "many_to_many"
)

// Default filter values
const (
	DefaultLimit     = 20
	DefaultMaxLimit  = 1000
	DefaultSortOrder = SortDirectionDesc
)

// Helper methods for filters

// SetDefaults sets default values for report filters
func (rf *ReportFilters) SetDefaults() {
	if rf.Limit <= 0 {
		rf.Limit = DefaultLimit
	}
	if rf.Limit > DefaultMaxLimit {
		rf.Limit = DefaultMaxLimit
	}
	if rf.SortOrder == "" {
		rf.SortOrder = DefaultSortOrder
	}
	if rf.SortBy == "" {
		rf.SortBy = "created_at"
	}
}

// SetDefaults sets default values for execution filters
func (ef *ExecutionFilters) SetDefaults() {
	if ef.Limit <= 0 {
		ef.Limit = DefaultLimit
	}
	if ef.Limit > DefaultMaxLimit {
		ef.Limit = DefaultMaxLimit
	}
	if ef.SortOrder == "" {
		ef.SortOrder = DefaultSortOrder
	}
	if ef.SortBy == "" {
		ef.SortBy = "started_at"
	}
}

// SetDefaults sets default values for dashboard filters
func (df *DashboardFilters) SetDefaults() {
	if df.Limit <= 0 {
		df.Limit = DefaultLimit
	}
	if df.Limit > DefaultMaxLimit {
		df.Limit = DefaultMaxLimit
	}
	if df.SortOrder == "" {
		df.SortOrder = DefaultSortOrder
	}
	if df.SortBy == "" {
		df.SortBy = "created_at"
	}
}

// SetDefaults sets default values for template filters
func (tf *TemplateFilters) SetDefaults() {
	if tf.Limit <= 0 {
		tf.Limit = DefaultLimit
	}
	if tf.Limit > DefaultMaxLimit {
		tf.Limit = DefaultMaxLimit
	}
	if tf.SortOrder == "" {
		tf.SortOrder = DefaultSortOrder
	}
	if tf.SortBy == "" {
		tf.SortBy = "created_at"
	}
}

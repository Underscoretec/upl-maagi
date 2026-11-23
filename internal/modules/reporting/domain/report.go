package domain

import (
	"encoding/json"
	"time"

	"maagi/internal/shared/domain"
)

// Report represents a business intelligence report
type Report struct {
	domain.AggregateRoot
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Type        ReportType     `json:"type"`
	Category    ReportCategory `json:"category"`

	// Report Configuration
	Parameters json.RawMessage `json:"parameters"`
	Filters    json.RawMessage `json:"filters"`
	Columns    json.RawMessage `json:"columns"`
	Sorting    json.RawMessage `json:"sorting"`

	// Data Sources
	DataSources json.RawMessage `json:"data_sources"`

	// Scheduling
	IsScheduled bool            `json:"is_scheduled"`
	Schedule    json.RawMessage `json:"schedule,omitempty"`

	// Access Control
	Visibility ReportVisibility `json:"visibility"`
	SharedWith json.RawMessage  `json:"shared_with"`

	// Metadata
	CreatedBy domain.ID  `json:"created_by"`
	LastRunAt *time.Time `json:"last_run_at,omitempty"`
	NextRunAt *time.Time `json:"next_run_at,omitempty"`

	// Performance
	MaxRows     int `json:"max_rows"`
	TimeoutSecs int `json:"timeout_seconds"`

	// Relationships
	Executions []ReportExecution `json:"executions,omitempty"`
}

// ReportType defines the type of report
type ReportType string

const (
	ReportTypeTabular   ReportType = "tabular"
	ReportTypeChart     ReportType = "chart"
	ReportTypeDashboard ReportType = "dashboard"
	ReportTypeSummary   ReportType = "summary"
	ReportTypeCustom    ReportType = "custom"
)

// ReportCategory defines the business category of the report
type ReportCategory string

const (
	CategoryFinancial   ReportCategory = "financial"
	CategoryProperty    ReportCategory = "property"
	CategoryListing     ReportCategory = "listing"
	CategoryRental      ReportCategory = "rental"
	CategoryMaintenance ReportCategory = "maintenance"
	CategoryUser        ReportCategory = "user"
	CategoryAnalytics   ReportCategory = "analytics"
	CategoryCompliance  ReportCategory = "compliance"
)

// ReportVisibility defines who can access the report
type ReportVisibility string

const (
	VisibilityPrivate ReportVisibility = "private"
	VisibilityShared  ReportVisibility = "shared"
	VisibilityPublic  ReportVisibility = "public"
	VisibilityTenant  ReportVisibility = "tenant"
)

// ReportExecution represents an instance of report execution.
// ReportID is nullable: ad-hoc agency rollup jobs have no saved report parent
// (report_id = NULL). The database column was made nullable by migration
// 20260508000001_extend_report_executions_for_agency_rollups.sql.
type ReportExecution struct {
	domain.Entity
	ReportID   *domain.ID `json:"report_id"`
	ExecutedBy domain.ID  `json:"executed_by"`

	// Execution Details
	Status      ExecutionStatus `json:"status"`
	StartedAt   time.Time       `json:"started_at"`
	CompletedAt *time.Time      `json:"completed_at,omitempty"`
	Duration    int64           `json:"duration"` // nanoseconds

	// Parameters used for this execution
	Parameters json.RawMessage `json:"parameters"`
	Filters    json.RawMessage `json:"filters"`

	// Results
	ResultData  json.RawMessage `json:"result_data"`
	ResultCount int64           `json:"result_count"`
	ResultSize  int64           `json:"result_size"` // in bytes

	// Output
	OutputFormat ExportFormat `json:"output_format"`
	OutputPath   string       `json:"output_path,omitempty"`
	OutputURL    string       `json:"output_url,omitempty"`

	// Error Handling
	ErrorMessage string          `json:"error_message,omitempty"`
	ErrorDetails json.RawMessage `json:"error_details,omitempty"`

	// Performance Metrics
	QueryTime   int64 `json:"query_time"`   // nanoseconds
	ProcessTime int64 `json:"process_time"` // nanoseconds
	ExportTime  int64 `json:"export_time"`  // nanoseconds

	// Agency rollup fields (Phase 0 — added by migration
	// 20260508000001_extend_report_executions_for_agency_rollups.sql)
	ReportType        string     `json:"report_type,omitempty"`
	Granularity       string     `json:"granularity,omitempty"`
	Format            string     `json:"format,omitempty"`
	SubmittedByUserID *domain.ID `json:"submitted_by_user_id,omitempty"`
	FirstDownloadedAt *time.Time `json:"first_downloaded_at,omitempty"`
	DownloadCount     int        `json:"download_count"`
	ResultExpiresAt   *time.Time `json:"result_expires_at,omitempty"`

	// Relationships
	// Report is omitted when ReportID is nil (ad-hoc rollup jobs have no parent report).
	Report *Report `json:"report,omitempty"`
}

// ExecutionStatus represents the status of a report execution
type ExecutionStatus string

const (
	StatusPending   ExecutionStatus = "pending"
	StatusRunning   ExecutionStatus = "running"
	StatusCompleted ExecutionStatus = "completed"
	StatusFailed    ExecutionStatus = "failed"
	StatusCancelled ExecutionStatus = "cancelled"
)

// ExportFormat defines the output format for report exports
type ExportFormat string

const (
	FormatJSON  ExportFormat = "json"
	FormatCSV   ExportFormat = "csv"
	FormatPDF   ExportFormat = "pdf"
	FormatExcel ExportFormat = "excel"
)

// ReportTemplate represents a reusable report configuration
type ReportTemplate struct {
	domain.AggregateRoot
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Category    ReportCategory `json:"category"`

	// Template Configuration
	Template      json.RawMessage `json:"template"`
	DefaultParams json.RawMessage `json:"default_params"`

	// Metadata
	IsPublic   bool      `json:"is_public"`
	UsageCount int64     `json:"usage_count"`
	CreatedBy  domain.ID `json:"created_by"`

	// Validation
	Schema         json.RawMessage `json:"schema"`
	RequiredFields json.RawMessage `json:"required_fields"`
}

// TableName returns the table name for GORM
func (Report) TableName() string {
	return "reporting.reports"
}

// TableName returns the table name for GORM
func (ReportExecution) TableName() string {
	return "reporting.report_executions"
}

// TableName returns the table name for GORM
func (ReportTemplate) TableName() string {
	return "reporting.report_templates"
}

// Business Methods

// CanBeExecutedBy checks if a user can execute this report
func (r *Report) CanBeExecutedBy(userID domain.ID, userRole string) bool {
	// Owner can always execute
	if r.CreatedBy == userID {
		return true
	}

	// Check visibility rules
	switch r.Visibility {
	case VisibilityPublic:
		return true
	case VisibilityTenant:
		return userRole == "admin" || userRole == "agent"
	case VisibilityShared:
		// Would need to check SharedWith JSON field
		return false // Simplified for now
	default: // Private
		return false
	}
}

// HasScheduling returns true if the report has scheduling enabled
func (r *Report) HasScheduling() bool {
	return r.IsScheduled && r.Schedule != nil
}

// CalculateDuration returns the execution duration as time.Duration
func (re *ReportExecution) CalculateDuration() time.Duration {
	return time.Duration(re.Duration)
}

// CalculateQueryTime returns the query time as time.Duration
func (re *ReportExecution) CalculateQueryTime() time.Duration {
	return time.Duration(re.QueryTime)
}

// CalculateProcessTime returns the process time as time.Duration
func (re *ReportExecution) CalculateProcessTime() time.Duration {
	return time.Duration(re.ProcessTime)
}

// CalculateExportTime returns the export time as time.Duration
func (re *ReportExecution) CalculateExportTime() time.Duration {
	return time.Duration(re.ExportTime)
}

// IsCompleted returns true if the execution completed successfully
func (re *ReportExecution) IsCompleted() bool {
	return re.Status == StatusCompleted
}

// IsFailed returns true if the execution failed
func (re *ReportExecution) IsFailed() bool {
	return re.Status == StatusFailed
}

// IsRunning returns true if the execution is currently running
func (re *ReportExecution) IsRunning() bool {
	return re.Status == StatusRunning
}

// MarkAsCompleted marks the execution as completed and sets completion time
func (re *ReportExecution) MarkAsCompleted() {
	re.Status = StatusCompleted
	now := time.Now()
	re.CompletedAt = &now
	re.Duration = now.Sub(re.StartedAt).Nanoseconds()
}

// MarkAsFailed marks the execution as failed with error details
func (re *ReportExecution) MarkAsFailed(errorMsg string, errorDetails interface{}) {
	re.Status = StatusFailed
	now := time.Now()
	re.CompletedAt = &now
	re.Duration = now.Sub(re.StartedAt).Nanoseconds()
	re.ErrorMessage = errorMsg

	if errorDetails != nil {
		if jsonData, err := json.Marshal(errorDetails); err == nil {
			re.ErrorDetails = json.RawMessage(jsonData)
		}
	}
}

// MarkAsRunning marks the execution as currently running
func (re *ReportExecution) MarkAsRunning() {
	re.Status = StatusRunning
}

// IncrementUsage increments the usage count for a template
func (rt *ReportTemplate) IncrementUsage() {
	rt.UsageCount++
}

// Validation

// ValidateReportType checks if the report type is valid
func ValidateReportType(reportType ReportType) bool {
	switch reportType {
	case ReportTypeTabular, ReportTypeChart, ReportTypeDashboard, ReportTypeSummary, ReportTypeCustom:
		return true
	default:
		return false
	}
}

// ValidateReportCategory checks if the report category is valid
func ValidateReportCategory(category ReportCategory) bool {
	switch category {
	case CategoryFinancial, CategoryProperty, CategoryListing, CategoryRental, CategoryMaintenance, CategoryUser, CategoryAnalytics, CategoryCompliance:
		return true
	default:
		return false
	}
}

// ValidateReportVisibility checks if the report visibility is valid
func ValidateReportVisibility(visibility ReportVisibility) bool {
	switch visibility {
	case VisibilityPrivate, VisibilityShared, VisibilityPublic, VisibilityTenant:
		return true
	default:
		return false
	}
}

// ValidateExportFormat checks if the export format is valid
func ValidateExportFormat(format ExportFormat) bool {
	switch format {
	case FormatJSON, FormatCSV, FormatPDF, FormatExcel:
		return true
	default:
		return false
	}
}

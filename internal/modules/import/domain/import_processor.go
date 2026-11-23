package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// ImportProcessor defines the interface for entity-specific import logic
// Each entity type (prospects, owners, properties, renters) implements this interface
type ImportProcessor interface {
	// Metadata
	GetEntityType() EntityType
	GetTemplate() *ProcessorTemplate

	// Validation
	ValidateRecord(ctx context.Context, record map[string]string) []ValidationError

	// Processing
	ProcessRecord(
		ctx context.Context,
		record map[string]string,
		tenantID, userID domain.ID,
		options ProcessOptions,
	) (*ProcessResult, error)

	// Lifecycle hooks (optional, can return nil for no-op)
	PreProcess(ctx context.Context, job *ImportJob) error
	PostProcess(ctx context.Context, job *ImportJob, results *BatchResults) error

	// Capabilities
	SupportsOperation(operation Operation) bool
}

// ProcessOptions defines options for processing import records
type ProcessOptions struct {
	SkipDuplicates  bool // Skip records that already exist
	ContinueOnError bool // Continue processing even if some records fail
	ValidateOnly    bool // Only validate, don't actually import
	DryRun          bool // Perform all operations but don't commit to database
	TaxYear         *int // Explicit tax year override for tax imports (if nil, use record data or current year)

	// Payment schedule controls (legacy combo import; safely ignored by other processors)
	SkipPaymentSchedule      bool       // true = lease created without auto-generated payments
	GenerateScheduleFromDate *time.Time // nil = use lease.StartDate; non-nil bounds the lower edge of generated due dates
}

// ProcessResult represents the result of processing a single record
type ProcessResult struct {
	Success          bool
	Action           ImportAction     // created, updated, skipped, failed
	EntityID         *domain.ID       // ID of created/updated entity
	ValidationErrors []ValidationError // Validation errors (reusing existing type)
	ProcessingErrors []ProcessingError // Processing errors
	Metadata         map[string]interface{} // Additional metadata

	// WouldCreate is populated only when options.DryRun is true. It carries
	// per-row impact facts (entity type, would-use-existing vs would-create,
	// payment schedule projection). The orchestrator aggregates these into a
	// job-level preview report.
	// json:"would_create,omitempty" — when serialized in API responses this
	// field uses snake_case per CLAUDE-API-GUIDELINES.
	WouldCreate map[string]interface{} `json:"would_create,omitempty"`
}

// ProcessingError represents an error during record processing
type ProcessingError struct {
	Code    ProcessingErrorCode `json:"code"`
	Message string              `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// BatchResults represents the aggregated results of a batch of records
type BatchResults struct {
	TotalRecords     int
	ProcessedRecords int
	SuccessCount     int
	FailedCount      int
	SkippedCount     int
	Results          []*ProcessResult
	Duration         int64 // Duration in milliseconds
}

// ProcessorTemplate defines the structure and requirements for import files
// This extends the basic ImportTemplate with additional metadata
type ProcessorTemplate struct {
	EntityType       EntityType       `json:"entity_type"`
	DisplayName      string           `json:"display_name"`
	Description      string           `json:"description"`
	Fields           []TemplateField  `json:"fields"`
	SampleData       []map[string]string `json:"sample_data"`
	SupportedFormats []string         `json:"supported_formats"` // ["csv", "xlsx"]
}

// TemplateField defines a field in the import template
type TemplateField struct {
	Name        string           `json:"name"`          // Field name in CSV header
	DisplayName string           `json:"display_name"`  // Human-readable name
	Required    bool             `json:"required"`      // Is field required?
	DataType    string           `json:"data_type"`     // string, number, date, email, etc.
	Description string           `json:"description"`   // Field description
	Example     string           `json:"example"`       // Example value
	Validation  *FieldValidation `json:"validation,omitempty"` // Validation rules
}

// FieldValidation defines validation rules for a field
type FieldValidation struct {
	MinLength *int     `json:"min_length,omitempty"`
	MaxLength *int     `json:"max_length,omitempty"`
	Pattern   *string  `json:"pattern,omitempty"`      // Regex pattern
	AllowedValues []string `json:"allowed_values,omitempty"` // Enum values
	MinValue  *float64 `json:"min_value,omitempty"`    // For numbers
	MaxValue  *float64 `json:"max_value,omitempty"`    // For numbers
}

// ImportRecord represents a single row in the import file
type ImportRecord struct {
	RowNumber int
	RawData   map[string]string
	Result    *ProcessResult
}

// NewProcessingError creates a new processing error
func NewProcessingError(code ProcessingErrorCode, message string) ProcessingError {
	return ProcessingError{
		Code:    code,
		Message: message,
		Details: make(map[string]interface{}),
	}
}

// WithDetails adds details to a processing error
func (e ProcessingError) WithDetails(key string, value interface{}) ProcessingError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// IsSuccessful returns true if the result is successful
func (r *ProcessResult) IsSuccessful() bool {
	return r.Success && len(r.ValidationErrors) == 0 && len(r.ProcessingErrors) == 0
}

// HasErrors returns true if the result has any errors
func (r *ProcessResult) HasErrors() bool {
	return len(r.ValidationErrors) > 0 || len(r.ProcessingErrors) > 0
}

// GetErrorCount returns the total number of errors
func (r *ProcessResult) GetErrorCount() int {
	return len(r.ValidationErrors) + len(r.ProcessingErrors)
}

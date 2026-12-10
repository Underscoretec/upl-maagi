package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// ImportJobStatus represents the status of an import job
type ImportJobStatus string

const (
	ImportJobStatusPending    ImportJobStatus = "pending"
	ImportJobStatusValidating ImportJobStatus = "validating"
	ImportJobStatusProcessing ImportJobStatus = "processing"
	ImportJobStatusCompleted  ImportJobStatus = "completed"
	ImportJobStatusFailed     ImportJobStatus = "failed"
)

// ImportJobType represents the type of data being imported
type ImportJobType string

const (
	ImportJobTypeOwners     ImportJobType = "owners"
	ImportJobTypeProperties ImportJobType = "properties"
	ImportJobTypeLeases     ImportJobType = "leases"
)

// ValidationError represents a validation error for a specific record
type ValidationError struct {
	Row     int      `json:"row"`
	Column  string   `json:"column"`
	Value   string   `json:"value"`
	Message string   `json:"message"`
	Errors  []string `json:"errors,omitempty"`
}

// ImportJob represents a CSV import job
// It is an aggregate root that manages domain events for event-driven processing
type ImportJob struct {
	domain.AggregateRoot
	Type              ImportJobType `json:"type"`
	FileName          string        `json:"file_name"`
	TotalRecords      int           `json:"total_records"`
	ProcessedRecords  int           `json:"processed_records"`
	SuccessfulRecords int           `json:"successful_records"`
	FailedRecords     int           `json:"failed_records"`
	// SkippedRecords counts rows that were intentionally not created — an
	// already-imported duplicate (idempotent re-import) or a collision the policy
	// resolved by skipping. These are neither successes (nothing was written) nor
	// failures (nothing went wrong), so they get their own counter; without it a
	// skip had to be tallied as a success, making successful+failed exceed the rows
	// actually persisted.
	SkippedRecords int             `json:"skipped_records"`
	Status         ImportJobStatus `json:"status"`
	// `serializer:json` is required — without it GORM tries to send each
	// ValidationError as a separate SQL placeholder when the slice is non-empty,
	// which choked the disbursement import when 2,281 row-level errors were
	// accumulated by the orchestrator (2026-05-20 KCRA test). The sibling
	// ErrorDetails field below has the same pattern.
	ValidationErrors []ValidationError `json:"validation_errors"`
	ErrorDetails     []string          `json:"error_details,omitempty"` // First N processing errors for debugging
	StartedAt        *time.Time        `json:"started_at,omitempty"`
	CompletedAt      *time.Time        `json:"completed_at,omitempty"`
	Options          domain.JSONMap    `json:"options,omitempty"` // Processing options (e.g., tax_year for tax imports)
}

// TableName overrides the table name
func (ImportJob) TableName() string {
	return "import.import_jobs"
}

// NewImportJob creates a new import job
func NewImportJob(importType ImportJobType, fileName string, totalRecords int, tenantID, createdBy domain.ID) (*ImportJob, error) {
	if importType == "" {
		return nil, domain.NewValidationError("type", "import type is required")
	}

	if fileName == "" {
		return nil, domain.NewValidationError("file_name", "file name is required")
	}

	if totalRecords <= 0 {
		return nil, domain.NewValidationError("total_records", "total records must be greater than 0")
	}

	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if createdBy.IsEmpty() {
		return nil, domain.NewValidationError("created_by", "created_by is required")
	}

	// Validate import type
	// Note: Extended to support new entity types (prospects, renters, lease_onboarding, properties_with_units, legacy_combo)
	validTypes := []ImportJobType{
		ImportJobTypeOwners,
		ImportJobTypeProperties,
		ImportJobTypeLeases,
		ImportJobType("prospects"),               // Rental prospects
		ImportJobType("renters"),                 // Renters/tenants
		ImportJobType("lease_onboarding"),        // Lease with renter creation
		ImportJobType("properties_with_units"),   // Properties with units
		ImportJobType("tax_records"),             // Tax records
		ImportJobType("legacy_combo"),            // Legacy system combo import (owners + properties + leases)
		ImportJobType("documents"),               // ZIP document import with manifest
		ImportJobType("renter_payments"),         // Historical renter payment import
		ImportJobType("renter_payments_invoice"), // Invoice-native renter payments (settle invoices; no rent_payments shadow)
		ImportJobType("owner_disbursements"),     // Historical owner disbursement import
		ImportJobType("expenses"),                // Historical expense bulk import
		ImportJobType("invoices"),                // Standalone invoices import (paid + unpaid/arrears periods)
		ImportJobType("renter_opening_balances"), // Pre-window renter opening balances (arrears invoice / on-ledger credit)
		ImportJobType("owner_opening_balances"),  // Pre-window owner opening balances (owner-account credit/debit)
		ImportJobType("review_items"),            // Statement lines held in the review bucket
		ImportJobType("owner_advances"),          // Historical owner advances (loans and their paybacks)
	}
	isValid := false
	for _, validType := range validTypes {
		if importType == validType {
			isValid = true
			break
		}
	}

	if !isValid {
		return nil, domain.NewValidationError("type", "invalid import type")
	}

	jobID := domain.NewID()
	job := &ImportJob{
		AggregateRoot:     domain.NewAggregateRoot(jobID, tenantID, createdBy),
		Type:              importType,
		FileName:          fileName,
		TotalRecords:      totalRecords,
		ProcessedRecords:  0,
		SuccessfulRecords: 0,
		FailedRecords:     0,
		Status:            ImportJobStatusPending,
		ValidationErrors:  make([]ValidationError, 0),
	}

	// Emit domain event for job creation
	// Note: This event will trigger automatic processing via NATS
	job.AddEvent(&ImportJobCreatedEvent{
		JobID:      jobID,
		TenantID:   tenantID,
		CreatedBy:  createdBy,
		EntityType: EntityType(importType), // Convert ImportJobType to EntityType
		FileID:     domain.NewID(),         // Placeholder - actual file ID should be set by caller
		FileName:   fileName,
		FileSize:   0, // Will be set when file is uploaded
		TotalRows:  totalRecords,
		Status:     ImportStatus(ImportJobStatusPending),
		// Default import options
		SkipDuplicates:  false,
		ContinueOnError: true,
		ValidateOnly:    false,
		CreatedAt:       time.Now(),
	})

	return job, nil
}

// StartValidation marks the job as validating
func (j *ImportJob) StartValidation() {
	j.Status = ImportJobStatusValidating
	j.UpdatedAt = time.Now().UTC()
}

// StartProcessing marks the job as processing
func (j *ImportJob) StartProcessing() error {
	oldStatus := j.Status
	if oldStatus != ImportJobStatusPending && oldStatus != ImportJobStatusValidating {
		return domain.NewBusinessLogicError("invalid_status", "job must be pending or validating to start processing")
	}

	now := time.Now().UTC()
	j.Status = ImportJobStatusProcessing
	j.StartedAt = &now
	j.UpdatedAt = now

	// Emit status changed event
	j.AddEvent(&ImportJobStatusChangedEvent{
		JobID:      j.ID,
		TenantID:   j.TenantID,
		EntityType: EntityType(j.Type),
		OldStatus:  ImportStatus(oldStatus),
		NewStatus:  ImportStatus(ImportJobStatusProcessing),
		Message:    "Import job processing started",
		UpdatedAt:  now,
		// Progress information
		TotalRows:       j.TotalRecords,
		ProcessedRows:   j.ProcessedRecords,
		SuccessCount:    j.SuccessfulRecords,
		FailedCount:     j.FailedRecords,
		ProgressPercent: j.GetProgress(),
	})

	return nil
}

// Complete marks the job as completed
func (j *ImportJob) Complete() {
	oldStatus := j.Status
	now := time.Now().UTC()
	j.Status = ImportJobStatusCompleted
	j.CompletedAt = &now
	j.UpdatedAt = now

	// Calculate duration if job was started
	var duration int64
	if j.StartedAt != nil {
		duration = now.Sub(*j.StartedAt).Milliseconds()
	}

	// Emit status changed event
	j.AddEvent(&ImportJobStatusChangedEvent{
		JobID:           j.ID,
		TenantID:        j.TenantID,
		EntityType:      EntityType(j.Type),
		OldStatus:       ImportStatus(oldStatus),
		NewStatus:       ImportStatus(ImportJobStatusCompleted),
		Message:         "Import job completed successfully",
		UpdatedAt:       now,
		TotalRows:       j.TotalRecords,
		ProcessedRows:   j.ProcessedRecords,
		SuccessCount:    j.SuccessfulRecords,
		FailedCount:     j.FailedRecords,
		SkippedCount:    j.SkippedRecords + (j.TotalRecords - j.ProcessedRecords),
		ProgressPercent: 100.0,
	})

	// Emit job completed event
	j.AddEvent(&ImportJobCompletedEvent{
		JobID:        j.ID,
		TenantID:     j.TenantID,
		EntityType:   EntityType(j.Type),
		Status:       ImportStatus(ImportJobStatusCompleted),
		TotalRows:    j.TotalRecords,
		SuccessCount: j.SuccessfulRecords,
		FailedCount:  j.FailedRecords,
		SkippedCount: j.SkippedRecords + (j.TotalRecords - j.ProcessedRecords),
		Duration:     duration,
		CompletedAt:  now,
	})
}

// Fail marks the job as failed
func (j *ImportJob) Fail() {
	j.FailWithMessage("")
}

// FailWithMessage marks the job as failed with an error message
func (j *ImportJob) FailWithMessage(errorMessage string) {
	oldStatus := j.Status
	now := time.Now().UTC()
	j.Status = ImportJobStatusFailed
	j.CompletedAt = &now
	j.UpdatedAt = now

	// Calculate duration if job was started
	var duration int64
	if j.StartedAt != nil {
		duration = now.Sub(*j.StartedAt).Milliseconds()
	}

	// Emit status changed event
	j.AddEvent(&ImportJobStatusChangedEvent{
		JobID:           j.ID,
		TenantID:        j.TenantID,
		EntityType:      EntityType(j.Type),
		OldStatus:       ImportStatus(oldStatus),
		NewStatus:       ImportStatus(ImportJobStatusFailed),
		Message:         "Import job failed",
		UpdatedAt:       now,
		TotalRows:       j.TotalRecords,
		ProcessedRows:   j.ProcessedRecords,
		SuccessCount:    j.SuccessfulRecords,
		FailedCount:     j.FailedRecords,
		SkippedCount:    j.SkippedRecords + (j.TotalRecords - j.ProcessedRecords),
		ProgressPercent: j.GetProgress(),
	})

	// Emit job completed event (with failed status)
	j.AddEvent(&ImportJobCompletedEvent{
		JobID:        j.ID,
		TenantID:     j.TenantID,
		EntityType:   EntityType(j.Type),
		Status:       ImportStatus(ImportJobStatusFailed),
		TotalRows:    j.TotalRecords,
		SuccessCount: j.SuccessfulRecords,
		FailedCount:  j.FailedRecords,
		SkippedCount: j.SkippedRecords + (j.TotalRecords - j.ProcessedRecords),
		Duration:     duration,
		ErrorMessage: errorMessage,
		CompletedAt:  now,
	})
}

// AddValidationError adds a validation error
func (j *ImportJob) AddValidationError(err ValidationError) {
	j.ValidationErrors = append(j.ValidationErrors, err)
}

// AddValidationErrors adds multiple validation errors
func (j *ImportJob) AddValidationErrors(errors []ValidationError) {
	j.ValidationErrors = append(j.ValidationErrors, errors...)
}

// IncrementProcessed increments the processed record count
func (j *ImportJob) IncrementProcessed() {
	j.ProcessedRecords++
	j.UpdatedAt = time.Now().UTC()
}

// IncrementSuccessful increments the successful record count
func (j *ImportJob) IncrementSuccessful() {
	j.SuccessfulRecords++
	j.UpdatedAt = time.Now().UTC()
}

// IncrementFailed increments the failed record count
func (j *ImportJob) IncrementFailed() {
	j.FailedRecords++
	j.UpdatedAt = time.Now().UTC()
}

// IncrementSkipped increments the skipped record count (rows intentionally not
// created: idempotent duplicates or policy-resolved collisions).
func (j *ImportJob) IncrementSkipped() {
	j.SkippedRecords++
	j.UpdatedAt = time.Now().UTC()
}

// UpdateProgress updates the job progress
func (j *ImportJob) UpdateProgress(processed, successful, failed int) {
	j.ProcessedRecords = processed
	j.SuccessfulRecords = successful
	j.FailedRecords = failed
	j.UpdatedAt = time.Now().UTC()
}

// GetProgress returns the current progress percentage
func (j *ImportJob) GetProgress() float64 {
	if j.TotalRecords == 0 {
		return 0
	}
	return float64(j.ProcessedRecords) / float64(j.TotalRecords) * 100
}

// HasValidationErrors checks if the job has validation errors
func (j *ImportJob) HasValidationErrors() bool {
	return len(j.ValidationErrors) > 0
}

// GetValidationErrorCount returns the number of validation errors
func (j *ImportJob) GetValidationErrorCount() int {
	return len(j.ValidationErrors)
}

// IsCompleted checks if the job is completed
func (j *ImportJob) IsCompleted() bool {
	return j.Status == ImportJobStatusCompleted
}

// IsFailed checks if the job has failed
func (j *ImportJob) IsFailed() bool {
	return j.Status == ImportJobStatusFailed
}

// IsProcessing checks if the job is currently processing
func (j *ImportJob) IsProcessing() bool {
	return j.Status == ImportJobStatusProcessing || j.Status == ImportJobStatusValidating
}

// CanStart checks if the job can be started
func (j *ImportJob) CanStart() bool {
	return j.Status == ImportJobStatusPending
}

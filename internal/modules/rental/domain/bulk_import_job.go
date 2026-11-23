package domain

import (
	"crypto/sha256"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"maagi/internal/shared/domain"
)

// BulkImportJob represents a batch operation for importing multiple records
type BulkImportJob struct {
	domain.AggregateRoot

	// Job Configuration
	JobType     BulkImportJobType `json:"job_type"`
	JobName     string            `json:"job_name"`
	Description *string           `json:"description,omitempty"`

	// File Details
	OriginalFilename *string `json:"original_filename,omitempty"`
	FileSizeBytes    *int64  `json:"file_size_bytes,omitempty"`
	FilePath         *string `json:"file_path,omitempty"` // Storage path for uploaded file
	FileHash         *string `json:"file_hash,omitempty"` // SHA256 hash for integrity

	// Processing Configuration
	BatchSize      int  `json:"batch_size"`
	MaxFailures    int  `json:"max_failures"` // Fail job after this many failures
	SkipDuplicates bool `json:"skip_duplicates"`
	ValidateOnly   bool `json:"validate_only"` // Validation run without changes

	// Processing Counters
	TotalRecords      int `json:"total_records"`
	ProcessedRecords  int `json:"processed_records"`
	SuccessfulRecords int `json:"successful_records"`
	FailedRecords     int `json:"failed_records"`
	SkippedRecords    int `json:"skipped_records"`

	// Status and Timing
	Status      BulkImportStatus `json:"status"`
	StartedAt   *time.Time       `json:"started_at,omitempty"`
	PausedAt    *time.Time       `json:"paused_at,omitempty"`
	ResumedAt   *time.Time       `json:"resumed_at,omitempty"`
	CompletedAt *time.Time       `json:"completed_at,omitempty"`

	// Progress Estimation
	EstimatedCompletion *time.Time     `json:"estimated_completion,omitempty"`
	EstimatedDuration   *time.Duration `json:"estimated_duration,omitempty"`  // nanoseconds
	AverageRecordTime   *time.Duration `json:"average_record_time,omitempty"` // nanoseconds

	// Results and Errors
	ValidationErrors []ValidationError  `json:"validation_errors"`
	ProcessingErrors []ProcessingError  `json:"processing_errors"`
	SummaryStats     ImportSummaryStats `json:"summary_stats"`

	// Output Files
	ResultFilePath  *string `json:"result_file_path,omitempty"`  // Path to results/report file
	ErrorReportPath *string `json:"error_report_path,omitempty"` // Path to detailed error report

	// Cancellation
	CancelledBy        *domain.ID `json:"cancelled_by,omitempty"`
	CancellationReason *string    `json:"cancellation_reason,omitempty"`

	// Metadata and Configuration
	Metadata            map[string]interface{} `json:"metadata"`
	ImportConfiguration ImportConfiguration    `json:"import_configuration"`

	// Quality Control
	QualityChecks       []QualityCheck       `json:"quality_checks"`
	DataTransformations []DataTransformation `json:"data_transformations"`

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// BulkImportJobType represents the type of bulk import operation
type BulkImportJobType string

const (
	JobTypeProspectImport       BulkImportJobType = "prospect_import"        // Importing new prospects
	JobTypeExistingRenterImport BulkImportJobType = "existing_renter_import" // Importing existing renters
	JobTypeProspectStatusUpdate BulkImportJobType = "prospect_status_update" // Bulk status updates
	JobTypeRenterDataMigration  BulkImportJobType = "renter_data_migration"  // Data migration operations
	JobTypeValidationReport     BulkImportJobType = "validation_report"      // Data validation and reconciliation
)

// BulkImportStatus represents the current status of the import job
type BulkImportStatus string

const (
	ImportStatusPending    BulkImportStatus = "pending"    // Job created, not yet started
	ImportStatusProcessing BulkImportStatus = "processing" // Currently processing records
	ImportStatusPaused     BulkImportStatus = "paused"     // Temporarily paused (can be resumed)
	ImportStatusCompleted  BulkImportStatus = "completed"  // Successfully completed
	ImportStatusFailed     BulkImportStatus = "failed"     // Failed with errors
	ImportStatusCancelled  BulkImportStatus = "cancelled"  // Manually cancelled
)

// ValidationError represents an error found during validation
type ValidationError struct {
	RecordIndex  int                    `json:"record_index"`
	FieldName    string                 `json:"field_name"`
	ErrorType    string                 `json:"error_type"` // required, format, range, duplicate
	ErrorMessage string                 `json:"error_message"`
	Value        interface{}            `json:"value,omitempty"`
	Expected     interface{}            `json:"expected,omitempty"`
	Severity     string                 `json:"severity"` // critical, warning, info
	Context      map[string]interface{} `json:"context,omitempty"`
}

// ProcessingError represents an error that occurred during processing
type ProcessingError struct {
	RecordIndex   int                    `json:"record_index"`
	ErrorType     string                 `json:"error_type"`
	ErrorMessage  string                 `json:"error_message"`
	ErrorCode     *string                `json:"error_code,omitempty"`
	StackTrace    *string                `json:"stack_trace,omitempty"`
	Timestamp     time.Time              `json:"timestamp"`
	Retryable     bool                   `json:"retryable"`
	RetryAttempts int                    `json:"retry_attempts"`
	Context       map[string]interface{} `json:"context,omitempty"`
}

// ImportSummaryStats represents summary statistics for the import job
type ImportSummaryStats struct {
	ProcessingStartTime time.Time      `json:"processing_start_time"`
	ProcessingEndTime   *time.Time     `json:"processing_end_time,omitempty"`
	TotalProcessingTime *time.Duration `json:"total_processing_time,omitempty"`
	RecordsPerSecond    float64        `json:"records_per_second"`
	SuccessRate         float64        `json:"success_rate"` // Percentage
	ErrorRate           float64        `json:"error_rate"`   // Percentage

	// Entity creation statistics
	ProspectsCreated      int `json:"prospects_created"`
	RenterProfilesCreated int `json:"renter_profiles_created"`
	UsersCreated          int `json:"users_created"`
	ActivationsCreated    int `json:"activations_created"`

	// Error breakdown
	ErrorsByType  map[string]int `json:"errors_by_type"`
	ErrorsByField map[string]int `json:"errors_by_field"`

	// Quality metrics
	DataQualityScore      float64 `json:"data_quality_score"`
	DuplicateCount        int     `json:"duplicate_count"`
	DataCompletenessScore float64 `json:"data_completeness_score"`

	// Processing metrics
	AverageRecordSize int      `json:"average_record_size"`
	PeakMemoryUsage   *int64   `json:"peak_memory_usage,omitempty"`
	TotalApiCalls     int      `json:"total_api_calls"`
	ApiCallCost       *float64 `json:"api_call_cost,omitempty"`
}

// ImportConfiguration represents configuration for the import job
type ImportConfiguration struct {
	FileFormat string `json:"file_format"` // csv, json, xlsx
	Delimiter  string `json:"delimiter"`   // For CSV files
	HasHeader  bool   `json:"has_header"`
	Encoding   string `json:"encoding"` // utf-8, latin1, etc.

	// Field mapping
	FieldMappings map[string]string      `json:"field_mappings"` // CSV column -> domain field
	DefaultValues map[string]interface{} `json:"default_values"` // Default values for missing fields

	// Validation rules
	RequiredFields  []string               `json:"required_fields"`
	UniqueFields    []string               `json:"unique_fields"`
	ValidationRules map[string]interface{} `json:"validation_rules"`

	// Processing options
	CreateMissingUsers   bool `json:"create_missing_users"`
	SendActivationEmails bool `json:"send_activation_emails"`
	AutoApproveProspects bool `json:"auto_approve_prospects"`

	// Error handling
	ContinueOnError    bool    `json:"continue_on_error"`
	ErrorThresholdPct  float64 `json:"error_threshold_pct"` // Stop if error rate exceeds this
	RetryFailedRecords bool    `json:"retry_failed_records"`
	MaxRetryAttempts   int     `json:"max_retry_attempts"`
}

// QualityCheck represents a data quality check performed during import
type QualityCheck struct {
	CheckType       string                 `json:"check_type"` // completeness, consistency, accuracy, validity
	CheckName       string                 `json:"check_name"`
	Description     string                 `json:"description"`
	Passed          bool                   `json:"passed"`
	Score           float64                `json:"score"` // 0-100
	IssuesFound     int                    `json:"issues_found"`
	RecordsAffected int                    `json:"records_affected"`
	Severity        string                 `json:"severity"` // critical, high, medium, low
	Details         map[string]interface{} `json:"details,omitempty"`
	Recommendations []string               `json:"recommendations,omitempty"`
	PerformedAt     time.Time              `json:"performed_at"`
}

// DataTransformation represents a transformation applied to the data
type DataTransformation struct {
	TransformationType string                 `json:"transformation_type"` // normalize, standardize, clean, enrich
	FieldName          string                 `json:"field_name"`
	Description        string                 `json:"description"`
	RecordsAffected    int                    `json:"records_affected"`
	AppliedAt          time.Time              `json:"applied_at"`
	Configuration      map[string]interface{} `json:"configuration,omitempty"`

	// Before/after examples
	ExampleBefore interface{} `json:"example_before,omitempty"`
	ExampleAfter  interface{} `json:"example_after,omitempty"`
}

// NewBulkImportJob creates a new bulk import job
func NewBulkImportJob(
	jobType BulkImportJobType,
	jobName string,
	config ImportConfiguration,
	tenantID domain.ID,
	createdBy domain.ID,
) (*BulkImportJob, error) {

	if !jobType.IsValid() {
		return nil, fmt.Errorf("invalid job type: %s", jobType)
	}

	if jobName == "" {
		return nil, fmt.Errorf("job name is required")
	}

	job := &BulkImportJob{
		AggregateRoot:       domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		JobType:             jobType,
		JobName:             jobName,
		Status:              ImportStatusPending,
		BatchSize:           config.getDefaultBatchSize(),
		MaxFailures:         10, // Default
		SkipDuplicates:      true,
		ValidateOnly:        false,
		TotalRecords:        0,
		ProcessedRecords:    0,
		SuccessfulRecords:   0,
		FailedRecords:       0,
		SkippedRecords:      0,
		ValidationErrors:    []ValidationError{},
		ProcessingErrors:    []ProcessingError{},
		SummaryStats:        ImportSummaryStats{},
		Metadata:            make(map[string]interface{}),
		ImportConfiguration: config,
		QualityChecks:       []QualityCheck{},
		DataTransformations: []DataTransformation{},
		CreatedBy:           createdBy,
		UpdatedBy:           createdBy,
	}

	return job, nil
}

// SetFileInfo sets file information for the import job
func (bij *BulkImportJob) SetFileInfo(filename string, filePath string, fileSize int64, fileContent io.Reader) error {
	if filename == "" {
		return fmt.Errorf("filename is required")
	}

	if filePath == "" {
		return fmt.Errorf("file path is required")
	}

	// Calculate file hash
	hash := sha256.New()
	if fileContent != nil {
		if _, err := io.Copy(hash, fileContent); err != nil {
			return fmt.Errorf("failed to calculate file hash: %w", err)
		}
	}
	hashString := hex.EncodeToString(hash.Sum(nil))

	bij.OriginalFilename = &filename
	bij.FilePath = &filePath
	bij.FileSizeBytes = &fileSize
	bij.FileHash = &hashString
	bij.UpdatedAt = time.Now()

	return nil
}

// Start begins the import job
func (bij *BulkImportJob) Start(totalRecords int, startedBy domain.ID) error {
	if bij.Status != ImportStatusPending {
		return fmt.Errorf("job must be in pending status to start")
	}

	if totalRecords <= 0 {
		return fmt.Errorf("total records must be greater than 0")
	}

	bij.Status = ImportStatusProcessing
	now := time.Now()
	bij.StartedAt = &now
	bij.TotalRecords = totalRecords
	bij.SummaryStats.ProcessingStartTime = now
	bij.UpdatedBy = startedBy
	bij.UpdatedAt = now

	// Estimate duration based on batch size and job type
	bij.estimateDuration()

	return nil
}

// Pause pauses the import job
func (bij *BulkImportJob) Pause(pausedBy domain.ID) error {
	if bij.Status != ImportStatusProcessing {
		return fmt.Errorf("can only pause jobs that are currently processing")
	}

	bij.Status = ImportStatusPaused
	now := time.Now()
	bij.PausedAt = &now
	bij.UpdatedBy = pausedBy
	bij.UpdatedAt = now

	return nil
}

// Resume resumes a paused import job
func (bij *BulkImportJob) Resume(resumedBy domain.ID) error {
	if bij.Status != ImportStatusPaused {
		return fmt.Errorf("can only resume paused jobs")
	}

	bij.Status = ImportStatusProcessing
	now := time.Now()
	bij.ResumedAt = &now
	bij.UpdatedBy = resumedBy
	bij.UpdatedAt = now

	// Recalculate estimated completion
	bij.updateProgressEstimates()

	return nil
}

// RecordProcessed updates counters when a record is processed
func (bij *BulkImportJob) RecordProcessed(success bool, skipped bool) {
	bij.ProcessedRecords++

	if skipped {
		bij.SkippedRecords++
	} else if success {
		bij.SuccessfulRecords++
	} else {
		bij.FailedRecords++
	}

	bij.UpdatedAt = time.Now()

	// Update progress estimates
	bij.updateProgressEstimates()

	// Check for automatic completion
	if bij.isComplete() {
		bij.complete()
	}

	// Check for failure threshold
	if bij.shouldFailDueToErrors() {
		bij.failDueToErrors()
	}
}

// AddValidationError adds a validation error
func (bij *BulkImportJob) AddValidationError(recordIndex int, fieldName, errorType, errorMessage string, value, expected interface{}, severity string, context map[string]interface{}) {
	error := ValidationError{
		RecordIndex:  recordIndex,
		FieldName:    fieldName,
		ErrorType:    errorType,
		ErrorMessage: errorMessage,
		Value:        value,
		Expected:     expected,
		Severity:     severity,
		Context:      context,
	}

	bij.ValidationErrors = append(bij.ValidationErrors, error)
}

// AddProcessingError adds a processing error
func (bij *BulkImportJob) AddProcessingError(recordIndex int, errorType, errorMessage string, retryable bool, context map[string]interface{}) {
	error := ProcessingError{
		RecordIndex:   recordIndex,
		ErrorType:     errorType,
		ErrorMessage:  errorMessage,
		Timestamp:     time.Now(),
		Retryable:     retryable,
		RetryAttempts: 0,
		Context:       context,
	}

	bij.ProcessingErrors = append(bij.ProcessingErrors, error)
}

// Cancel cancels the import job
func (bij *BulkImportJob) Cancel(reason string, cancelledBy domain.ID) error {
	if bij.Status == ImportStatusCompleted {
		return fmt.Errorf("cannot cancel completed job")
	}

	if bij.Status == ImportStatusCancelled {
		return fmt.Errorf("job is already cancelled")
	}

	bij.Status = ImportStatusCancelled
	bij.CancelledBy = &cancelledBy
	bij.CancellationReason = &reason
	now := time.Now()
	bij.CompletedAt = &now
	bij.UpdatedBy = cancelledBy
	bij.UpdatedAt = now

	bij.finalizeSummaryStats()

	return nil
}

// Fail marks the job as failed
func (bij *BulkImportJob) Fail(reason string, failedBy domain.ID) error {
	if bij.Status == ImportStatusCompleted {
		return fmt.Errorf("cannot fail completed job")
	}

	bij.Status = ImportStatusFailed
	now := time.Now()
	bij.CompletedAt = &now
	bij.UpdatedBy = failedBy
	bij.UpdatedAt = now

	// Add the failure reason as a processing error
	bij.AddProcessingError(-1, "job_failure", reason, false, map[string]interface{}{
		"failed_by": failedBy.String(),
		"failed_at": now.Format(time.RFC3339),
	})

	bij.finalizeSummaryStats()

	return nil
}

// AddQualityCheck adds a quality check result
func (bij *BulkImportJob) AddQualityCheck(checkType, checkName, description string, passed bool, score float64, issuesFound, recordsAffected int, severity string, details map[string]interface{}, recommendations []string) {
	check := QualityCheck{
		CheckType:       checkType,
		CheckName:       checkName,
		Description:     description,
		Passed:          passed,
		Score:           score,
		IssuesFound:     issuesFound,
		RecordsAffected: recordsAffected,
		Severity:        severity,
		Details:         details,
		Recommendations: recommendations,
		PerformedAt:     time.Now(),
	}

	bij.QualityChecks = append(bij.QualityChecks, check)
}

// AddDataTransformation records a data transformation
func (bij *BulkImportJob) AddDataTransformation(transformationType, fieldName, description string, recordsAffected int, config map[string]interface{}, exampleBefore, exampleAfter interface{}) {
	transformation := DataTransformation{
		TransformationType: transformationType,
		FieldName:          fieldName,
		Description:        description,
		RecordsAffected:    recordsAffected,
		AppliedAt:          time.Now(),
		Configuration:      config,
		ExampleBefore:      exampleBefore,
		ExampleAfter:       exampleAfter,
	}

	bij.DataTransformations = append(bij.DataTransformations, transformation)
}

// GetProgress returns the current progress percentage
func (bij *BulkImportJob) GetProgress() float64 {
	if bij.TotalRecords == 0 {
		return 0
	}
	return float64(bij.ProcessedRecords) / float64(bij.TotalRecords) * 100
}

// GetSuccessRate returns the current success rate percentage
func (bij *BulkImportJob) GetSuccessRate() float64 {
	if bij.ProcessedRecords == 0 {
		return 0
	}
	return float64(bij.SuccessfulRecords) / float64(bij.ProcessedRecords) * 100
}

// GetErrorRate returns the current error rate percentage
func (bij *BulkImportJob) GetErrorRate() float64 {
	if bij.ProcessedRecords == 0 {
		return 0
	}
	return float64(bij.FailedRecords) / float64(bij.ProcessedRecords) * 100
}

// IsCompleted checks if the job is completed
func (bij *BulkImportJob) IsCompleted() bool {
	return bij.Status == ImportStatusCompleted
}

// IsFailed checks if the job has failed
func (bij *BulkImportJob) IsFailed() bool {
	return bij.Status == ImportStatusFailed
}

// IsActive checks if the job is currently active (processing or paused)
func (bij *BulkImportJob) IsActive() bool {
	return bij.Status == ImportStatusProcessing || bij.Status == ImportStatusPaused
}

// GetRemainingRecords returns the number of records left to process
func (bij *BulkImportJob) GetRemainingRecords() int {
	remaining := bij.TotalRecords - bij.ProcessedRecords
	if remaining < 0 {
		return 0
	}
	return remaining
}

// GetEstimatedTimeRemaining returns the estimated time until completion
func (bij *BulkImportJob) GetEstimatedTimeRemaining() *time.Duration {
	if bij.EstimatedCompletion == nil {
		return nil
	}

	timeRemaining := time.Until(*bij.EstimatedCompletion)
	if timeRemaining < 0 {
		return nil
	}

	return &timeRemaining
}

// GetCriticalErrors returns validation and processing errors with critical severity
func (bij *BulkImportJob) GetCriticalErrors() ([]ValidationError, []ProcessingError) {
	var criticalValidationErrors []ValidationError
	var criticalProcessingErrors []ProcessingError

	for _, err := range bij.ValidationErrors {
		if err.Severity == "critical" {
			criticalValidationErrors = append(criticalValidationErrors, err)
		}
	}

	for _, err := range bij.ProcessingErrors {
		if !err.Retryable {
			criticalProcessingErrors = append(criticalProcessingErrors, err)
		}
	}

	return criticalValidationErrors, criticalProcessingErrors
}

// GetQualityScore returns the overall data quality score
func (bij *BulkImportJob) GetQualityScore() float64 {
	if len(bij.QualityChecks) == 0 {
		return 0
	}

	var totalScore float64
	for _, check := range bij.QualityChecks {
		totalScore += check.Score
	}

	return totalScore / float64(len(bij.QualityChecks))
}

// Private methods

// isComplete checks if the job processing is complete
func (bij *BulkImportJob) isComplete() bool {
	return bij.ProcessedRecords >= bij.TotalRecords
}

// complete marks the job as completed
func (bij *BulkImportJob) complete() {
	bij.Status = ImportStatusCompleted
	now := time.Now()
	bij.CompletedAt = &now
	bij.UpdatedAt = now

	bij.finalizeSummaryStats()
}

// shouldFailDueToErrors checks if the job should fail due to too many errors
func (bij *BulkImportJob) shouldFailDueToErrors() bool {
	if bij.ImportConfiguration.ErrorThresholdPct <= 0 {
		return false
	}

	if bij.ProcessedRecords < 10 { // Don't fail too early
		return false
	}

	errorRate := bij.GetErrorRate()
	return errorRate > bij.ImportConfiguration.ErrorThresholdPct
}

// failDueToErrors fails the job due to excessive errors
func (bij *BulkImportJob) failDueToErrors() {
	bij.Status = ImportStatusFailed
	now := time.Now()
	bij.CompletedAt = &now

	bij.AddProcessingError(-1, "error_threshold_exceeded",
		fmt.Sprintf("Error rate %.2f%% exceeded threshold %.2f%%", bij.GetErrorRate(), bij.ImportConfiguration.ErrorThresholdPct),
		false, map[string]interface{}{
			"error_rate": bij.GetErrorRate(),
			"threshold":  bij.ImportConfiguration.ErrorThresholdPct,
		})

	bij.finalizeSummaryStats()
}

// updateProgressEstimates updates progress and time estimates
func (bij *BulkImportJob) updateProgressEstimates() {
	if bij.StartedAt == nil || bij.ProcessedRecords <= 0 {
		return
	}

	// Calculate average time per record
	elapsed := time.Since(*bij.StartedAt)
	avgTime := elapsed / time.Duration(bij.ProcessedRecords)
	bij.AverageRecordTime = &avgTime

	// Estimate completion time
	remaining := bij.GetRemainingRecords()
	if remaining > 0 {
		estimatedTimeRemaining := avgTime * time.Duration(remaining)
		estimatedCompletion := time.Now().Add(estimatedTimeRemaining)
		bij.EstimatedCompletion = &estimatedCompletion
	}

	// Update summary stats
	bij.SummaryStats.RecordsPerSecond = float64(bij.ProcessedRecords) / elapsed.Seconds()
	bij.SummaryStats.SuccessRate = bij.GetSuccessRate()
	bij.SummaryStats.ErrorRate = bij.GetErrorRate()
}

// estimateDuration estimates total job duration based on job type and records
func (bij *BulkImportJob) estimateDuration() {
	// Base time per record by job type (in milliseconds)
	baseTimeMs := map[BulkImportJobType]int{
		JobTypeProspectImport:       100, // 100ms per prospect
		JobTypeExistingRenterImport: 150, // 150ms per renter
		JobTypeProspectStatusUpdate: 50,  // 50ms per update
		JobTypeRenterDataMigration:  200, // 200ms per migration
		JobTypeValidationReport:     25,  // 25ms per validation
	}

	timePerRecord, exists := baseTimeMs[bij.JobType]
	if !exists {
		timePerRecord = 100 // Default
	}

	totalDuration := time.Duration(bij.TotalRecords*timePerRecord) * time.Millisecond
	bij.EstimatedDuration = &totalDuration

	if bij.StartedAt != nil {
		estimatedCompletion := bij.StartedAt.Add(totalDuration)
		bij.EstimatedCompletion = &estimatedCompletion
	}
}

// finalizeSummaryStats finalizes summary statistics when job completes
func (bij *BulkImportJob) finalizeSummaryStats() {
	now := time.Now()
	bij.SummaryStats.ProcessingEndTime = &now

	if bij.StartedAt != nil {
		totalTime := now.Sub(*bij.StartedAt)
		bij.SummaryStats.TotalProcessingTime = &totalTime

		if totalTime.Seconds() > 0 {
			bij.SummaryStats.RecordsPerSecond = float64(bij.ProcessedRecords) / totalTime.Seconds()
		}
	}

	bij.SummaryStats.SuccessRate = bij.GetSuccessRate()
	bij.SummaryStats.ErrorRate = bij.GetErrorRate()
	bij.SummaryStats.DataQualityScore = bij.GetQualityScore()

	// Count errors by type
	bij.SummaryStats.ErrorsByType = make(map[string]int)
	for _, err := range bij.ProcessingErrors {
		bij.SummaryStats.ErrorsByType[err.ErrorType]++
	}

	// Count errors by field
	bij.SummaryStats.ErrorsByField = make(map[string]int)
	for _, err := range bij.ValidationErrors {
		bij.SummaryStats.ErrorsByField[err.FieldName]++
	}
}

// Helper methods for ImportConfiguration
func (ic ImportConfiguration) getDefaultBatchSize() int {
	if ic.FileFormat == "csv" {
		return 100
	} else if ic.FileFormat == "json" {
		return 50
	} else if ic.FileFormat == "xlsx" {
		return 25
	}
	return 100 // Default
}

// Validation methods
func (bijt BulkImportJobType) IsValid() bool {
	switch bijt {
	case JobTypeProspectImport, JobTypeExistingRenterImport, JobTypeProspectStatusUpdate,
		JobTypeRenterDataMigration, JobTypeValidationReport:
		return true
	}
	return false
}

func (bis BulkImportStatus) IsValid() bool {
	switch bis {
	case ImportStatusPending, ImportStatusProcessing, ImportStatusPaused,
		ImportStatusCompleted, ImportStatusFailed, ImportStatusCancelled:
		return true
	}
	return false
}

// String methods
func (bijt BulkImportJobType) String() string {
	return string(bijt)
}

func (bis BulkImportStatus) String() string {
	return string(bis)
}

// Database interface implementations
func (bijt BulkImportJobType) Value() (driver.Value, error) {
	return string(bijt), nil
}

func (bijt *BulkImportJobType) Scan(value interface{}) error {
	if value == nil {
		*bijt = JobTypeProspectImport
		return nil
	}

	switch s := value.(type) {
	case string:
		*bijt = BulkImportJobType(s)
	case []byte:
		*bijt = BulkImportJobType(s)
	default:
		return fmt.Errorf("cannot scan %T into BulkImportJobType", value)
	}

	return nil
}

func (bis BulkImportStatus) Value() (driver.Value, error) {
	return string(bis), nil
}

func (bis *BulkImportStatus) Scan(value interface{}) error {
	if value == nil {
		*bis = ImportStatusPending
		return nil
	}

	switch s := value.(type) {
	case string:
		*bis = BulkImportStatus(s)
	case []byte:
		*bis = BulkImportStatus(s)
	default:
		return fmt.Errorf("cannot scan %T into BulkImportStatus", value)
	}

	return nil
}

// JSONB implementations for complex types
func (iss *ImportSummaryStats) Scan(value interface{}) error {
	return scanJSONValue(value, iss)
}

func (iss ImportSummaryStats) Value() (driver.Value, error) {
	return json.Marshal(iss)
}

func (ic *ImportConfiguration) Scan(value interface{}) error {
	return scanJSONValue(value, ic)
}

func (ic ImportConfiguration) Value() (driver.Value, error) {
	return json.Marshal(ic)
}

// Table name for GORM
func (BulkImportJob) TableName() string {
	return "rental.bulk_import_jobs"
}

// Summary methods for reporting
func (bij *BulkImportJob) GetJobSummary() map[string]interface{} {
	summary := map[string]interface{}{
		"id":                 bij.ID.String(),
		"job_type":           bij.JobType.String(),
		"job_name":           bij.JobName,
		"status":             bij.Status.String(),
		"created_at":         bij.CreatedAt.Format(time.RFC3339),
		"total_records":      bij.TotalRecords,
		"processed_records":  bij.ProcessedRecords,
		"successful_records": bij.SuccessfulRecords,
		"failed_records":     bij.FailedRecords,
		"skipped_records":    bij.SkippedRecords,
		"progress_pct":       bij.GetProgress(),
		"success_rate_pct":   bij.GetSuccessRate(),
		"error_rate_pct":     bij.GetErrorRate(),
		"quality_score":      bij.GetQualityScore(),
		"validation_errors":  len(bij.ValidationErrors),
		"processing_errors":  len(bij.ProcessingErrors),
		"quality_checks":     len(bij.QualityChecks),
		"transformations":    len(bij.DataTransformations),
	}

	if bij.StartedAt != nil {
		summary["started_at"] = bij.StartedAt.Format(time.RFC3339)
	}

	if bij.CompletedAt != nil {
		summary["completed_at"] = bij.CompletedAt.Format(time.RFC3339)
		if bij.StartedAt != nil {
			summary["total_duration"] = bij.CompletedAt.Sub(*bij.StartedAt).String()
		}
	}

	if bij.EstimatedCompletion != nil && !bij.IsCompleted() {
		summary["estimated_completion"] = bij.EstimatedCompletion.Format(time.RFC3339)
		if remaining := bij.GetEstimatedTimeRemaining(); remaining != nil {
			summary["estimated_time_remaining"] = remaining.String()
		}
	}

	if bij.OriginalFilename != nil {
		summary["original_filename"] = *bij.OriginalFilename
	}

	if bij.FileSizeBytes != nil {
		summary["file_size_bytes"] = *bij.FileSizeBytes
	}

	return summary
}

// GetDetailedReport returns a detailed report of the job
func (bij *BulkImportJob) GetDetailedReport() map[string]interface{} {
	report := bij.GetJobSummary()

	// Add detailed error information
	criticalValidationErrors, criticalProcessingErrors := bij.GetCriticalErrors()
	report["critical_validation_errors"] = len(criticalValidationErrors)
	report["critical_processing_errors"] = len(criticalProcessingErrors)

	// Add quality check summary
	qualityCheckSummary := make(map[string]interface{})
	passedChecks := 0
	for _, check := range bij.QualityChecks {
		if check.Passed {
			passedChecks++
		}
	}
	qualityCheckSummary["total_checks"] = len(bij.QualityChecks)
	qualityCheckSummary["passed_checks"] = passedChecks
	qualityCheckSummary["failed_checks"] = len(bij.QualityChecks) - passedChecks
	report["quality_check_summary"] = qualityCheckSummary

	// Add transformation summary
	transformationSummary := make(map[string]int)
	for _, transform := range bij.DataTransformations {
		transformationSummary[transform.TransformationType]++
	}
	report["transformation_summary"] = transformationSummary

	// Add performance metrics
	if bij.SummaryStats.RecordsPerSecond > 0 {
		report["records_per_second"] = bij.SummaryStats.RecordsPerSecond
	}

	if bij.AverageRecordTime != nil {
		report["average_record_time_ms"] = float64(bij.AverageRecordTime.Nanoseconds()) / 1000000
	}

	return report
}

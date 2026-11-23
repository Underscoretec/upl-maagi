package scheduling

import (
	"encoding/json"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ExecutionStatus defines the status of a schedule execution
type ExecutionStatus string

const (
	ExecutionStatusTriggered  ExecutionStatus = "triggered"
	ExecutionStatusProcessing ExecutionStatus = "processing"
	ExecutionStatusCompleted  ExecutionStatus = "completed"
	ExecutionStatusFailed     ExecutionStatus = "failed"
)

// ScheduleExecution represents a single execution instance of a tenant schedule.
// It tracks the execution lifecycle, progress, and errors.
//
// Lifecycle: triggered → processing → completed/failed
type ScheduleExecution struct {
	// Primary key
	ID sharedDomain.ID `json:"id"`

	// Schedule reference
	TenantScheduleID sharedDomain.ID `json:"tenant_schedule_id"`

	// Execution metadata
	ExecutedAt  time.Time  `json:"executed_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	DurationMs  *int       `json:"duration_ms,omitempty"` // Duration in milliseconds

	// Status (pattern from import_jobs)
	Status ExecutionStatus `json:"status"`

	// Progress tracking (pattern from import_jobs)
	ItemsProcessed  int `json:"items_processed"`
	ItemsSuccessful int `json:"items_successful"`
	ItemsFailed     int `json:"items_failed"`

	// Error tracking (pattern from import_jobs validation_errors)
	ErrorMessage    string          `json:"error_message,omitempty"`
	ExecutionErrors json.RawMessage `json:"execution_errors"` // Array of error objects

	// Event reference
	EventID   *sharedDomain.ID `json:"event_id,omitempty"`
	EventType string           `json:"event_type,omitempty"`

	// Metadata
	Metadata json.RawMessage `json:"metadata"`
}

// ExecutionError represents a single error that occurred during execution
type ExecutionError struct {
	ItemID    string `json:"item_id,omitempty"`   // ID of the item that failed (e.g., renter_id, property_id)
	ItemType  string `json:"item_type,omitempty"` // Type of item (e.g., "renter", "property")
	Error     string `json:"error"`               // Error message
	Channel   string `json:"channel,omitempty"`   // Channel where error occurred (e.g., "email", "sms")
	Timestamp string `json:"timestamp"`           // ISO 8601 timestamp
	Retryable bool   `json:"retryable,omitempty"` // Whether the error is retryable
}

// NewScheduleExecution creates a new schedule execution record
func NewScheduleExecution(
	tenantScheduleID sharedDomain.ID,
	eventID *sharedDomain.ID,
	eventType string,
) *ScheduleExecution {
	return &ScheduleExecution{
		ID:               sharedDomain.NewID(),
		TenantScheduleID: tenantScheduleID,
		ExecutedAt:       time.Now().UTC(),
		Status:           ExecutionStatusTriggered,
		ItemsProcessed:   0,
		ItemsSuccessful:  0,
		ItemsFailed:      0,
		ExecutionErrors:  json.RawMessage("[]"),
		EventID:          eventID,
		EventType:        eventType,
		Metadata:         json.RawMessage("{}"),
	}
}

// TableName returns the table name for GORM
func (ScheduleExecution) TableName() string {
	return "messaging.schedule_execution_history"
}

// ============================================================================
// Validation Methods
// ============================================================================

// IsValid validates the schedule execution
func (se *ScheduleExecution) IsValid() error {
	if !se.IsValidStatus() {
		return sharedDomain.NewDomainError("invalid_status", fmt.Sprintf("Invalid status: %s", se.Status))
	}

	// Validate counters are non-negative
	if se.ItemsProcessed < 0 || se.ItemsSuccessful < 0 || se.ItemsFailed < 0 {
		return sharedDomain.NewDomainError("invalid_counters", "Item counters cannot be negative")
	}

	// Validate counter integrity
	if se.ItemsProcessed < (se.ItemsSuccessful + se.ItemsFailed) {
		return sharedDomain.NewDomainError("invalid_counters", "Items processed must be >= (successful + failed)")
	}

	// Validate completion time if status is completed or failed
	if (se.Status == ExecutionStatusCompleted || se.Status == ExecutionStatusFailed) && se.CompletedAt == nil {
		return sharedDomain.NewDomainError("missing_completion_time", "Completion time required for completed/failed executions")
	}

	// Validate completed_at is after executed_at
	if se.CompletedAt != nil && se.CompletedAt.Before(se.ExecutedAt) {
		return sharedDomain.NewDomainError("invalid_timestamps", "Completion time cannot be before execution time")
	}

	return nil
}

// IsValidStatus checks if the status is one of the allowed values
func (se *ScheduleExecution) IsValidStatus() bool {
	validStatuses := map[ExecutionStatus]bool{
		ExecutionStatusTriggered:  true,
		ExecutionStatusProcessing: true,
		ExecutionStatusCompleted:  true,
		ExecutionStatusFailed:     true,
	}

	return validStatuses[se.Status]
}

// ============================================================================
// Lifecycle Methods
// ============================================================================

// StartProcessing marks the execution as processing
func (se *ScheduleExecution) StartProcessing() error {
	if se.Status != ExecutionStatusTriggered {
		return sharedDomain.NewDomainError("invalid_transition",
			fmt.Sprintf("Can only start processing from triggered state (current: %s)", se.Status))
	}

	se.Status = ExecutionStatusProcessing
	return nil
}

// Complete marks the execution as completed successfully
func (se *ScheduleExecution) Complete() error {
	if se.Status == ExecutionStatusCompleted {
		return sharedDomain.NewDomainError("already_completed", "Execution is already completed")
	}

	if se.Status == ExecutionStatusFailed {
		return sharedDomain.NewDomainError("invalid_transition", "Cannot complete a failed execution")
	}

	now := time.Now().UTC()
	se.Status = ExecutionStatusCompleted
	se.CompletedAt = &now
	se.DurationMs = se.calculateDuration()

	return nil
}

// Fail marks the execution as failed
func (se *ScheduleExecution) Fail(errorMsg string) error {
	if se.Status == ExecutionStatusCompleted {
		return sharedDomain.NewDomainError("invalid_transition", "Cannot fail a completed execution")
	}

	if se.Status == ExecutionStatusFailed {
		return sharedDomain.NewDomainError("already_failed", "Execution is already failed")
	}

	now := time.Now().UTC()
	se.Status = ExecutionStatusFailed
	se.ErrorMessage = errorMsg
	se.CompletedAt = &now
	se.DurationMs = se.calculateDuration()

	return nil
}

// calculateDuration calculates the duration in milliseconds
func (se *ScheduleExecution) calculateDuration() *int {
	if se.CompletedAt == nil {
		return nil
	}

	duration := se.CompletedAt.Sub(se.ExecutedAt)
	durationMs := int(duration.Milliseconds())
	return &durationMs
}

// ============================================================================
// Progress Tracking Methods
// ============================================================================

// IncrementProcessed increments the processed counter
func (se *ScheduleExecution) IncrementProcessed() {
	se.ItemsProcessed++
}

// IncrementSuccessful increments both processed and successful counters
func (se *ScheduleExecution) IncrementSuccessful() {
	se.ItemsProcessed++
	se.ItemsSuccessful++
}

// IncrementFailed increments both processed and failed counters
func (se *ScheduleExecution) IncrementFailed() {
	se.ItemsProcessed++
	se.ItemsFailed++
}

// UpdateProgress updates the progress counters directly
func (se *ScheduleExecution) UpdateProgress(processed, successful, failed int) error {
	if processed < 0 || successful < 0 || failed < 0 {
		return sharedDomain.NewDomainError("invalid_counters", "Counters cannot be negative")
	}

	if processed < (successful + failed) {
		return sharedDomain.NewDomainError("invalid_counters", "Processed must be >= (successful + failed)")
	}

	se.ItemsProcessed = processed
	se.ItemsSuccessful = successful
	se.ItemsFailed = failed

	return nil
}

// GetProgress calculates the execution progress percentage
func (se *ScheduleExecution) GetProgress(totalExpected int) float64 {
	if totalExpected == 0 {
		return 100.0 // No items to process
	}

	return (float64(se.ItemsProcessed) / float64(totalExpected)) * 100.0
}

// GetSuccessRate calculates the success rate percentage
func (se *ScheduleExecution) GetSuccessRate() float64 {
	if se.ItemsProcessed == 0 {
		return 0.0
	}

	return (float64(se.ItemsSuccessful) / float64(se.ItemsProcessed)) * 100.0
}

// GetFailureRate calculates the failure rate percentage
func (se *ScheduleExecution) GetFailureRate() float64 {
	if se.ItemsProcessed == 0 {
		return 0.0
	}

	return (float64(se.ItemsFailed) / float64(se.ItemsProcessed)) * 100.0
}

// ============================================================================
// Error Tracking Methods
// ============================================================================

// AddError adds an error to the execution errors array
func (se *ScheduleExecution) AddError(err ExecutionError) error {
	// Set timestamp if not provided
	if err.Timestamp == "" {
		err.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}

	errors, parseErr := se.GetErrors()
	if parseErr != nil {
		return parseErr
	}

	errors = append(errors, err)

	errorsJSON, marshalErr := json.Marshal(errors)
	if marshalErr != nil {
		return sharedDomain.NewDomainError("serialization_error", "Failed to serialize execution errors")
	}

	se.ExecutionErrors = json.RawMessage(errorsJSON)
	return nil
}

// GetErrors returns the execution errors as a slice
func (se *ScheduleExecution) GetErrors() ([]ExecutionError, error) {
	var errors []ExecutionError

	if len(se.ExecutionErrors) == 0 || string(se.ExecutionErrors) == "[]" {
		return []ExecutionError{}, nil
	}

	err := json.Unmarshal(se.ExecutionErrors, &errors)
	if err != nil {
		return nil, sharedDomain.NewDomainError("parse_error", "Failed to parse execution errors")
	}

	return errors, nil
}

// GetErrorCount returns the number of errors
func (se *ScheduleExecution) GetErrorCount() int {
	errors, err := se.GetErrors()
	if err != nil {
		return 0
	}

	return len(errors)
}

// HasErrors checks if there are any errors
func (se *ScheduleExecution) HasErrors() bool {
	return se.ItemsFailed > 0 || se.ErrorMessage != ""
}

// GetRetryableErrors returns only the errors that are retryable
func (se *ScheduleExecution) GetRetryableErrors() ([]ExecutionError, error) {
	errors, err := se.GetErrors()
	if err != nil {
		return nil, err
	}

	retryable := []ExecutionError{}
	for _, e := range errors {
		if e.Retryable {
			retryable = append(retryable, e)
		}
	}

	return retryable, nil
}

// ============================================================================
// Metadata Methods
// ============================================================================

// GetMetadata returns the metadata as a map
func (se *ScheduleExecution) GetMetadata() (map[string]interface{}, error) {
	var metadata map[string]interface{}

	if len(se.Metadata) == 0 || string(se.Metadata) == "{}" {
		return make(map[string]interface{}), nil
	}

	err := json.Unmarshal(se.Metadata, &metadata)
	if err != nil {
		return nil, sharedDomain.NewDomainError("parse_error", "Failed to parse metadata")
	}

	return metadata, nil
}

// SetMetadata sets the metadata
func (se *ScheduleExecution) SetMetadata(metadata map[string]interface{}) error {
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return sharedDomain.NewDomainError("serialization_error", "Failed to serialize metadata")
	}

	se.Metadata = json.RawMessage(metadataJSON)
	return nil
}

// UpdateMetadata updates specific fields in the metadata
func (se *ScheduleExecution) UpdateMetadata(updates map[string]interface{}) error {
	metadata, err := se.GetMetadata()
	if err != nil {
		return err
	}

	// Merge updates into existing metadata
	for key, value := range updates {
		metadata[key] = value
	}

	return se.SetMetadata(metadata)
}

// ============================================================================
// Query Helper Methods
// ============================================================================

// IsCompleted checks if the execution has completed (successfully or failed)
func (se *ScheduleExecution) IsCompleted() bool {
	return se.Status == ExecutionStatusCompleted || se.Status == ExecutionStatusFailed
}

// IsSuccessful checks if the execution completed successfully
func (se *ScheduleExecution) IsSuccessful() bool {
	return se.Status == ExecutionStatusCompleted
}

// IsFailed checks if the execution failed
func (se *ScheduleExecution) IsFailed() bool {
	return se.Status == ExecutionStatusFailed
}

// IsProcessing checks if the execution is currently processing
func (se *ScheduleExecution) IsProcessing() bool {
	return se.Status == ExecutionStatusProcessing
}

// GetDuration returns the execution duration in milliseconds
func (se *ScheduleExecution) GetDuration() int {
	if se.DurationMs != nil {
		return *se.DurationMs
	}

	// If not completed yet, calculate current duration
	if se.CompletedAt == nil {
		duration := time.Since(se.ExecutedAt)
		return int(duration.Milliseconds())
	}

	return 0
}

// GetDurationFormatted returns the duration in human-readable format
func (se *ScheduleExecution) GetDurationFormatted() string {
	durationMs := se.GetDuration()
	duration := time.Duration(durationMs) * time.Millisecond

	if duration < time.Second {
		return fmt.Sprintf("%dms", durationMs)
	}

	if duration < time.Minute {
		return fmt.Sprintf("%.1fs", duration.Seconds())
	}

	return fmt.Sprintf("%.1fm", duration.Minutes())
}

// ============================================================================
// Helper Functions
// ============================================================================

// ParseExecutionStatus parses a string into ExecutionStatus
func ParseExecutionStatus(status string) (ExecutionStatus, error) {
	switch status {
	case "triggered":
		return ExecutionStatusTriggered, nil
	case "processing":
		return ExecutionStatusProcessing, nil
	case "completed":
		return ExecutionStatusCompleted, nil
	case "failed":
		return ExecutionStatusFailed, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_status",
			fmt.Sprintf("Invalid execution status: %s", status))
	}
}

// NewExecutionError creates a new execution error
func NewExecutionError(itemID, itemType, errorMsg, channel string, retryable bool) ExecutionError {
	return ExecutionError{
		ItemID:    itemID,
		ItemType:  itemType,
		Error:     errorMsg,
		Channel:   channel,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Retryable: retryable,
	}
}

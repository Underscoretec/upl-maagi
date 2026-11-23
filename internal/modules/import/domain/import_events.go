package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// ImportJobCreatedEvent is published when a new import job is created
// This event triggers automatic processing via NATS
type ImportJobCreatedEvent struct {
	JobID           domain.ID  `json:"job_id"`
	TenantID        domain.ID  `json:"tenant_id"`
	CreatedBy       domain.ID  `json:"created_by"`
	EntityType      EntityType `json:"entity_type"` // prospects, owners, properties, renters
	FileID          domain.ID  `json:"file_id"`     // Reference to uploaded file
	FileName        string     `json:"file_name"`
	FileSize        int64      `json:"file_size"`
	TotalRows       int        `json:"total_rows"`
	Status          ImportStatus `json:"status"` // Should be "pending"

	// Import options
	SkipDuplicates  bool `json:"skip_duplicates"`
	ContinueOnError bool `json:"continue_on_error"`
	ValidateOnly    bool `json:"validate_only"`

	CreatedAt time.Time `json:"created_at"`
}

// EventName returns the event name for NATS routing
func (e ImportJobCreatedEvent) EventName() string {
	return "import.job.created"
}

// AggregateID returns the job ID as string
func (e ImportJobCreatedEvent) AggregateID() string {
	return e.JobID.String()
}

// EventVersion returns the event schema version
func (e ImportJobCreatedEvent) EventVersion() int {
	return 1
}

// OccurredAt returns when the event occurred
func (e ImportJobCreatedEvent) OccurredAt() time.Time {
	return e.CreatedAt
}

// DomainEvent interface implementation for full event bus compatibility
func (e ImportJobCreatedEvent) GetEventID() domain.ID {
	return domain.NewID() // Generate new ID each time
}

func (e ImportJobCreatedEvent) GetEventType() string {
	return "import.job.created"
}

func (e ImportJobCreatedEvent) GetAggregateID() domain.ID {
	return e.JobID
}

func (e ImportJobCreatedEvent) GetAggregateType() string {
	return "import_job"
}

func (e ImportJobCreatedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

func (e ImportJobCreatedEvent) GetUserID() domain.ID {
	return e.CreatedBy
}

func (e ImportJobCreatedEvent) GetTenantID() domain.ID {
	return e.TenantID
}

func (e ImportJobCreatedEvent) GetPayload() interface{} {
	return e
}

// ImportJobStatusChangedEvent is published when a job's status changes
type ImportJobStatusChangedEvent struct {
	JobID      domain.ID    `json:"job_id"`
	TenantID   domain.ID    `json:"tenant_id"`
	EntityType EntityType   `json:"entity_type"` // Entity type for frontend filtering
	OldStatus  ImportStatus `json:"old_status"`
	NewStatus  ImportStatus `json:"new_status"`
	Message    string       `json:"message,omitempty"`
	UpdatedBy  *domain.ID   `json:"updated_by,omitempty"`
	UpdatedAt  time.Time    `json:"updated_at"`

	// Progress information
	TotalRows        int     `json:"total_rows,omitempty"`
	ProcessedRows    int     `json:"processed_rows,omitempty"`
	SuccessCount     int     `json:"success_count,omitempty"`
	FailedCount      int     `json:"failed_count,omitempty"`
	SkippedCount     int     `json:"skipped_count,omitempty"`
	ProgressPercent  float64 `json:"progress_percent,omitempty"`
}

func (e ImportJobStatusChangedEvent) EventName() string {
	return "import.job.status_changed"
}

func (e ImportJobStatusChangedEvent) AggregateID() string {
	return e.JobID.String()
}

func (e ImportJobStatusChangedEvent) EventVersion() int {
	return 1
}

func (e ImportJobStatusChangedEvent) OccurredAt() time.Time {
	return e.UpdatedAt
}

func (e ImportJobStatusChangedEvent) GetEventID() domain.ID {
	return domain.NewID()
}

func (e ImportJobStatusChangedEvent) GetEventType() string {
	return "import.job.status_changed"
}

func (e ImportJobStatusChangedEvent) GetAggregateID() domain.ID {
	return e.JobID
}

func (e ImportJobStatusChangedEvent) GetAggregateType() string {
	return "import_job"
}

func (e ImportJobStatusChangedEvent) GetOccurredAt() time.Time {
	return e.UpdatedAt
}

func (e ImportJobStatusChangedEvent) GetUserID() domain.ID {
	if e.UpdatedBy != nil {
		return *e.UpdatedBy
	}
	return domain.ID{}
}

func (e ImportJobStatusChangedEvent) GetTenantID() domain.ID {
	return e.TenantID
}

func (e ImportJobStatusChangedEvent) GetPayload() interface{} {
	return e
}

// ImportJobCompletedEvent is published when a job completes (success or failure)
type ImportJobCompletedEvent struct {
	JobID         domain.ID    `json:"job_id"`
	TenantID      domain.ID    `json:"tenant_id"`
	EntityType    EntityType   `json:"entity_type"`
	Status        ImportStatus `json:"status"` // completed or failed
	TotalRows     int          `json:"total_rows"`
	SuccessCount  int          `json:"success_count"`
	FailedCount   int          `json:"failed_count"`
	SkippedCount  int          `json:"skipped_count"`
	Duration      int64        `json:"duration_ms"` // Duration in milliseconds
	ErrorMessage  string       `json:"error_message,omitempty"`
	CompletedAt   time.Time    `json:"completed_at"`
}

func (e ImportJobCompletedEvent) EventName() string {
	return "import.job.completed"
}

func (e ImportJobCompletedEvent) AggregateID() string {
	return e.JobID.String()
}

func (e ImportJobCompletedEvent) EventVersion() int {
	return 1
}

func (e ImportJobCompletedEvent) OccurredAt() time.Time {
	return e.CompletedAt
}

func (e ImportJobCompletedEvent) GetEventID() domain.ID {
	return domain.NewID()
}

func (e ImportJobCompletedEvent) GetEventType() string {
	return "import.job.completed"
}

func (e ImportJobCompletedEvent) GetAggregateID() domain.ID {
	return e.JobID
}

func (e ImportJobCompletedEvent) GetAggregateType() string {
	return "import_job"
}

func (e ImportJobCompletedEvent) GetOccurredAt() time.Time {
	return e.CompletedAt
}

func (e ImportJobCompletedEvent) GetUserID() domain.ID {
	return domain.ID{} // System event
}

func (e ImportJobCompletedEvent) GetTenantID() domain.ID {
	return e.TenantID
}

func (e ImportJobCompletedEvent) GetPayload() interface{} {
	return e
}

// ImportRecordProcessedEvent is published for each processed record (optional, for detailed tracking)
type ImportRecordProcessedEvent struct {
	JobID       domain.ID    `json:"job_id"`
	TenantID    domain.ID    `json:"tenant_id"`
	EntityType  EntityType   `json:"entity_type"`
	RowNumber   int          `json:"row_number"`
	Action      ImportAction `json:"action"` // created, updated, skipped, failed
	EntityID    *domain.ID   `json:"entity_id,omitempty"`
	ErrorCount  int          `json:"error_count"`
	ProcessedAt time.Time    `json:"processed_at"`
}

func (e ImportRecordProcessedEvent) EventName() string {
	return "import.record.processed"
}

func (e ImportRecordProcessedEvent) AggregateID() string {
	return e.JobID.String()
}

func (e ImportRecordProcessedEvent) EventVersion() int {
	return 1
}

func (e ImportRecordProcessedEvent) OccurredAt() time.Time {
	return e.ProcessedAt
}

func (e ImportRecordProcessedEvent) GetEventID() domain.ID {
	return domain.NewID()
}

func (e ImportRecordProcessedEvent) GetEventType() string {
	return "import.record.processed"
}

func (e ImportRecordProcessedEvent) GetAggregateID() domain.ID {
	return e.JobID
}

func (e ImportRecordProcessedEvent) GetAggregateType() string {
	return "import_job"
}

func (e ImportRecordProcessedEvent) GetOccurredAt() time.Time {
	return e.ProcessedAt
}

func (e ImportRecordProcessedEvent) GetUserID() domain.ID {
	return domain.ID{} // System event
}

func (e ImportRecordProcessedEvent) GetTenantID() domain.ID {
	return e.TenantID
}

func (e ImportRecordProcessedEvent) GetPayload() interface{} {
	return e
}

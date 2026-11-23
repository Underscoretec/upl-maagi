package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// PropertyStatusChangedEvent is published when property status changes due to lease
type PropertyStatusChangedEvent struct {
	PropertyID domain.ID `json:"property_id"`
	LeaseID    domain.ID `json:"lease_id"`
	OldStatus  string    `json:"old_status"`
	NewStatus  string    `json:"new_status"`
	Reason     string    `json:"reason"`
	ChangedBy  domain.ID `json:"changed_by"`
	ChangedAt  time.Time `json:"changed_at"`
}

func (e PropertyStatusChangedEvent) EventName() string {
	return "rental.property.status_changed"
}

func (e PropertyStatusChangedEvent) AggregateID() string {
	return e.PropertyID.String()
}

func (e PropertyStatusChangedEvent) EventVersion() int {
	return 1
}

func (e PropertyStatusChangedEvent) OccurredAt() time.Time {
	return e.ChangedAt
}

// DomainEvent interface implementation
func (e PropertyStatusChangedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e PropertyStatusChangedEvent) GetEventType() string { return "rental.property.status_changed" }

func (e PropertyStatusChangedEvent) GetAggregateID() domain.ID { return e.PropertyID }

func (e PropertyStatusChangedEvent) GetAggregateType() string { return "property" }

func (e PropertyStatusChangedEvent) GetOccurredAt() time.Time { return e.ChangedAt }

func (e PropertyStatusChangedEvent) GetUserID() domain.ID { return e.ChangedBy }

func (e PropertyStatusChangedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e PropertyStatusChangedEvent) GetPayload() interface{} { return e }

// MaintenanceRequestedEvent is published when maintenance is requested for rental property
type MaintenanceRequestedEvent struct {
	RequestID   domain.ID `json:"request_id"`
	LeaseID     domain.ID `json:"lease_id"`
	PropertyID  domain.ID `json:"property_id"`
	TenantID    domain.ID `json:"tenant_id"`
	RequestType string    `json:"request_type"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	RequestedBy domain.ID `json:"requested_by"`
	RequestedAt time.Time `json:"requested_at"`
}

func (e MaintenanceRequestedEvent) EventName() string {
	return "rental.maintenance.requested"
}

func (e MaintenanceRequestedEvent) AggregateID() string {
	return e.RequestID.String()
}

func (e MaintenanceRequestedEvent) EventVersion() int {
	return 1
}

func (e MaintenanceRequestedEvent) OccurredAt() time.Time {
	return e.RequestedAt
}

// DomainEvent interface implementation
func (e MaintenanceRequestedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e MaintenanceRequestedEvent) GetEventType() string { return "rental.maintenance.requested" }

func (e MaintenanceRequestedEvent) GetAggregateID() domain.ID { return e.RequestID }

func (e MaintenanceRequestedEvent) GetAggregateType() string { return "maintenance_request" }

func (e MaintenanceRequestedEvent) GetOccurredAt() time.Time { return e.RequestedAt }

func (e MaintenanceRequestedEvent) GetUserID() domain.ID { return e.RequestedBy }

func (e MaintenanceRequestedEvent) GetTenantID() domain.ID { return e.TenantID }

func (e MaintenanceRequestedEvent) GetPayload() interface{} { return e }

// BulkImportProgressEvent is published to track bulk import job progress
type BulkImportProgressEvent struct {
	JobID             domain.ID `json:"job_id"`
	BatchNumber       int       `json:"batch_number"`
	TotalBatches      int       `json:"total_batches"`
	RecordsProcessed  int       `json:"records_processed"`
	RecordsSuccessful int       `json:"records_successful"`
	RecordsFailed     int       `json:"records_failed"`
	ProgressPercent   float64   `json:"progress_percent"`
	CurrentStatus     string    `json:"current_status"` // processing, paused, completed, failed
	ErrorSummary      []string  `json:"error_summary,omitempty"`
	ProcessedAt       time.Time `json:"processed_at"`
	EstimatedTimeLeft *int64    `json:"estimated_time_left_seconds,omitempty"`
}

func (e BulkImportProgressEvent) EventName() string {
	return "rental.bulk_import.progress"
}

func (e BulkImportProgressEvent) AggregateID() string {
	return e.JobID.String()
}

func (e BulkImportProgressEvent) EventVersion() int {
	return 1
}

func (e BulkImportProgressEvent) OccurredAt() time.Time {
	return e.ProcessedAt
}

// DomainEvent interface implementation
func (e BulkImportProgressEvent) GetEventID() domain.ID { return domain.NewID() }

func (e BulkImportProgressEvent) GetEventType() string { return "rental.bulk_import.progress" }

func (e BulkImportProgressEvent) GetAggregateID() domain.ID { return e.JobID }

func (e BulkImportProgressEvent) GetAggregateType() string { return "bulk_import_job" }

func (e BulkImportProgressEvent) GetOccurredAt() time.Time { return e.ProcessedAt }

func (e BulkImportProgressEvent) GetUserID() domain.ID { return domain.ID{} }

func (e BulkImportProgressEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e BulkImportProgressEvent) GetPayload() interface{} { return e }

// BulkImportCompletedEvent is published when bulk import job completes
type BulkImportCompletedEvent struct {
	JobID                 domain.ID   `json:"job_id"`
	TotalRecordsProcessed int         `json:"total_records_processed"`
	SuccessfulRecords     int         `json:"successful_records"`
	FailedRecords         int         `json:"failed_records"`
	SkippedRecords        int         `json:"skipped_records"`
	ProcessingTimeSeconds int64       `json:"processing_time_seconds"`
	CompletedAt           time.Time   `json:"completed_at"`
	FinalStatus           string      `json:"final_status"` // completed, failed, partially_completed
	ErrorSummary          []string    `json:"error_summary,omitempty"`
	GeneratedReportURL    string      `json:"generated_report_url,omitempty"`
	ImportedProspectIDs   []domain.ID `json:"imported_prospect_ids"`
	ImportedRenterIDs     []domain.ID `json:"imported_renter_ids"`
}

func (e BulkImportCompletedEvent) EventName() string {
	return "rental.bulk_import.completed"
}

func (e BulkImportCompletedEvent) AggregateID() string {
	return e.JobID.String()
}

func (e BulkImportCompletedEvent) EventVersion() int {
	return 1
}

func (e BulkImportCompletedEvent) OccurredAt() time.Time {
	return e.CompletedAt
}

// DomainEvent interface implementation
func (e BulkImportCompletedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e BulkImportCompletedEvent) GetEventType() string { return "rental.bulk_import.completed" }

func (e BulkImportCompletedEvent) GetAggregateID() domain.ID { return e.JobID }

func (e BulkImportCompletedEvent) GetAggregateType() string { return "bulk_import_job" }

func (e BulkImportCompletedEvent) GetOccurredAt() time.Time { return e.CompletedAt }

func (e BulkImportCompletedEvent) GetUserID() domain.ID { return domain.ID{} }

func (e BulkImportCompletedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e BulkImportCompletedEvent) GetPayload() interface{} { return e }

// DocumentUploadedEvent is published when prospect uploads a document
type DocumentUploadedEvent struct {
	ProspectID           domain.ID `json:"prospect_id"`
	DocumentID           domain.ID `json:"document_id"`
	DocumentType         string    `json:"document_type"`
	FileName             string    `json:"file_name"`
	FileSize             int64     `json:"file_size"`
	MimeType             string    `json:"mime_type"`
	UploadedAt           time.Time `json:"uploaded_at"`
	UploadedBy           domain.ID `json:"uploaded_by"`
	RequiresVerification bool      `json:"requires_verification"`
}

func (e DocumentUploadedEvent) EventName() string {
	return "rental.document.uploaded"
}

func (e DocumentUploadedEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e DocumentUploadedEvent) EventVersion() int {
	return 1
}

func (e DocumentUploadedEvent) OccurredAt() time.Time {
	return e.UploadedAt
}

// DomainEvent interface implementation
func (e DocumentUploadedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e DocumentUploadedEvent) GetEventType() string { return "rental.document.uploaded" }

func (e DocumentUploadedEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e DocumentUploadedEvent) GetAggregateType() string { return "prospect" }

func (e DocumentUploadedEvent) GetOccurredAt() time.Time { return e.UploadedAt }

func (e DocumentUploadedEvent) GetUserID() domain.ID { return e.UploadedBy }

func (e DocumentUploadedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e DocumentUploadedEvent) GetPayload() interface{} { return e }

// DocumentVerifiedEvent is published when a document is verified by staff
type DocumentVerifiedEvent struct {
	ProspectID         domain.ID `json:"prospect_id"`
	DocumentID         domain.ID `json:"document_id"`
	DocumentType       string    `json:"document_type"`
	VerificationResult string    `json:"verification_result"` // verified, rejected, needs_resubmission
	VerifierNotes      string    `json:"verifier_notes,omitempty"`
	VerifiedAt         time.Time `json:"verified_at"`
	VerifiedBy         domain.ID `json:"verified_by"`
}

func (e DocumentVerifiedEvent) EventName() string {
	return "rental.document.verified"
}

func (e DocumentVerifiedEvent) AggregateID() string {
	return e.ProspectID.String()
}

func (e DocumentVerifiedEvent) EventVersion() int {
	return 1
}

func (e DocumentVerifiedEvent) OccurredAt() time.Time {
	return e.VerifiedAt
}

// DomainEvent interface implementation
func (e DocumentVerifiedEvent) GetEventID() domain.ID { return domain.NewID() }

func (e DocumentVerifiedEvent) GetEventType() string { return "rental.document.verified" }

func (e DocumentVerifiedEvent) GetAggregateID() domain.ID { return e.ProspectID }

func (e DocumentVerifiedEvent) GetAggregateType() string { return "prospect" }

func (e DocumentVerifiedEvent) GetOccurredAt() time.Time { return e.VerifiedAt }

func (e DocumentVerifiedEvent) GetUserID() domain.ID { return e.VerifiedBy }

func (e DocumentVerifiedEvent) GetTenantID() domain.ID { return domain.ID{} }

func (e DocumentVerifiedEvent) GetPayload() interface{} { return e }

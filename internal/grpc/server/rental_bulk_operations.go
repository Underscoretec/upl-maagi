package server

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	// Generated protobuf types
	rentalpb "maagi/internal/grpc/generated/proto/rental/v1"

	// Domain types
	"maagi/internal/shared/domain"
)

// BulkOperationManager manages bulk operations with concurrency control
type BulkOperationManager struct {
	operations map[string]*BulkOperation
	mutex      sync.RWMutex
	config     *ServiceConfig
	metrics    *ServiceMetrics
}

// BulkOperation represents a bulk operation instance
type BulkOperation struct {
	ID                 string
	Type               rentalpb.BulkOperationType
	Name               string
	Status             rentalpb.BulkOperationStatus
	TenantID           domain.ID
	RequestedBy        domain.ID
	CreatedAt          time.Time
	StartedAt          *time.Time
	CompletedAt        *time.Time
	EstimatedDuration  *time.Duration
	ActualDuration     *time.Duration
	TotalRecords       int
	ProcessedRecords   int
	SuccessfulRecords  int
	FailedRecords      int
	ProgressPercentage float64
	Configuration      map[string]string
	Metadata           map[string]string
	ResultSummary      string
	ErrorMessages      []string
	ResultFileURL      string
	LogFileURL         string
	
	// Cancellation support
	cancelFunc context.CancelFunc
	cancelled  bool
	
	// Progress tracking
	progressMutex sync.RWMutex
	currentPhase  string
	phases        []string
}

// BulkOperationProgress represents the current progress of an operation
type BulkOperationProgress struct {
	OperationID         string
	ProgressPercentage  float64
	CurrentPhase        string
	RecordsProcessed    int
	RecordsRemaining    int
	RecordsPerMinute    int
	EstimatedCompletion time.Time
	PhaseDetails        map[string]string
}

// NewBulkOperationManager creates a new bulk operation manager
func NewBulkOperationManager(config *ServiceConfig, metrics *ServiceMetrics) *BulkOperationManager {
	return &BulkOperationManager{
		operations: make(map[string]*BulkOperation),
		config:     config,
		metrics:    metrics,
	}
}

// CreateOperation creates a new bulk operation
func (bom *BulkOperationManager) CreateOperation(
	ctx context.Context,
	operationType rentalpb.BulkOperationType,
	operationName string,
) *BulkOperation {
	
	operationID := uuid.New().String()
	
	// Create cancellable context for the operation
	operationCtx, cancelFunc := context.WithCancel(ctx)
	
	operation := &BulkOperation{
		ID:                operationID,
		Type:              operationType,
		Name:              operationName,
		Status:            rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_QUEUED,
		CreatedAt:         time.Now(),
		Configuration:     make(map[string]string),
		Metadata:          make(map[string]string),
		ErrorMessages:     []string{},
		cancelFunc:        cancelFunc,
		phases:           []string{"initialization", "processing", "completion"},
		currentPhase:     "initialization",
	}

	// Store the operation
	bom.mutex.Lock()
	bom.operations[operationID] = operation
	bom.mutex.Unlock()

	// Cleanup goroutine to remove completed operations after some time
	go func() {
		select {
		case <-operationCtx.Done():
			// Operation was cancelled
		case <-time.After(24 * time.Hour): // Keep operations for 24 hours
			bom.removeOperation(operationID)
		}
	}()

	if bom.metrics != nil {
		bom.metrics.IncrementBulkOperationCount(string(operationType))
	}

	return operation
}

// GetOperation retrieves an operation by ID
func (bom *BulkOperationManager) GetOperation(operationID string) *BulkOperation {
	bom.mutex.RLock()
	defer bom.mutex.RUnlock()
	
	return bom.operations[operationID]
}

// ListOperations returns all operations (with optional filtering)
func (bom *BulkOperationManager) ListOperations(
	tenantID *domain.ID,
	operationType *rentalpb.BulkOperationType,
	status *rentalpb.BulkOperationStatus,
) []*BulkOperation {
	
	bom.mutex.RLock()
	defer bom.mutex.RUnlock()
	
	var filtered []*BulkOperation
	
	for _, operation := range bom.operations {
		// Apply filters
		if tenantID != nil && operation.TenantID != *tenantID {
			continue
		}
		if operationType != nil && operation.Type != *operationType {
			continue
		}
		if status != nil && operation.Status != *status {
			continue
		}
		
		filtered = append(filtered, operation)
	}
	
	return filtered
}

// removeOperation removes an operation from the manager
func (bom *BulkOperationManager) removeOperation(operationID string) {
	bom.mutex.Lock()
	defer bom.mutex.Unlock()
	
	if operation, exists := bom.operations[operationID]; exists {
		// Cancel the operation if it's still running
		if operation.cancelFunc != nil {
			operation.cancelFunc()
		}
		delete(bom.operations, operationID)
	}
}

// ==== BulkOperation Methods ====

// Start marks the operation as started
func (bo *BulkOperation) Start() {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	now := time.Now()
	bo.StartedAt = &now
	bo.Status = rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_IN_PROGRESS
	bo.currentPhase = "processing"
}

// UpdateProgress updates the operation progress
func (bo *BulkOperation) UpdateProgress(
	processedRecords, successfulRecords, failedRecords int,
	currentPhase string,
) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	bo.ProcessedRecords = processedRecords
	bo.SuccessfulRecords = successfulRecords
	bo.FailedRecords = failedRecords
	bo.currentPhase = currentPhase
	
	// Calculate progress percentage
	if bo.TotalRecords > 0 {
		bo.ProgressPercentage = float64(processedRecords) / float64(bo.TotalRecords) * 100
	}
}

// SetTotalRecords sets the total number of records to process
func (bo *BulkOperation) SetTotalRecords(total int) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	bo.TotalRecords = total
}

// AddError adds an error message to the operation
func (bo *BulkOperation) AddError(errorMessage string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	bo.ErrorMessages = append(bo.ErrorMessages, errorMessage)
}

// Complete marks the operation as completed
func (bo *BulkOperation) Complete(resultSummary string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	now := time.Now()
	bo.CompletedAt = &now
	bo.Status = rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_COMPLETED
	bo.ProgressPercentage = 100.0
	bo.currentPhase = "completion"
	bo.ResultSummary = resultSummary
	
	if bo.StartedAt != nil {
		duration := now.Sub(*bo.StartedAt)
		bo.ActualDuration = &duration
	}
	
	// Determine final status based on results
	if bo.FailedRecords > 0 && bo.SuccessfulRecords > 0 {
		bo.Status = rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_PARTIAL
	} else if bo.FailedRecords > 0 && bo.SuccessfulRecords == 0 {
		bo.Status = rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_FAILED
	}
}

// MarkFailed marks the operation as failed
func (bo *BulkOperation) MarkFailed(reason string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	now := time.Now()
	bo.CompletedAt = &now
	bo.Status = rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_FAILED
	bo.currentPhase = "failed"
	bo.AddError(reason)
	
	if bo.StartedAt != nil {
		duration := now.Sub(*bo.StartedAt)
		bo.ActualDuration = &duration
	}
}

// Cancel cancels the operation
func (bo *BulkOperation) Cancel(reason string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	if !bo.cancelled && bo.cancelFunc != nil {
		bo.cancelled = true
		bo.Status = rentalpb.BulkOperationStatus_BULK_OPERATION_STATUS_CANCELLED
		bo.currentPhase = "cancelled"
		bo.AddError(fmt.Sprintf("Operation cancelled: %s", reason))
		
		// Cancel the context
		go func() {
			bo.cancelFunc()
		}()
		
		now := time.Now()
		bo.CompletedAt = &now
		
		if bo.StartedAt != nil {
			duration := now.Sub(*bo.StartedAt)
			bo.ActualDuration = &duration
		}
	}
}

// IsCancelled checks if the operation is cancelled
func (bo *BulkOperation) IsCancelled() bool {
	bo.progressMutex.RLock()
	defer bo.progressMutex.RUnlock()
	
	return bo.cancelled
}

// GetProgress returns the current progress of the operation
func (bo *BulkOperation) GetProgress() *BulkOperationProgress {
	bo.progressMutex.RLock()
	defer bo.progressMutex.RUnlock()
	
	// Calculate estimated completion
	estimatedCompletion := time.Now().Add(time.Hour) // Default to 1 hour
	if bo.StartedAt != nil && bo.ProcessedRecords > 0 && bo.TotalRecords > 0 {
		elapsed := time.Since(*bo.StartedAt)
		recordsPerSecond := float64(bo.ProcessedRecords) / elapsed.Seconds()
		if recordsPerSecond > 0 {
			remainingRecords := bo.TotalRecords - bo.ProcessedRecords
			remainingSeconds := float64(remainingRecords) / recordsPerSecond
			estimatedCompletion = time.Now().Add(time.Duration(remainingSeconds) * time.Second)
		}
	}
	
	// Calculate records per minute
	recordsPerMinute := 0
	if bo.StartedAt != nil && bo.ProcessedRecords > 0 {
		elapsed := time.Since(*bo.StartedAt)
		if elapsed.Minutes() > 0 {
			recordsPerMinute = int(float64(bo.ProcessedRecords) / elapsed.Minutes())
		}
	}
	
	return &BulkOperationProgress{
		OperationID:         bo.ID,
		ProgressPercentage:  bo.ProgressPercentage,
		CurrentPhase:        bo.currentPhase,
		RecordsProcessed:    bo.ProcessedRecords,
		RecordsRemaining:    bo.TotalRecords - bo.ProcessedRecords,
		RecordsPerMinute:    recordsPerMinute,
		EstimatedCompletion: estimatedCompletion,
		PhaseDetails:        make(map[string]string),
	}
}

// SetConfiguration sets configuration values for the operation
func (bo *BulkOperation) SetConfiguration(key, value string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	if bo.Configuration == nil {
		bo.Configuration = make(map[string]string)
	}
	bo.Configuration[key] = value
}

// SetMetadata sets metadata values for the operation
func (bo *BulkOperation) SetMetadata(key, value string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	if bo.Metadata == nil {
		bo.Metadata = make(map[string]string)
	}
	bo.Metadata[key] = value
}

// SetResultFiles sets the URLs for result and log files
func (bo *BulkOperation) SetResultFiles(resultURL, logURL string) {
	bo.progressMutex.Lock()
	defer bo.progressMutex.Unlock()
	
	bo.ResultFileURL = resultURL
	bo.LogFileURL = logURL
}
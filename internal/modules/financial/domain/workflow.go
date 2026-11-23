package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// WorkflowSteps is a custom type that implements database serialization
type WorkflowSteps []WorkflowStep

// Value implements the driver Valuer interface for database storage
func (ws WorkflowSteps) Value() (driver.Value, error) {
	if len(ws) == 0 {
		return "[]", nil
	}
	return json.Marshal(ws)
}

// Scan implements the sql Scanner interface for database retrieval
func (ws *WorkflowSteps) Scan(value interface{}) error {
	if value == nil {
		*ws = WorkflowSteps{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into WorkflowSteps", value)
	}

	return json.Unmarshal(bytes, ws)
}

// WorkflowMetadata is a custom type for metadata storage
type WorkflowMetadata map[string]interface{}

// Value implements the driver Valuer interface for database storage
func (wm WorkflowMetadata) Value() (driver.Value, error) {
	if len(wm) == 0 {
		return "{}", nil
	}
	return json.Marshal(wm)
}

// Scan implements the sql Scanner interface for database retrieval
func (wm *WorkflowMetadata) Scan(value interface{}) error {
	if value == nil {
		*wm = WorkflowMetadata{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into WorkflowMetadata", value)
	}

	return json.Unmarshal(bytes, wm)
}

// PaymentWorkflowState represents the current state of a payment workflow
type PaymentWorkflowState string

const (
	WorkflowStateInitiated    PaymentWorkflowState = "initiated"
	WorkflowStateValidating   PaymentWorkflowState = "validating"
	WorkflowStateProcessing   PaymentWorkflowState = "processing"
	WorkflowStateAwaitingAuth PaymentWorkflowState = "awaiting_auth"
	WorkflowStatePending      PaymentWorkflowState = "pending"
	WorkflowStateCompleted    PaymentWorkflowState = "completed"
	WorkflowStateFailed       PaymentWorkflowState = "failed"
	WorkflowStateCancelled    PaymentWorkflowState = "cancelled"
	WorkflowStateExpired      PaymentWorkflowState = "expired"
	WorkflowStateRefunded     PaymentWorkflowState = "refunded"
)

// PaymentWorkflowAction represents actions that can be taken in a workflow
type PaymentWorkflowAction string

const (
	ActionValidate  PaymentWorkflowAction = "validate"
	ActionProcess   PaymentWorkflowAction = "process"
	ActionAuthorize PaymentWorkflowAction = "authorize"
	ActionComplete  PaymentWorkflowAction = "complete"
	ActionFail      PaymentWorkflowAction = "fail"
	ActionCancel    PaymentWorkflowAction = "cancel"
	ActionExpire    PaymentWorkflowAction = "expire"
	ActionRefund    PaymentWorkflowAction = "refund"
	ActionRetry     PaymentWorkflowAction = "retry"
)

// WorkflowStep represents a single step in the payment workflow
type WorkflowStep struct {
	ID          sharedDomain.ID       `json:"id"`
	Name        string                `json:"name"`
	State       PaymentWorkflowState  `json:"state"`
	Action      PaymentWorkflowAction `json:"action"`
	StartedAt   time.Time             `json:"started_at"`
	CompletedAt *time.Time            `json:"completed_at,omitempty"`
	Duration    *time.Duration        `json:"duration,omitempty"`
	Success     bool                  `json:"success"`
	ErrorCode   string                `json:"error_code,omitempty"`
	ErrorMsg    string                `json:"error_message,omitempty"`
	RetryCount  int                   `json:"retry_count"`
	MaxRetries  int                   `json:"max_retries"`
	Metadata    WorkflowMetadata      `json:"metadata,omitempty"`
}

// PaymentWorkflow represents the complete payment processing workflow
type PaymentWorkflow struct {
	sharedDomain.AggregateRoot
	PaymentID       sharedDomain.ID      `json:"payment_id"`
	WorkflowType    string               `json:"workflow_type"`
	CurrentState    PaymentWorkflowState `json:"current_state"`
	PreviousState   PaymentWorkflowState `json:"previous_state"`
	Steps           WorkflowSteps        `json:"steps"`
	StartedAt       time.Time            `json:"started_at"`
	CompletedAt     *time.Time           `json:"completed_at,omitempty"`
	ExpiresAt       *time.Time           `json:"expires_at,omitempty"`
	TotalRetries    int                  `json:"total_retries"`
	MaxRetries      int                  `json:"max_retries"`
	TimeoutDuration time.Duration        `json:"timeout_duration"`
	Priority        int                  `json:"priority"`
	Metadata        WorkflowMetadata     `json:"metadata,omitempty"`
}

// NewPaymentWorkflow creates a new payment workflow
func NewPaymentWorkflow(
	paymentID sharedDomain.ID,
	tenantID sharedDomain.ID,
	workflowType string,
	timeoutDuration time.Duration,
	maxRetries int,
	priority int,
) *PaymentWorkflow {
	now := time.Now()
	expiresAt := now.Add(timeoutDuration)

	workflow := &PaymentWorkflow{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		PaymentID:       paymentID,
		WorkflowType:    workflowType,
		CurrentState:    WorkflowStateInitiated,
		PreviousState:   "",
		Steps:           make(WorkflowSteps, 0),
		StartedAt:       now,
		ExpiresAt:       &expiresAt,
		MaxRetries:      maxRetries,
		TimeoutDuration: timeoutDuration,
		Priority:        priority,
		Metadata:        make(WorkflowMetadata),
	}

	// Add initiated event
	workflow.AddEvent(NewWorkflowInitiatedEvent(
		workflow.ID, workflow.TenantID, paymentID, workflowType,
	))

	return workflow
}

// TransitionTo transitions the workflow to a new state
func (w *PaymentWorkflow) TransitionTo(newState PaymentWorkflowState, action PaymentWorkflowAction, metadata WorkflowMetadata) error {
	// Validate state transition
	if !w.canTransitionTo(newState) {
		return sharedDomain.NewDomainError(
			"invalid_state_transition",
			fmt.Sprintf("Cannot transition from %s to %s", w.CurrentState, newState),
		)
	}

	// Update states
	w.PreviousState = w.CurrentState
	w.CurrentState = newState

	// Add workflow step
	step := WorkflowStep{
		ID:         sharedDomain.NewID(),
		Name:       string(action),
		State:      newState,
		Action:     action,
		StartedAt:  time.Now(),
		Success:    w.isSuccessState(newState),
		RetryCount: 0,
		MaxRetries: w.MaxRetries,
		Metadata:   metadata,
	}

	w.Steps = append(w.Steps, step)

	// Handle completion
	if w.isTerminalState(newState) {
		now := time.Now()
		w.CompletedAt = &now

		// Update the last step completion
		if len(w.Steps) > 0 {
			lastStep := &w.Steps[len(w.Steps)-1]
			lastStep.CompletedAt = &now
			duration := now.Sub(lastStep.StartedAt)
			lastStep.Duration = &duration
		}
	}

	// Add state transition event
	w.AddEvent(NewWorkflowStateChangedEvent(
		w.ID, w.TenantID, w.PaymentID,
		string(w.PreviousState), string(w.CurrentState), string(action),
	))

	return nil
}

// AddStep adds a new step to the workflow
func (w *PaymentWorkflow) AddStep(action PaymentWorkflowAction, metadata WorkflowMetadata) *WorkflowStep {
	step := WorkflowStep{
		ID:         sharedDomain.NewID(),
		Name:       string(action),
		State:      w.CurrentState,
		Action:     action,
		StartedAt:  time.Now(),
		Success:    false,
		RetryCount: 0,
		MaxRetries: w.MaxRetries,
		Metadata:   metadata,
	}

	w.Steps = append(w.Steps, step)
	return &w.Steps[len(w.Steps)-1]
}

// CompleteStep marks a step as completed
func (w *PaymentWorkflow) CompleteStep(stepID sharedDomain.ID, success bool, errorCode, errorMsg string) error {
	for i := range w.Steps {
		if w.Steps[i].ID == stepID {
			now := time.Now()
			w.Steps[i].CompletedAt = &now
			duration := now.Sub(w.Steps[i].StartedAt)
			w.Steps[i].Duration = &duration
			w.Steps[i].Success = success
			w.Steps[i].ErrorCode = errorCode
			w.Steps[i].ErrorMsg = errorMsg

			if !success {
				w.Steps[i].RetryCount++
				w.TotalRetries++
			}

			return nil
		}
	}

	return sharedDomain.NewDomainError("step_not_found", "Workflow step not found")
}

// CanRetry checks if the workflow can be retried
func (w *PaymentWorkflow) CanRetry() bool {
	if w.isTerminalState(w.CurrentState) && w.CurrentState != WorkflowStateFailed {
		return false
	}

	return w.TotalRetries < w.MaxRetries
}

// IsExpired checks if the workflow has expired
func (w *PaymentWorkflow) IsExpired() bool {
	if w.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*w.ExpiresAt)
}

// GetCurrentStep returns the current active step
func (w *PaymentWorkflow) GetCurrentStep() *WorkflowStep {
	if len(w.Steps) == 0 {
		return nil
	}

	// Return the last step that hasn't been completed
	for i := len(w.Steps) - 1; i >= 0; i-- {
		if w.Steps[i].CompletedAt == nil {
			return &w.Steps[i]
		}
	}

	// If all steps are completed, return the last one
	return &w.Steps[len(w.Steps)-1]
}

// GetDuration returns the total workflow duration
func (w *PaymentWorkflow) GetDuration() time.Duration {
	if w.CompletedAt != nil {
		return w.CompletedAt.Sub(w.StartedAt)
	}
	return time.Since(w.StartedAt)
}

// GetSuccessfulSteps returns the number of successful steps
func (w *PaymentWorkflow) GetSuccessfulSteps() int {
	count := 0
	for _, step := range w.Steps {
		if step.Success {
			count++
		}
	}
	return count
}

// GetFailedSteps returns the number of failed steps
func (w *PaymentWorkflow) GetFailedSteps() int {
	count := 0
	for _, step := range w.Steps {
		if !step.Success && step.CompletedAt != nil {
			count++
		}
	}
	return count
}

// Helper methods for state management

func (w *PaymentWorkflow) canTransitionTo(newState PaymentWorkflowState) bool {
	validTransitions := map[PaymentWorkflowState][]PaymentWorkflowState{
		WorkflowStateInitiated: {
			WorkflowStateValidating,
			WorkflowStateFailed,
			WorkflowStateCancelled,
		},
		WorkflowStateValidating: {
			WorkflowStateProcessing,
			WorkflowStateFailed,
			WorkflowStateCancelled,
		},
		WorkflowStateProcessing: {
			WorkflowStateAwaitingAuth,
			WorkflowStatePending,
			WorkflowStateCompleted,
			WorkflowStateFailed,
			WorkflowStateCancelled,
		},
		WorkflowStateAwaitingAuth: {
			WorkflowStatePending,
			WorkflowStateCompleted,
			WorkflowStateFailed,
			WorkflowStateCancelled,
			WorkflowStateExpired,
		},
		WorkflowStatePending: {
			WorkflowStateCompleted,
			WorkflowStateFailed,
			WorkflowStateCancelled,
			WorkflowStateExpired,
		},
		WorkflowStateCompleted: {
			WorkflowStateRefunded,
		},
		WorkflowStateFailed: {
			WorkflowStateProcessing, // Allow retry
			WorkflowStateCancelled,
		},
	}

	allowedStates, exists := validTransitions[w.CurrentState]
	if !exists {
		return false
	}

	for _, allowed := range allowedStates {
		if allowed == newState {
			return true
		}
	}

	return false
}

func (w *PaymentWorkflow) isTerminalState(state PaymentWorkflowState) bool {
	terminalStates := []PaymentWorkflowState{
		WorkflowStateCompleted,
		WorkflowStateFailed,
		WorkflowStateCancelled,
		WorkflowStateExpired,
		WorkflowStateRefunded,
	}

	for _, terminal := range terminalStates {
		if terminal == state {
			return true
		}
	}

	return false
}

func (w *PaymentWorkflow) isSuccessState(state PaymentWorkflowState) bool {
	successStates := []PaymentWorkflowState{
		WorkflowStateValidating,
		WorkflowStateProcessing,
		WorkflowStateAwaitingAuth,
		WorkflowStatePending,
		WorkflowStateCompleted,
		WorkflowStateRefunded,
	}

	for _, success := range successStates {
		if success == state {
			return true
		}
	}

	return false
}

package domain

import (
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Payment Events

// PaymentInitiatedEvent is emitted when a payment is initiated
type PaymentInitiatedEvent struct {
	sharedDomain.BaseDomainEvent
	Amount      sharedDomain.Money       `json:"amount"`
	PaymentType PaymentType `json:"payment_type"`
}

func NewPaymentInitiatedEvent(paymentID, tenantID sharedDomain.ID, amount sharedDomain.Money, paymentType PaymentType) PaymentInitiatedEvent {
	event := PaymentInitiatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"payment.initiated",
			paymentID,
			"Payment",
			sharedDomain.ID{}, // No specific user for system events
			tenantID,
		),
		Amount:      amount,
		PaymentType: paymentType,
	}
	
	event.Payload["amount"] = amount
	event.Payload["payment_type"] = string(paymentType)
	
	return event
}

// PaymentStatusChangedEvent is emitted when a payment status changes
type PaymentStatusChangedEvent struct {
	sharedDomain.BaseDomainEvent
	FromStatus PaymentStatus `json:"from_status"`
	ToStatus   PaymentStatus `json:"to_status"`
	Reason     string        `json:"reason"`
}

func NewPaymentStatusChangedEvent(paymentID, tenantID sharedDomain.ID, fromStatus, toStatus PaymentStatus, reason string) PaymentStatusChangedEvent {
	event := PaymentStatusChangedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"payment.status_changed",
			paymentID,
			"Payment",
			sharedDomain.ID{},
			tenantID,
		),
		FromStatus: fromStatus,
		ToStatus:   toStatus,
		Reason:     reason,
	}
	
	event.Payload["from_status"] = string(fromStatus)
	event.Payload["to_status"] = string(toStatus)
	event.Payload["reason"] = reason
	
	return event
}

// PaymentCompletedEvent is emitted when a payment is completed
type PaymentCompletedEvent struct {
	sharedDomain.BaseDomainEvent
	Amount            sharedDomain.Money  `json:"amount"`
	PaymentType       PaymentType `json:"payment_type"`
	PayerID           sharedDomain.ID `json:"payer_id"`
	PayeeID           sharedDomain.ID `json:"payee_id"`
	ExternalReference string `json:"external_reference"`
}

func NewPaymentCompletedEvent(paymentID, tenantID, payerID, payeeID sharedDomain.ID, amount sharedDomain.Money, paymentType PaymentType, externalRef string) PaymentCompletedEvent {
	event := PaymentCompletedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"payment.completed",
			paymentID,
			"Payment",
			payerID,
			tenantID,
		),
		Amount:            amount,
		PaymentType:       paymentType,
		PayerID:           payerID,
		PayeeID:           payeeID,
		ExternalReference: externalRef,
	}
	
	event.Payload["amount"] = amount
	event.Payload["payment_type"] = string(paymentType)
	event.Payload["payer_id"] = payerID.String()
	event.Payload["payee_id"] = payeeID.String()
	event.Payload["external_reference"] = externalRef
	
	return event
}

// PaymentFailedEvent is emitted when a payment fails
type PaymentFailedEvent struct {
	sharedDomain.BaseDomainEvent
	Amount        sharedDomain.Money  `json:"amount"`
	PaymentType   PaymentType `json:"payment_type"`
	ErrorCode     string `json:"error_code"`
	ErrorMessage  string `json:"error_message"`
	FailureReason string `json:"failure_reason"`
	RetryCount    int    `json:"retry_count"`
}

func NewPaymentFailedEvent(paymentID, tenantID sharedDomain.ID, amount sharedDomain.Money, paymentType PaymentType, errorCode, errorMessage, failureReason string, retryCount int) PaymentFailedEvent {
	event := PaymentFailedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"payment.failed",
			paymentID,
			"Payment",
			sharedDomain.ID{},
			tenantID,
		),
		Amount:        amount,
		PaymentType:   paymentType,
		ErrorCode:     errorCode,
		ErrorMessage:  errorMessage,
		FailureReason: failureReason,
		RetryCount:    retryCount,
	}
	
	event.Payload["amount"] = amount
	event.Payload["payment_type"] = string(paymentType)
	event.Payload["error_code"] = errorCode
	event.Payload["error_message"] = errorMessage
	event.Payload["failure_reason"] = failureReason
	event.Payload["retry_count"] = retryCount
	
	return event
}

// PaymentRefundedEvent is emitted when a payment is refunded
type PaymentRefundedEvent struct {
	sharedDomain.BaseDomainEvent
	OriginalAmount sharedDomain.Money     `json:"original_amount"`
	RefundAmount   sharedDomain.Money     `json:"refund_amount"`
	RefundReason   string    `json:"refund_reason"`
	RefundedBy     sharedDomain.ID `json:"refunded_by"`
}

func NewPaymentRefundedEvent(paymentID, tenantID, refundedBy sharedDomain.ID, originalAmount, refundAmount sharedDomain.Money, reason string) PaymentRefundedEvent {
	event := PaymentRefundedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"payment.refunded",
			paymentID,
			"Payment",
			refundedBy,
			tenantID,
		),
		OriginalAmount: originalAmount,
		RefundAmount:   refundAmount,
		RefundReason:   reason,
		RefundedBy:     refundedBy,
	}
	
	event.Payload["original_amount"] = originalAmount
	event.Payload["refund_amount"] = refundAmount
	event.Payload["refund_reason"] = reason
	event.Payload["refunded_by"] = refundedBy.String()
	
	return event
}

// Invoice Events

// InvoiceCreatedEvent is emitted when an invoice is created
type InvoiceCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	InvoiceNumber string    `json:"invoice_number"`
	Amount        sharedDomain.Money     `json:"amount"`
	DueDate       string    `json:"due_date"`
	ClientID      sharedDomain.ID `json:"client_id"`
}

func NewInvoiceCreatedEvent(invoiceID, tenantID, createdBy, clientID sharedDomain.ID, invoiceNumber string, amount sharedDomain.Money, dueDate string) InvoiceCreatedEvent {
	event := InvoiceCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"invoice.created",
			invoiceID,
			"Invoice",
			createdBy,
			tenantID,
		),
		InvoiceNumber: invoiceNumber,
		Amount:        amount,
		DueDate:       dueDate,
		ClientID:      clientID,
	}
	
	event.Payload["invoice_number"] = invoiceNumber
	event.Payload["amount"] = amount
	event.Payload["due_date"] = dueDate
	event.Payload["client_id"] = clientID.String()
	
	return event
}

// InvoicePaidEvent is emitted when an invoice is paid
type InvoicePaidEvent struct {
	sharedDomain.BaseDomainEvent
	InvoiceNumber string    `json:"invoice_number"`
	Amount        sharedDomain.Money     `json:"amount"`
	PaymentID     sharedDomain.ID `json:"payment_id"`
	PaidBy        sharedDomain.ID `json:"paid_by"`
}

func NewInvoicePaidEvent(invoiceID, tenantID, paymentID, paidBy sharedDomain.ID, invoiceNumber string, amount sharedDomain.Money) InvoicePaidEvent {
	event := InvoicePaidEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"invoice.paid",
			invoiceID,
			"Invoice",
			paidBy,
			tenantID,
		),
		InvoiceNumber: invoiceNumber,
		Amount:        amount,
		PaymentID:     paymentID,
		PaidBy:        paidBy,
	}
	
	event.Payload["invoice_number"] = invoiceNumber
	event.Payload["amount"] = amount
	event.Payload["payment_id"] = paymentID.String()
	event.Payload["paid_by"] = paidBy.String()
	
	return event
}

// Commission Events

// CommissionCalculatedEvent is emitted when commission is calculated
type CommissionCalculatedEvent struct {
	sharedDomain.BaseDomainEvent
	PropertyID       sharedDomain.ID `json:"property_id"`
	TransactionID    sharedDomain.ID `json:"transaction_id"`
	AgentID          sharedDomain.ID `json:"agent_id"`
	CommissionAmount sharedDomain.Money     `json:"commission_amount"`
	CommissionRate   float64   `json:"commission_rate"`
	TransactionType  string    `json:"transaction_type"`
}

func NewCommissionCalculatedEvent(
	tenantID, propertyID, transactionID, agentID sharedDomain.ID,
	commissionAmount sharedDomain.Money,
	commissionRate float64,
	transactionType string,
) CommissionCalculatedEvent {
	event := CommissionCalculatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"commission.calculated",
			transactionID,
			"Transaction",
			agentID,
			tenantID,
		),
		PropertyID:       propertyID,
		TransactionID:    transactionID,
		AgentID:          agentID,
		CommissionAmount: commissionAmount,
		CommissionRate:   commissionRate,
		TransactionType:  transactionType,
	}
	
	event.Payload["property_id"] = propertyID.String()
	event.Payload["transaction_id"] = transactionID.String()
	event.Payload["agent_id"] = agentID.String()
	event.Payload["commission_amount"] = commissionAmount
	event.Payload["commission_rate"] = commissionRate
	event.Payload["transaction_type"] = transactionType
	
	return event
}

// CommissionPaidEvent is emitted when commission is paid to an agent
type CommissionPaidEvent struct {
	sharedDomain.BaseDomainEvent
	AgentID     sharedDomain.ID `json:"agent_id"`
	Amount      sharedDomain.Money     `json:"amount"`
	PaymentID   sharedDomain.ID `json:"payment_id"`
	PeriodStart string    `json:"period_start"`
	PeriodEnd   string    `json:"period_end"`
}

func NewCommissionPaidEvent(
	tenantID, agentID, paymentID sharedDomain.ID,
	amount sharedDomain.Money,
	periodStart, periodEnd string,
) CommissionPaidEvent {
	event := CommissionPaidEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"commission.paid",
			paymentID,
			"Payment",
			sharedDomain.ID{}, // System event
			tenantID,
		),
		AgentID:     agentID,
		Amount:      amount,
		PaymentID:   paymentID,
		PeriodStart: periodStart,
		PeriodEnd:   periodEnd,
	}
	
	event.Payload["agent_id"] = agentID.String()
	event.Payload["amount"] = amount
	event.Payload["payment_id"] = paymentID.String()
	event.Payload["period_start"] = periodStart
	event.Payload["period_end"] = periodEnd
	
	return event
}

// Transaction Events

// TransactionCreatedEvent is emitted by TransactionService.CreateTransaction
// when a new financial.transactions row is committed. The LedgerProjector
// (P3) subscribes to this event and derives paired LedgerEntry rows from
// the transaction's category. Event payload carries the full Transaction so
// the projector doesn't need to re-query.
//
// Topic: "transaction.created"
type TransactionCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	TransactionID    sharedDomain.ID           `json:"transaction_id"`
	TenantID         sharedDomain.ID           `json:"tenant_id"`
	Category         FinancialMovementCategory `json:"category"`
	Amount           sharedDomain.Money        `json:"amount"`
	// NetAmount is the amount actually paid out, net of expenses/commission, for
	// Category == owner_period_payout: the reversement to the owner (gross
	// collected minus expenses). deriveOwnerPayout posts THIS (not the gross
	// Amount) to the owner-payable and agency-cash legs. Zero/unset means "no
	// distinct net" — the projector falls back to Amount (callers whose Amount
	// already IS the payout, e.g. live owner payouts, need not set it).
	NetAmount        sharedDomain.Money        `json:"net_amount,omitempty"`
	// CommissionAmount is the agency's share when Category == rent_collection.
	// When non-zero, LedgerProjector.deriveRentCollection uses it to split the
	// payment into owner net credit and agency commission credit.
	// Zero value means no commission split (owner receives full amount).
	CommissionAmount sharedDomain.Money        `json:"commission_amount,omitempty"`
	// CommissionRate is stored for audit/display; the projector uses CommissionAmount
	// for precise arithmetic to avoid floating-point drift.
	CommissionRate   float64                   `json:"commission_rate,omitempty"`
	DebitAccount     string                    `json:"debit_account,omitempty"`
	CreditAccount    string                    `json:"credit_account,omitempty"`
	// BearerType and HasVendor are routing hints for vendor_payment / expense_accrual.
	// Set by expense Alt-B writers before ProjectInline; propagated by buildPayloadFromTransaction.
	BearerType       string                    `json:"bearer_type,omitempty"`
	HasVendor        bool                      `json:"has_vendor,omitempty"`
	BearerID         *sharedDomain.ID          `json:"bearer_id,omitempty"`
	VendorID         *sharedDomain.ID          `json:"vendor_id,omitempty"`
	PropertyID       *sharedDomain.ID          `json:"property_id,omitempty"`
	ContractID       *sharedDomain.ID          `json:"contract_id,omitempty"`
	InvoiceID        *sharedDomain.ID          `json:"invoice_id,omitempty"`
	PaymentID        *sharedDomain.ID          `json:"payment_id,omitempty"`
	SourceType       string                    `json:"source_type,omitempty"`
	SourceID         *sharedDomain.ID          `json:"source_id,omitempty"`
	OccurredAt       time.Time                 `json:"occurred_at"`
	Description      string                    `json:"description,omitempty"`
	Reference        string                    `json:"reference,omitempty"`
	CreatedBy        sharedDomain.ID           `json:"created_by"`

	// ClientID identifies the principal party of the transaction:
	//   - rent_collection         → renter user id
	//   - owner_period_payout     → owner user id
	//   - owner_advance_*         → owner user id
	//   - vendor_payment          → vendor user id
	// The projector uses it together with TenantID to resolve the typed
	// account row (renter_accounts.id, owner_accounts.id, etc.).
	ClientID sharedDomain.ID `json:"client_id,omitempty"`

	// Metadata carries optional projector hints written by upstream callers.
	// Recognised keys today:
	//   - "rent_charge_amount" (number) — total amount due for a rent
	//     payment, distinct from Amount (which is what was actually paid).
	//     Used by deriveRentCollection's renter charge leg so partial-payment
	//     imports record the correct arrears.
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// NewTransactionCreatedEvent constructs a TransactionCreatedEvent from a
// persisted Transaction. createdBy is the user (or system ID) that initiated
// the write.
func NewTransactionCreatedEvent(tx *Transaction, createdBy sharedDomain.ID) TransactionCreatedEvent {
	event := TransactionCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"transaction.created",
			tx.ID,
			"Transaction",
			createdBy,
			tx.TenantID,
		),
		TransactionID:    tx.ID,
		TenantID:         tx.TenantID,
		Category:         tx.Category,
		Amount:           tx.Amount,
		NetAmount:        tx.NetAmount,
		CommissionAmount: tx.CommissionAmount,
		CommissionRate:   tx.CommissionRate,
		PropertyID:       &tx.PropertyID,
		ContractID:       tx.ContractID,
		InvoiceID:        tx.InvoiceID,
		PaymentID:        tx.PaymentID,
		SourceType:       tx.SourceType,
		SourceID:         tx.SourceID,
		OccurredAt:       tx.TransactionDate,
		Description:      tx.Description,
		Reference:        tx.ExternalReference,
		CreatedBy:        createdBy,
		ClientID:         tx.ClientID,
	}
	// Carry transaction metadata through to the projector. Stored as JSONB
	// bytes on Transaction; unmarshal once at event-construction time so
	// downstream handlers don't have to.
	if len(tx.Metadata) > 0 {
		var m map[string]interface{}
		if err := json.Unmarshal(tx.Metadata, &m); err == nil {
			event.Metadata = m
		}
	}

	event.Payload["transaction_id"] = tx.ID.String()
	event.Payload["tenant_id"] = tx.TenantID.String()
	event.Payload["category"] = string(tx.Category)
	event.Payload["amount"] = tx.Amount
	event.Payload["net_amount"] = tx.NetAmount
	event.Payload["commission_amount"] = tx.CommissionAmount
	event.Payload["commission_rate"] = tx.CommissionRate
	event.Payload["property_id"] = tx.PropertyID.String()
	event.Payload["source_type"] = tx.SourceType
	event.Payload["occurred_at"] = tx.TransactionDate
	event.Payload["description"] = tx.Description
	event.Payload["created_by"] = createdBy.String()

	return event
}

// GetEventType returns the topic name the LedgerProjector subscribes to.
func (e TransactionCreatedEvent) GetEventType() string { return "transaction.created" }

// Revenue Events

// RevenueRecordedEvent is emitted when revenue is recorded
type RevenueRecordedEvent struct {
	sharedDomain.BaseDomainEvent
	RevenueType   string    `json:"revenue_type"`
	Amount        sharedDomain.Money     `json:"amount"`
	Source        string    `json:"source"`
	Period        string    `json:"period"`
	PropertyID    *sharedDomain.ID `json:"property_id,omitempty"`
	TransactionID *sharedDomain.ID `json:"transaction_id,omitempty"`
}

func NewRevenueRecordedEvent(
	tenantID sharedDomain.ID,
	revenueType string,
	amount sharedDomain.Money,
	source, period string,
	propertyID, transactionID *sharedDomain.ID,
) RevenueRecordedEvent {
	event := RevenueRecordedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"revenue.recorded",
			sharedDomain.NewID(),
			"Revenue",
			sharedDomain.ID{}, // System event
			tenantID,
		),
		RevenueType:   revenueType,
		Amount:        amount,
		Source:        source,
		Period:        period,
		PropertyID:    propertyID,
		TransactionID: transactionID,
	}
	
	event.Payload["revenue_type"] = revenueType
	event.Payload["amount"] = amount
	event.Payload["source"] = source
	event.Payload["period"] = period
	
	if propertyID != nil {
		event.Payload["property_id"] = propertyID.String()
	}
	
	if transactionID != nil {
		event.Payload["transaction_id"] = transactionID.String()
	}
	
	return event
}

// Workflow Events

// WorkflowInitiatedEvent is emitted when a workflow is initiated
type WorkflowInitiatedEvent struct {
	sharedDomain.BaseDomainEvent
	WorkflowID   sharedDomain.ID `json:"workflow_id"`
	PaymentID    sharedDomain.ID `json:"payment_id"`
	WorkflowType string          `json:"workflow_type"`
	InitiatedAt  time.Time       `json:"initiated_at"`
}

// WorkflowStateChangedEvent is emitted when a workflow changes state
type WorkflowStateChangedEvent struct {
	sharedDomain.BaseDomainEvent
	WorkflowID     sharedDomain.ID `json:"workflow_id"`
	PaymentID      sharedDomain.ID `json:"payment_id"`
	PreviousState  string          `json:"previous_state"`
	CurrentState   string          `json:"current_state"`
	Action         string          `json:"action"`
	ChangedAt      time.Time       `json:"changed_at"`
}

// WorkflowCompletedEvent is emitted when a workflow is completed
type WorkflowCompletedEvent struct {
	sharedDomain.BaseDomainEvent
	WorkflowID    sharedDomain.ID   `json:"workflow_id"`
	PaymentID     sharedDomain.ID   `json:"payment_id"`
	FinalState    string            `json:"final_state"`
	Duration      time.Duration     `json:"duration"`
	TotalSteps    int               `json:"total_steps"`
	SuccessSteps  int               `json:"success_steps"`
	FailedSteps   int               `json:"failed_steps"`
	TotalRetries  int               `json:"total_retries"`
	CompletedAt   time.Time         `json:"completed_at"`
}

// WorkflowFailedEvent is emitted when a workflow fails
type WorkflowFailedEvent struct {
	sharedDomain.BaseDomainEvent
	WorkflowID    sharedDomain.ID `json:"workflow_id"`
	PaymentID     sharedDomain.ID `json:"payment_id"`
	FailureReason string          `json:"failure_reason"`
	ErrorCode     string          `json:"error_code"`
	RetryCount    int             `json:"retry_count"`
	CanRetry      bool            `json:"can_retry"`
	FailedAt      time.Time       `json:"failed_at"`
}

// WorkflowExpiredEvent is emitted when a workflow expires
type WorkflowExpiredEvent struct {
	sharedDomain.BaseDomainEvent
	WorkflowID    sharedDomain.ID `json:"workflow_id"`
	PaymentID     sharedDomain.ID `json:"payment_id"`
	CurrentState  string          `json:"current_state"`
	Duration      time.Duration   `json:"duration"`
	ExpiredAt     time.Time       `json:"expired_at"`
}

// Workflow event constructors

func NewWorkflowInitiatedEvent(workflowID, tenantID, paymentID sharedDomain.ID, workflowType string) WorkflowInitiatedEvent {
	return WorkflowInitiatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"workflow.initiated",
			workflowID,
			"Workflow",
			sharedDomain.ID{},
			tenantID,
		),
		WorkflowID:   workflowID,
		PaymentID:    paymentID,
		WorkflowType: workflowType,
		InitiatedAt:  time.Now(),
	}
}

func NewWorkflowStateChangedEvent(workflowID, tenantID, paymentID sharedDomain.ID, previousState, currentState, action string) WorkflowStateChangedEvent {
	return WorkflowStateChangedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"workflow.state_changed",
			workflowID,
			"Workflow",
			sharedDomain.ID{},
			tenantID,
		),
		WorkflowID:     workflowID,
		PaymentID:      paymentID,
		PreviousState:  previousState,
		CurrentState:   currentState,
		Action:         action,
		ChangedAt:      time.Now(),
	}
}

func NewWorkflowCompletedEvent(workflowID, tenantID, paymentID sharedDomain.ID, finalState string, duration time.Duration, totalSteps, successSteps, failedSteps, totalRetries int) WorkflowCompletedEvent {
	return WorkflowCompletedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"workflow.completed",
			workflowID,
			"Workflow",
			sharedDomain.ID{},
			tenantID,
		),
		WorkflowID:     workflowID,
		PaymentID:      paymentID,
		FinalState:     finalState,
		Duration:       duration,
		TotalSteps:     totalSteps,
		SuccessSteps:   successSteps,
		FailedSteps:    failedSteps,
		TotalRetries:   totalRetries,
		CompletedAt:    time.Now(),
	}
}

func NewWorkflowFailedEvent(workflowID, tenantID, paymentID sharedDomain.ID, failureReason, errorCode string, retryCount int, canRetry bool) WorkflowFailedEvent {
	return WorkflowFailedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"workflow.failed",
			workflowID,
			"Workflow",
			sharedDomain.ID{},
			tenantID,
		),
		WorkflowID:      workflowID,
		PaymentID:       paymentID,
		FailureReason:   failureReason,
		ErrorCode:       errorCode,
		RetryCount:      retryCount,
		CanRetry:        canRetry,
		FailedAt:        time.Now(),
	}
}

func NewWorkflowExpiredEvent(workflowID, tenantID, paymentID sharedDomain.ID, currentState string, duration time.Duration) WorkflowExpiredEvent {
	return WorkflowExpiredEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"workflow.expired",
			workflowID,
			"Workflow",
			sharedDomain.ID{},
			tenantID,
		),
		WorkflowID:    workflowID,
		PaymentID:     paymentID,
		CurrentState:  currentState,
		Duration:      duration,
		ExpiredAt:     time.Now(),
	}
}
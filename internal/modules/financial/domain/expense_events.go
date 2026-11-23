package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// ExpenseCreatedEvent is emitted when a new expense is created (draft state).
type ExpenseCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	Category   ExpenseCategory   `json:"category"`
	BearerType ExpenseBearerType `json:"bearer_type"`
	SourceType ExpenseSourceType `json:"source_type"`
	Amount     sharedDomain.Money `json:"amount"`
}

// NewExpenseCreatedEvent constructs an ExpenseCreatedEvent from an expense aggregate.
func NewExpenseCreatedEvent(expense *Expense, actorID sharedDomain.ID) ExpenseCreatedEvent {
	event := ExpenseCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"expense.created",
			expense.ID,
			"Expense",
			actorID,
			expense.TenantID,
		),
		Category:   expense.Category,
		BearerType: expense.BearerType,
		SourceType: expense.SourceType,
		Amount:     expense.Amount,
	}

	event.Payload["category"] = string(expense.Category)
	event.Payload["bearer_type"] = string(expense.BearerType)
	event.Payload["source_type"] = string(expense.SourceType)
	event.Payload["amount"] = expense.Amount
	event.Payload["description"] = expense.Description

	return event
}

// ExpenseSubmittedEvent is emitted when an expense moves from draft to pending_approval.
type ExpenseSubmittedEvent struct {
	sharedDomain.BaseDomainEvent
	Category ExpenseCategory `json:"category"`
	Amount   sharedDomain.Money `json:"amount"`
}

// NewExpenseSubmittedEvent constructs an ExpenseSubmittedEvent from an expense aggregate.
func NewExpenseSubmittedEvent(expense *Expense, actorID sharedDomain.ID) ExpenseSubmittedEvent {
	event := ExpenseSubmittedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"expense.submitted",
			expense.ID,
			"Expense",
			actorID,
			expense.TenantID,
		),
		Category: expense.Category,
		Amount:   expense.Amount,
	}

	event.Payload["category"] = string(expense.Category)
	event.Payload["amount"] = expense.Amount
	event.Payload["bearer_type"] = string(expense.BearerType)

	return event
}

// ExpenseApprovedEvent is emitted when an expense is approved.
// The application layer uses this event to trigger ledger accrual posting in Phase 2.
type ExpenseApprovedEvent struct {
	sharedDomain.BaseDomainEvent
	ApproverID sharedDomain.ID    `json:"approver_id"`
	Category   ExpenseCategory    `json:"category"`
	BearerType ExpenseBearerType  `json:"bearer_type"`
	Amount     sharedDomain.Money `json:"amount"`
}

// NewExpenseApprovedEvent constructs an ExpenseApprovedEvent from an expense aggregate.
func NewExpenseApprovedEvent(expense *Expense, actorID sharedDomain.ID) ExpenseApprovedEvent {
	event := ExpenseApprovedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"expense.approved",
			expense.ID,
			"Expense",
			actorID,
			expense.TenantID,
		),
		ApproverID: actorID,
		Category:   expense.Category,
		BearerType: expense.BearerType,
		Amount:     expense.Amount,
	}

	event.Payload["approver_id"] = actorID.String()
	event.Payload["category"] = string(expense.Category)
	event.Payload["bearer_type"] = string(expense.BearerType)
	event.Payload["amount"] = expense.Amount

	if expense.BearerID != nil {
		event.Payload["bearer_id"] = expense.BearerID.String()
	}
	if expense.PropertyID != nil {
		event.Payload["property_id"] = expense.PropertyID.String()
	}
	if expense.VendorID != nil {
		event.Payload["vendor_id"] = expense.VendorID.String()
	}

	return event
}

// ExpenseRejectedEvent is emitted when an approver declines an expense.
type ExpenseRejectedEvent struct {
	sharedDomain.BaseDomainEvent
	RejecterID     sharedDomain.ID `json:"rejecter_id"`
	RejectionNote  string          `json:"rejection_note"`
	Category       ExpenseCategory `json:"category"`
}

// NewExpenseRejectedEvent constructs an ExpenseRejectedEvent from an expense aggregate.
func NewExpenseRejectedEvent(expense *Expense, actorID sharedDomain.ID) ExpenseRejectedEvent {
	event := ExpenseRejectedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"expense.rejected",
			expense.ID,
			"Expense",
			actorID,
			expense.TenantID,
		),
		RejecterID:    actorID,
		RejectionNote: expense.RejectionNote,
		Category:      expense.Category,
	}

	event.Payload["rejecter_id"] = actorID.String()
	event.Payload["rejection_note"] = expense.RejectionNote
	event.Payload["category"] = string(expense.Category)

	return event
}

// ExpensePaidEvent is emitted when an expense transitions to paid.
// The application layer uses this event to post the cash-out ledger entry in Phase 2.
// Phase 6: SourceType and SourceID are included so the tax module's reverse handler
// can identify tax installment expenses and mark the installment paid.
type ExpensePaidEvent struct {
	sharedDomain.BaseDomainEvent
	Category   ExpenseCategory    `json:"category"`
	BearerType ExpenseBearerType  `json:"bearer_type"`
	Amount     sharedDomain.Money `json:"amount"`
	SourceType ExpenseSourceType  `json:"source_type"`
	SourceID   *sharedDomain.ID   `json:"source_id,omitempty"`
}

// NewExpensePaidEvent constructs an ExpensePaidEvent from an expense aggregate.
func NewExpensePaidEvent(expense *Expense, actorID sharedDomain.ID) ExpensePaidEvent {
	event := ExpensePaidEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"expense.paid",
			expense.ID,
			"Expense",
			actorID,
			expense.TenantID,
		),
		Category:   expense.Category,
		BearerType: expense.BearerType,
		Amount:     expense.Amount,
		SourceType: expense.SourceType,
		SourceID:   expense.SourceID,
	}

	event.Payload["category"] = string(expense.Category)
	event.Payload["bearer_type"] = string(expense.BearerType)
	event.Payload["amount"] = expense.Amount
	event.Payload["source_type"] = string(expense.SourceType)

	if expense.SourceID != nil {
		event.Payload["source_id"] = expense.SourceID.String()
	}
	if expense.PaidDate != nil {
		event.Payload["paid_date"] = expense.PaidDate.String()
	}
	if expense.VendorID != nil {
		event.Payload["vendor_id"] = expense.VendorID.String()
	}

	return event
}

// ExpenseVoidedEvent is emitted when an expense is voided.
// If the expense had been approved, the application layer posts a reversing ledger entry.
type ExpenseVoidedEvent struct {
	sharedDomain.BaseDomainEvent
	Category             ExpenseCategory    `json:"category"`
	Amount               sharedDomain.Money `json:"amount"`
	HadLedgerEntries     bool               `json:"had_ledger_entries"`
}

// NewExpenseVoidedEvent constructs an ExpenseVoidedEvent from an expense aggregate.
func NewExpenseVoidedEvent(expense *Expense, actorID sharedDomain.ID) ExpenseVoidedEvent {
	hadLedgerEntries := expense.AccrualTransactionID != nil

	event := ExpenseVoidedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"expense.voided",
			expense.ID,
			"Expense",
			actorID,
			expense.TenantID,
		),
		Category:         expense.Category,
		Amount:           expense.Amount,
		HadLedgerEntries: hadLedgerEntries,
	}

	event.Payload["category"] = string(expense.Category)
	event.Payload["amount"] = expense.Amount
	event.Payload["had_ledger_entries"] = hadLedgerEntries

	if expense.AccrualTransactionID != nil {
		event.Payload["accrual_transaction_id"] = expense.AccrualTransactionID.String()
	}

	return event
}

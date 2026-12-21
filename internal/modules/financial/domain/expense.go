package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Expense is the root aggregate for any cost the agency incurs or processes,
// regardless of source (manual entry, work order, recurring schedule, tax module,
// or bulk import).
//
// The aggregate follows the same GORM/JSONB patterns as the rest of the financial
// module: no separate model struct — GORM tags live directly on the domain struct.
// Table: financial.expenses.
type Expense struct {
	sharedDomain.AggregateRoot

	// Classification
	Category    ExpenseCategory `json:"category"`
	Subcategory string          `json:"subcategory,omitempty"`
	Description string          `json:"description"`
	Reference   string          `json:"reference,omitempty"` // external invoice/bill ref

	// Financial — all stored as JSONB via sharedDomain.Money
	Amount      sharedDomain.Money  `json:"amount"`
	TaxAmount   *sharedDomain.Money `json:"tax_amount,omitempty"`
	TotalAmount sharedDomain.Money  `json:"total_amount"`

	// Attribution — who bears the cost
	BearerType ExpenseBearerType `json:"bearer_type"`
	BearerID   *sharedDomain.ID  `json:"bearer_id,omitempty"` // nil for agency bearer

	// Property / unit / lease context
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	UnitID     *sharedDomain.ID `json:"unit_id,omitempty"`
	LeaseID    *sharedDomain.ID `json:"lease_id,omitempty"`

	// Source — how the expense was created
	SourceType ExpenseSourceType `json:"source_type"`
	SourceID   *sharedDomain.ID  `json:"source_id,omitempty"`

	// Vendor / payee
	VendorID   *sharedDomain.ID `json:"vendor_id,omitempty"`
	VendorName string           `json:"vendor_name,omitempty"` // denormalized snapshot

	// Statement-line attributes — see statement_line_attributes.go.
	Purpose          LinePurpose   `json:"purpose"`
	FundedBy         FundedBy      `json:"funded_by,omitempty"`
	Channel          string        `json:"channel,omitempty"`
	ChannelDetail    string        `json:"channel_detail,omitempty"`
	PaymentReference string        `json:"payment_reference,omitempty"`
	RecipientType    RecipientType `json:"recipient_type,omitempty"`
	RecipientName    string        `json:"recipient_name,omitempty"`

	// Lifecycle
	Status       ExpenseStatus `json:"status"`
	IncurredDate time.Time     `json:"incurred_date"`
	DueDate      *time.Time    `json:"due_date,omitempty"`
	PaidDate     *time.Time    `json:"paid_date,omitempty"`

	// Approval workflow
	ApprovedBy    *sharedDomain.ID `json:"approved_by,omitempty"`
	ApprovedAt    *time.Time       `json:"approved_at,omitempty"`
	RejectedBy    *sharedDomain.ID `json:"rejected_by,omitempty"`
	RejectedAt    *time.Time       `json:"rejected_at,omitempty"`
	RejectionNote string           `json:"rejection_note,omitempty"`

	// Ledger linkage — populated by Phase 2 posting wiring
	AccrualTransactionID *sharedDomain.ID `json:"accrual_transaction_id,omitempty"`
	PaymentTransactionID *sharedDomain.ID `json:"payment_transaction_id,omitempty"`
	VoidTransactionID    *sharedDomain.ID `json:"void_transaction_id,omitempty"`

	// Documents — file IDs stored in the documents module, kept as JSONB array
	Receipts []sharedDomain.ID `json:"receipts,omitempty"`

	// Recurring schedule linkage
	RecurringScheduleID *sharedDomain.ID `json:"recurring_schedule_id,omitempty"`

	// Extensibility
	Metadata sharedDomain.JSONMap `json:"metadata,omitempty"`
}

// TableName returns the GORM table name.
func (Expense) TableName() string {
	return "financial.expenses"
}

// NewExpense creates a new Expense in draft status after validating core invariants.
//
// Validation rules:
//   - description must be non-empty
//   - amount must be positive
//   - incurredDate must not be in the future (up to 24 h tolerance for timezone skew)
//   - category and bearerType must be valid enum values
//   - sourceType must be a valid enum value
func NewExpense(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	category ExpenseCategory,
	description string,
	amount sharedDomain.Money,
	bearerType ExpenseBearerType,
	sourceType ExpenseSourceType,
	incurredDate time.Time,
) (*Expense, error) {
	if description == "" {
		return nil, sharedDomain.NewDomainError("invalid_description", "description is required")
	}
	if !amount.IsPositive() {
		return nil, sharedDomain.NewDomainError("invalid_amount", "amount must be positive")
	}
	if incurredDate.After(time.Now().UTC().Add(24 * time.Hour)) {
		return nil, sharedDomain.NewDomainError("invalid_incurred_date", "incurred date cannot be in the future")
	}
	if !category.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_category", "expense category is not valid")
	}
	if !bearerType.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_bearer_type", "expense bearer type is not valid")
	}
	if !sourceType.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_source_type", "expense source type is not valid")
	}

	expense := &Expense{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Category:      category,
		Description:   description,
		Amount:        amount,
		TotalAmount:   amount, // no tax by default; caller may set TaxAmount and call RecalculateTotal
		BearerType:    bearerType,
		SourceType:    sourceType,
		Purpose:       DefaultPurposeForBearer(bearerType),
		Status:        ExpenseStatusDraft,
		IncurredDate:  incurredDate.UTC(),
		Receipts:      make([]sharedDomain.ID, 0),
		Metadata:      make(sharedDomain.JSONMap),
	}

	if bearerType == ExpenseBearerOwner || bearerType == ExpenseBearerPassthrough {
		expense.FundedBy = FundedByOwnerFunds
	}

	expense.AddEvent(NewExpenseCreatedEvent(expense, createdBy))

	return expense, nil
}

// LineAttributes returns the expense's statement-line attributes.
func (e *Expense) LineAttributes() LineAttributes {
	return LineAttributes{
		Purpose: e.Purpose, FundedBy: e.FundedBy,
		Channel: e.Channel, ChannelDetail: e.ChannelDetail, PaymentReference: e.PaymentReference,
		RecipientType: e.RecipientType, RecipientName: e.RecipientName,
	}
}

// SetLineAttributes validates and applies statement-line attributes, filling
// defaults from the bearer (see NormalizeLineAttributes).
func (e *Expense) SetLineAttributes(a LineAttributes) error {
	n, err := NormalizeLineAttributes(a, e.BearerType)
	if err != nil {
		return err
	}
	e.Purpose, e.FundedBy = n.Purpose, n.FundedBy
	e.Channel, e.ChannelDetail, e.PaymentReference = n.Channel, n.ChannelDetail, n.PaymentReference
	e.RecipientType, e.RecipientName = n.RecipientType, n.RecipientName
	return nil
}

// Submit transitions the expense from draft to pending_approval.
func (e *Expense) Submit() error {
	if !e.Status.CanTransitionTo(ExpenseStatusPendingApproval) {
		return e.Status.transitionError(ExpenseStatusPendingApproval)
	}
	e.Status = ExpenseStatusPendingApproval
	e.IncrementVersion()
	e.AddEvent(NewExpenseSubmittedEvent(e, e.CreatedBy))
	return nil
}

// Approve transitions the expense from pending_approval to approved.
// It records who approved and when.
func (e *Expense) Approve(approverID sharedDomain.ID) error {
	if !e.Status.CanTransitionTo(ExpenseStatusApproved) {
		return e.Status.transitionError(ExpenseStatusApproved)
	}
	now := time.Now().UTC()
	e.Status = ExpenseStatusApproved
	e.ApprovedBy = &approverID
	e.ApprovedAt = &now
	e.IncrementVersion()
	e.AddEvent(NewExpenseApprovedEvent(e, approverID))
	return nil
}

// Reject transitions the expense from pending_approval to rejected.
// A non-empty reason is required for auditability.
func (e *Expense) Reject(rejecterID sharedDomain.ID, reason string) error {
	if reason == "" {
		return sharedDomain.NewDomainError("missing_rejection_reason", "rejection reason is required")
	}
	if !e.Status.CanTransitionTo(ExpenseStatusRejected) {
		return e.Status.transitionError(ExpenseStatusRejected)
	}
	now := time.Now().UTC()
	e.Status = ExpenseStatusRejected
	e.RejectedBy = &rejecterID
	e.RejectedAt = &now
	e.RejectionNote = reason
	e.IncrementVersion()
	e.AddEvent(NewExpenseRejectedEvent(e, rejecterID))
	return nil
}

// MarkPaid transitions the expense from approved to paid.
// It records the payment date.
func (e *Expense) MarkPaid(paidAt time.Time) error {
	if !e.Status.CanTransitionTo(ExpenseStatusPaid) {
		return e.Status.transitionError(ExpenseStatusPaid)
	}
	paidAtUTC := paidAt.UTC()
	e.Status = ExpenseStatusPaid
	e.PaidDate = &paidAtUTC
	e.IncrementVersion()
	e.AddEvent(NewExpensePaidEvent(e, e.CreatedBy))
	return nil
}

// Void transitions the expense from approved or paid to voided.
// A non-empty reason is required. If the expense had ledger entries, a reversing
// entry will be posted by the application layer (Phase 2).
func (e *Expense) Void(reason string) error {
	if reason == "" {
		return sharedDomain.NewDomainError("missing_void_reason", "void reason is required")
	}
	if !e.Status.CanTransitionTo(ExpenseStatusVoided) {
		return e.Status.transitionError(ExpenseStatusVoided)
	}
	e.Status = ExpenseStatusVoided
	e.IncrementVersion()
	e.AddEvent(NewExpenseVoidedEvent(e, e.CreatedBy))
	return nil
}

// AttachReceipt appends a file ID to the Receipts list.
func (e *Expense) AttachReceipt(fileID sharedDomain.ID) {
	e.Receipts = append(e.Receipts, fileID)
	e.IncrementVersion()
}

// RemoveReceipt removes a file ID from the Receipts list.
// Returns a domain error if the file ID is not found.
func (e *Expense) RemoveReceipt(fileID sharedDomain.ID) error {
	for i, id := range e.Receipts {
		if id == fileID {
			e.Receipts = append(e.Receipts[:i], e.Receipts[i+1:]...)
			e.IncrementVersion()
			return nil
		}
	}
	return sharedDomain.NewDomainError("receipt_not_found", "receipt file ID not found on this expense")
}

// CanBeEdited returns true only when the expense is in draft status.
func (e *Expense) CanBeEdited() bool {
	return e.Status == ExpenseStatusDraft
}

// CanBeDeleted returns true only when the expense is in draft status.
func (e *Expense) CanBeDeleted() bool {
	return e.Status == ExpenseStatusDraft
}

// IsFinalized returns true when the expense has reached a terminal or committed state:
// approved, paid, voided, or rejected.
func (e *Expense) IsFinalized() bool {
	switch e.Status {
	case ExpenseStatusApproved, ExpenseStatusPaid, ExpenseStatusVoided, ExpenseStatusRejected:
		return true
	}
	return false
}

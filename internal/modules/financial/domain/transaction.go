package domain

import (
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Transaction represents a financial transaction in the system
type Transaction struct {
	sharedDomain.AggregateRoot

	// Transaction identification
	TransactionNumber string `json:"transaction_number"`
	ExternalReference string `json:"external_reference,omitempty"`

	// Transaction details
	TransactionType string `json:"transaction_type"`
	Description     string `json:"description"`

	// Category classifies the kind of financial movement this transaction
	// represents. Drives the LedgerProjector's debit/credit derivation in P3.
	// Must be a valid FinancialMovementCategory value; defaults to CategoryUnknown
	// for rows pre-dating this column.
	Category FinancialMovementCategory `json:"category"`

	// SourceType + SourceID identify the originating record (import job row,
	// payment batch, owner advance, etc.). Optional but strongly recommended
	// for traceability. The pair is indexed via idx_transactions_source.
	SourceType string           `json:"source_type,omitempty"`
	SourceID   *sharedDomain.ID `json:"source_id,omitempty"`

	// IdempotencyKey allows callers to guard against duplicate inserts on retry
	// (most commonly the legacy import re-running with the same job_id).
	// Unique per tenant when non-NULL — enforced by uq_transactions_tenant_idempotency_key.
	//
	// Pointer so empty-string callers map cleanly to SQL NULL. With a plain string
	// the Go zero value "" would be persisted, then the next caller passing "" would
	// collide on the partial unique index (which treats "" as a regular non-NULL value).
	// TransactionService.CreateTransaction normalises request.IdempotencyKey == ""
	// into nil before persisting.
	IdempotencyKey *string `json:"idempotency_key,omitempty"`

	// Amount information
	Amount   sharedDomain.Money `json:"amount"`
	Currency string             `json:"currency"`

	// Commission information
	CommissionAmount sharedDomain.Money `json:"commission_amount"`
	CommissionRate   float64            `json:"commission_rate"`

	// Transaction parties
	ClientID   sharedDomain.ID `json:"client_id"`
	ClientName string          `json:"client_name"`
	AgentID    sharedDomain.ID `json:"agent_id"`
	AgentName  string          `json:"agent_name"`

	// Related entities
	PropertyID    sharedDomain.ID  `json:"property_id"`
	PropertyTitle string           `json:"property_title"`
	ContractID    *sharedDomain.ID `json:"contract_id,omitempty"`
	InvoiceID     *sharedDomain.ID `json:"invoice_id,omitempty"`
	PaymentID     *sharedDomain.ID `json:"payment_id,omitempty"`

	// Status and timing
	Status        TransactionStatus    `json:"status"`
	StatusHistory sharedDomain.JSONRaw `json:"status_history"`

	// Dates
	TransactionDate time.Time  `json:"transaction_date"`
	EffectiveDate   time.Time  `json:"effective_date"`
	CompletedAt     *time.Time `json:"completed_at,omitempty"`
	CancelledAt     *time.Time `json:"cancelled_at,omitempty"`

	// Financial details
	TaxAmount sharedDomain.Money `json:"tax_amount"`
	TaxRate   float64            `json:"tax_rate"`
	NetAmount sharedDomain.Money `json:"net_amount"`

	// Commission tracking
	CommissionStatus    CommissionStatus `json:"commission_status"`
	CommissionDueDate   *time.Time       `json:"commission_due_date,omitempty"`
	CommissionPaidDate  *time.Time       `json:"commission_paid_date,omitempty"`
	CommissionPaymentID *sharedDomain.ID `json:"commission_payment_id,omitempty"`

	// Additional information
	Notes    string               `json:"notes,omitempty"`
	Tags     []string             `json:"tags"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`

	// Audit information
	Source       string           `json:"source"` // manual, import, api, etc.
	LedgerStatus string           `json:"ledger_status"`
	ImportJobID  *string          `json:"import_job_id,omitempty"`
	ApprovedBy   *sharedDomain.ID `json:"approved_by,omitempty"`
	ApprovedAt   *time.Time       `json:"approved_at,omitempty"`

	// DebitAccount and CreditAccount are transient hints set by writers that use the
	// manual_adjustment category.  They are NOT persisted to the DB (gorm:"-") but are
	// required by the LedgerProjector.deriveManualAdjustment path.  Writers must stamp
	// these before calling LedgerProjector.ProjectInline.
	DebitAccount  string `json:"debit_account,omitempty"`
	CreditAccount string `json:"credit_account,omitempty"`

	// BearerType and HasVendor are transient routing hints for the vendor_payment /
	// expense_accrual projector shape.  NOT persisted (gorm:"-").  Writers that call
	// postExpenseAccrualAltB must stamp these on the returned Transaction before
	// calling LedgerProjector.ProjectInline so deriveVendorPayment can select the
	// correct multi-leg shape that matches the legacy PostExpenseAccrual behaviour.
	BearerType string `json:"bearer_type,omitempty"`
	HasVendor  bool   `json:"has_vendor,omitempty"`
	// BearerID and VendorID carry the expense's resolved bearer and vendor to the
	// projector. Approval can fill the bearer from the property before the expense
	// row is saved, so the projector must not rely on reading the row back.
	BearerID *sharedDomain.ID `json:"bearer_id,omitempty"`
	VendorID *sharedDomain.ID `json:"vendor_id,omitempty"`
}

// TransactionStatus represents the current status of a transaction
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusActive    TransactionStatus = "active"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusCancelled TransactionStatus = "cancelled"
	TransactionStatusDisputed  TransactionStatus = "disputed"
	TransactionStatusRefunded  TransactionStatus = "refunded"
)

// CommissionStatus represents the status of commission payment
type CommissionStatus string

const (
	CommissionStatusPending    CommissionStatus = "pending"
	CommissionStatusCalculated CommissionStatus = "calculated"
	CommissionStatusApproved   CommissionStatus = "approved"
	CommissionStatusPaid       CommissionStatus = "paid"
	CommissionStatusCancelled  CommissionStatus = "cancelled"
)

// TransactionStatusChange tracks status changes over time
type TransactionStatusChange struct {
	Status    TransactionStatus `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	ChangedBy *sharedDomain.ID  `json:"changed_by,omitempty"`
	Reason    string            `json:"reason,omitempty"`
	Details   string            `json:"details,omitempty"`
}

// Commission represents a calculated commission for a transaction
//
// BaseAmount/CommissionAmount reconcile to the real financial.commissions
// schema (migration 20250902002545): there is no jsonb Money column, only
// plain BIGINT amount columns paired with separate base_currency/
// commission_currency CHAR(3) columns. The *Value/*Currency fields below are
// what GORM actually reads/writes; the Money-typed fields are gorm:"-"
// (business-logic-facing only) and are kept in sync via
// BeforeCreate/BeforeUpdate/AfterFind, mirroring exactly how
// commission_sqlc_reader.go's commissionRowToDomain builds Money from the
// bigint+currency column pairs (see that file for the read-side twin of this
// mapping). This is the same dual-mapping pattern InvoiceItem uses for
// UnitPriceNumeric/UnitPrice.
//
// TransactionType, PropertyID, and ClientID were removed: the table has no
// matching columns (transaction_type/property_id/client_id don't exist on
// financial.commissions) and the GORM write path that populated them was
// dead code (CommissionRepository.Create has no live caller — see
// CommissionService.CreateCommission / TransactionService.createCommissionRecord).
type Commission struct {
	sharedDomain.AggregateRoot

	// Commission identification
	CommissionNumber string `json:"commission_number"`

	// Related transaction
	TransactionID sharedDomain.ID `json:"transaction_id"`

	// Agent information
	AgentID   sharedDomain.ID `json:"agent_id"`
	AgentName string          `json:"agent_name"`

	// Commission calculation — raw columns GORM persists (BIGINT + CHAR(3)).
	BaseAmountValue       int64   `json:"-"`
	BaseCurrency          string  `json:"-"`
	CommissionRate        float64 `json:"commission_rate"`
	CommissionAmountValue int64   `json:"-"`
	CommissionCurrency    string  `json:"-"`

	// Commission calculation — business-logic-facing Money views of the raw
	// columns above. Not persisted directly (gorm:"-"); synchronized via
	// BeforeCreate/BeforeUpdate/AfterFind.
	BaseAmount       sharedDomain.Money `json:"base_amount"`
	CommissionAmount sharedDomain.Money `json:"commission_amount"`

	// Status and timing
	Status       CommissionStatus `json:"status"`
	CalculatedAt time.Time        `json:"calculated_at"`
	DueDate      time.Time        `json:"due_date"`
	PaidAt       *time.Time       `json:"paid_at,omitempty"`

	// Payment information
	PaymentID *sharedDomain.ID `json:"payment_id,omitempty"`

	// Additional information
	Notes    string               `json:"notes,omitempty"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// NOTE: the former Commission GORM lifecycle hooks (BeforeCreate/BeforeUpdate
// syncing the raw amount/currency columns from the Money fields, AfterFind
// rehydrating them) were removed with the GORM exit — commission persistence is
// sqlc/pgx; commission_pgx_writer.go maps the columns directly from the Money
// fields and commission_sqlc_reader.go rehydrates them on read.

// Revenue represents revenue tracking for the system
type Revenue struct {
	sharedDomain.AggregateRoot

	// Revenue identification
	RevenueNumber string `json:"revenue_number"`

	// Revenue details
	RevenueType string `json:"revenue_type"` // subscription, commission, transaction_fee
	Source      string `json:"source"`       // property_sale, rental, commission
	// Amount is the domain-facing Money value object. It is intentionally excluded
	// from GORM (gorm:"-") because sharedDomain.Money implements driver.Valuer /
	// sql.Scanner for a single JSONB column (see Money.GormDataType), but
	// financial.revenues stores the amount as a plain BIGINT + a separate
	// currency column. AmountValue carries the numeric value to/from that BIGINT
	// column; the BeforeSave/AfterFind hooks below keep Amount and AmountValue
	// (and Currency) synchronized.
	Amount      sharedDomain.Money `json:"amount"`
	AmountValue int64              `json:"-"`
	Currency    string             `json:"currency"`

	// Period information
	Period     string    `json:"period"`
	StartDate  time.Time `json:"start_date"`
	EndDate    time.Time `json:"end_date"`
	RecordedAt time.Time `json:"recorded_at"`

	// Related entities
	PropertyID    *sharedDomain.ID `json:"property_id,omitempty"`
	TransactionID *sharedDomain.ID `json:"transaction_id,omitempty"`
	AgentID       *sharedDomain.ID `json:"agent_id,omitempty"`

	// Categorization
	// Category is NOT persisted: the physical "category" column is already owned
	// by RevenueType (see gorm:"column:category" above). Having both RevenueType
	// and Category map to the same column caused GORM to emit "category" twice
	// in the INSERT column list. Category remains available in-memory (e.g. set
	// by CreateRevenue from the request) for callers within the same request,
	// but does not round-trip through the database.
	Category    string `json:"category,omitempty"`
	Subcategory string `json:"subcategory,omitempty"`

	// Additional information
	Notes    string               `json:"notes,omitempty"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// NOTE: the former Revenue GORM lifecycle hooks (BeforeCreate/BeforeUpdate
// syncing AmountValue/Currency from the Money field, AfterFind rehydrating
// Amount) were removed with the GORM exit — revenue persistence is sqlc/pgx;
// revenue_sqlc_writer.go copies Amount→AmountValue/Currency on write and
// revenue_sqlc_reader.go rehydrates Amount on read.

// NewTransaction creates a new transaction
func NewTransaction(
	transactionType, description string,
	amount sharedDomain.Money,
	clientID, agentID, propertyID, tenantID, createdBy sharedDomain.ID,
	clientName, agentName, propertyTitle string,
) *Transaction {
	now := time.Now().UTC()

	transaction := &Transaction{
		AggregateRoot:     sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		TransactionNumber: generateTransactionNumber(),
		TransactionType:   transactionType,
		Category:          CategoryUnknown,
		Description:       description,
		Amount:            amount,
		Currency:          amount.Currency,
		ClientID:          clientID,
		ClientName:        clientName,
		AgentID:           agentID,
		AgentName:         agentName,
		PropertyID:        propertyID,
		PropertyTitle:     propertyTitle,
		Status:            TransactionStatusPending,
		TransactionDate:   now,
		EffectiveDate:     now,
		CommissionStatus:  CommissionStatusPending,
		Source:            "manual",
		StatusHistory:     sharedDomain.JSONRaw("[]"),
		Tags:              make([]string, 0),
		Metadata:          sharedDomain.JSONRaw("{}"),
	}

	// Initialize zero amounts
	transaction.CommissionAmount = sharedDomain.Money{Amount: 0, Currency: amount.Currency}
	transaction.TaxAmount = sharedDomain.Money{Amount: 0, Currency: amount.Currency}
	transaction.NetAmount = amount

	// Add initial status change
	transaction.addStatusChange(TransactionStatusPending, &createdBy, "Transaction created", "")

	// NOTE: The TransactionCreatedEvent is emitted by TransactionService.CreateTransaction
	// (not here) so it can include the full transaction state (category, source fields,
	// idempotency key) after all optional fields have been set. The service calls
	// ClearEvents() then AddEvent(NewTransactionCreatedEvent(tx, createdBy)).

	return transaction
}

// UpdateStatus updates the transaction status and adds to history
func (t *Transaction) UpdateStatus(newStatus TransactionStatus, changedBy *sharedDomain.ID, reason, details string) error {
	if t.Status == newStatus {
		return sharedDomain.NewDomainError("status_unchanged", "Transaction status is already "+string(newStatus))
	}

	// Validate status transition
	if !t.isValidStatusTransition(t.Status, newStatus) {
		return sharedDomain.NewDomainError("invalid_status_transition",
			"Cannot change status from "+string(t.Status)+" to "+string(newStatus))
	}

	t.Status = newStatus
	t.addStatusChange(newStatus, changedBy, reason, details)

	// Update timestamps based on status
	now := time.Now().UTC()
	switch newStatus {
	case TransactionStatusCompleted:
		if t.CompletedAt == nil {
			t.CompletedAt = &now
		}
		// Calculate commission when transaction completes
		t.calculateCommission()
	case TransactionStatusCancelled:
		if t.CancelledAt == nil {
			t.CancelledAt = &now
		}
		// Cancel any pending commission
		t.CommissionStatus = CommissionStatusCancelled
	}

	t.IncrementVersion()

	return nil
}

// CalculateCommission calculates the commission for this transaction
func (t *Transaction) calculateCommission() {
	if t.CommissionRate > 0 {
		t.CommissionAmount.Amount = int64(float64(t.Amount.Amount) * t.CommissionRate / 100)
		t.CommissionAmount.Currency = t.Amount.Currency
		t.CommissionStatus = CommissionStatusCalculated

		// Set commission due date (typically 30 days from completion)
		dueDate := time.Now().UTC().AddDate(0, 0, 30)
		t.CommissionDueDate = &dueDate

		// Emit commission calculated event
		t.AddEvent(NewCommissionCalculatedEvent(
			t.TenantID, t.PropertyID, t.ID, t.AgentID,
			t.CommissionAmount, t.CommissionRate, t.TransactionType,
		))
	}
}

// ApproveCommission marks the commission as approved
func (t *Transaction) ApproveCommission(approvedBy sharedDomain.ID) error {
	if t.CommissionStatus != CommissionStatusCalculated {
		return sharedDomain.NewDomainError("commission_not_calculated", "Commission must be calculated before approval")
	}

	t.CommissionStatus = CommissionStatusApproved
	t.ApprovedBy = &approvedBy
	now := time.Now().UTC()
	t.ApprovedAt = &now

	t.IncrementVersion()

	return nil
}

// MarkCommissionPaid marks the commission as paid
func (t *Transaction) MarkCommissionPaid(paymentID sharedDomain.ID) error {
	if t.CommissionStatus != CommissionStatusApproved {
		return sharedDomain.NewDomainError("commission_not_approved", "Commission must be approved before marking as paid")
	}

	t.CommissionStatus = CommissionStatusPaid
	t.CommissionPaymentID = &paymentID
	now := time.Now().UTC()
	t.CommissionPaidDate = &now

	t.IncrementVersion()

	return nil
}

// SetCommissionRate sets the commission rate for this transaction
func (t *Transaction) SetCommissionRate(rate float64) error {
	if t.Status == TransactionStatusCompleted {
		return sharedDomain.NewDomainError("transaction_completed", "Cannot change commission rate after completion")
	}

	if rate < 0 || rate > 100 {
		return sharedDomain.NewDomainError("invalid_commission_rate", "Commission rate must be between 0 and 100")
	}

	t.CommissionRate = rate
	t.IncrementVersion()

	return nil
}

// Cancel cancels the transaction
func (t *Transaction) Cancel(reason string, cancelledBy sharedDomain.ID) error {
	if t.Status == TransactionStatusCompleted {
		return sharedDomain.NewDomainError("cannot_cancel_completed", "Cannot cancel completed transaction")
	}

	return t.UpdateStatus(TransactionStatusCancelled, &cancelledBy, "Transaction cancelled", reason)
}

// IsCommissionDue checks if the commission is due for payment
func (t *Transaction) IsCommissionDue() bool {
	return t.CommissionStatus == CommissionStatusApproved &&
		t.CommissionDueDate != nil &&
		time.Now().UTC().After(*t.CommissionDueDate)
}

// GetFormattedAmount returns the amount formatted for display
func (t *Transaction) GetFormattedAmount() string {
	return formatMoney(t.Amount)
}

// GetFormattedCommission returns the commission amount formatted for display
func (t *Transaction) GetFormattedCommission() string {
	return formatMoney(t.CommissionAmount)
}

// Helper methods

func (t *Transaction) addStatusChange(status TransactionStatus, changedBy *sharedDomain.ID, reason, details string) {
	change := TransactionStatusChange{
		Status:    status,
		Timestamp: time.Now().UTC(),
		ChangedBy: changedBy,
		Reason:    reason,
		Details:   details,
	}

	// Convert to JSON array for storage
	var history []TransactionStatusChange
	if len(t.StatusHistory) > 0 {
		_ = json.Unmarshal(t.StatusHistory, &history)
	}
	history = append(history, change)
	if jsonBytes, err := json.Marshal(history); err == nil {
		t.StatusHistory = sharedDomain.JSONRaw(jsonBytes)
	}
}

func (t *Transaction) isValidStatusTransition(from, to TransactionStatus) bool {
	validTransitions := map[TransactionStatus][]TransactionStatus{
		TransactionStatusPending: {
			TransactionStatusActive,
			TransactionStatusCompleted,
			TransactionStatusCancelled,
		},
		TransactionStatusActive: {
			TransactionStatusCompleted,
			TransactionStatusCancelled,
			TransactionStatusDisputed,
		},
		TransactionStatusCompleted: {
			TransactionStatusDisputed,
			TransactionStatusRefunded,
		},
		TransactionStatusDisputed: {
			TransactionStatusCompleted,
			TransactionStatusCancelled,
		},
	}

	allowedTransitions, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == to {
			return true
		}
	}

	return false
}

// NewCommission creates a new commission record
func NewCommission(
	transactionID, agentID, tenantID sharedDomain.ID,
	agentName string,
	baseAmount sharedDomain.Money,
	commissionRate float64,
) *Commission {
	now := time.Now().UTC()

	commissionAmount := sharedDomain.Money{
		Amount:   int64(float64(baseAmount.Amount) * commissionRate / 100),
		Currency: baseAmount.Currency,
	}

	commission := &Commission{
		AggregateRoot:    sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.ID{}),
		CommissionNumber: generateCommissionNumber(),
		TransactionID:    transactionID,
		AgentID:          agentID,
		AgentName:        agentName,
		BaseAmount:       baseAmount,
		CommissionRate:   commissionRate,
		CommissionAmount: commissionAmount,
		Status:           CommissionStatusCalculated,
		CalculatedAt:     now,
		DueDate:          now.AddDate(0, 0, 30), // Due in 30 days
		Metadata:         sharedDomain.JSONRaw("{}"),
	}

	return commission
}

// NewRevenue creates a new revenue record
func NewRevenue(
	revenueType, source, period string,
	amount sharedDomain.Money,
	startDate, endDate time.Time,
	tenantID sharedDomain.ID,
) *Revenue {
	return &Revenue{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, sharedDomain.ID{}),
		RevenueNumber: generateRevenueNumber(),
		RevenueType:   revenueType,
		Source:        source,
		Amount:        amount,
		Currency:      amount.Currency,
		Period:        period,
		StartDate:     startDate,
		EndDate:       endDate,
		RecordedAt:    time.Now().UTC(),
		Metadata:      sharedDomain.JSONRaw("{}"),
	}
}

func generateTransactionNumber() string {
	timestamp := time.Now().Unix()
	return sharedDomain.GenerateUniqueCode("TXN", timestamp)
}

func generateCommissionNumber() string {
	timestamp := time.Now().Unix()
	return sharedDomain.GenerateUniqueCode("COM", timestamp)
}

func generateRevenueNumber() string {
	timestamp := time.Now().Unix()
	return sharedDomain.GenerateUniqueCode("REV", timestamp)
}

// TableName returns the table name for GORM
func (Transaction) TableName() string {
	return "financial.transactions"
}

// TableName returns the table name for GORM
func (Commission) TableName() string {
	return "financial.commissions"
}

// TableName returns the table name for GORM
func (Revenue) TableName() string {
	return "financial.revenues"
}

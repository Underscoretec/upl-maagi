package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerStatement represents a financial statement for an owner
type OwnerStatement struct {
	domain.AggregateRoot
	DeletedAt *time.Time `json:"deleted_at,omitempty"`

	// Statement identification
	StatementNumber string             `json:"statement_number"`
	StatementType   OwnerStatementType `json:"statement_type"`
	Period          StatementPeriod    `json:"period"`

	// Owner information
	OwnerID    domain.ID `json:"owner_id"`
	OwnerName  string    `json:"owner_name"`
	// OwnerSalutation is the owner's title code; empty for a company. Read-time
	// only (never persisted on the statement).
	OwnerSalutation string `json:"owner_salutation,omitempty"`
	OwnerEmail string    `json:"owner_email"`

	// Financial summary (JSONB — matches rental module Money pattern)
	GrossRentalIncome domain.Money `json:"gross_rental_income"`
	TotalExpenses     domain.Money `json:"total_expenses"`
	AgencyCommission  domain.Money `json:"agency_commission"`
	NetAmount         domain.Money `json:"net_amount"`
	TaxWithheld       domain.Money `json:"tax_withheld"`
	AmountDue         domain.Money `json:"amount_due"`

	// Statement status
	Status        OwnerStatementStatus `json:"status"`
	StatusHistory domain.JSONRaw       `json:"status_history"`

	// Phase 9: review/finalize lifecycle timestamps and actor IDs
	OpenedForReviewAt *time.Time `json:"opened_for_review_at,omitempty"`
	OpenedForReviewBy *domain.ID `json:"opened_for_review_by,omitempty"`
	FinalizedAt       *time.Time `json:"finalized_at,omitempty"`
	FinalizedBy       *domain.ID `json:"finalized_by,omitempty"`
	SentAt            *time.Time `json:"sent_at,omitempty"`
	SentBy            *domain.ID `json:"sent_by,omitempty"`
	DiscardedAt       *time.Time `json:"discarded_at,omitempty"`
	DiscardedBy       *domain.ID `json:"discarded_by,omitempty"`
	DiscardedReason   string     `json:"discarded_reason,omitempty"`
	ReopenedAt        *time.Time `json:"reopened_at,omitempty"`
	ReopenedBy        *domain.ID `json:"reopened_by,omitempty"`
	ReopenedReason    string     `json:"reopened_reason,omitempty"`

	// Wave 2.5: revision / supersede tracking
	RevisionNumber          int        `json:"revision_number"`
	SupersedesStatementID   *domain.ID `json:"supersedes_statement_id,omitempty"`
	SupersededByStatementID *domain.ID `json:"superseded_by_statement_id,omitempty"`
	SupersededAt            *time.Time `json:"superseded_at,omitempty"`
	SupersedeReason         string     `json:"supersede_reason"`

	// Phase 9: snapshot, annotations, deferrals
	SnapshotLineItems   domain.JSONMap `json:"snapshot_line_items,omitempty"`
	LineItemAnnotations domain.JSONMap `json:"line_item_annotations"`
	DeferredLineItemIDs domain.JSONMap `json:"deferred_line_item_ids"`

	// Dates
	IssuedDate time.Time  `json:"issued_date"`
	DueDate    time.Time  `json:"due_date"`
	SentDate   *time.Time `json:"sent_date"`
	PaidDate   *time.Time `json:"paid_date"`

	// Statement details
	RentalIncomes []OwnerRentalIncome `json:"rental_incomes"`
	Expenses      []OwnerExpense      `json:"expenses"`
	Adjustments   []OwnerAdjustment   `json:"adjustments"`

	// Payment information
	PaymentID        *domain.ID `json:"payment_id"`
	PaymentMethod    string     `json:"payment_method"`
	PaymentReference string     `json:"payment_reference"`

	// P9: batch remittance — populated by P7 auto-statement trigger (nil for manually generated statements)
	PaymentBatchID *domain.ID `json:"payment_batch_id,omitempty"`

	// Document references
	DocumentPath string `json:"document_path"`
	DocumentHash string `json:"document_hash"`

	// Tax management
	TaxManagement TaxManagementPreference `json:"tax_management"`
	TaxRate       float64                 `json:"tax_rate"`
	TaxAmount     domain.Money            `json:"tax_amount"`

	// Communication
	NotificationsSent  int        `json:"notifications_sent"`
	LastNotificationAt *time.Time `json:"last_notification_at"`

	// Metadata
	Notes    string         `json:"notes"`
	Metadata domain.JSONRaw `json:"metadata"`
}

// OwnerRentalIncome represents rental income for a specific property
type OwnerRentalIncome struct {
	domain.Entity
	StatementID domain.ID `json:"statement_id"`

	PropertyID        domain.ID `json:"property_id"`
	PropertyAddress   string    `json:"property_address"`
	PropertyReference string    `json:"property_reference"`

	// Rent details
	MonthlyRent  domain.Money `json:"monthly_rent"`
	RentPeriod   string       `json:"rent_period"`
	DaysInPeriod int          `json:"days_in_period"`

	// Payments received
	RentReceived     domain.Money `json:"rent_received"`
	PaidDate         *time.Time   `json:"paid_date"`
	PaymentReference string       `json:"payment_reference"`

	// Outstanding amounts
	OutstandingAmount domain.Money `json:"outstanding_amount"`

	// Renter information
	// RenterID is the renter's ID (not the multi-tenancy TenantID from Entity).
	RenterID   *domain.ID `json:"renter_id"`
	RenterName string     `json:"renter_name"`
	// RenterSalutation is the renter's title code; empty for a company. Read-time only.
	RenterSalutation string `json:"renter_salutation,omitempty"`

	// Commission details
	CommissionType   CommissionType `json:"commission_type"`
	CommissionRate   float64        `json:"commission_rate"`
	CommissionAmount domain.Money   `json:"commission_amount"`

	Notes string `json:"notes"`
}

// OwnerExpense represents an expense charged to the owner
type OwnerExpense struct {
	domain.Entity
	StatementID domain.ID `json:"statement_id"`

	PropertyID      *domain.ID `json:"property_id"`
	PropertyAddress string     `json:"property_address"`

	// Expense details
	ExpenseType OwnerExpenseType `json:"expense_type"`
	Category    string           `json:"category"`
	Description string           `json:"description"`
	Amount      domain.Money     `json:"amount"`

	// Documentation
	InvoiceReference string     `json:"invoice_reference"`
	InvoiceDate      *time.Time `json:"invoice_date"`
	VendorName       string     `json:"vendor_name"`
	VendorID         *domain.ID `json:"vendor_id"`

	// Approval
	IsApproved bool       `json:"is_approved"`
	ApprovedBy *domain.ID `json:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at"`

	Notes    string         `json:"notes"`
	Metadata domain.JSONRaw `json:"metadata"`
}

// OwnerAdjustment represents adjustments to the owner's statement
type OwnerAdjustment struct {
	domain.Entity
	StatementID domain.ID `json:"statement_id"`

	// Adjustment details
	AdjustmentType OwnerAdjustmentType `json:"adjustment_type"`
	Description    string              `json:"description"`
	Amount         domain.Money        `json:"amount"`
	IsCredit       bool                `json:"is_credit"`

	// Reference
	ReferenceID   *domain.ID `json:"reference_id"`
	ReferenceType string     `json:"reference_type"`

	// Approval
	IsApproved bool       `json:"is_approved"`
	ApprovedBy *domain.ID `json:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at"`

	Reason string `json:"reason"`
	Notes  string `json:"notes"`
}

// PaymentSchedule represents scheduled payments to owners
type PaymentSchedule struct {
	domain.Entity

	OwnerID      domain.ID           `json:"owner_id"`
	ScheduleType PaymentScheduleType `json:"schedule_type"`

	// Bi-monthly schedule (11th and 20th)
	PaymentDay1 int `json:"payment_day1"`
	PaymentDay2 int `json:"payment_day2"`

	// Status and preferences
	IsActive     bool `json:"is_active"`
	AutoGenerate bool `json:"auto_generate"`

	// Payment method preferences
	PreferredPaymentMethod string     `json:"preferred_payment_method"`
	BankAccountID          *domain.ID `json:"bank_account_id"`

	// Thresholds
	MinimumAmount domain.Money `json:"minimum_amount"`
	HoldThreshold domain.Money `json:"hold_threshold"`

	// Last execution
	LastExecuted  *time.Time `json:"last_executed"`
	NextExecution time.Time  `json:"next_execution"`

	// Configuration
	Configuration domain.JSONRaw `json:"configuration"`
	Notes         string         `json:"notes"`
}

// Enums and types
type OwnerStatementType string

const (
	StatementTypeMonthly   OwnerStatementType = "monthly"
	StatementTypeQuarterly OwnerStatementType = "quarterly"
	StatementTypeAnnual    OwnerStatementType = "annual"
	StatementTypeOnDemand  OwnerStatementType = "on_demand"
)

type OwnerStatementStatus string

const (
	StatementStatusDraft     OwnerStatementStatus = "draft"
	StatementStatusIssued    OwnerStatementStatus = "issued"
	StatementStatusSent      OwnerStatementStatus = "sent"
	StatementStatusViewed    OwnerStatementStatus = "viewed"
	StatementStatusPaid      OwnerStatementStatus = "paid"
	StatementStatusDisputed  OwnerStatementStatus = "disputed"
	StatementStatusCancelled OwnerStatementStatus = "cancelled"

	// Phase 9: review/finalize lifecycle
	OwnerStatementStatusDraft         OwnerStatementStatus = "draft"
	OwnerStatementStatusPendingReview OwnerStatementStatus = "pending_review"
	OwnerStatementStatusFinalized     OwnerStatementStatus = "finalized"
	OwnerStatementStatusSent          OwnerStatementStatus = "sent"
	OwnerStatementStatusDiscarded     OwnerStatementStatus = "discarded"
	OwnerStatementStatusReopened      OwnerStatementStatus = "reopened"

	// Wave 2.5: statement supersede
	OwnerStatementStatusSuperseded OwnerStatementStatus = "superseded"
)

type OwnerExpenseType string

const (
	ExpenseTypeMaintenance OwnerExpenseType = "maintenance"
	ExpenseTypeRepair      OwnerExpenseType = "repair"
	ExpenseTypeInsurance   OwnerExpenseType = "insurance"
	ExpenseTypeUtility     OwnerExpenseType = "utility"
	ExpenseTypeTax         OwnerExpenseType = "tax"
	ExpenseTypeFee         OwnerExpenseType = "fee"
	ExpenseTypeCommission  OwnerExpenseType = "commission"
	ExpenseTypeOther       OwnerExpenseType = "other"
)

type OwnerAdjustmentType string

const (
	AdjustmentTypeCredit     OwnerAdjustmentType = "credit"
	AdjustmentTypeDebit      OwnerAdjustmentType = "debit"
	AdjustmentTypeRefund     OwnerAdjustmentType = "refund"
	AdjustmentTypeCorrection OwnerAdjustmentType = "correction"
	AdjustmentTypePenalty    OwnerAdjustmentType = "penalty"
	AdjustmentTypeBonus      OwnerAdjustmentType = "bonus"
)

type PaymentScheduleType string

const (
	ScheduleTypeBiMonthly PaymentScheduleType = "bi_monthly"
	ScheduleTypeMonthly   PaymentScheduleType = "monthly"
	ScheduleTypeWeekly    PaymentScheduleType = "weekly"
	ScheduleTypeCustom    PaymentScheduleType = "custom"
)

// Use existing types from owner.go - remove duplicates

// StatementPeriod represents the period covered by a statement
type StatementPeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	Month     int       `json:"month"`
	Year      int       `json:"year"`
	Quarter   int       `json:"quarter"`
}

// MonthKey is the statement's month as YYYY-MM, from its stored year and month.
// StartDate is read back in the server's time zone, so the first of the month
// at midnight UTC can fall on the last day of the month before.
func (p StatementPeriod) MonthKey() string {
	if p.Year > 0 && p.Month >= 1 && p.Month <= 12 {
		return fmt.Sprintf("%04d-%02d", p.Year, p.Month)
	}
	return p.StartDate.UTC().Format("2006-01")
}

// NewOwnerStatement creates a new owner statement. StatementNumber is left
// empty: numbering is now assigned by the caller at the application/service
// layer (GAP A — maagi/internal/modules/owner/application/services.
// OwnerStatementNumberer), reserved gap-free inside the persist transaction via
// the shared tenant-configurable numbering.Service, instead of here in the
// domain constructor. A caller that cannot reach the numberer may fall back to
// FallbackStatementNumber (legacy, not gap-free — see its doc comment).
func NewOwnerStatement(
	ownerID, tenantID, createdBy domain.ID,
	ownerName, ownerEmail string,
	statementType OwnerStatementType,
	period StatementPeriod,
	currency string,
) *OwnerStatement {
	now := time.Now().UTC()

	statement := &OwnerStatement{
		AggregateRoot:     domain.NewAggregateRoot(domain.NewID(), tenantID, createdBy),
		StatementType:     statementType,
		Period:            period,
		OwnerID:           ownerID,
		OwnerName:         ownerName,
		OwnerEmail:        ownerEmail,
		Status:            StatementStatusDraft,
		IssuedDate:        now,
		DueDate:           calculateDueDate(now, statementType),
		StatusHistory:     domain.JSONRaw("[]"),
		RentalIncomes:     make([]OwnerRentalIncome, 0),
		Expenses:          make([]OwnerExpense, 0),
		Adjustments:       make([]OwnerAdjustment, 0),
		NotificationsSent: 0,
		Metadata:          domain.JSONRaw("{}"),
		RevisionNumber:    1,
	}

	// Initialize amounts to zero in the specified currency
	statement.GrossRentalIncome = domain.Money{Amount: 0, Currency: currency}
	statement.TotalExpenses = domain.Money{Amount: 0, Currency: currency}
	statement.AgencyCommission = domain.Money{Amount: 0, Currency: currency}
	statement.NetAmount = domain.Money{Amount: 0, Currency: currency}
	statement.TaxWithheld = domain.Money{Amount: 0, Currency: currency}
	statement.AmountDue = domain.Money{Amount: 0, Currency: currency}
	statement.TaxAmount = domain.Money{Amount: 0, Currency: currency}

	// Add initial status change
	statement.addStatusChange(StatementStatusDraft, &createdBy, "Statement created", "")

	return statement
}

// AddRentalIncome adds rental income to the statement
func (s *OwnerStatement) AddRentalIncome(income OwnerRentalIncome) {
	s.RentalIncomes = append(s.RentalIncomes, income)
	s.RecalculateAmounts()
	s.IncrementVersion()
}

// AddExpense adds an expense to the statement
func (s *OwnerStatement) AddExpense(expense OwnerExpense) {
	s.Expenses = append(s.Expenses, expense)
	s.RecalculateAmounts()
	s.IncrementVersion()
}

// AddAdjustment adds an adjustment to the statement
func (s *OwnerStatement) AddAdjustment(adjustment OwnerAdjustment) {
	s.Adjustments = append(s.Adjustments, adjustment)
	s.RecalculateAmounts()
	s.IncrementVersion()
}

// UpdateStatus updates the statement status
func (s *OwnerStatement) UpdateStatus(newStatus OwnerStatementStatus, changedBy *domain.ID, reason, details string) error {
	if s.Status == newStatus {
		return fmt.Errorf("statement status is already %s", newStatus)
	}

	// Validate status transition
	if !s.isValidStatusTransition(s.Status, newStatus) {
		return fmt.Errorf("cannot change status from %s to %s", s.Status, newStatus)
	}

	s.Status = newStatus
	s.addStatusChange(newStatus, changedBy, reason, details)

	// Update timestamps based on status
	now := time.Now().UTC()
	switch newStatus {
	case StatementStatusSent:
		if s.SentDate == nil {
			s.SentDate = &now
		}
	case StatementStatusPaid:
		if s.PaidDate == nil {
			s.PaidDate = &now
		}
	}

	s.IncrementVersion()
	return nil
}

// MarkAsPaid marks the statement as paid
func (s *OwnerStatement) MarkAsPaid(paymentID domain.ID, paymentMethod, paymentReference string, paidBy domain.ID) error {
	if s.Status == StatementStatusPaid {
		return fmt.Errorf("statement is already paid")
	}

	s.PaymentID = &paymentID
	s.PaymentMethod = paymentMethod
	s.PaymentReference = paymentReference

	return s.UpdateStatus(StatementStatusPaid, &paidBy, "Statement paid", "")
}

// Validate validates the statement
func (s *OwnerStatement) Validate() error {
	if s.OwnerID.IsEmpty() {
		return fmt.Errorf("owner ID is required")
	}

	if s.OwnerName == "" {
		return fmt.Errorf("owner name is required")
	}

	if s.Period.StartDate.After(s.Period.EndDate) {
		return fmt.Errorf("period start date must be before end date")
	}

	if s.StatementType == "" {
		return fmt.Errorf("statement type is required")
	}

	return nil
}

// Helper methods

// RecalculateAmounts recalculates all financial amounts based on current incomes, expenses, and adjustments
func (s *OwnerStatement) RecalculateAmounts() {
	// Calculate gross rental income
	var grossIncome int64 = 0
	var totalCommission int64 = 0

	for _, income := range s.RentalIncomes {
		grossIncome += income.RentReceived.Amount
		totalCommission += income.CommissionAmount.Amount
	}

	s.GrossRentalIncome.Amount = grossIncome
	s.AgencyCommission.Amount = totalCommission

	// Calculate total expenses
	var totalExpenses int64 = 0
	for _, expense := range s.Expenses {
		if expense.IsApproved {
			totalExpenses += expense.Amount.Amount
		}
	}
	s.TotalExpenses.Amount = totalExpenses

	// Calculate adjustments
	var adjustmentTotal int64 = 0
	for _, adj := range s.Adjustments {
		if adj.IsApproved {
			if adj.IsCredit {
				adjustmentTotal += adj.Amount.Amount
			} else {
				adjustmentTotal -= adj.Amount.Amount
			}
		}
	}

	// Calculate net amount
	s.NetAmount.Amount = grossIncome - totalCommission - totalExpenses + adjustmentTotal

	// Calculate tax if agency managed
	if s.TaxManagement == TaxManagementAgency && s.TaxRate > 0 {
		s.TaxAmount.Amount = int64(float64(s.NetAmount.Amount) * s.TaxRate / 100)
		s.TaxWithheld = s.TaxAmount
		s.AmountDue.Amount = s.NetAmount.Amount - s.TaxWithheld.Amount
	} else {
		s.AmountDue.Amount = s.NetAmount.Amount
	}
}

func (s *OwnerStatement) addStatusChange(status OwnerStatementStatus, changedBy *domain.ID, reason, details string) {
	change := map[string]interface{}{
		"status":     status,
		"timestamp":  time.Now().UTC(),
		"changed_by": changedBy,
		"reason":     reason,
		"details":    details,
	}

	// Convert to JSON array for storage
	var history []map[string]interface{}
	if len(s.StatusHistory) > 0 {
		_ = json.Unmarshal(s.StatusHistory, &history)
	}
	history = append(history, change)
	if jsonBytes, err := json.Marshal(history); err == nil {
		s.StatusHistory = domain.JSONRaw(jsonBytes)
	}
}

func (s *OwnerStatement) isValidStatusTransition(from, to OwnerStatementStatus) bool {
	validTransitions := map[OwnerStatementStatus][]OwnerStatementStatus{
		StatementStatusDraft: {
			StatementStatusIssued,
			StatementStatusCancelled,
		},
		StatementStatusIssued: {
			StatementStatusSent,
			StatementStatusCancelled,
		},
		StatementStatusSent: {
			StatementStatusViewed,
			StatementStatusPaid,
			StatementStatusDisputed,
			StatementStatusCancelled,
		},
		StatementStatusViewed: {
			StatementStatusPaid,
			StatementStatusDisputed,
			StatementStatusCancelled,
		},
		StatementStatusDisputed: {
			StatementStatusPaid,
			StatementStatusCancelled,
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

// ========== Phase 9: Review/Finalize Lifecycle Methods ==========

// IsEditable returns true only when the statement is in draft or pending_review.
func (s *OwnerStatement) IsEditable() bool {
	return s.Status == OwnerStatementStatusDraft || s.Status == StatementStatusDraft ||
		s.Status == OwnerStatementStatusPendingReview
}

// IsFinalized returns true for finalized and sent statuses.
func (s *OwnerStatement) IsFinalized() bool {
	return s.Status == OwnerStatementStatusFinalized || s.Status == OwnerStatementStatusSent || s.Status == StatementStatusSent
}

// CanBeReopened returns true only when the statement is in sent status.
func (s *OwnerStatement) CanBeReopened() bool {
	return s.Status == OwnerStatementStatusSent || s.Status == StatementStatusSent
}

// ReturnLegacyIssuedToDraft returns a statement left in the legacy status
// 'issued' (never sent) to draft, so the review rules can settle it: generation
// used to set 'issued', which the review step refuses. A statement with a sent
// date was delivered and is not touched.
func (s *OwnerStatement) ReturnLegacyIssuedToDraft(actorID domain.ID) error {
	if s.Status != StatementStatusIssued {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot return to draft: statement is in status '%s', expected 'issued'", s.Status))
	}
	if s.SentAt != nil || s.SentDate != nil {
		return domain.NewDomainError("invalid_statement_transition",
			"cannot return to draft: the statement was sent")
	}
	s.Status = OwnerStatementStatusDraft
	s.addStatusChange(OwnerStatementStatusDraft, &actorID, "Returned to draft to apply the review rules", "")
	s.IncrementVersion()
	return nil
}

// OpenForReview transitions the statement from draft → pending_review.
func (s *OwnerStatement) OpenForReview(actorID domain.ID) error {
	if s.Status != OwnerStatementStatusDraft && s.Status != StatementStatusDraft {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot open for review: statement is in status '%s', expected 'draft'", s.Status))
	}
	now := time.Now().UTC()
	s.Status = OwnerStatementStatusPendingReview
	s.OpenedForReviewAt = &now
	s.OpenedForReviewBy = &actorID
	s.addStatusChange(OwnerStatementStatusPendingReview, &actorID, "Opened for review", "")
	s.AddEvent(NewOwnerStatementOpenedForReviewEvent(s.ID, s.OwnerID, s.TenantID, actorID))
	s.IncrementVersion()
	return nil
}

// Finalize transitions the statement from pending_review → finalized and stores the snapshot.
func (s *OwnerStatement) Finalize(actorID domain.ID, snapshot domain.JSONMap) error {
	if s.Status != OwnerStatementStatusPendingReview {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot finalize: statement is in status '%s', expected 'pending_review'", s.Status))
	}
	now := time.Now().UTC()
	s.Status = OwnerStatementStatusFinalized
	s.FinalizedAt = &now
	s.FinalizedBy = &actorID
	s.SnapshotLineItems = snapshot
	s.addStatusChange(OwnerStatementStatusFinalized, &actorID, "Statement finalized", "")
	s.AddEvent(NewOwnerStatementFinalizedEvent(s.ID, s.OwnerID, s.TenantID, actorID, s.AmountDue))
	s.IncrementVersion()
	return nil
}

// ReturnToReview takes a finalized statement that has not been sent back to
// pending_review, so it can be corrected (refreshed from the ledger, lines
// deferred or annotated) before it is finalized again. A sent statement is
// amended with a revision instead (OwnerStatementService.AmendStatement).
func (s *OwnerStatement) ReturnToReview(actorID domain.ID, reason string) error {
	if s.Status != OwnerStatementStatusFinalized {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot return to review: statement is in status '%s', expected 'finalized'", s.Status))
	}
	s.Status = OwnerStatementStatusPendingReview
	s.SnapshotLineItems = nil // the reviewer works on fresh data
	s.addStatusChange(OwnerStatementStatusPendingReview, &actorID, "Statement returned to review", reason)
	s.IncrementVersion()
	return nil
}

// MarkSent transitions the statement from finalized → sent.
func (s *OwnerStatement) MarkSent(actorID domain.ID) error {
	if s.Status != OwnerStatementStatusFinalized {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot mark as sent: statement is in status '%s', expected 'finalized'", s.Status))
	}
	now := time.Now().UTC()
	s.Status = OwnerStatementStatusSent
	s.SentAt = &now
	s.SentBy = &actorID
	s.addStatusChange(OwnerStatementStatusSent, &actorID, "Statement sent", "")
	s.AddEvent(NewOwnerStatementSentLifecycleEvent(s.ID, s.OwnerID, s.TenantID, actorID))
	s.IncrementVersion()
	return nil
}

// Discard transitions the statement from draft or pending_review → discarded.
func (s *OwnerStatement) Discard(actorID domain.ID, reason string) error {
	if s.Status != OwnerStatementStatusDraft && s.Status != StatementStatusDraft &&
		s.Status != OwnerStatementStatusPendingReview {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot discard: statement is in status '%s', expected 'draft' or 'pending_review'", s.Status))
	}
	now := time.Now().UTC()
	s.Status = OwnerStatementStatusDiscarded
	s.DiscardedAt = &now
	s.DiscardedBy = &actorID
	s.DiscardedReason = reason
	s.addStatusChange(OwnerStatementStatusDiscarded, &actorID, "Statement discarded", reason)
	s.AddEvent(NewOwnerStatementDiscardedEvent(s.ID, s.OwnerID, s.TenantID, actorID, reason))
	s.IncrementVersion()
	return nil
}

// Reopen transitions the statement from sent → reopened → pending_review.
// Requires a non-empty reason explaining why the statement is being re-issued.
func (s *OwnerStatement) Reopen(actorID domain.ID, reason string) error {
	if !s.CanBeReopened() {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot reopen: statement is in status '%s', expected 'sent'", s.Status))
	}
	if reason == "" {
		return domain.NewDomainError("invalid_statement_reopen", "reason is required when reopening a sent statement")
	}
	now := time.Now().UTC()
	s.Status = OwnerStatementStatusPendingReview
	s.ReopenedAt = &now
	s.ReopenedBy = &actorID
	s.ReopenedReason = reason
	// Clear finalization snapshot so the reviewer gets fresh data
	s.SnapshotLineItems = nil
	s.addStatusChange(OwnerStatementStatusReopened, &actorID, "Statement reopened", reason)
	s.AddEvent(NewOwnerStatementReopenedEvent(s.ID, s.OwnerID, s.TenantID, actorID, reason))
	s.IncrementVersion()
	return nil
}

// CanBeSuperseded returns true when the statement is in a status that an
// operator can already have seen (issued, sent, or viewed). Draft/finalized/
// pending_review statements have not been communicated to the owner yet and
// should simply be regenerated, not superseded. Already-superseded or
// cancelled/discarded statements are terminal and cannot be superseded again.
func (s *OwnerStatement) CanBeSuperseded() bool {
	return s.Status == StatementStatusIssued ||
		s.Status == StatementStatusSent ||
		s.Status == StatementStatusViewed ||
		s.Status == OwnerStatementStatusSent ||
		s.Status == OwnerStatementStatusFinalized
}

// Supersede transitions the statement to superseded status. This locks the
// statement as an immutable record of what was communicated to the owner, so
// that a corrected revision can be generated by OwnerStatementService.Supersede.
//
// Calling Supersede on a statement that is already superseded returns an error
// (409 Conflict at the service layer) to prevent double-supersede.
func (s *OwnerStatement) Supersede(actorID domain.ID, reason string) error {
	if s.Status == OwnerStatementStatusSuperseded {
		return domain.NewDomainError("statement_already_superseded",
			fmt.Sprintf("statement %s has already been superseded", s.ID))
	}
	if !s.CanBeSuperseded() {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot supersede: statement is in status '%s', expected one of 'issued', 'sent', 'viewed', 'finalized'", s.Status))
	}
	if reason == "" {
		return domain.NewDomainError("invalid_statement_supersede", "reason is required when superseding a statement")
	}
	now := time.Now().UTC()
	s.Status = OwnerStatementStatusSuperseded
	s.SupersededAt = &now
	s.SupersedeReason = reason
	s.addStatusChange(OwnerStatementStatusSuperseded, &actorID, "Statement superseded", reason)
	s.AddEvent(NewOwnerStatementSupersededEvent(s.ID, s.OwnerID, s.TenantID, actorID, reason))
	s.IncrementVersion()
	return nil
}

// DeferLineItem appends a ledger entry ID to DeferredLineItemIDs.
// Only allowed in pending_review state.
func (s *OwnerStatement) DeferLineItem(ledgerEntryID domain.ID, reason string) error {
	if s.Status != OwnerStatementStatusPendingReview {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot defer line item: statement is in status '%s', expected 'pending_review'", s.Status))
	}
	// Ensure the map is initialised; it's stored as a JSONMap but semantically we use it as an array.
	// We track deferred IDs in a JSONMap keyed by string index for JSONB compatibility.
	if s.DeferredLineItemIDs == nil {
		s.DeferredLineItemIDs = domain.JSONMap{}
	}
	entryKey := ledgerEntryID.String()
	s.DeferredLineItemIDs[entryKey] = map[string]interface{}{
		"id":     entryKey,
		"reason": reason,
	}
	s.AddEvent(NewOwnerStatementLineItemDeferredEvent(s.ID, s.OwnerID, s.TenantID, ledgerEntryID, reason))
	s.IncrementVersion()
	return nil
}

// AnnotateLineItem sets an admin note for a specific ledger entry.
// Only allowed in pending_review state.
func (s *OwnerStatement) AnnotateLineItem(ledgerEntryID domain.ID, note string) error {
	if s.Status != OwnerStatementStatusPendingReview {
		return domain.NewDomainError("invalid_statement_transition",
			fmt.Sprintf("cannot annotate line item: statement is in status '%s', expected 'pending_review'", s.Status))
	}
	if s.LineItemAnnotations == nil {
		s.LineItemAnnotations = domain.JSONMap{}
	}
	s.LineItemAnnotations[ledgerEntryID.String()] = map[string]interface{}{
		"note": note,
	}
	s.AddEvent(NewOwnerStatementLineItemAnnotatedEvent(s.ID, s.OwnerID, s.TenantID, ledgerEntryID, note))
	s.IncrementVersion()
	return nil
}

// FallbackStatementNumber is the LEGACY owner-statement number generator
// (timestamp + random suffix) — NOT gap-free and NOT tenant-configurable.
// GAP A replaced its use as the default with the shared, tenant-configurable
// numbering.Service (see application/services.OwnerStatementNumberer,
// numbering.DocumentTypeOwnerStatement). It is kept, exported, ONLY as a
// fallback for a write path that cannot reach the numberer (e.g. a unit test
// exercising the service without wiring OwnerStatementService.SetNumberer) —
// every production write path wires the numberer. Existing "STMT-…" numbers
// generated by the old unexported generateStatementNumber are untouched; no
// backfill is performed.
func FallbackStatementNumber(statementType OwnerStatementType, period StatementPeriod) string {
	timestamp := time.Now().Unix()
	prefix := fmt.Sprintf("STMT-%s-%d%02d",
		string(statementType)[:3],
		period.Year,
		period.Month)
	return domain.GenerateUniqueCode(prefix, timestamp)
}

func calculateDueDate(issuedDate time.Time, statementType OwnerStatementType) time.Time {
	switch statementType {
	case StatementTypeMonthly:
		return issuedDate.AddDate(0, 0, 7) // 7 days for monthly
	case StatementTypeQuarterly:
		return issuedDate.AddDate(0, 0, 14) // 14 days for quarterly
	case StatementTypeAnnual:
		return issuedDate.AddDate(0, 0, 30) // 30 days for annual
	default:
		return issuedDate.AddDate(0, 0, 7) // Default 7 days
	}
}

// NewPaymentSchedule creates a new payment schedule for an owner
func NewPaymentSchedule(ownerID, tenantID, createdBy domain.ID, scheduleType PaymentScheduleType) *PaymentSchedule {
	now := time.Now().UTC()
	nextExecution := calculateNextBiMonthlyExecution(now)

	schedule := &PaymentSchedule{
		Entity:        domain.NewEntity(domain.NewID(), tenantID, createdBy),
		OwnerID:       ownerID,
		ScheduleType:  scheduleType,
		PaymentDay1:   11, // 11th of each month
		PaymentDay2:   20, // 20th of each month
		IsActive:      true,
		AutoGenerate:  true,
		NextExecution: nextExecution,
		MinimumAmount: domain.Money{Amount: 1000, Currency: "XOF"}, // Minimum 10 XOF
		HoldThreshold: domain.Money{Amount: 0, Currency: "XOF"},
		Configuration: domain.JSONRaw("{}"),
	}

	return schedule
}

// Calculate next bi-monthly execution date (11th or 20th)
func calculateNextBiMonthlyExecution(from time.Time) time.Time {
	year, month, day := from.Date()

	// If before 11th, next execution is 11th of current month
	if day < 11 {
		return time.Date(year, month, 11, 9, 0, 0, 0, time.UTC)
	}

	// If between 11th and 20th, next execution is 20th of current month
	if day < 20 {
		return time.Date(year, month, 20, 9, 0, 0, 0, time.UTC)
	}

	// If after 20th, next execution is 11th of next month
	if month == 12 {
		return time.Date(year+1, 1, 11, 9, 0, 0, 0, time.UTC)
	}
	return time.Date(year, month+1, 11, 9, 0, 0, 0, time.UTC)
}

// Table names for GORM
func (OwnerStatement) TableName() string {
	return "owner.owner_statements"
}

func (OwnerRentalIncome) TableName() string {
	return "owner.owner_rental_incomes"
}

func (OwnerExpense) TableName() string {
	return "owner.owner_expenses"
}

func (OwnerAdjustment) TableName() string {
	return "owner.owner_adjustments"
}

func (PaymentSchedule) TableName() string {
	return "owner.payment_schedules"
}

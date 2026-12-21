package domain

import (
	"context"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Enums ───────────────────────────────────────────────────────────────────

// PayeeType identifies the category of a disbursement recipient.
type PayeeType string

const (
	PayeeTypeOwner        PayeeType = "owner"
	PayeeTypeVendor       PayeeType = "vendor"
	PayeeTypeRenter       PayeeType = "renter"
	PayeeTypeTaxAuthority PayeeType = "tax_authority"
	PayeeTypeOther        PayeeType = "other"
)

// IsValidPayeeType reports whether s is a recognised PayeeType.
func IsValidPayeeType(s string) bool {
	switch PayeeType(s) {
	case PayeeTypeOwner, PayeeTypeVendor, PayeeTypeRenter,
		PayeeTypeTaxAuthority, PayeeTypeOther:
		return true
	}
	return false
}

// DisbursementMethod is the payment channel used to transfer funds.
type DisbursementMethod string

const (
	DisbursementMethodBankTransfer DisbursementMethod = "bank_transfer"
	DisbursementMethodMobileMoney  DisbursementMethod = "mobile_money"
	DisbursementMethodCash         DisbursementMethod = "cash"
	DisbursementMethodCheck        DisbursementMethod = "check"
	DisbursementMethodWireSwift    DisbursementMethod = "wire_swift"
	DisbursementMethodOther        DisbursementMethod = "other"
)

// IsValidDisbursementMethod reports whether s is a recognised DisbursementMethod.
func IsValidDisbursementMethod(s string) bool {
	switch DisbursementMethod(s) {
	case DisbursementMethodBankTransfer, DisbursementMethodMobileMoney,
		DisbursementMethodCash, DisbursementMethodCheck,
		DisbursementMethodWireSwift, DisbursementMethodOther:
		return true
	}
	return false
}

// DisbursementStatus represents the lifecycle state of a Disbursement.
//
// State machine (UI: Draft → Awaiting signature → Sent → Paid):
//
//	draft → pending_signature → deposited → confirmed
//	Any state before confirmed → cancelled (terminal)
//	Any state before confirmed → failed    (terminal)
//
// confirmed (Paid) is the end of a successful payout: the payee has the money.
// Mobile money clears when it is sent, so sending it pays it at once; a bank
// transfer or a cheque stays deposited (Sent) until someone records that the
// money arrived. The old final 'validated' step is gone: its rows were moved
// to confirmed.
type DisbursementStatus string

const (
	DisbursementStatusDraft            DisbursementStatus = "draft"
	DisbursementStatusPendingSignature DisbursementStatus = "pending_signature"
	DisbursementStatusDeposited        DisbursementStatus = "deposited"
	DisbursementStatusConfirmed        DisbursementStatus = "confirmed"
	DisbursementStatusCancelled        DisbursementStatus = "cancelled"
	DisbursementStatusFailed           DisbursementStatus = "failed"
)

// IsValidDisbursementStatus reports whether s is a recognised DisbursementStatus.
func IsValidDisbursementStatus(s string) bool {
	switch DisbursementStatus(s) {
	case DisbursementStatusDraft, DisbursementStatusPendingSignature,
		DisbursementStatusDeposited, DisbursementStatusConfirmed,
		DisbursementStatusCancelled, DisbursementStatusFailed:
		return true
	}
	return false
}

// isTerminalDisbursementStatus reports whether status is an end state.
func isTerminalDisbursementStatus(s DisbursementStatus) bool {
	return s == DisbursementStatusConfirmed ||
		s == DisbursementStatusCancelled ||
		s == DisbursementStatusFailed
}

// ─── Sentinel errors ──────────────────────────────────────────────────────────

// ErrInvalidDisbursementTransition is returned when a state-machine transition
// is attempted from an incompatible source status.
var ErrInvalidDisbursementTransition = sharedDomain.NewDomainError(
	"invalid_disbursement_transition",
	"disbursement state-machine transition is not allowed from the current status",
)

// ─── Aggregate ────────────────────────────────────────────────────────────────

// Disbursement represents an outbound payment from the agency to a payee.
// It drives a multi-step approval lifecycle and records an immutable snapshot
// of the payee and destination at the time of creation.
type Disbursement struct {
	sharedDomain.AggregateRoot

	// ── Payee ────────────────────────────────────────────────────────────
	PayeeType     PayeeType            `json:"payee_type"`
	PayeeID       sharedDomain.ID      `json:"payee_id"`
	PayeeSnapshot sharedDomain.JSONRaw `json:"payee_snapshot"`
	// PayeeSalutation is the payee's title code, read live from the owner or
	// renter (not part of the snapshot); empty for a company or another payee.
	PayeeSalutation string `json:"payee_salutation,omitempty" gorm:"-"`

	// ── Amount ────────────────────────────────────────────────────────────
	Amount sharedDomain.Money `json:"amount"`

	// ── Payment method ────────────────────────────────────────────────────
	Method DisbursementMethod `json:"method"`

	// ── Destination ───────────────────────────────────────────────────────
	// Nil for cash / in-person where no registered destination exists.
	DestinationID       *sharedDomain.ID     `json:"destination_id,omitempty"`
	DestinationSnapshot sharedDomain.JSONRaw `json:"destination_snapshot,omitempty"`

	// ── Lifecycle status ──────────────────────────────────────────────────
	Status DisbursementStatus `json:"status"`

	// ── Lifecycle audit fields ────────────────────────────────────────────
	SignatureRequestedAt *time.Time       `json:"signature_requested_at,omitempty"`
	SignatureRequestedBy *sharedDomain.ID `json:"signature_requested_by,omitempty"`

	DepositedAt       *time.Time       `json:"deposited_at,omitempty"`
	DepositedBy       *sharedDomain.ID `json:"deposited_by,omitempty"`
	DepositDocumentID *sharedDomain.ID `json:"deposit_document_id,omitempty"`
	DepositReference  string           `json:"deposit_reference,omitempty"`

	ConfirmedAt            *time.Time       `json:"confirmed_at,omitempty"`
	ConfirmedBy            *sharedDomain.ID `json:"confirmed_by,omitempty"`
	ConfirmationDocumentID *sharedDomain.ID `json:"confirmation_document_id,omitempty"`
	ConfirmationReference  string           `json:"confirmation_reference,omitempty"`

	// ValidatedAt/By are kept on payouts validated before that step was removed.
	ValidatedAt *time.Time       `json:"validated_at,omitempty"`
	ValidatedBy *sharedDomain.ID `json:"validated_by,omitempty"`

	CancelledAt        *time.Time       `json:"cancelled_at,omitempty"`
	CancelledBy        *sharedDomain.ID `json:"cancelled_by,omitempty"`
	CancellationReason string           `json:"cancellation_reason,omitempty"`

	FailedAt      *time.Time       `json:"failed_at,omitempty"`
	FailedBy      *sharedDomain.ID `json:"failed_by,omitempty"`
	FailureReason string           `json:"failure_reason,omitempty"`

	// ── Linkage ───────────────────────────────────────────────────────────
	SourceType          string           `json:"source_type,omitempty"`
	SourceID            *sharedDomain.ID `json:"source_id,omitempty"`
	LedgerTransactionID *sharedDomain.ID `json:"ledger_transaction_id,omitempty"`

	// ── Operator notes ────────────────────────────────────────────────────
	Notes     string               `json:"notes"`
	Reference string               `json:"reference"`
	Metadata  sharedDomain.JSONRaw `json:"metadata"`
}

// TableName tells GORM which table backs this aggregate.
func (Disbursement) TableName() string {
	return "financial.disbursement"
}

// ─── Constructor ─────────────────────────────────────────────────────────────

// NewDisbursement creates a new Disbursement in draft status.
// It validates inputs and returns a typed DomainError on failure.
func NewDisbursement(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeSnapshot sharedDomain.JSONRaw,
	amount sharedDomain.Money,
	method DisbursementMethod,
	destinationID *sharedDomain.ID,
	destinationSnapshot sharedDomain.JSONRaw,
) (*Disbursement, error) {
	if !IsValidPayeeType(string(payeeType)) {
		return nil, sharedDomain.NewDomainError("invalid_payee_type",
			"payee_type must be one of: owner, vendor, renter, tax_authority, other")
	}
	if payeeID.IsEmpty() {
		return nil, sharedDomain.NewDomainError("invalid_payee_id", "payee_id is required")
	}
	if !IsValidDisbursementMethod(string(method)) {
		return nil, sharedDomain.NewDomainError("invalid_disbursement_method",
			"method must be one of: bank_transfer, mobile_money, cash, check, wire_swift, other")
	}
	if amount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError("invalid_amount",
			"disbursement amount must be greater than zero")
	}
	if amount.Currency == "" {
		return nil, sharedDomain.NewDomainError("invalid_currency",
			"disbursement amount must have a non-empty currency")
	}

	d := &Disbursement{
		AggregateRoot:       sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		PayeeType:           payeeType,
		PayeeID:             payeeID,
		PayeeSnapshot:       payeeSnapshot,
		Amount:              amount,
		Method:              method,
		DestinationID:       destinationID,
		DestinationSnapshot: destinationSnapshot,
		Status:              DisbursementStatusDraft,
		Notes:               "",
		Reference:           "",
		Metadata:            sharedDomain.JSONRaw("{}"),
	}

	if d.PayeeSnapshot == nil {
		d.PayeeSnapshot = sharedDomain.JSONRaw("{}")
	}

	return d, nil
}

// NewImportedDisbursement creates a Disbursement that represents a historical
// payout already completed before the Payment Center existed. The aggregate is
// constructed directly in 'confirmed' (Paid) status with all lifecycle audit fields
// stamped to the historical disbursement date — this is what the importer needs
// so the row surfaces in the Payment Center alongside live disbursements.
//
// Caller wires LedgerTransactionID / SourceType / SourceID after construction
// (the constructor does not take them so the same helper can be reused by
// non-import backfills).
func NewImportedDisbursement(
	tenantID sharedDomain.ID,
	importedBy sharedDomain.ID,
	payeeType PayeeType,
	payeeID sharedDomain.ID,
	payeeSnapshot sharedDomain.JSONRaw,
	amount sharedDomain.Money,
	method DisbursementMethod,
	disbursementDate time.Time,
) (*Disbursement, error) {
	d, err := NewDisbursement(
		tenantID, importedBy,
		payeeType, payeeID, payeeSnapshot,
		amount, method,
		nil, nil,
	)
	if err != nil {
		return nil, err
	}
	disbDate := disbursementDate.UTC()
	d.Status = DisbursementStatusConfirmed
	d.SignatureRequestedAt = &disbDate
	d.SignatureRequestedBy = &importedBy
	d.DepositedAt = &disbDate
	d.DepositedBy = &importedBy
	d.ConfirmedAt = &disbDate
	d.ConfirmedBy = &importedBy
	d.UpdatedAt = disbDate
	d.CreatedAt = disbDate
	return d, nil
}

// ─── State-machine helpers ────────────────────────────────────────────────────

// CanEditFields returns true iff the disbursement is still in draft status,
// which is the only state where field-edit PATCHes are permitted.
func (d *Disbursement) CanEditFields() bool {
	return d.Status == DisbursementStatusDraft
}

// requireStatus returns ErrInvalidDisbursementTransition (typed) if the current
// status is not in the set of allowed source statuses.
func (d *Disbursement) requireStatus(allowed ...DisbursementStatus) *sharedDomain.DomainError {
	for _, s := range allowed {
		if d.Status == s {
			return nil
		}
	}
	return sharedDomain.NewDomainError("invalid_disbursement_transition",
		"cannot perform transition from status '"+string(d.Status)+"'")
}

// ─── Transition methods ───────────────────────────────────────────────────────

// RequestSignature transitions the disbursement from draft to pending_signature.
// Only valid from DisbursementStatusDraft.
func (d *Disbursement) RequestSignature(by sharedDomain.ID) error {
	if err := d.requireStatus(DisbursementStatusDraft); err != nil {
		return err
	}
	now := time.Now().UTC()
	d.Status = DisbursementStatusPendingSignature
	d.SignatureRequestedAt = &now
	d.SignatureRequestedBy = &by
	d.UpdatedBy = by
	d.UpdatedAt = now
	d.IncrementVersion()
	return nil
}

// MarkDeposited transitions the disbursement from pending_signature to
// deposited (Sent). Mobile money clears when it is sent, so a mobile money
// disbursement goes straight on to confirmed (Paid), its send reference
// standing as the proof. docID is optional (pass nil when no scanned document is
// uploaded); reference is a free-text identifier the agency uses
// (bank slip number, transfer ref, etc.) and is also optional. At least
// one of the two should be provided by the caller, but the domain does
// not enforce that — the service layer decides what's required per agency
// workflow.
func (d *Disbursement) MarkDeposited(at time.Time, docID *sharedDomain.ID, reference string, by sharedDomain.ID) error {
	if err := d.requireStatus(DisbursementStatusPendingSignature); err != nil {
		return err
	}
	now := time.Now().UTC()
	d.Status = DisbursementStatusDeposited
	d.DepositedAt = &at
	d.DepositedBy = &by
	d.DepositDocumentID = docID
	d.DepositReference = reference
	if d.ClearsWhenSent() {
		d.markPaid(at, docID, reference, by)
	}
	d.UpdatedBy = by
	d.UpdatedAt = now
	d.IncrementVersion()
	return nil
}

// markPaid records that the payee has the money and raises disbursement.paid.
func (d *Disbursement) markPaid(at time.Time, docID *sharedDomain.ID, reference string, by sharedDomain.ID) {
	d.Status = DisbursementStatusConfirmed
	d.ConfirmedAt = &at
	d.ConfirmedBy = &by
	d.ConfirmationDocumentID = docID
	d.ConfirmationReference = reference
	d.AddEvent(NewDisbursementPaidEvent(d, by))
}

// ClearsWhenSent reports whether the method pays the payee as soon as it is
// sent (mobile money), with no separate confirmation.
func (d *Disbursement) ClearsWhenSent() bool {
	return d.Method == DisbursementMethodMobileMoney
}

// Confirm transitions the disbursement from deposited (Sent) to confirmed
// (Paid): the payee has the money. It is the end of a successful payout.
// Both docID and reference are optional — same rationale as MarkDeposited.
func (d *Disbursement) Confirm(at time.Time, docID *sharedDomain.ID, reference string, by sharedDomain.ID) error {
	if err := d.requireStatus(DisbursementStatusDeposited); err != nil {
		return err
	}
	now := time.Now().UTC()
	d.markPaid(at, docID, reference, by)
	d.UpdatedBy = by
	d.UpdatedAt = now
	d.IncrementVersion()
	return nil
}

// Cancel transitions the disbursement to cancelled (terminal) from any
// state before confirmed.
func (d *Disbursement) Cancel(reason string, by sharedDomain.ID) error {
	if isTerminalDisbursementStatus(d.Status) {
		return sharedDomain.NewDomainError("invalid_disbursement_transition",
			"cannot cancel a disbursement that is already in terminal status '"+string(d.Status)+"'")
	}
	now := time.Now().UTC()
	d.Status = DisbursementStatusCancelled
	d.CancelledAt = &now
	d.CancelledBy = &by
	d.CancellationReason = reason
	d.UpdatedBy = by
	d.UpdatedAt = now
	d.IncrementVersion()
	return nil
}

// Fail transitions the disbursement to failed (terminal) from any
// non-terminal state.
func (d *Disbursement) Fail(reason string, by sharedDomain.ID) error {
	if isTerminalDisbursementStatus(d.Status) {
		return sharedDomain.NewDomainError("invalid_disbursement_transition",
			"cannot fail a disbursement that is already in terminal status '"+string(d.Status)+"'")
	}
	now := time.Now().UTC()
	d.Status = DisbursementStatusFailed
	d.FailedAt = &now
	d.FailedBy = &by
	d.FailureReason = reason
	d.UpdatedBy = by
	d.UpdatedAt = now
	d.IncrementVersion()
	return nil
}

// ─── Ledger category helper ───────────────────────────────────────────────────

// LedgerCategoryForPayee returns the FinancialMovementCategory that should be
// used when posting a ledger transaction for this disbursement.
func (d *Disbursement) LedgerCategoryForPayee() FinancialMovementCategory {
	switch d.PayeeType {
	case PayeeTypeOwner:
		return CategoryOwnerPeriodPayout
	case PayeeTypeVendor:
		return CategoryVendorPayment
	case PayeeTypeRenter:
		return CategoryRenterRefund
	case PayeeTypeTaxAuthority:
		return CategoryTaxPayment
	default:
		return CategoryManualAdjustment
	}
}

// ─── Repository errors ────────────────────────────────────────────────────────

// ErrDisbursementNotFound is returned when a disbursement cannot be located
// for the given id/tenantID pair (not found or RLS-filtered).
var ErrDisbursementNotFound = sharedDomain.NewDomainError(
	"disbursement_not_found",
	"disbursement not found",
)

// ErrDisbursementConcurrentUpdate is returned by Update when the updated_at
// timestamp in the database no longer matches what was loaded — another writer
// has intervened since the aggregate was read.
var ErrDisbursementConcurrentUpdate = sharedDomain.NewDomainError(
	"disbursement_concurrent_update",
	"disbursement was modified by another operation; reload and retry",
)

// ─── Repository interface ─────────────────────────────────────────────────────

// DisbursementFilters carries optional predicates for List queries.
type DisbursementFilters struct {
	PayeeType *PayeeType       // exact match on payee_type
	PayeeID   *sharedDomain.ID // exact match on payee_id
	Status    *DisbursementStatus
	Statuses  []DisbursementStatus // any of these (a Payment Center tab's steps)
	Method    *DisbursementMethod
	WaveID    *sharedDomain.ID // reserved for future wave grouping; ignored for now

	DateFrom *time.Time // created_at >=
	DateTo   *time.Time // created_at <=

	// LeftFrom/LeftTo filter on the day the money left (deposited, else confirmed or validated) or
	// the payment was stopped (cancelled, failed): the History tab's period.
	LeftFrom *time.Time
	LeftTo   *time.Time

	AmountMin *int64 // amount->>'amount' >= (minor units)
	AmountMax *int64 // amount->>'amount' <=

	Q string // ILIKE substring match on notes

	// Pagination — 1-based; enforced: Page ≥ 1, PageSize ∈ [1, 100]
	Page     int
	PageSize int
}

// DisbursementRepository defines the persistence contract for Disbursement aggregates.
type DisbursementRepository interface {
	// Create persists a new Disbursement. The caller is responsible for setting
	// TenantID on the aggregate before calling Create.
	Create(ctx context.Context, d *Disbursement) error

	// FindByID retrieves a Disbursement scoped to the given tenantID.
	// Returns ErrDisbursementNotFound when the row does not exist or is in a
	// different tenant (RLS will also filter those rows, but the explicit
	// tenant_id = ? clause is a belt-and-braces defence).
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*Disbursement, error)

	// Update persists state changes using optimistic concurrency: it includes
	// WHERE updated_at = <value loaded from DB> in the update. Returns
	// ErrDisbursementConcurrentUpdate when the row was modified between the
	// read and the write (RowsAffected == 0 after the WHERE guard).
	Update(ctx context.Context, d *Disbursement) error

	// List returns a page of Disbursements matching filters together with the
	// total matching count (before pagination). Honours DisbursementFilters
	// pagination caps: Page defaults to 1, PageSize defaults to 25, max 100.
	List(ctx context.Context, filters DisbursementFilters, tenantID sharedDomain.ID) ([]*Disbursement, int64, error)
}

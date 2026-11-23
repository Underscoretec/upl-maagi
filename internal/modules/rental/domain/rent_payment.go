package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// ClearanceStatus represents the clearance state of a rent payment.
// Async methods (cheque, bank transfer, bank deposit) start as pending and
// transition to cleared when the operator (or bank feed) confirms funds.
// Sync methods (cash, mobile money, cards) are set to cleared at record time.
type ClearanceStatus string

const (
	// ClearanceStatusPending — payment recorded but not yet confirmed by the bank.
	// Invoice, ledger, and owner statement are not updated until clearance.
	ClearanceStatusPending ClearanceStatus = "pending"

	// ClearanceStatusCleared — funds confirmed. Invoice settled, ledger posted,
	// owner statement includes this payment.
	ClearanceStatusCleared ClearanceStatus = "cleared"

	// ClearanceStatusReversed — payment bounced or reversed. If previously cleared,
	// the invoice and ledger are unwound. Owner statement superseded if issued.
	ClearanceStatusReversed ClearanceStatus = "reversed"
)

// PaymentType represents the type of payment
type PaymentType string

const (
	PaymentTypeRent           PaymentType = "rent"
	PaymentTypeLateFee        PaymentType = "late_fee"
	PaymentTypeDeposit        PaymentType = "deposit"
	PaymentTypeOther          PaymentType = "other"
	PaymentTypeOpeningBalance PaymentType = "opening_balance"
)

// PaymentKind tags a RentPayment row with its role in the lease's payment
// stream. Design A (consolidate-first-payment): the onboarding payment is
// no longer a separate aggregate — it's a regular rent_payment row with
// payment_kind='first_payment' and a populated LineItems breakdown
// (deposit + prepaid months + fees). All other rows are 'recurring'.
type PaymentKind string

const (
	PaymentKindRecurring    PaymentKind = "recurring"
	PaymentKindFirstPayment PaymentKind = "first_payment"
)

// IsValid returns true for the closed set of accepted values.
func (k PaymentKind) IsValid() bool {
	return k == PaymentKindRecurring || k == PaymentKindFirstPayment
}

// LineItem is one composition row inside a RentPayment's LineItems breakdown.
// First-payment rows always carry line items (security deposit, one row per
// prepaid month, one row per fee). Recurring rows usually have a single
// implicit "rent" line and LineItems is nil — callers should treat nil as
// "just the AmountDue, no breakdown".
type LineItem struct {
	// Code is a stable machine identifier (e.g. "security_deposit",
	// "prepaid_rent", "fee:agency_fee"). UI can switch on this for icons.
	Code string `json:"code"`
	// Label is the resolved human-readable label at row creation time
	// (frozen — does NOT track later locale changes).
	Label string `json:"label"`
	// Quantity is the count (e.g. 2 months of prepaid rent). 1 for fixed fees.
	Quantity int `json:"quantity"`
	// UnitPrice is the per-unit amount in minor units, same currency as the
	// containing RentPayment.AmountDue.
	UnitPrice int64 `json:"unit_price"`
	// Amount is the row total (= Quantity × UnitPrice). Persisted explicitly
	// so the receipt template can render it without re-multiplying.
	Amount int64 `json:"amount"`
	// Kind tags the line type for grouping / sorting in the UI.
	// One of: "deposit" | "prepaid_rent" | "fee" | "rent".
	Kind string `json:"kind"`
}

// RentPayment represents a single rent payment for a lease
type RentPayment struct {
	domain.AggregateRoot

	// Relationships
	LeaseID domain.ID `json:"lease_id"`

	// Payment Details
	AmountDue  domain.Money `json:"amount_due"`
	AmountPaid domain.Money `json:"amount_paid"`

	// Timeline
	DueDate  time.Time  `json:"due_date"`
	PaidDate *time.Time `json:"paid_date,omitempty"`

	// Status and Type
	Status        PaymentStatus `json:"status"`
	PaymentType   PaymentType   `json:"payment_type"`
	PaymentMethod *string       `json:"payment_method,omitempty"` // "cash", "bank_transfer", "orange_money", etc.

	// Late Fees
	LateFeeAmount  domain.Money `json:"late_fee_amount"`
	LateFeeApplied bool         `json:"late_fee_applied"`

	// Integration with Financial Module
	FinancialTransactionID *domain.ID `json:"financial_transaction_id,omitempty"`
	// PaymentID is a FK to financial.payments(id); populated by the event bridge after a
	// financial.payments row is created for this rent payment.
	PaymentID *domain.ID `json:"payment_id,omitempty"`

	// Payment Processing
	ExternalTransactionID *string `json:"external_transaction_id,omitempty"` // Payment gateway transaction ID
	ProcessorResponse     *string `json:"processor_response,omitempty"`      // Raw response from payment processor
	FailureReason         *string `json:"failure_reason,omitempty"`          // Reason for payment failure

	// Refund Tracking
	RefundAmount domain.Money `json:"refund_amount"`
	RefundReason string       `json:"refund_reason,omitempty"`
	RefundedAt   *time.Time   `json:"refunded_at,omitempty"`

	// Notes and References
	PaymentNotes *string `json:"payment_notes,omitempty"`

	// Metadata stores arbitrary key-value pairs including cheque details (cheque_bank, cheque_number, cheque_scan_id).
	Metadata json.RawMessage `json:"metadata,omitempty"`

	// Import tracking
	Source       string  `json:"source"`
	LedgerStatus string  `json:"ledger_status"`
	ImportJobID  *string `json:"import_job_id,omitempty"`

	// Invoice-native display fields — populated only for invoice-mode leases,
	// where the invoice IS the payment record (there are no rent_payments rows).
	// Transient (gorm:"-"): these rows are mapped from financial.invoices for the
	// read views and are never persisted, so the fields carry the invoice's
	// identity + billed period through to the UI without touching the schema.
	//
	// InvoiceID is the financial.invoices id this row maps to. The agency
	// record-payment modal keys the invoice-settlement path on it (together with
	// the renter/client id): without it the modal falls back to the schedule-mode
	// processRentPayment(row.id) path, which 404s ("Payment not found") because
	// row.id is the invoice id, not a rent_payments row. Pointer + omitempty so
	// schedule-mode rows (which have no backing invoice) omit it entirely.
	InvoiceID     *domain.ID `json:"invoice_id,omitempty"`
	InvoiceNumber string     `json:"invoice_number,omitempty"`
	PeriodStart   *time.Time `json:"period_start,omitempty"`
	PeriodEnd     *time.Time `json:"period_end,omitempty"`

	// Clearance tracking (Wave 1 — async payment clearance workflow)
	// Async methods (cheque, bank transfer, bank deposit) start as pending.
	// Sync methods (cash, mobile money, cards) default to cleared at record time.
	// Existing rows all default to 'cleared' — backwards-compatible.
	ClearanceStatus    ClearanceStatus `json:"clearance_status"`
	ClearedAt          *time.Time      `json:"cleared_at,omitempty"`
	ClearedBy          *domain.ID      `json:"cleared_by,omitempty"`
	ClearanceReference string          `json:"clearance_reference"`
	ReversedAt         *time.Time      `json:"reversed_at,omitempty"`
	ReversedBy         *domain.ID      `json:"reversed_by,omitempty"`
	ReversalReason     string          `json:"reversal_reason"`
	// UnappliedAmount holds the residual when a cleared payment exceeds the invoice
	// it was applied against. Zero until clearance. Stored as a NUMERIC column;
	// the currency is always the same as AmountDue.Currency.
	UnappliedAmount int64 `json:"unapplied_amount"`

	// Pending intent (Option B — async clearance keeps Status/AmountPaid untouched
	// until the cheque actually clears). PendingAmount holds the cheque amount the
	// operator wrote down at submit time. On Clear() it moves into AmountPaid and
	// these fields are zeroed. Currency is always AmountDue.Currency.
	PendingAmount        int64  `json:"pending_amount"`
	PendingPaymentMethod string `json:"pending_payment_method"`
	PendingTransactionID string `json:"pending_transaction_id"`

	// Design A — payment kind + line items breakdown. PaymentKind defaults to
	// 'recurring' for every row that doesn't explicitly opt in. LineItems is
	// nil for plain recurring rent; populated only for first-payment rows
	// (where it carries security deposit + prepaid months + fees) — the
	// service marshals []LineItem into this raw JSONB blob via SetLineItems.
	PaymentKind PaymentKind     `json:"payment_kind"`
	LineItems   json.RawMessage `json:"line_items,omitempty"`

	// PeriodIndex is the 1-based, lease-relative ordinal of the rent period
	// this row covers, derived via DerivePeriodIndex() at insert time.
	// Nullable on legacy rows pending backfill (migration 20260605162703);
	// tightened to NOT NULL in a follow-up after backfill verification.
	// Populated only for recurring rows — first-payment rows leave it NULL.
	PeriodIndex *int `json:"period_index,omitempty"`

	// Applications is the append-only receipt journal — each entry is one
	// physical receipt (cheque, mobile money transfer, cash drop) applied to
	// this period. Stored as JSONB; AmountPaid / paid_amount are denormalised
	// from SUM(Applications[].Amount.Amount) by the trigger in migration
	// 20260605162705. Access via DecodeApplications() / SetApplications().
	Applications json.RawMessage `json:"applications,omitempty"`

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`
}

// NewRentPayment creates a new rent payment record
func NewRentPayment(
	leaseID domain.ID,
	amountDue domain.Money,
	dueDate time.Time,
	tenantID domain.ID,
	createdBy domain.ID,
) (*RentPayment, error) {

	if amountDue.Amount <= 0 {
		return nil, fmt.Errorf("amount due must be positive, got %d", amountDue.Amount)
	}

	if dueDate.IsZero() {
		return nil, fmt.Errorf("due date is required")
	}

	payment := &RentPayment{
		AggregateRoot:   domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		LeaseID:         leaseID,
		AmountDue:       amountDue,
		AmountPaid:      domain.Money{Amount: 0, Currency: amountDue.Currency},
		DueDate:         dueDate,
		Status:          PaymentStatusPending,
		LateFeeAmount:   domain.Money{Amount: 0, Currency: amountDue.Currency},
		ClearanceStatus: ClearanceStatusCleared, // default; service sets to pending for async methods
		PaymentKind:     PaymentKindRecurring,
		CreatedBy:       createdBy,
		UpdatedBy:       createdBy,
	}

	// TODO: Publish PaymentDueEvent in application service layer

	return payment, nil
}

// RecordPayment processes a payment for this rent payment
func (rp *RentPayment) RecordPayment(
	amountPaid domain.Money,
	paymentMethod string,
	transactionID string,
	processedBy domain.ID,
) error {

	if amountPaid.Amount <= 0 {
		return fmt.Errorf("payment amount must be positive, got %d", amountPaid.Amount)
	}

	if amountPaid.Currency != rp.AmountDue.Currency {
		return fmt.Errorf("payment currency %s does not match due amount currency %s",
			amountPaid.Currency, rp.AmountDue.Currency)
	}

	if rp.Status == PaymentStatusPaid || rp.Status == PaymentStatusOverpaid {
		return fmt.Errorf("payment has already been fully paid")
	}

	if rp.Status == PaymentStatusCancelled || rp.Status == PaymentStatusRefunded {
		return fmt.Errorf("cannot record payment for cancelled or refunded payment")
	}

	// Update payment amount. Overpayment is allowed — the excess is reflected
	// as credit on the renter account at the ledger layer (Bug #463). The
	// status field distinguishes paid vs overpaid so downstream consumers
	// can surface credit handling without recomputing from amounts.
	newTotalPaid := rp.AmountPaid.Amount + amountPaid.Amount
	totalDue := rp.AmountDue.Amount + rp.LateFeeAmount.Amount

	// Update fields
	rp.AmountPaid.Amount = newTotalPaid
	now := time.Now()
	rp.PaidDate = &now
	rp.PaymentMethod = &paymentMethod
	rp.ExternalTransactionID = &transactionID
	rp.UpdatedBy = processedBy
	rp.UpdatedAt = now

	// Determine new status
	switch {
	case newTotalPaid > totalDue:
		rp.Status = PaymentStatusOverpaid
	case newTotalPaid == totalDue:
		rp.Status = PaymentStatusPaid
	default:
		rp.Status = PaymentStatusPartial
	}

	// TODO: Publish PaymentReceivedEvent in application service layer

	return nil
}

// MarkAsPaid marks the payment as fully paid
func (rp *RentPayment) MarkAsPaid(paidBy domain.ID) error {
	if rp.Status == PaymentStatusPaid || rp.Status == PaymentStatusOverpaid {
		return fmt.Errorf("payment is already marked as paid")
	}

	totalDue := rp.GetTotalAmountDue()
	rp.AmountPaid = totalDue
	rp.Status = PaymentStatusPaid
	now := time.Now()
	rp.PaidDate = &now
	rp.UpdatedBy = paidBy
	rp.UpdatedAt = now

	return nil
}

// ApplyLateFee applies a late fee to this payment
func (rp *RentPayment) ApplyLateFee(lateFeeAmount domain.Money, appliedBy domain.ID) error {
	if rp.LateFeeApplied {
		return fmt.Errorf("late fee has already been applied to this payment")
	}

	if lateFeeAmount.Amount < 0 {
		return fmt.Errorf("late fee amount cannot be negative")
	}

	if lateFeeAmount.Currency != rp.AmountDue.Currency {
		return fmt.Errorf("late fee currency %s does not match payment currency %s",
			lateFeeAmount.Currency, rp.AmountDue.Currency)
	}

	rp.LateFeeAmount = lateFeeAmount
	rp.LateFeeApplied = true
	rp.UpdatedBy = appliedBy
	rp.UpdatedAt = time.Now()

	// Update status to overdue if not already paid
	if rp.Status == PaymentStatusPending {
		rp.Status = PaymentStatusOverdue
	}

	return nil
}

// MarkAsOverdue marks the payment as overdue and applies late fees
func (rp *RentPayment) MarkAsOverdue(lateFee domain.Money, markedBy domain.ID) error {
	if rp.Status == PaymentStatusPaid || rp.Status == PaymentStatusOverpaid {
		return fmt.Errorf("cannot mark paid payment as overdue")
	}

	if rp.Status == PaymentStatusOverdue {
		return fmt.Errorf("payment is already marked as overdue")
	}

	rp.Status = PaymentStatusOverdue
	rp.UpdatedBy = markedBy
	rp.UpdatedAt = time.Now()

	// Apply late fee if provided
	if lateFee.Amount > 0 && !rp.LateFeeApplied {
		if err := rp.ApplyLateFee(lateFee, markedBy); err != nil {
			return fmt.Errorf("failed to apply late fee: %w", err)
		}
	}

	// Calculate days overdue
	daysOverdue := int(time.Now().Sub(rp.DueDate).Hours() / 24)
	if daysOverdue < 0 {
		daysOverdue = 0
	}

	// TODO: Publish PaymentOverdueEvent in application service layer

	return nil
}

// Cancel cancels the payment (e.g., if lease is terminated early)
func (rp *RentPayment) Cancel(reason string, cancelledBy domain.ID) error {
	if rp.Status == PaymentStatusPaid || rp.Status == PaymentStatusOverpaid {
		return fmt.Errorf("cannot cancel a paid payment")
	}

	if rp.Status == PaymentStatusCancelled {
		return fmt.Errorf("payment is already cancelled")
	}

	rp.Status = PaymentStatusCancelled
	if reason != "" {
		rp.PaymentNotes = &reason
	}
	rp.UpdatedBy = cancelledBy
	rp.UpdatedAt = time.Now()

	return nil
}

// Refund processes a refund for this payment. Allowed against any state
// where money was actually received: paid, partial, or overpaid (Bug #463 —
// the existing Refund flow is the path to convert a credit balance back to
// the renter when needed).
func (rp *RentPayment) Refund(refundAmount domain.Money, reason string, refundedBy domain.ID) error {
	if rp.Status != PaymentStatusPaid && rp.Status != PaymentStatusPartial && rp.Status != PaymentStatusOverpaid {
		return fmt.Errorf("can only refund paid, partially paid, or overpaid payments")
	}

	if refundAmount.Amount <= 0 {
		return fmt.Errorf("refund amount must be positive")
	}

	if refundAmount.Amount > rp.AmountPaid.Amount {
		return fmt.Errorf("refund amount %d cannot exceed paid amount %d",
			refundAmount.Amount, rp.AmountPaid.Amount)
	}

	// Track refund details — preserve amount_paid at the original value
	// so the UI can show what was paid vs what was refunded (bug #379).
	now := time.Now()
	rp.RefundAmount = refundAmount
	rp.RefundReason = reason
	rp.RefundedAt = &now
	rp.Status = PaymentStatusRefunded
	rp.PaymentNotes = &reason
	rp.UpdatedBy = refundedBy
	rp.UpdatedAt = now

	return nil
}

// IsOverdue checks if the payment is past its due date (considering grace period)
func (rp *RentPayment) IsOverdue() bool {
	return time.Now().After(rp.DueDate) &&
		rp.Status != PaymentStatusPaid &&
		rp.Status != PaymentStatusOverpaid
}

// GetDaysOverdue returns the number of days this payment is overdue
func (rp *RentPayment) GetDaysOverdue() int {
	if !rp.IsOverdue() {
		return 0
	}

	return int(time.Now().Sub(rp.DueDate).Hours() / 24)
}

// GetTotalAmountDue returns the total amount due including late fees
func (rp *RentPayment) GetTotalAmountDue() domain.Money {
	return domain.Money{
		Amount:   rp.AmountDue.Amount + rp.LateFeeAmount.Amount,
		Currency: rp.AmountDue.Currency,
	}
}

// GetRemainingBalance returns the amount still owed. Negative when overpaid
// (the renter has credit on the agency books — see RenterAccount.Balance).
// Use GetCreditAmount() for a positive-valued credit display.
func (rp *RentPayment) GetRemainingBalance() domain.Money {
	totalDue := rp.GetTotalAmountDue()
	return domain.Money{
		Amount:   totalDue.Amount - rp.AmountPaid.Amount,
		Currency: rp.AmountDue.Currency,
	}
}

// GetCreditAmount returns the amount paid in excess of the total due. Zero
// when not overpaid. Mirror of GetRemainingBalance but always non-negative,
// suited for UI / report consumption that want the credit value directly
// (Bug #463).
func (rp *RentPayment) GetCreditAmount() domain.Money {
	excess := rp.AmountPaid.Amount - rp.GetTotalAmountDue().Amount
	if excess <= 0 {
		return domain.Money{Amount: 0, Currency: rp.AmountDue.Currency}
	}
	return domain.Money{Amount: excess, Currency: rp.AmountDue.Currency}
}

// IsFullyPaid checks if the payment obligation is satisfied. Includes the
// overpaid case — semantically the underlying due amount has been covered
// (and then some).
func (rp *RentPayment) IsFullyPaid() bool {
	return rp.Status == PaymentStatusPaid || rp.Status == PaymentStatusOverpaid
}

// IsOverpayment returns true when the recorded amount exceeds the total due.
func (rp *RentPayment) IsOverpayment() bool {
	return rp.Status == PaymentStatusOverpaid
}

// IsPartiallyPaid checks if the payment has been partially paid
func (rp *RentPayment) IsPartiallyPaid() bool {
	return rp.Status == PaymentStatusPartial
}

// GetPaymentStatus returns a human-readable status description
func (rp *RentPayment) GetPaymentStatus() string {
	switch rp.Status {
	case PaymentStatusPending:
		if rp.IsOverdue() {
			return "Overdue"
		}
		return "Pending"
	case PaymentStatusPaid:
		return "Paid"
	case PaymentStatusPartial:
		return "Partially Paid"
	case PaymentStatusOverdue:
		return "Overdue"
	case PaymentStatusCancelled:
		return "Cancelled"
	case PaymentStatusRefunded:
		return "Refunded"
	default:
		return "Unknown"
	}
}

// ChequePaymentDetails holds cheque-specific information stored in the Metadata JSONB field.
type ChequePaymentDetails struct {
	Bank       string  `json:"cheque_bank"`
	Number     string  `json:"cheque_number"`
	ScanFileID *string `json:"cheque_scan_id,omitempty"`
}

// GetChequeDetails extracts cheque details from the Metadata JSONB field.
// Returns nil when no cheque information is stored.
func (rp *RentPayment) GetChequeDetails() *ChequePaymentDetails {
	if len(rp.Metadata) == 0 {
		return nil
	}
	var m map[string]interface{}
	if err := json.Unmarshal(rp.Metadata, &m); err != nil {
		return nil
	}
	bank, _ := m["cheque_bank"].(string)
	number, _ := m["cheque_number"].(string)
	if bank == "" && number == "" {
		return nil
	}
	d := &ChequePaymentDetails{Bank: bank, Number: number}
	if s, ok := m["cheque_scan_id"].(string); ok && s != "" {
		d.ScanFileID = &s
	}
	return d
}

// SetChequeDetails encodes cheque details into the Metadata JSONB field,
// preserving any existing non-cheque metadata keys.
// LedgerStatusUnlinked marks an invoice-mode payment recorded on import that
// could not be tied to an invoice (IF-10 record+flag). The payment row and its
// financial.payments join row are kept, but with no invoice allocation it is
// invisible to the invoice-first reads until reconciled. Queryable via
// ledger_status; the reason lives in Metadata["unlinked_reason"].
const LedgerStatusUnlinked = "unlinked"

// MarkUnlinked flags an invoice-mode payment that could not be settled against
// an invoice during import: sets ledger_status='unlinked' and records the reason
// in Metadata for the reconciliation worklist. Non-destructive to existing
// metadata (cheque details, etc.).
func (rp *RentPayment) MarkUnlinked(reason string) {
	rp.LedgerStatus = LedgerStatusUnlinked
	m := make(map[string]interface{})
	if len(rp.Metadata) > 0 {
		_ = json.Unmarshal(rp.Metadata, &m)
	}
	m["unlinked_reason"] = reason
	if b, err := json.Marshal(m); err == nil {
		rp.Metadata = json.RawMessage(b)
	}
}

func (rp *RentPayment) SetChequeDetails(bank, number string, scanFileID *string) error {
	m := make(map[string]interface{})
	if len(rp.Metadata) > 0 {
		_ = json.Unmarshal(rp.Metadata, &m)
	}
	m["cheque_bank"] = bank
	m["cheque_number"] = number
	if scanFileID != nil {
		m["cheque_scan_id"] = *scanFileID
	}
	b, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to marshal cheque details into metadata: %w", err)
	}
	rp.Metadata = json.RawMessage(b)
	return nil
}

// MarkPendingClearance transitions the payment to pending clearance status
// WITHOUT recording any amount. Use RecordPendingPayment when the caller has
// an amount + method to stash. Kept for backwards compatibility with the
// Wave 1 contract — prefer RecordPendingPayment going forward.
func (rp *RentPayment) MarkPendingClearance() error {
	if rp.ClearanceStatus != ClearanceStatusCleared {
		return fmt.Errorf("cannot mark pending clearance: clearance_status is %q, expected %q",
			rp.ClearanceStatus, ClearanceStatusCleared)
	}
	rp.ClearanceStatus = ClearanceStatusPending
	return nil
}

// RecordPendingPayment stashes a payment intent (cheque amount + method +
// transaction id) WITHOUT touching Status or AmountPaid. Used by the async
// clearance path in PaymentService.ProcessPayment: the invoice stays unpaid
// until Clear() moves the pending amount into the real columns.
//
// Multiple pending intents are allowed on the same row — operators routinely
// receive multiple cheques against one rent invoice (e.g. 100k now + 250k
// post-dated). Repeated calls accumulate PendingAmount and overwrite the
// last-seen PendingPaymentMethod / PendingTransactionID (last-write-wins;
// per-cheque audit lives in metadata + transactions table). Rejecting
// already-reversed payments is the only hard stop.
func (rp *RentPayment) RecordPendingPayment(
	amount domain.Money,
	paymentMethod string,
	transactionID string,
	recordedBy domain.ID,
) error {
	if amount.Amount <= 0 {
		return fmt.Errorf("pending payment amount must be positive, got %d", amount.Amount)
	}
	if amount.Currency != rp.AmountDue.Currency {
		return fmt.Errorf("pending payment currency %s does not match due amount currency %s",
			amount.Currency, rp.AmountDue.Currency)
	}
	if rp.Status == PaymentStatusPaid || rp.Status == PaymentStatusOverpaid {
		return fmt.Errorf("payment has already been fully paid")
	}
	if rp.Status == PaymentStatusCancelled || rp.Status == PaymentStatusRefunded {
		return fmt.Errorf("cannot stage pending payment for cancelled or refunded payment")
	}
	if rp.ClearanceStatus == ClearanceStatusReversed {
		return fmt.Errorf("cannot stage pending payment: payment was reversed")
	}

	now := time.Now()
	// Accumulate when there's already a pending intent on this row; otherwise
	// flip clearance_status from cleared → pending for the first cheque.
	rp.PendingAmount += amount.Amount
	rp.PendingPaymentMethod = paymentMethod
	rp.PendingTransactionID = transactionID
	rp.ClearanceStatus = ClearanceStatusPending
	rp.UpdatedBy = recordedBy
	rp.UpdatedAt = now
	return nil
}

// Clear transitions a pending payment to cleared AND moves the pending intent
// into the real AmountPaid / PaymentMethod / ExternalTransactionID fields,
// recomputing Status (paid / partial / overpaid). The caller publishes
// PaymentReceivedEvent after this call so the event handler can settle the
// invoice and post the ledger — same flow as the synchronous path.
//
// Returns an error if the payment is not in pending clearance state.
//
// Wrapper around ApplyClearance using the row's full PendingAmount as the
// settlement amount. For per-event (selective) clearance, the service layer
// should call ApplyClearance directly with the specific event's amount.
func (rp *RentPayment) Clear(at time.Time, reference string, clearedBy domain.ID) error {
	return rp.ApplyClearance(at, reference, clearedBy, rp.PendingAmount, rp.PendingPaymentMethod, rp.PendingTransactionID)
}

// ApplyClearance applies a clearance to the row. `amount` is the cleared
// portion (in minor units); `method` and `txnID` describe the cleared
// payment. PendingAmount decreases by `amount`. When PendingAmount remains
// positive, ClearanceStatus stays `pending` (per-cheque selective clearance);
// otherwise it flips to `cleared`. Status/AmountPaid update unconditionally
// when amount > 0. PaymentMethod/ExternalTransactionID are overwritten by
// the cleared event's values (last-cleared-wins for the row display).
func (rp *RentPayment) ApplyClearance(at time.Time, reference string, clearedBy domain.ID, amount int64, method string, txnID string) error {
	if rp.ClearanceStatus != ClearanceStatusPending {
		return fmt.Errorf("cannot clear payment: clearance_status is %q, expected %q",
			rp.ClearanceStatus, ClearanceStatusPending)
	}
	if amount < 0 {
		return fmt.Errorf("clearance amount must be non-negative, got %d", amount)
	}
	if amount > rp.PendingAmount {
		return fmt.Errorf("clearance amount %d exceeds pending amount %d", amount, rp.PendingAmount)
	}

	if amount > 0 {
		newTotalPaid := rp.AmountPaid.Amount + amount
		totalDue := rp.AmountDue.Amount + rp.LateFeeAmount.Amount
		rp.AmountPaid.Amount = newTotalPaid
		rp.PaidDate = &at
		if method != "" {
			m := method
			rp.PaymentMethod = &m
		}
		if txnID != "" {
			t := txnID
			rp.ExternalTransactionID = &t
		}

		switch {
		case newTotalPaid > totalDue:
			rp.Status = PaymentStatusOverpaid
		case newTotalPaid == totalDue:
			rp.Status = PaymentStatusPaid
		default:
			rp.Status = PaymentStatusPartial
		}

		rp.PendingAmount -= amount
	}

	if rp.PendingAmount == 0 {
		// Final clear — flip to cleared, zero the pending method/txn metadata.
		rp.PendingPaymentMethod = ""
		rp.PendingTransactionID = ""
		rp.ClearanceStatus = ClearanceStatusCleared
		rp.ClearedAt = &at
		rp.ClearedBy = &clearedBy
		rp.ClearanceReference = reference
	}
	// Partial clear: clearance_status stays pending. ClearedAt/ClearedBy/
	// ClearanceReference are deliberately NOT touched — they capture the
	// FINAL clearance event on the row, not intermediate ones (per-event
	// audit lives in rent_payment_events).

	rp.UpdatedBy = clearedBy
	rp.UpdatedAt = at
	return nil
}

// Reverse transitions a cleared or pending payment to reversed.
// Returns the prior ClearanceStatus so the caller can decide whether ledger /
// invoice unwinding is needed (only required when prior state was cleared).
// When reversing from pending, the staged PendingAmount / PendingPaymentMethod /
// PendingTransactionID fields are zeroed — there was no money applied, so
// there's nothing for the ledger to unwind.
// Returns an error if the payment is already reversed.
func (rp *RentPayment) Reverse(at time.Time, reason string, reversedBy domain.ID) (ClearanceStatus, error) {
	prior := rp.ClearanceStatus
	if prior == ClearanceStatusReversed {
		return prior, fmt.Errorf("payment is already reversed")
	}

	// From pending: discard the staged intent (nothing applied yet).
	if prior == ClearanceStatusPending {
		rp.PendingAmount = 0
		rp.PendingPaymentMethod = ""
		rp.PendingTransactionID = ""
	}

	rp.ClearanceStatus = ClearanceStatusReversed
	rp.ReversedAt = &at
	rp.ReversedBy = &reversedBy
	rp.ReversalReason = reason
	rp.UpdatedBy = reversedBy
	rp.UpdatedAt = at
	return prior, nil
}

// SetUnappliedAmount stores the residual amount computed at clearance time.
// The residual is the portion of AmountPaid that exceeds the invoice total
// (AmountDue + LateFeeAmount). Must be zero or positive. Returns an error for
// negative values.
func (rp *RentPayment) SetUnappliedAmount(amount int64) error {
	if amount < 0 {
		return fmt.Errorf("unapplied_amount must be non-negative, got %d", amount)
	}
	rp.UnappliedAmount = amount
	return nil
}

// Table name for GORM
func (RentPayment) TableName() string {
	return "rental.rent_payments"
}

// ─── Design A — first-payment helpers ────────────────────────────────────────

// NewFirstPaymentRow constructs the single onboarding rent_payment row for a
// new lease. amountDue must equal the sum of the line items' amounts; the
// caller is responsible for computing that. dueDate is typically lease.StartDate.
// The row is created with PaymentKind=first_payment + the LineItems blob
// pre-marshalled.
func NewFirstPaymentRow(
	leaseID domain.ID,
	amountDue domain.Money,
	dueDate time.Time,
	lineItems []LineItem,
	tenantID domain.ID,
	createdBy domain.ID,
) (*RentPayment, error) {
	if amountDue.Amount < 0 {
		return nil, fmt.Errorf("first payment amount must be non-negative, got %d", amountDue.Amount)
	}
	if dueDate.IsZero() {
		return nil, fmt.Errorf("first payment due_date is required")
	}
	raw, err := json.Marshal(lineItems)
	if err != nil {
		return nil, fmt.Errorf("marshal line items: %w", err)
	}
	return &RentPayment{
		AggregateRoot:   domain.NewAggregateRoot(domain.ID{}, tenantID, createdBy),
		LeaseID:         leaseID,
		AmountDue:       amountDue,
		AmountPaid:      domain.Money{Amount: 0, Currency: amountDue.Currency},
		DueDate:         dueDate,
		Status:          PaymentStatusPending,
		PaymentType:     PaymentTypeOther, // composite — not just rent
		LateFeeAmount:   domain.Money{Amount: 0, Currency: amountDue.Currency},
		ClearanceStatus: ClearanceStatusCleared,
		PaymentKind:     PaymentKindFirstPayment,
		LineItems:       json.RawMessage(raw),
		CreatedBy:       createdBy,
		UpdatedBy:       createdBy,
	}, nil
}

// DecodeLineItems unmarshals the LineItems JSONB blob into a typed slice.
// Returns nil for rows without line items (typical recurring rows).
func (rp *RentPayment) DecodeLineItems() ([]LineItem, error) {
	if len(rp.LineItems) == 0 {
		return nil, nil
	}
	var items []LineItem
	if err := json.Unmarshal(rp.LineItems, &items); err != nil {
		return nil, fmt.Errorf("unmarshal line_items: %w", err)
	}
	return items, nil
}

// DecodeApplications unmarshals the Applications JSONB blob into a typed
// slice. Returns an empty slice (not nil) for rows that have never received
// a payment — callers can safely len() the result without nil-checking.
func (rp *RentPayment) DecodeApplications() ([]Application, error) {
	if len(rp.Applications) == 0 {
		return []Application{}, nil
	}
	var apps []Application
	if err := json.Unmarshal(rp.Applications, &apps); err != nil {
		return nil, fmt.Errorf("unmarshal applications: %w", err)
	}
	return apps, nil
}

// SetApplications marshals a typed slice into the Applications JSONB column.
// Pass an empty slice (or nil) to clear; the trigger will recompute
// AmountPaid to zero on next save. The slice is treated as the new full
// state — to append a single new entry, call DecodeApplications, append,
// then SetApplications.
func (rp *RentPayment) SetApplications(apps []Application) error {
	if len(apps) == 0 {
		rp.Applications = json.RawMessage([]byte("[]"))
		return nil
	}
	raw, err := json.Marshal(apps)
	if err != nil {
		return fmt.Errorf("marshal applications: %w", err)
	}
	rp.Applications = json.RawMessage(raw)
	return nil
}

// AppendApplication adds a single new entry to the Applications journal,
// preserving append-only semantics. Returns an error if the existing JSONB
// is malformed (callers should NOT silently swallow this — a corrupt journal
// means the trigger will misreport AmountPaid).
func (rp *RentPayment) AppendApplication(app Application) error {
	existing, err := rp.DecodeApplications()
	if err != nil {
		return err
	}
	existing = append(existing, app)
	return rp.SetApplications(existing)
}

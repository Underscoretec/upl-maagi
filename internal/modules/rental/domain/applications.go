package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Application is one entry in a RentPayment.Applications journal. Each entry
// represents a single receipt (cheque, mobile money transfer, cash drop)
// applied to this period. The slice is append-only; corrections happen by
// adding a new entry, never by mutating an existing one.
//
// paid_amount on the rent_payments row is denormalised from
// SUM(Applications[].Amount.Amount) by the rental.recompute_paid_amount_from_applications()
// trigger (migration 20260605162705) — write Applications, read paid_amount.
//
// See proposal §4.4 + Appendix E.5.
type Application struct {
	// ReceiptID is the deterministic content-hash idempotency key (UUID v5
	// derived from tenant + lease + paid_at + amount + currency + tiebreaker).
	// Two re-imports of the same source row produce the same ReceiptID, so
	// the matcher's FindApplicationByReceiptID check makes re-runs safe by
	// construction.
	ReceiptID string `json:"receipt_id"`

	// ReceivedAt is the physical / banking date of the receipt — distinct
	// from RecordedAt (when the operator entered it).
	ReceivedAt time.Time `json:"received_at"`

	// Amount is the money the renter actually paid for this application
	// entry. For a split overpayment (1 receipt → 2 applications across
	// 2 periods), each application carries its slice of the total.
	Amount domain.Money `json:"amount"`

	// Method enumerates how the receipt arrived. Matches the existing
	// payment_method enum: cash, bank_transfer, bank_deposit, orange_money,
	// wave, moov_money, mtn_momo, check, card.
	Method string `json:"method,omitempty"`

	// TransactionRef is an external reference (bank transfer ID, mobile
	// money confirmation code, etc.). Optional but strongly recommended —
	// becomes part of the ReceiptID hash when present.
	TransactionRef string `json:"transaction_ref,omitempty"`

	// Cheque-specific fields. Populated only when Method == "check".
	ChequeBank    string `json:"cheque_bank,omitempty"`
	ChequeNumber  string `json:"cheque_number,omitempty"`
	ChequeScanURL string `json:"cheque_scan_url,omitempty"`

	// Notes is free-form text — operator's notes at recording time.
	Notes string `json:"notes,omitempty"`

	// RecordedBy is the user who recorded the application.
	RecordedBy domain.ID `json:"recorded_by"`

	// RecordedAt is when the application was written to the journal
	// (distinct from ReceivedAt — operator may record days after the fact).
	RecordedAt time.Time `json:"recorded_at"`

	// Late is a derived flag: true when ReceivedAt > (DueDate + grace_days)
	// for the target period. Set at write time; consumed by late-fee logic
	// and by the "Overdue Nd" badge on the payments table.
	Late bool `json:"late,omitempty"`

	// AppliedPeriodIndexChosenBy is "auto" when the matcher picked the
	// target period via DerivePeriodIndex, "operator" when the operator
	// overrode the Applied-to dropdown, or "import-drift" when the
	// import-pipeline's oldest-unpaid fallback fired (§9.4).
	AppliedPeriodIndexChosenBy string `json:"applied_period_index_chosen_by,omitempty"`
}

// ApplicationLocation is the return shape of
// RentPaymentRepository.FindApplicationByReceiptID — one entry per row where
// the receipt landed. A split overpayment returns 2 locations.
type ApplicationLocation struct {
	RentPaymentID domain.ID    `json:"rent_payment_id"`
	PeriodIndex   int          `json:"period_index"`
	AppliedAmount domain.Money `json:"applied_amount"`
	ReceivedAt    time.Time    `json:"received_at"`
}

// OverpaymentPolicy controls what the matcher does when the receipt amount
// exceeds the remaining balance on the bound period. Set per-receipt by the
// operator (interactive flow) or per-import-job + per-tenant default
// (import flow); §9.5.
type OverpaymentPolicy string

const (
	// PolicyApplyToNext spreads the excess onto the next scheduled period.
	// If no next period exists (lease ending), falls back to PolicyHoldAsCredit
	// automatically and surfaces a review flag.
	PolicyApplyToNext OverpaymentPolicy = "apply-to-next"

	// PolicyHoldAsCredit parks the excess on the lease's CreditBalance.
	// Drained by the next billing cycle's recurring matcher.
	PolicyHoldAsCredit OverpaymentPolicy = "hold-as-credit"
)

// IsValid returns true when p is one of the defined values.
func (p OverpaymentPolicy) IsValid() bool {
	return p == PolicyApplyToNext || p == PolicyHoldAsCredit
}

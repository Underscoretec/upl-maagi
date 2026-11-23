package domain

// BillingMode is the financial-module mirror of rental/domain.BillingMode
// (IF-9 — per-lease ledger-feeder exclusivity). Defined locally rather than
// imported from the rental module to keep the modules decoupled (financial
// must not import rental/domain) — the two types are string-identical by
// convention and both default to "schedule".
//
// financial.renter_accounts.billing_mode is a denormalized copy of
// rental.leases.billing_mode, set once when the renter account is created, so
// the ledger feeders in THIS module (InvoiceLedgerPoster,
// PaymentReceivedEventHandler) can read it locally instead of hopping back to
// the rental module on every posting.
type BillingMode string

const (
	// BillingModeSchedule is the default, legacy ledger feeder: the
	// schedule-driven 4-leg projection posts renter charges/payments.
	// Safe-by-default — this is what every lease gets when the global
	// IsInvoiceGenerationEnabled() flag is OFF.
	BillingModeSchedule BillingMode = "schedule"

	// BillingModeInvoice is the go-forward ledger feeder: InvoiceLedgerPoster
	// posts the charge leg on invoice issue and the payment leg on
	// allocation; the schedule-driven feeders must no-op for this account.
	BillingModeInvoice BillingMode = "invoice"
)

// IsValid reports whether the billing mode is one of the known values.
func (m BillingMode) IsValid() bool {
	switch m {
	case BillingModeSchedule, BillingModeInvoice:
		return true
	default:
		return false
	}
}

// String returns the string representation of the billing mode.
func (m BillingMode) String() string {
	return string(m)
}

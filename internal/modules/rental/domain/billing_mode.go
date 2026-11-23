package domain

// BillingMode identifies which ledger feeder owns posting to
// financial.renter_accounts for a given lease (IF-9 — per-lease ledger-feeder
// exclusivity). Exactly one feeder must post per lease so legacy
// (schedule-fed) and go-forward (invoice-fed) leases can coexist without
// double-counting the renter's account:
//
//   - BillingModeSchedule (default): the legacy schedule-driven 4-leg
//     projection feeds renter_accounts (LedgerPostingService.PostInstallment /
//     the import matcher hook / PaymentReceivedEventHandler.
//     PostRentPaymentDoubleEntry). The invoice-first InvoiceLedgerPoster
//     no-ops for these leases even if an invoice + allocation exist.
//   - BillingModeInvoice: the invoice lifecycle (charge on issue + payment on
//     allocation, via InvoiceLedgerPoster) feeds renter_accounts. The
//     schedule-driven feeders no-op for these leases.
//
// Safe-by-default: leases default to BillingModeSchedule (DB column default
// 'schedule', migration 20260808232733) so that with the global
// IsInvoiceGenerationEnabled() flag OFF, every lease behaves exactly as
// before this feature was introduced — the invoice feeder never fires.
//
// See docs/proposals/agency/financial/invoice/05-invoice-first-target-model.md
// §9 and docs/BACKLOG.md §A IF-9.
type BillingMode string

const (
	// BillingModeSchedule is the default, legacy ledger feeder: the
	// schedule-driven 4-leg projection posts renter charges/payments.
	BillingModeSchedule BillingMode = "schedule"

	// BillingModeInvoice is the go-forward ledger feeder: the invoice
	// lifecycle (charge-on-issue + payment-on-allocation) posts renter
	// charges/payments; the schedule-driven feeders are dormant for this lease.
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

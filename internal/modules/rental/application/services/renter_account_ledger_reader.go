package services

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// RenterAccountLedgerReader is the rental-side port for the computed Renter
// Account Statement ledger. Implemented by the financial module's
// RenterAccountStatementReader and wired in bootstrap via a translating
// adapter (renterAccountLedgerReaderAdapter in
// cmd/api/bootstrap/modules/financial_invoice_adapters.go), so this module
// never imports financial directly — see
// docs/proposals/agency/renter-statements-and-document-culture.md §4/§6
// (build order step 2).
type RenterAccountLedgerReader interface {
	// ComputeLedger builds the ledger for one lease account. clientID is the
	// renter profile ID (invoice ClientID == renter_credit ClientID).
	ComputeLedger(ctx context.Context, tenantID, leaseID, clientID domain.ID, opts LedgerOptions) (*RenterAccountLedger, error)
}

// LedgerOptions narrows a ledger computation to a date range. A nil From
// means lease-to-date; a nil To defaults to now. Mirrors the financial
// package's identically-shaped type (kept distinct so rental never imports
// financial — see the translating adapter above).
type LedgerOptions struct {
	From *time.Time
	To   *time.Time
}

// LedgerTxn is one row of the computed ledger — see the proposal §4 data
// contract's `transactions[]` shape. Balance is the running balance AFTER
// this row is applied.
type LedgerTxn struct {
	Date      time.Time
	DocType   string
	Reference string
	Label     string
	Debit     int64
	Credit    int64
	Balance   int64
}

// RenterAccountLedger is the full computed ledger for one lease account — the
// pure ledger, with no header (renter/lease/property) data.
type RenterAccountLedger struct {
	OpeningBalance int64
	Transactions   []LedgerTxn
	TotalCharged   int64
	TotalPaid      int64
	ClosingBalance int64
	Currency       string
	// CreditAvailable is the renter's standing (client-wide, cross-lease)
	// credit balance — INFORMATIONAL only; never folded into
	// Opening/Closing/Transactions. Clamped to >= 0. Mirrors the
	// financial-side RenterAccountLedger field 1:1 (see the translating
	// adapter in cmd/api/bootstrap/modules/financial_invoice_adapters.go).
	CreditAvailable int64
}

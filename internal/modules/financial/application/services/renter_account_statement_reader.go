// Package services — RenterAccountStatementReader computes the renter's
// cumulative account ledger (opening balance → charges → payments/credits →
// running balance → closing balance), live, on demand. Unlike the owner
// statement (a persisted, reviewable aggregate) this object is never stored —
// see docs/proposals/agency/renter-statements-and-document-culture.md §4/§6
// (build order step 2).
package services

import (
	"context"
	"fmt"
	"sort"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Ledger transaction doc types (LedgerTxn.DocType). Mirrors the proposal's §4
// data contract vocabulary.
const (
	LedgerDocTypeNotice        = "notice"         // invoice charge (the "avis" line)
	LedgerDocTypeReceipt       = "receipt"        // a settlement allocation against an invoice
	LedgerDocTypeAdjustment    = "adjustment"     // reserved — not emitted yet
	LedgerDocTypeCredit        = "credit"         // a renter_credit movement
	LedgerDocTypeCreditApplied = "credit_applied" // a settlement allocation funded by standing renter credit (alloc.Method == CreditAllocationMethod), not a real payment
)

// RenterLedgerInvoiceReader is the narrow read-only invoice-ledger port this
// reader needs. GetByLease and OutstandingByLease match
// *repositories.InvoiceRepository's own methods directly (same pattern as
// ReconciliationInvoiceReader / invoiceOutstandingReaderAdapter elsewhere in
// this module: those helpers are intentionally NOT on domain.InvoiceRepository
// so adding them wouldn't ripple through every mock of that interface).
// ArrearsBefore narrows ArrearsForLeaseBefore's infra-only LeaseArrearsBefore
// struct down to just the amount this reader needs (its FirstPeriod/
// LastPeriod/Count aren't used here) — wired via a small bootstrap adapter so
// this package never imports financial/infrastructure/repositories.
type RenterLedgerInvoiceReader interface {
	GetByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*financialDomain.Invoice, error)
	OutstandingByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (sharedDomain.Money, error)
	ArrearsBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (sharedDomain.Money, error)
}

// LedgerOptions narrows a ledger computation to a date range. A nil From
// means "lease-to-date" (no carried-forward opening balance — the invoice
// loop already starts at the lease's first invoice). A nil To defaults to
// now.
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

// RenterAccountLedger is the full computed ledger for one lease account —
// the pure ledger, with NO header (renter/lease/property) data; callers
// (rental module handlers/assemblers) compose the header separately.
type RenterAccountLedger struct {
	OpeningBalance int64
	Transactions   []LedgerTxn
	TotalCharged   int64
	TotalPaid      int64
	ClosingBalance int64
	Currency       string
	// CreditAvailable is the renter's standing (client-wide, cross-lease)
	// credit balance — INFORMATIONAL only, never folded into
	// Opening/Closing/transactions (see the package doc on ComputeLedger for
	// why). Clamped to >= 0, mirroring the avis's own
	// RenterCreditBalanceReader.CreditBalanceForClient call-site convention
	// (internal/modules/rental/infrastructure/adapters/documentgen/rental_invoice_assembler.go).
	CreditAvailable int64
}

// RenterAccountStatementReader computes a renter's cumulative account ledger
// for one lease, from financial.invoices (charges) and payment_allocations
// (settlements — cash/cheque AND credit-funded, since credit consumption
// always writes a matching method="credit" allocation; see
// renter_credit_application_service.go). renter_credit itself is NOT a
// balance-row source: overpayment excess posts only to renter_credit (never
// to payment_allocations), and credit consumption double-writes a
// renter_credit debit alongside the allocation that already settled the
// invoice. Folding renter_credit into the running balance would therefore
// both re-inject overpayment excess as a phantom credit AND double-count its
// later consumption — and, since renter_credit has no lease_id (it's
// client-wide), bleed across a multi-lease renter's other leases. The
// renter's standing credit is surfaced instead as the informational
// CreditAvailable field (mirrors the avis's RenterCreditBalanceReader —
// rental_invoice_assembler.go's creditBalance/hasCreditBalance — and the
// invoice-ledger reconciliation report, both of which treat standing credit
// as informational, not a lease-balance movement). No new tables — composed
// entirely from existing reads.
type RenterAccountStatementReader struct {
	invoices    RenterLedgerInvoiceReader
	allocations financialDomain.PaymentAllocationRepository
	credits     financialDomain.RenterCreditRepository
	logger      sharedDomain.Logger
}

// NewRenterAccountStatementReader wires the reader's dependencies.
func NewRenterAccountStatementReader(
	invoices RenterLedgerInvoiceReader,
	allocations financialDomain.PaymentAllocationRepository,
	credits financialDomain.RenterCreditRepository,
	logger sharedDomain.Logger,
) *RenterAccountStatementReader {
	return &RenterAccountStatementReader{
		invoices:    invoices,
		allocations: allocations,
		credits:     credits,
		logger:      logger,
	}
}

// ComputeLedger builds the ledger for leaseID/clientID over the window opts
// describes. clientID is the invoice ClientID == renter_credit ClientID (the
// renter profile ID) — credit is tenant-wide per client, attributed here to
// this one lease's ledger (callers with a single-lease renter get all of it;
// multi-lease attribution is a documented refinement, not solved here).
func (r *RenterAccountStatementReader) ComputeLedger(
	ctx context.Context,
	tenantID, leaseID, clientID sharedDomain.ID,
	opts LedgerOptions,
) (*RenterAccountLedger, error) {
	to := time.Now()
	if opts.To != nil {
		to = *opts.To
	}

	currency := "XOF"

	// Opening balance: carried-forward arrears before the range start.
	// Lease-to-date (no From) has nothing to carry — the invoice loop below
	// already starts at the lease's first invoice, so there is no earlier
	// history to fold into an opening line.
	var opening int64
	if opts.From != nil {
		arrears, err := r.invoices.ArrearsBefore(ctx, leaseID, tenantID, *opts.From)
		if err != nil {
			return nil, fmt.Errorf("renter ledger: opening balance: %w", err)
		}
		opening = arrears.Amount
		if arrears.Currency != "" {
			currency = arrears.Currency
		}
	}

	invoices, err := r.invoices.GetByLease(ctx, leaseID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("renter ledger: invoices: %w", err)
	}

	txns := make([]LedgerTxn, 0, len(invoices)*2)

	for _, inv := range invoices {
		if inv == nil {
			continue
		}
		// Only billed invoices are real charges — draft/cancelled never
		// posted (matches OutstandingByLease / ArrearsForLeaseBefore's own
		// "issued, not draft/cancelled" predicate).
		if inv.Status == financialDomain.InvoiceStatusDraft || inv.Status == financialDomain.InvoiceStatusCancelled {
			continue
		}
		if inv.Currency != "" {
			currency = inv.Currency
		}

		// Debit row — only within the window. Invoices before `From` are
		// already folded into the opening balance; invoices issued after
		// `to` aren't part of this snapshot yet.
		noticeDate := inv.IssueDate
		if inv.PeriodStart != nil {
			noticeDate = *inv.PeriodStart
		}
		if (opts.From == nil || !inv.IssueDate.Before(*opts.From)) && !inv.IssueDate.After(to) {
			txns = append(txns, LedgerTxn{
				Date:      noticeDate,
				DocType:   LedgerDocTypeNotice,
				Reference: inv.InvoiceNumber,
				Label:     invoiceLedgerLabel(inv),
				Debit:     inv.TotalAmount.Amount,
			})
		}

		// Credit rows — every settlement allocation against this invoice
		// that falls inside the window, regardless of whether the invoice
		// itself predates it (arrears paid down during the window must still
		// show as a movement).
		allocs, err := r.allocations.FindByInvoice(ctx, inv.ID)
		if err != nil {
			return nil, fmt.Errorf("renter ledger: allocations for invoice %s: %w", inv.ID, err)
		}
		for _, alloc := range allocs {
			if opts.From != nil && alloc.AppliedAt.Before(*opts.From) {
				continue
			}
			if alloc.AppliedAt.After(to) {
				continue
			}
			if alloc.Amount.Currency != "" {
				currency = alloc.Amount.Currency
			}
			docType := LedgerDocTypeReceipt
			label := fmt.Sprintf("Règlement %s", inv.InvoiceNumber)
			if alloc.Method == CreditAllocationMethod {
				docType = LedgerDocTypeCreditApplied
				label = fmt.Sprintf("Règlement par avoir %s", inv.InvoiceNumber)
			}
			txns = append(txns, LedgerTxn{
				Date:      alloc.AppliedAt,
				DocType:   docType,
				Reference: alloc.ReceiptRef,
				Label:     label,
				Credit:    alloc.Amount.Amount,
			})
		}
	}

	// Standing renter credit — INFORMATIONAL only (see the type doc above):
	// never a balance row, never a transaction. Clamped to >= 0, matching the
	// avis call-site convention.
	var creditAvailable int64
	creditBalance, err := r.credits.BalanceByClient(ctx, tenantID, clientID)
	if err != nil {
		return nil, fmt.Errorf("renter ledger: credit balance: %w", err)
	}
	if creditBalance.Amount > 0 {
		creditAvailable = creditBalance.Amount
	}

	sort.SliceStable(txns, func(i, j int) bool { return txns[i].Date.Before(txns[j].Date) })

	ledger := &RenterAccountLedger{
		OpeningBalance:  opening,
		Currency:        currency,
		CreditAvailable: creditAvailable,
	}
	balance := opening
	for _, txn := range txns {
		balance += txn.Debit - txn.Credit
		txn.Balance = balance
		ledger.Transactions = append(ledger.Transactions, txn)
		ledger.TotalCharged += txn.Debit
		ledger.TotalPaid += txn.Credit
	}
	ledger.ClosingBalance = balance

	r.assertTieOut(ctx, tenantID, leaseID, ledger)

	return ledger, nil
}

// assertTieOut compares the computed closing balance to the single-source
// OutstandingByLease. They must agree exactly when the window runs to "now"
// (the common, default case); a custom historical window legitimately
// diverges (it excludes movements after `to`), so this is always a soft
// warning, never a failure — the computed ledger is returned either way.
func (r *RenterAccountStatementReader) assertTieOut(ctx context.Context, tenantID, leaseID sharedDomain.ID, ledger *RenterAccountLedger) {
	if r.logger == nil {
		return
	}
	outstanding, err := r.invoices.OutstandingByLease(ctx, leaseID, tenantID)
	if err != nil {
		r.logger.Warn("renter ledger: tie-out check failed",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
		return
	}
	if outstanding.Amount != ledger.ClosingBalance {
		r.logger.Warn("renter ledger: closing balance does not tie out to OutstandingByLease",
			sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "computed_closing", Value: ledger.ClosingBalance},
			sharedDomain.Field{Key: "outstanding_by_lease", Value: outstanding.Amount},
		)
	}
}

// invoiceLedgerLabel builds the ledger label for an invoice's debit row, e.g.
// "Loyer + charges Août 2026" when the invoice bills a period, falling back to
// the invoice title/number for invoices with no period (deposit/fee invoices).
func invoiceLedgerLabel(inv *financialDomain.Invoice) string {
	if inv.PeriodStart != nil {
		return fmt.Sprintf("Loyer + charges %s", frenchMonthYearFull(*inv.PeriodStart))
	}
	if inv.Title != "" {
		return inv.Title
	}
	return inv.InvoiceNumber
}

// frenchMonthsFull are the French full month names, used for ledger charge
// labels (e.g. "Août 2026") — a local table rather than importing the owner
// aggregator's abbreviated FrenchMonthShort (different format, and financial
// shouldn't depend on owner for a date-formatting helper).
var frenchMonthsFull = [...]string{
	"Janvier", "Février", "Mars", "Avril", "Mai", "Juin",
	"Juillet", "Août", "Septembre", "Octobre", "Novembre", "Décembre",
}

func frenchMonthYearFull(t time.Time) string {
	return fmt.Sprintf("%s %d", frenchMonthsFull[t.Month()-1], t.Year())
}

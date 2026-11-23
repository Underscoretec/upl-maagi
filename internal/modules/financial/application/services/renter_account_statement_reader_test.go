package services

import (
	"context"
	"testing"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ──────────────────────────────────────────────────────────────────

type fakeRenterLedgerInvoiceReader struct {
	invoices       []*financialDomain.Invoice
	outstanding    sharedDomain.Money
	outstandingErr error
	arrears        sharedDomain.Money
	arrearsErr     error
	arrearsCalled  bool
}

func (f *fakeRenterLedgerInvoiceReader) GetByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*financialDomain.Invoice, error) {
	return f.invoices, nil
}

func (f *fakeRenterLedgerInvoiceReader) OutstandingByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	return f.outstanding, f.outstandingErr
}

func (f *fakeRenterLedgerInvoiceReader) ArrearsBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (sharedDomain.Money, error) {
	f.arrearsCalled = true
	return f.arrears, f.arrearsErr
}

// fakeAllocationRepository implements financialDomain.PaymentAllocationRepository
// with configurable FindByInvoice; every other method is an unused no-op stub.
type fakeAllocationRepository struct {
	byInvoice map[string][]financialDomain.PaymentAllocation
}

func (f *fakeAllocationRepository) Create(ctx context.Context, allocation *financialDomain.PaymentAllocation) error {
	return nil
}
func (f *fakeAllocationRepository) CreateBatch(ctx context.Context, allocations []financialDomain.PaymentAllocation) error {
	return nil
}
func (f *fakeAllocationRepository) FindByInvoice(ctx context.Context, invoiceID sharedDomain.ID) ([]financialDomain.PaymentAllocation, error) {
	return f.byInvoice[invoiceID.String()], nil
}
func (f *fakeAllocationRepository) FindByPayment(ctx context.Context, paymentID sharedDomain.ID) ([]financialDomain.PaymentAllocation, error) {
	return nil, nil
}
func (f *fakeAllocationRepository) FindByReceiptRef(ctx context.Context, tenantID sharedDomain.ID, receiptRef string) ([]financialDomain.PaymentAllocation, error) {
	return nil, nil
}
func (f *fakeAllocationRepository) SumByInvoice(ctx context.Context, invoiceID sharedDomain.ID) (sharedDomain.Money, error) {
	return sharedDomain.Money{}, nil
}

var _ financialDomain.PaymentAllocationRepository = (*fakeAllocationRepository)(nil)

// fakeRenterCreditRepository implements financialDomain.RenterCreditRepository
// with configurable BalanceByClient (the only method ComputeLedger now calls
// — see the reader's informational CreditAvailable field) and ListByClient
// (kept configurable for any other caller/test, but the reader itself no
// longer calls it: renter_credit entries must NOT be folded into the
// lease-balance running total — that was the double-counting/cross-lease-
// bleed bug this reader fixes).
type fakeRenterCreditRepository struct {
	entries []financialDomain.RenterCreditEntry
	balance sharedDomain.Money
	balErr  error
}

func (f *fakeRenterCreditRepository) AddCredit(ctx context.Context, tenantID, clientID sharedDomain.ID, amount sharedDomain.Money, reason string, by sharedDomain.ID) error {
	return nil
}
func (f *fakeRenterCreditRepository) LockClientCredit(_ context.Context, _, _ sharedDomain.ID) error {
	return nil
}

func (f *fakeRenterCreditRepository) BalanceByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error) {
	return f.balance, f.balErr
}
func (f *fakeRenterCreditRepository) ListByClient(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]financialDomain.RenterCreditEntry, error) {
	return f.entries, nil
}

var _ financialDomain.RenterCreditRepository = (*fakeRenterCreditRepository)(nil)

// recordingLogger is a minimal sharedDomain.Logger that records Warn calls so
// tests can assert on (or assert the absence of) a tie-out warning.
type recordingLogger struct {
	warnings []string
}

func (l *recordingLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (l *recordingLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (l *recordingLogger) Warn(msg string, fields ...sharedDomain.Field) {
	l.warnings = append(l.warnings, msg)
}
func (l *recordingLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (l *recordingLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (l *recordingLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return l
}

var _ sharedDomain.Logger = (*recordingLogger)(nil)

// ─── Test fixtures ──────────────────────────────────────────────────────────

func newTestInvoice(id sharedDomain.ID, issueDate time.Time, amount int64, status financialDomain.InvoiceStatus) *financialDomain.Invoice {
	periodStart := issueDate
	inv := &financialDomain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(id, sharedDomain.ID{}, sharedDomain.ID{}),
		InvoiceNumber: "AV-" + id.String()[:8],
		Currency:      "XOF",
		TotalAmount:   sharedDomain.Money{Amount: amount, Currency: "XOF"},
		IssueDate:     issueDate,
		Status:        status,
		PeriodStart:   &periodStart,
	}
	return inv
}

func newTestAllocation(invoiceID sharedDomain.ID, amount int64, appliedAt time.Time) financialDomain.PaymentAllocation {
	return financialDomain.PaymentAllocation{
		BaseEntity: sharedDomain.NewBaseEntity(sharedDomain.NewID(), sharedDomain.ID{}, sharedDomain.ID{}),
		InvoiceID:  invoiceID,
		Amount:     sharedDomain.Money{Amount: amount, Currency: "XOF"},
		AppliedAt:  appliedAt,
	}
}

// newTestCreditAllocation is newTestAllocation with Method stamped to
// CreditAllocationMethod — mirrors renter_credit_application_service.go's
// double-write for a credit-funded settlement.
func newTestCreditAllocation(invoiceID sharedDomain.ID, amount int64, appliedAt time.Time) financialDomain.PaymentAllocation {
	alloc := newTestAllocation(invoiceID, amount, appliedAt)
	alloc.Method = CreditAllocationMethod
	return alloc
}

// ─── Tests ──────────────────────────────────────────────────────────────────

// TestComputeLedger_SampleScenario mirrors
// docs/proposals/agency/templates/renter_account_statement_sample.json: three
// months of 450,000 rent, August fully paid, September a 200,000 partial
// payment, October unpaid. Opening balance 0 (From = Aug 1). Expects
// totalCharged=1,350,000, totalPaid=650,000, closingBalance=700,000.
func TestComputeLedger_SampleScenario(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	augInvoice := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), 450000, financialDomain.InvoiceStatusPaid)
	sepInvoice := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC), 450000, financialDomain.InvoiceStatusPartial)
	octInvoice := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), 450000, financialDomain.InvoiceStatusSent)

	allocations := &fakeAllocationRepository{byInvoice: map[string][]financialDomain.PaymentAllocation{
		augInvoice.ID.String(): {newTestAllocation(augInvoice.ID, 450000, time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC))},
		sepInvoice.ID.String(): {newTestAllocation(sepInvoice.ID, 200000, time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC))},
	}}
	credits := &fakeRenterCreditRepository{}

	invoices := &fakeRenterLedgerInvoiceReader{
		invoices:    []*financialDomain.Invoice{augInvoice, sepInvoice, octInvoice},
		outstanding: sharedDomain.Money{Amount: 700000, Currency: "XOF"},
		arrears:     sharedDomain.Money{Amount: 0, Currency: "XOF"},
	}

	logger := &recordingLogger{}
	reader := NewRenterAccountStatementReader(invoices, allocations, credits, logger)

	from := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 10, 16, 23, 59, 59, 0, time.UTC)
	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{From: &from, To: &to})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ledger.OpeningBalance != 0 {
		t.Errorf("OpeningBalance: expected 0, got %d", ledger.OpeningBalance)
	}
	if ledger.TotalCharged != 1350000 {
		t.Errorf("TotalCharged: expected 1350000, got %d", ledger.TotalCharged)
	}
	if ledger.TotalPaid != 650000 {
		t.Errorf("TotalPaid: expected 650000, got %d", ledger.TotalPaid)
	}
	if ledger.ClosingBalance != 700000 {
		t.Errorf("ClosingBalance: expected 700000, got %d", ledger.ClosingBalance)
	}

	// opening + Σdebits − Σcredits = closing
	if ledger.OpeningBalance+ledger.TotalCharged-ledger.TotalPaid != ledger.ClosingBalance {
		t.Errorf("ledger does not balance: opening(%d) + charged(%d) - paid(%d) != closing(%d)",
			ledger.OpeningBalance, ledger.TotalCharged, ledger.TotalPaid, ledger.ClosingBalance)
	}

	if len(ledger.Transactions) != 5 {
		t.Fatalf("expected 5 transactions (3 debits + 2 credits), got %d", len(ledger.Transactions))
	}

	// Chronological ordering + per-row running balance.
	wantDates := []time.Time{
		time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 8, 5, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 9, 7, 0, 0, 0, 0, time.UTC),
		time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC),
	}
	wantBalances := []int64{450000, 0, 450000, 250000, 700000}
	for i, txn := range ledger.Transactions {
		if !txn.Date.Equal(wantDates[i]) {
			t.Errorf("transaction %d date: expected %v, got %v", i, wantDates[i], txn.Date)
		}
		if txn.Balance != wantBalances[i] {
			t.Errorf("transaction %d balance: expected %d, got %d", i, wantBalances[i], txn.Balance)
		}
	}

	// Tie-out: OutstandingByLease (700000) matches the computed closing
	// balance (700000) — no warning expected.
	if len(logger.warnings) != 0 {
		t.Errorf("expected no tie-out warning, got %v", logger.warnings)
	}
}

// TestComputeLedger_LeaseToDate_NoFrom_OpeningIsZero verifies the "no From"
// (lease-to-date) path never calls ArrearsBefore and opens at zero.
func TestComputeLedger_LeaseToDate_NoFrom_OpeningIsZero(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	invoices := &fakeRenterLedgerInvoiceReader{
		outstanding: sharedDomain.Money{Amount: 0, Currency: "XOF"},
	}
	reader := NewRenterAccountStatementReader(invoices, &fakeAllocationRepository{}, &fakeRenterCreditRepository{}, &recordingLogger{})

	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ledger.OpeningBalance != 0 {
		t.Errorf("OpeningBalance: expected 0, got %d", ledger.OpeningBalance)
	}
	if invoices.arrearsCalled {
		t.Errorf("ArrearsBefore should not be called when From is nil (lease-to-date)")
	}
}

// TestComputeLedger_TieOutMismatch_LogsWarning_NotError verifies a divergent
// OutstandingByLease produces a soft warning, never a failed read.
func TestComputeLedger_TieOutMismatch_LogsWarning_NotError(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	invoice := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 100000, financialDomain.InvoiceStatusSent)
	invoices := &fakeRenterLedgerInvoiceReader{
		invoices:    []*financialDomain.Invoice{invoice},
		outstanding: sharedDomain.Money{Amount: 999999, Currency: "XOF"}, // deliberately wrong
	}
	logger := &recordingLogger{}
	reader := NewRenterAccountStatementReader(invoices, &fakeAllocationRepository{}, &fakeRenterCreditRepository{}, logger)

	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("a tie-out mismatch must not fail the read, got error: %v", err)
	}
	if ledger.ClosingBalance != 100000 {
		t.Fatalf("expected the computed closing balance (100000) to be returned as-is, got %d", ledger.ClosingBalance)
	}
	if len(logger.warnings) == 0 {
		t.Errorf("expected a tie-out warning to be logged")
	}
}

// TestComputeLedger_RenterCreditNotFoldedIntoBalance is the regression test
// for the double-counting / cross-lease-bleed bug: a renter overpays one
// invoice (the excess posts ONLY to renter_credit — never to
// payment_allocations, per payment_correlation_service.go), the invoice's
// own allocation settles the invoice's own total, and some of the standing
// credit is later consumed against ANOTHER invoice via a method="credit"
// allocation (renter_credit_application_service.go's double-write: a
// matching allocation + a −credit renter_credit entry). The reader must:
//
//  1. NOT source any balance row from renter_credit — closing_balance must
//     equal OutstandingByLease exactly (no double-counted overpayment, no
//     double-counted consumption via the duplicate credit allocation).
//  2. Emit no `credit`-doc-type transaction rows (payment_allocations is the
//     sole settlement source now; its FindByInvoice rows carry
//     LedgerDocTypeReceipt regardless of cash/cheque/credit funding).
//  3. Surface CreditAvailable == BalanceByClient's remaining balance,
//     clamped >= 0, as an informational field untouched by the above.
func TestComputeLedger_RenterCreditNotFoldedIntoBalance(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	// Invoice A: 100,000 billed, renter pays 150,000 cash — 100,000 settles
	// this invoice (one allocation), the 50,000 excess goes only to
	// renter_credit (no second allocation for the excess).
	invoiceA := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC), 100000, financialDomain.InvoiceStatusPaid)
	// Invoice B: 80,000 billed, settled entirely by consuming standing
	// credit — the renter_credit_application_service double-write means
	// payment_allocations ALSO carries a method="credit" allocation for it.
	invoiceB := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), 80000, financialDomain.InvoiceStatusPaid)

	allocations := &fakeAllocationRepository{byInvoice: map[string][]financialDomain.PaymentAllocation{
		invoiceA.ID.String(): {newTestAllocation(invoiceA.ID, 100000, time.Date(2026, 5, 3, 0, 0, 0, 0, time.UTC))},
		invoiceB.ID.String(): {newTestAllocation(invoiceB.ID, 80000, time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC))},
	}}

	// renter_credit entries exist (overpayment +50,000, then −80,000
	// consumed against invoice B) but must be completely ignored by the
	// balance computation. Standing remainder: 50,000 − 80,000 = −30,000 →
	// BalanceByClient (the single source of truth the reader now reads
	// instead) reports 0 (can't go negative); CreditAvailable must clamp to
	// that, never read the raw entries.
	credits := &fakeRenterCreditRepository{
		entries: []financialDomain.RenterCreditEntry{
			{
				BaseEntity: sharedDomain.BaseEntity{Entity: sharedDomain.Entity{CreatedAt: time.Date(2026, 5, 3, 0, 0, 0, 0, time.UTC)}},
				ClientID:   clientID,
				Amount:     sharedDomain.Money{Amount: 50000, Currency: "XOF"},
				Reason:     "Overpayment",
			},
			{
				BaseEntity: sharedDomain.BaseEntity{Entity: sharedDomain.Entity{CreatedAt: time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC)}},
				ClientID:   clientID,
				Amount:     sharedDomain.Money{Amount: -80000, Currency: "XOF"},
				Reason:     "Applied to invoice B",
			},
		},
		balance: sharedDomain.Money{Amount: 20000, Currency: "XOF"},
	}

	invoices := &fakeRenterLedgerInvoiceReader{
		invoices: []*financialDomain.Invoice{invoiceA, invoiceB},
		// Σinvoices(100000+80000) − Σallocations(100000+80000) = 0 — the
		// single-source-of-truth outstanding figure the computed ledger must
		// tie out to exactly.
		outstanding: sharedDomain.Money{Amount: 0, Currency: "XOF"},
	}

	logger := &recordingLogger{}
	reader := NewRenterAccountStatementReader(invoices, allocations, credits, logger)
	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if ledger.ClosingBalance != 0 {
		t.Errorf("ClosingBalance: expected 0 (== OutstandingByLease, credit NOT folded in), got %d", ledger.ClosingBalance)
	}
	if len(logger.warnings) != 0 {
		t.Errorf("expected no tie-out warning (closing_balance must equal OutstandingByLease), got %v", logger.warnings)
	}

	if len(ledger.Transactions) != 4 {
		t.Fatalf("expected exactly 4 rows (2 invoice debits + 2 allocation credits, zero renter_credit rows), got %d", len(ledger.Transactions))
	}
	for _, txn := range ledger.Transactions {
		if txn.DocType == LedgerDocTypeCredit {
			t.Errorf("found a %q-doc-type row sourced from renter_credit; renter_credit must not emit transaction rows: %+v", LedgerDocTypeCredit, txn)
		}
	}

	if ledger.CreditAvailable != 20000 {
		t.Errorf("CreditAvailable: expected the clamped BalanceByClient value 20000, got %d", ledger.CreditAvailable)
	}
}

// TestComputeLedger_CreditAvailable_ClampedToZero verifies a negative
// BalanceByClient (should not happen, but defensively) never surfaces as a
// negative CreditAvailable.
func TestComputeLedger_CreditAvailable_ClampedToZero(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	invoices := &fakeRenterLedgerInvoiceReader{outstanding: sharedDomain.Money{Amount: 0, Currency: "XOF"}}
	credits := &fakeRenterCreditRepository{balance: sharedDomain.Money{Amount: -10000, Currency: "XOF"}}
	reader := NewRenterAccountStatementReader(invoices, &fakeAllocationRepository{}, credits, &recordingLogger{})

	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ledger.CreditAvailable != 0 {
		t.Errorf("CreditAvailable: expected 0 (clamped), got %d", ledger.CreditAvailable)
	}
}

// TestComputeLedger_ExcludesDraftAndCancelledInvoices verifies draft/
// cancelled invoices never post as charges (matches OutstandingByLease /
// ArrearsForLeaseBefore's own "issued, not draft/cancelled" predicate).
func TestComputeLedger_ExcludesDraftAndCancelledInvoices(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	draft := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 100000, financialDomain.InvoiceStatusDraft)
	cancelled := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), 100000, financialDomain.InvoiceStatusCancelled)
	billed := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), 100000, financialDomain.InvoiceStatusSent)

	invoices := &fakeRenterLedgerInvoiceReader{
		invoices:    []*financialDomain.Invoice{draft, cancelled, billed},
		outstanding: sharedDomain.Money{Amount: 100000, Currency: "XOF"},
	}
	reader := NewRenterAccountStatementReader(invoices, &fakeAllocationRepository{}, &fakeRenterCreditRepository{}, &recordingLogger{})

	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ledger.Transactions) != 1 {
		t.Fatalf("expected only the billed invoice to post, got %d transactions", len(ledger.Transactions))
	}
	if ledger.TotalCharged != 100000 {
		t.Errorf("TotalCharged: expected 100000, got %d", ledger.TotalCharged)
	}
}

// TestComputeLedger_CreditFundedAllocation_LabeledCreditApplied verifies the
// #4 fix: a settlement allocation funded by standing renter credit
// (Method == CreditAllocationMethod) must be labeled/doc-typed distinctly
// from a real cash/cheque payment, while the balance math (Credit amount,
// running balance, tie-out) stays identical either way.
func TestComputeLedger_CreditFundedAllocation_LabeledCreditApplied(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	cashInvoice := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 100000, financialDomain.InvoiceStatusPaid)
	creditInvoice := newTestInvoice(sharedDomain.NewID(), time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), 80000, financialDomain.InvoiceStatusPaid)

	allocations := &fakeAllocationRepository{byInvoice: map[string][]financialDomain.PaymentAllocation{
		cashInvoice.ID.String():   {newTestAllocation(cashInvoice.ID, 100000, time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC))},
		creditInvoice.ID.String(): {newTestCreditAllocation(creditInvoice.ID, 80000, time.Date(2026, 2, 2, 0, 0, 0, 0, time.UTC))},
	}}

	invoices := &fakeRenterLedgerInvoiceReader{
		invoices:    []*financialDomain.Invoice{cashInvoice, creditInvoice},
		outstanding: sharedDomain.Money{Amount: 0, Currency: "XOF"},
	}

	reader := NewRenterAccountStatementReader(invoices, allocations, &fakeRenterCreditRepository{}, &recordingLogger{})
	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var cashRow, creditRow *LedgerTxn
	for i := range ledger.Transactions {
		txn := &ledger.Transactions[i]
		switch txn.Credit {
		case 100000:
			cashRow = txn
		case 80000:
			creditRow = txn
		}
	}
	if cashRow == nil || creditRow == nil {
		t.Fatalf("expected both the cash and credit-funded settlement rows, got %+v", ledger.Transactions)
	}

	if cashRow.DocType != LedgerDocTypeReceipt {
		t.Errorf("cash-funded allocation DocType: expected %q, got %q", LedgerDocTypeReceipt, cashRow.DocType)
	}
	if cashRow.Label != "Règlement "+cashInvoice.InvoiceNumber {
		t.Errorf("cash-funded allocation Label: expected %q, got %q", "Règlement "+cashInvoice.InvoiceNumber, cashRow.Label)
	}

	if creditRow.DocType != LedgerDocTypeCreditApplied {
		t.Errorf("credit-funded allocation DocType: expected %q, got %q", LedgerDocTypeCreditApplied, creditRow.DocType)
	}
	if creditRow.Label != "Règlement par avoir "+creditInvoice.InvoiceNumber {
		t.Errorf("credit-funded allocation Label: expected %q, got %q", "Règlement par avoir "+creditInvoice.InvoiceNumber, creditRow.Label)
	}

	// Balance math is unaffected by the label/doc-type branch.
	if ledger.ClosingBalance != 0 {
		t.Errorf("ClosingBalance: expected 0 (== OutstandingByLease), got %d", ledger.ClosingBalance)
	}
}

// TestComputeLedger_NoticeDatedByPeriodStart_NotIssueDate verifies the #6
// fix: the notice (charge) row's Date is the invoice's billed period start,
// not its (potentially skewed) IssueDate — so a monthly series stays
// contiguous even when invoices are issued ahead of their period (e.g.
// February's invoice issued in January).
func TestComputeLedger_NoticeDatedByPeriodStart_NotIssueDate(t *testing.T) {
	tenantID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()

	issueDate := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	periodStart := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	inv := &financialDomain.Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), sharedDomain.ID{}, sharedDomain.ID{}),
		InvoiceNumber: "AV-FEB",
		Currency:      "XOF",
		TotalAmount:   sharedDomain.Money{Amount: 450000, Currency: "XOF"},
		IssueDate:     issueDate,
		Status:        financialDomain.InvoiceStatusSent,
		PeriodStart:   &periodStart,
	}

	invoices := &fakeRenterLedgerInvoiceReader{
		invoices:    []*financialDomain.Invoice{inv},
		outstanding: sharedDomain.Money{Amount: 450000, Currency: "XOF"},
	}
	reader := NewRenterAccountStatementReader(invoices, &fakeAllocationRepository{}, &fakeRenterCreditRepository{}, &recordingLogger{})

	ledger, err := reader.ComputeLedger(context.Background(), tenantID, leaseID, clientID, LedgerOptions{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ledger.Transactions) != 1 {
		t.Fatalf("expected exactly 1 notice row, got %d", len(ledger.Transactions))
	}
	if !ledger.Transactions[0].Date.Equal(periodStart) {
		t.Errorf("notice row Date: expected PeriodStart %v, got %v (IssueDate %v)", periodStart, ledger.Transactions[0].Date, issueDate)
	}
}

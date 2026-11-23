package services

// IF-1 — invoice <-> ledger reconciliation harness (read-only).
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
// docs/proposals/agency/financial/invoice/10-target-accounting-model.md
// docs/BACKLOG.md §A IF-1
//
// Unit tests exercise InvoiceLedgerReconciliationService against fakes for the
// four narrow read-only ports (ReconciliationRenterAccountReader,
// ReconciliationInvoiceReader, ReconciliationAllocationReader,
// ReconciliationCreditReader). Real-Postgres coverage lives in
// internal/modules/financial/integration_tests/invoice_ledger_reconciliation_integration_test.go.

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// Fakes — one per narrow read-only port the service depends on.
// ---------------------------------------------------------------------------

type fakeRenterAccountReader struct {
	byLease map[sharedDomain.ID]*domain.RenterAccount
	all     []*domain.RenterAccount
}

func (f *fakeRenterAccountReader) GetByLeaseID(_ context.Context, leaseID, _ sharedDomain.ID) (*domain.RenterAccount, error) {
	acct, ok := f.byLease[leaseID]
	if !ok {
		return nil, sharedDomain.NewNotFoundError("RenterAccount", leaseID.String())
	}
	return acct, nil
}

func (f *fakeRenterAccountReader) FindAll(_ context.Context, _ sharedDomain.ID, limit, offset int) ([]*domain.RenterAccount, int64, error) {
	total := int64(len(f.all))
	if offset >= len(f.all) {
		return []*domain.RenterAccount{}, total, nil
	}
	end := offset + limit
	if end > len(f.all) {
		end = len(f.all)
	}
	return f.all[offset:end], total, nil
}

type fakeInvoiceReader struct {
	byLease map[sharedDomain.ID][]*domain.Invoice
}

func (f *fakeInvoiceReader) GetByLease(_ context.Context, leaseID, _ sharedDomain.ID) ([]*domain.Invoice, error) {
	return f.byLease[leaseID], nil
}

type fakeAllocationReader struct {
	byInvoice       map[sharedDomain.ID]sharedDomain.Money
	allocsByInvoice map[sharedDomain.ID][]domain.PaymentAllocation
}

func (f *fakeAllocationReader) SumByInvoice(_ context.Context, invoiceID sharedDomain.ID) (sharedDomain.Money, error) {
	if m, ok := f.byInvoice[invoiceID]; ok {
		return m, nil
	}
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

func (f *fakeAllocationReader) FindByInvoice(_ context.Context, invoiceID sharedDomain.ID) ([]domain.PaymentAllocation, error) {
	return f.allocsByInvoice[invoiceID], nil
}

// fakeOwnerAccountReader + fakeLedgerReader back the IF-1b owner/agency slices.
type fakeOwnerAccountReader struct {
	byOwner map[sharedDomain.ID]*domain.OwnerAccount
}

func (f *fakeOwnerAccountReader) GetByOwnerID(_ context.Context, ownerID, _ sharedDomain.ID) (*domain.OwnerAccount, error) {
	if a, ok := f.byOwner[ownerID]; ok {
		return a, nil
	}
	return nil, sharedDomain.NewNotFoundError("OwnerAccount", ownerID.String())
}

type fakeLedgerReader struct {
	bySource map[string]sharedDomain.Money // key: sourceType + "/" + sourceID
}

func (f *fakeLedgerReader) SumBySource(_ context.Context, sourceType string, sourceID, _ sharedDomain.ID) (sharedDomain.Money, error) {
	if m, ok := f.bySource[sourceType+"/"+sourceID.String()]; ok {
		return m, nil
	}
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

type fakeCreditReader struct {
	byClient map[sharedDomain.ID]sharedDomain.Money
}

func (f *fakeCreditReader) BalanceByClient(_ context.Context, _ sharedDomain.ID, clientID sharedDomain.ID) (sharedDomain.Money, error) {
	if m, ok := f.byClient[clientID]; ok {
		return m, nil
	}
	return sharedDomain.NewMoneyFromMinorUnits(0, "XOF"), nil
}

// ---------------------------------------------------------------------------
// Fixture builders
// ---------------------------------------------------------------------------

func newTestRenterAccount(t *testing.T, tenantID, renterID, leaseID sharedDomain.ID, balanceMinor int64, currency string) *domain.RenterAccount {
	t.Helper()
	acct, err := domain.NewRenterAccount(
		renterID, leaseID, sharedDomain.NewID(), sharedDomain.NewID(), tenantID, sharedDomain.NewID(),
		nil, sharedDomain.NewMoneyFromMinorUnits(0, currency), currency,
		"Test Renter", "renter@test.local", "+0000000",
	)
	require.NoError(t, err)
	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceMinor, currency))
	return acct
}

func newTestRentInvoice(tenantID, clientID, leaseID sharedDomain.ID, totalMinor int64, currency string, status domain.InvoiceStatus) *domain.Invoice {
	inv := domain.NewInvoice(clientID, tenantID, sharedDomain.NewID(), "Test Renter", "Loyer",
		time.Now().UTC().Add(30*24*time.Hour), currency, domain.InvoiceTypeRental)
	inv.LeaseID = &leaseID
	inv.TotalAmount = sharedDomain.NewMoneyFromMinorUnits(totalMinor, currency)
	inv.Status = status
	return inv
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestInvoiceLedgerReconciliation_FullyPaid_Match(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, ReconciliationMatch, row.Status)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, int64(0), row.InvoiceOutstanding.Amount)
	assert.Equal(t, int64(1), int64(result.Summary.Matched))
	assert.Equal(t, 0, result.Summary.Mismatched)
	assert.Equal(t, 0, result.Summary.NoInvoice)
}

func TestInvoiceLedgerReconciliation_PartiallyPaid_LedgerEqualsOutstanding_Match(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	// Total 100_000, paid 40_000 -> outstanding 60_000. Ledger balance also 60_000.
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 60_000, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPartial)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(40_000, "XOF")}},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, ReconciliationMatch, row.Status)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, int64(60_000), row.InvoiceOutstanding.Amount)
}

func TestInvoiceLedgerReconciliation_NoInvoices_ClassifiedNoInvoice(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	// Legacy schedule-driven balance with zero invoices generated yet (flag OFF today).
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 75_000, "XOF")

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{}},
		&fakeAllocationReader{},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, ReconciliationNoInvoice, row.Status, "no invoices must classify as no_invoice, never mismatch")
	assert.Equal(t, int64(0), row.InvoiceOutstanding.Amount)
	assert.Equal(t, int64(75_000), row.LedgerBalance.Amount)
	assert.Equal(t, 1, result.Summary.NoInvoice)
	assert.Equal(t, 0, result.Summary.Mismatched)
	assert.Equal(t, 0, result.Summary.Matched)
}

func TestInvoiceLedgerReconciliation_Divergence_Mismatch_ExactDelta(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	// Ledger says renter owes 80_000; invoices say 100_000 outstanding. Drift = 20_000.
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 80_000, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusSent)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(0, "XOF")}},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, ReconciliationMismatch, row.Status)
	assert.Equal(t, int64(-20_000), row.Delta, "delta = ledgerBalance - invoiceOutstanding = 80_000 - 100_000")
	assert.Equal(t, int64(20_000), result.Summary.TotalAbsDelta)
	assert.Equal(t, 1, result.Summary.Mismatched)
}

func TestInvoiceLedgerReconciliation_Overpayment_CreditReported_DeltaUnaffected(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	// Fully settled: ledger balance 0, invoice outstanding 0, but renter has a
	// credit balance sitting separately from an earlier overpayment.
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}},
		&fakeCreditReader{byClient: map[sharedDomain.ID]sharedDomain.Money{renterID: sharedDomain.NewMoneyFromMinorUnits(15_000, "XOF")}},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, int64(15_000), row.CreditBalance.Amount, "credit is reported alongside, not netted into the delta")
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, ReconciliationMatch, row.Status)
}

func TestInvoiceLedgerReconciliation_CurrencyMismatch_ForcesMismatchEvenWhenRawDeltaIsZero(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 1_000, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 1_000, "EUR", domain.InvoiceStatusSent)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(0, "EUR")}},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, ReconciliationMismatch, result.Rows[0].Status, "currency mismatch must be flagged even if the raw minor-unit delta is 0")
}

func TestInvoiceLedgerReconciliation_DraftAndCancelledInvoices_ExcludedFromOutstanding(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	// A lease whose only invoices are a draft (not yet issued -> no charge leg
	// posted to the ledger yet) and a cancelled one (voided). Neither should
	// count toward invoiceOutstanding; the lease has effectively no BILLED
	// rent invoice, so it must classify as no_invoice, not mismatch.
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF")
	draft := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusDraft)
	cancelled := newTestRentInvoice(tenantID, renterID, leaseID, 50_000, "XOF", domain.InvoiceStatusCancelled)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {draft, cancelled}}},
		&fakeAllocationReader{},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, ReconciliationNoInvoice, result.Rows[0].Status)
	assert.Equal(t, int64(0), result.Rows[0].InvoiceOutstanding.Amount)
}

func TestInvoiceLedgerReconciliation_NonRentInvoiceType_Ignored(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF")
	maintenance := newTestRentInvoice(tenantID, renterID, leaseID, 20_000, "XOF", domain.InvoiceStatusSent)
	maintenance.Type = domain.InvoiceTypeMaintenance

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {maintenance}}},
		&fakeAllocationReader{},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, ReconciliationNoInvoice, result.Rows[0].Status, "maintenance invoices are out of the rent-billing scope")
}

func TestInvoiceLedgerReconciliation_MixedSet_SummaryCounts(t *testing.T) {
	tenantID := sharedDomain.NewID()
	renter1, lease1 := sharedDomain.NewID(), sharedDomain.NewID()
	renter2, lease2 := sharedDomain.NewID(), sharedDomain.NewID()
	renter3, lease3 := sharedDomain.NewID(), sharedDomain.NewID()

	acct1 := newTestRenterAccount(t, tenantID, renter1, lease1, 0, "XOF") // match
	inv1 := newTestRentInvoice(tenantID, renter1, lease1, 50_000, "XOF", domain.InvoiceStatusPaid)

	acct2 := newTestRenterAccount(t, tenantID, renter2, lease2, 10_000, "XOF") // mismatch, delta -40_000
	inv2 := newTestRentInvoice(tenantID, renter2, lease2, 50_000, "XOF", domain.InvoiceStatusSent)

	acct3 := newTestRenterAccount(t, tenantID, renter3, lease3, 30_000, "XOF") // no_invoice

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{all: []*domain.RenterAccount{acct1, acct2, acct3}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{
			lease1: {inv1},
			lease2: {inv2},
		}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{
			inv1.ID: sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"),
			inv2.ID: sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
		}},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{})
	require.NoError(t, err)
	require.Len(t, result.Rows, 3)
	assert.Equal(t, 1, result.Summary.Matched)
	assert.Equal(t, 1, result.Summary.Mismatched)
	assert.Equal(t, 1, result.Summary.NoInvoice)
	// TotalAbsDelta sums |delta| across ALL rows, including no_invoice ones —
	// it's a magnitude-of-drift indicator, not scoped to mismatches only.
	// lease2 mismatch: |10_000 - 50_000| = 40_000. lease3 no_invoice: |30_000 - 0| = 30_000.
	assert.Equal(t, int64(70_000), result.Summary.TotalAbsDelta)
}

func TestInvoiceLedgerReconciliation_LeaseFilter_NoAccount_ReturnsEmptyNotError(t *testing.T) {
	tenantID, leaseID := sharedDomain.NewID(), sharedDomain.NewID()

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{}},
		&fakeInvoiceReader{},
		&fakeAllocationReader{},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	assert.Empty(t, result.Rows)
}

// TestInvoiceLedgerReconciliation_FullTenantSweep_MultiPage proves the default
// (no Limit) sweeps EVERY renter account across multiple internal pages — the
// summary must count all accounts, not just the first page (regression for the
// 500-row cap that made the tenant summary partial).
func TestInvoiceLedgerReconciliation_FullTenantSweep_MultiPage(t *testing.T) {
	tenantID := sharedDomain.NewID()
	const n = 5
	all := make([]*domain.RenterAccount, 0, n)
	invByLease := map[sharedDomain.ID][]*domain.Invoice{}
	allocByInv := map[sharedDomain.ID]sharedDomain.Money{}
	for i := 0; i < n; i++ {
		renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID()
		acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF") // balance 0
		inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)
		all = append(all, acct)
		invByLease[leaseID] = []*domain.Invoice{inv}
		allocByInv[inv.ID] = sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF") // fully paid -> outstanding 0 -> match
	}

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{all: all},
		&fakeInvoiceReader{byLease: invByLease},
		&fakeAllocationReader{byInvoice: allocByInv},
		&fakeCreditReader{},
	)
	svc.sweepPageSize = 2 // force 3 internal pages (2+2+1) for n=5

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{})
	require.NoError(t, err)
	assert.Len(t, result.Rows, n, "all accounts swept, not capped at one page")
	assert.Equal(t, n, result.Summary.Matched, "summary covers the whole tenant across pages")
	assert.Equal(t, 0, result.Summary.Mismatched)
	assert.Equal(t, 0, result.Summary.NoInvoice)
}

// TestInvoiceLedgerReconciliation_SummaryOnly_OmitsRows proves SummaryOnly still
// runs the full sweep + computes the tenant-wide summary, but drops the rows.
func TestInvoiceLedgerReconciliation_SummaryOnly_OmitsRows(t *testing.T) {
	tenantID := sharedDomain.NewID()
	const n = 3
	all := make([]*domain.RenterAccount, 0, n)
	invByLease := map[sharedDomain.ID][]*domain.Invoice{}
	allocByInv := map[sharedDomain.ID]sharedDomain.Money{}
	for i := 0; i < n; i++ {
		renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID()
		all = append(all, newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF"))
		inv := newTestRentInvoice(tenantID, renterID, leaseID, 50_000, "XOF", domain.InvoiceStatusPaid)
		invByLease[leaseID] = []*domain.Invoice{inv}
		allocByInv[inv.ID] = sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF")
	}

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{all: all},
		&fakeInvoiceReader{byLease: invByLease},
		&fakeAllocationReader{byInvoice: allocByInv},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{SummaryOnly: true})
	require.NoError(t, err)
	assert.Empty(t, result.Rows, "SummaryOnly omits per-lease rows")
	assert.Equal(t, n, result.Summary.Matched, "summary still computed over the full sweep")
}

// ---------------------------------------------------------------------------
// IF-1b — owner/agency cash-basis rent slices
// ---------------------------------------------------------------------------

func newTestRenterAccountWithOwner(t *testing.T, tenantID, renterID, leaseID, ownerID sharedDomain.ID, balanceMinor int64, currency string) *domain.RenterAccount {
	t.Helper()
	acct, err := domain.NewRenterAccount(
		renterID, leaseID, sharedDomain.NewID(), ownerID, tenantID, sharedDomain.NewID(),
		nil, sharedDomain.NewMoneyFromMinorUnits(0, currency), currency,
		"Test Renter", "renter@test.local", "+0000000",
	)
	require.NoError(t, err)
	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceMinor, currency))
	return acct
}

func newTestOwnerAccount(t *testing.T, tenantID, ownerID sharedDomain.ID, rate float64) *domain.OwnerAccount {
	t.Helper()
	acc, err := domain.NewOwnerAccount(ownerID, tenantID, sharedDomain.NewID(), "XOF", "percentage", rate,
		"Owner", "owner@test.local", "+221000")
	require.NoError(t, err)
	return acc
}

func addLine(inv *domain.Invoice, tenantID sharedDomain.ID, kind domain.LineKind, amountMinor int64, currency string) {
	inv.Items = append(inv.Items, domain.InvoiceItem{
		BaseEntity:  sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, sharedDomain.NewID()),
		InvoiceID:   inv.ID,
		Kind:        kind,
		Description: string(kind),
		Quantity:    1,
		UnitPrice:   sharedDomain.NewMoneyFromMinorUnits(amountMinor, currency),
		TotalPrice:  sharedDomain.NewMoneyFromMinorUnits(amountMinor, currency),
	})
}

// rent-only invoice, fully paid: owner (net of 8% commission) and agency
// (commission) legs posted correctly → both slices match.
func TestReconciliation_OwnerAgency_RentOnly_Match(t *testing.T) {
	tenantID, renterID, leaseID, ownerID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccountWithOwner(t, tenantID, renterID, leaseID, ownerID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)
	addLine(inv, tenantID, domain.LineKindRent, 100_000, "XOF")

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, sharedDomain.NewID(),
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{
			byInvoice:       map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")},
			allocsByInvoice: map[sharedDomain.ID][]domain.PaymentAllocation{inv.ID: {alloc}},
		},
		&fakeCreditReader{},
	).WithOwnerAgencySlices(
		&fakeOwnerAccountReader{byOwner: map[sharedDomain.ID]*domain.OwnerAccount{ownerID: newTestOwnerAccount(t, tenantID, ownerID, 8.0)}},
		&fakeLedgerReader{bySource: map[string]sharedDomain.Money{
			"owner_rent_collection/" + alloc.ID.String(): sharedDomain.NewMoneyFromMinorUnits(92_000, "XOF"),
			"agency_commission/" + alloc.ID.String():     sharedDomain.NewMoneyFromMinorUnits(8_000, "XOF"),
		}},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	require.NotNil(t, row.Owner)
	require.NotNil(t, row.Agency)
	assert.Equal(t, ReconciliationMatch, row.Owner.Status)
	assert.Equal(t, int64(0), row.Owner.Delta)
	assert.Equal(t, int64(92_000), row.Owner.Expected.Amount)
	assert.Equal(t, int64(92_000), row.Owner.LedgerPosted.Amount)
	assert.Equal(t, ReconciliationMatch, row.Agency.Status)
	assert.Equal(t, int64(8_000), row.Agency.Expected.Amount)
	assert.Equal(t, 1, result.Summary.OwnerMatched)
	assert.Equal(t, 1, result.Summary.AgencyMatched)
}

// mixed invoice (rent 100k + deposit 100k), fully paid 200k: owner/agency legs
// apply to the 100k rent portion only → match at owner 92k / agency 8k.
func TestReconciliation_OwnerAgency_MixedInvoice_RentPortion(t *testing.T) {
	tenantID, renterID, leaseID, ownerID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccountWithOwner(t, tenantID, renterID, leaseID, ownerID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 200_000, "XOF", domain.InvoiceStatusPaid)
	addLine(inv, tenantID, domain.LineKindRent, 100_000, "XOF")
	addLine(inv, tenantID, domain.LineKindDeposit, 100_000, "XOF")

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, sharedDomain.NewID(),
		sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"), time.Now().UTC())

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{allocsByInvoice: map[sharedDomain.ID][]domain.PaymentAllocation{inv.ID: {alloc}}},
		&fakeCreditReader{},
	).WithOwnerAgencySlices(
		&fakeOwnerAccountReader{byOwner: map[sharedDomain.ID]*domain.OwnerAccount{ownerID: newTestOwnerAccount(t, tenantID, ownerID, 8.0)}},
		&fakeLedgerReader{bySource: map[string]sharedDomain.Money{
			"owner_rent_collection/" + alloc.ID.String(): sharedDomain.NewMoneyFromMinorUnits(92_000, "XOF"),
			"agency_commission/" + alloc.ID.String():     sharedDomain.NewMoneyFromMinorUnits(8_000, "XOF"),
		}},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	row := result.Rows[0]
	require.NotNil(t, row.Owner)
	assert.Equal(t, int64(92_000), row.Owner.Expected.Amount, "expected owner = 100k rent portion - 8k commission")
	assert.Equal(t, ReconciliationMatch, row.Owner.Status)
	assert.Equal(t, ReconciliationMatch, row.Agency.Status)
}

// owner leg was never posted (ledger returns 0) → owner slice mismatches.
func TestReconciliation_OwnerAgency_MissingOwnerLeg_Mismatch(t *testing.T) {
	tenantID, renterID, leaseID, ownerID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccountWithOwner(t, tenantID, renterID, leaseID, ownerID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)
	addLine(inv, tenantID, domain.LineKindRent, 100_000, "XOF")

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, sharedDomain.NewID(),
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{allocsByInvoice: map[sharedDomain.ID][]domain.PaymentAllocation{inv.ID: {alloc}}},
		&fakeCreditReader{},
	).WithOwnerAgencySlices(
		&fakeOwnerAccountReader{byOwner: map[sharedDomain.ID]*domain.OwnerAccount{ownerID: newTestOwnerAccount(t, tenantID, ownerID, 8.0)}},
		&fakeLedgerReader{bySource: map[string]sharedDomain.Money{
			// only the agency leg posted; the owner leg is missing.
			"agency_commission/" + alloc.ID.String(): sharedDomain.NewMoneyFromMinorUnits(8_000, "XOF"),
		}},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	row := result.Rows[0]
	require.NotNil(t, row.Owner)
	assert.Equal(t, ReconciliationMismatch, row.Owner.Status)
	assert.Equal(t, int64(-92_000), row.Owner.Delta, "posted 0 - expected 92k")
	assert.Equal(t, 1, result.Summary.OwnerMismatched)
}

// §14 — with a commission resolver wired, the expected owner/agency split is
// re-derived through the SAME resolveRentCommission the poster posts with, so a
// rule-based posting (15% here, NOT the owner-account 8%) reconciles to a match.
// Without the resolver the same posting would mismatch (expected 8k vs posted 15k).
func TestReconciliation_OwnerAgency_AuthoredRule_Lockstep(t *testing.T) {
	tenantID, renterID, leaseID, ownerID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccountWithOwner(t, tenantID, renterID, leaseID, ownerID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)
	addLine(inv, tenantID, domain.LineKindRent, 100_000, "XOF")

	alloc := domain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, sharedDomain.NewID(),
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{allocsByInvoice: map[sharedDomain.ID][]domain.PaymentAllocation{inv.ID: {alloc}}},
		&fakeCreditReader{},
	).WithOwnerAgencySlices(
		&fakeOwnerAccountReader{byOwner: map[sharedDomain.ID]*domain.OwnerAccount{ownerID: newTestOwnerAccount(t, tenantID, ownerID, 8.0)}},
		&fakeLedgerReader{bySource: map[string]sharedDomain.Money{
			// legs posted at a 15% authored rule, not the owner-account 8%.
			"owner_rent_collection/" + alloc.ID.String(): sharedDomain.NewMoneyFromMinorUnits(85_000, "XOF"),
			"agency_commission/" + alloc.ID.String():     sharedDomain.NewMoneyFromMinorUnits(15_000, "XOF"),
		}},
	).WithCommissionResolution(nil, NewCommissionResolver(fakeCommissionRuleReader{rules: []*domain.CommissionRule{{
		Scope: domain.CommissionScopeTenant, Kind: domain.CommissionKindManagement,
		CalcType: domain.CommissionCalcPercentage, RateBP: 1500,
	}}}))

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	row := result.Rows[0]
	require.NotNil(t, row.Agency)
	require.NotNil(t, row.Owner)
	assert.Equal(t, int64(15_000), row.Agency.Expected.Amount, "expected = authored 15%% rule, not owner-account 8%%")
	assert.Equal(t, ReconciliationMatch, row.Agency.Status, "rule-based posting reconciles to a match via the shared resolver")
	assert.Equal(t, int64(85_000), row.Owner.Expected.Amount)
	assert.Equal(t, ReconciliationMatch, row.Owner.Status)
}

// renter-only reconciliation (owner/agency not wired) omits the slices.
func TestReconciliation_OwnerAgency_NotWired_SlicesOmitted(t *testing.T) {
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	acct := newTestRenterAccount(t, tenantID, renterID, leaseID, 0, "XOF")
	inv := newTestRentInvoice(tenantID, renterID, leaseID, 100_000, "XOF", domain.InvoiceStatusPaid)

	svc := NewInvoiceLedgerReconciliationService(
		&fakeRenterAccountReader{byLease: map[sharedDomain.ID]*domain.RenterAccount{leaseID: acct}},
		&fakeInvoiceReader{byLease: map[sharedDomain.ID][]*domain.Invoice{leaseID: {inv}}},
		&fakeAllocationReader{byInvoice: map[sharedDomain.ID]sharedDomain.Money{inv.ID: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")}},
		&fakeCreditReader{},
	)

	result, err := svc.Reconcile(context.Background(), tenantID, ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	row := result.Rows[0]
	assert.Nil(t, row.Owner)
	assert.Nil(t, row.Agency)
}

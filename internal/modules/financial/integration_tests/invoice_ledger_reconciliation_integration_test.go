//go:build integration

package integration_tests

// IF-1 — invoice <-> ledger reconciliation harness (read-only), real-Postgres
// coverage. Unit-level (fake-backed) coverage lives in
// internal/modules/financial/application/services/invoice_ledger_reconciliation_service_test.go.
//
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md
// docs/proposals/agency/financial/invoice/10-target-accounting-model.md
// docs/BACKLOG.md §A IF-1
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run InvoiceLedgerReconciliation
//
// Fixtures set renter_accounts.Balance directly via UpdateBalance rather than
// driving the full LedgerProjector/InvoiceLedgerPoster pipeline: that pipeline
// is already covered by invoice_ledger_posting_g4_test.go. This harness's own
// job is only to prove its OWN comparison logic reads real repos/tables
// correctly — not to re-prove the ledger posting mechanics.

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ---------------------------------------------------------------------------
// Fixture helpers
// ---------------------------------------------------------------------------

// reconRepos bundles the real repos the reconciliation service depends on.
type reconRepos struct {
	renterAccounts financialDomain.RenterAccountRepository
	invoices       *financialRepos.InvoiceRepository
	allocations    financialDomain.PaymentAllocationRepository
	credits        financialDomain.RenterCreditRepository
}

func newReconRepos(t *testing.T, db *sql.DB) reconRepos {
	t.Helper()
	invoiceRepoIface := financialRepos.NewInvoiceRepository(sharedPilotPool)
	concreteInv, ok := invoiceRepoIface.(*financialRepos.InvoiceRepository)
	require.True(t, ok, "NewInvoiceRepository must return *InvoiceRepository to expose GetByLease")
	return reconRepos{
		renterAccounts: financialRepos.NewRenterAccountRepository(sharedPilotPool),
		invoices:       concreteInv,
		allocations:    financialRepos.NewPaymentAllocationRepository(sharedPilotPool),
		credits:        financialRepos.NewRenterCreditRepository(sharedPilotPool),
	}
}

func (rr reconRepos) newService() *financialSvc.InvoiceLedgerReconciliationService {
	return financialSvc.NewInvoiceLedgerReconciliationService(rr.renterAccounts, rr.invoices, rr.allocations, rr.credits)
}

// reconSeedRenterAccount creates + persists a renter account with the given
// ledger balance, and registers cleanup.
func reconSeedRenterAccount(t *testing.T, db *sql.DB, tenantID, renterID, leaseID sharedDomain.ID, balanceMinor int64, currency string) *financialDomain.RenterAccount {
	t.Helper()
	acct, err := financialDomain.NewRenterAccount(
		renterID, leaseID, sharedDomain.NewID(), sharedDomain.NewID(), tenantID, sharedDomain.NewID(),
		nil, sharedDomain.NewMoneyFromMinorUnits(0, currency), currency,
		"Recon Test Renter", "recon-renter@test.local", "+221000000",
	)
	require.NoError(t, err)
	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceMinor, currency))
	insertRenterAccount(t, acct)
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", acct.GetID()) })
	return acct
}

// reconSeedRentInvoice creates + persists a rent invoice for a lease.
func reconSeedRentInvoice(t *testing.T, repo *financialRepos.InvoiceRepository, tenantID, clientID, leaseID sharedDomain.ID, totalMinor int64, currency string, status financialDomain.InvoiceStatus) *financialDomain.Invoice {
	t.Helper()
	inv := financialDomain.NewInvoice(clientID, tenantID, sharedDomain.NewID(), "Recon Test Renter", "Loyer",
		time.Now().UTC().Add(720*time.Hour), currency, financialDomain.InvoiceTypeRental)
	inv.LeaseID = &leaseID
	inv.TotalAmount = sharedDomain.NewMoneyFromMinorUnits(totalMinor, currency)
	inv.Status = status
	require.NoError(t, repo.Create(context.Background(), inv))
	return inv
}

func reconSeedAllocation(t *testing.T, db *sql.DB, allocRepo financialDomain.PaymentAllocationRepository, tenantID, invoiceID, actorID sharedDomain.ID, amountMinor int64, currency string) {
	t.Helper()
	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), invoiceID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(amountMinor, currency), time.Now().UTC())
	require.NoError(t, allocRepo.Create(context.Background(), &alloc))
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payment_allocations WHERE id = ?", alloc.ID) })
}

func reconCleanupInvoice(t *testing.T, db *sql.DB, invoiceID sharedDomain.ID) {
	t.Helper()
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_allocations WHERE invoice_id = ?", invoiceID)
		dbExec(db, "DELETE FROM financial.invoices WHERE id = ?", invoiceID)
	})
}

func reconCleanupCredit(t *testing.T, db *sql.DB, tenantID, clientID sharedDomain.ID) {
	t.Helper()
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.renter_credit_entries WHERE tenant_id = ? AND client_id = ?", tenantID, clientID)
	})
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestInvoiceLedgerReconciliationIntegration_FullyPaid_Match(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID, renterID, leaseID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	acct := reconSeedRenterAccount(t, db, tenantID, renterID, leaseID, 0, "XOF")
	inv := reconSeedRentInvoice(t, repos.invoices, tenantID, renterID, leaseID, 100_000, "XOF", financialDomain.InvoiceStatusPaid)
	reconCleanupInvoice(t, db, inv.ID)
	reconSeedAllocation(t, db, repos.allocations, tenantID, inv.ID, actorID, 100_000, "XOF")

	result, err := repos.newService().Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Status)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, acct.GetID(), row.RenterAccountID)
}

func TestInvoiceLedgerReconciliationIntegration_PartiallyPaid_Match(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID, renterID, leaseID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	// Total 100_000, paid 30_000 -> outstanding 70_000. Ledger balance also 70_000.
	reconSeedRenterAccount(t, db, tenantID, renterID, leaseID, 70_000, "XOF")
	inv := reconSeedRentInvoice(t, repos.invoices, tenantID, renterID, leaseID, 100_000, "XOF", financialDomain.InvoiceStatusPartial)
	reconCleanupInvoice(t, db, inv.ID)
	reconSeedAllocation(t, db, repos.allocations, tenantID, inv.ID, actorID, 30_000, "XOF")

	result, err := repos.newService().Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, financialSvc.ReconciliationMatch, result.Rows[0].Status)
	assert.Equal(t, int64(70_000), result.Rows[0].InvoiceOutstanding.Amount)
}

func TestInvoiceLedgerReconciliationIntegration_NoInvoices_NoInvoiceStatus(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	// Legacy schedule-driven balance, zero invoices generated (flag OFF today).
	reconSeedRenterAccount(t, db, tenantID, renterID, leaseID, 45_000, "XOF")

	result, err := repos.newService().Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	assert.Equal(t, financialSvc.ReconciliationNoInvoice, result.Rows[0].Status)
	assert.Equal(t, int64(45_000), result.Rows[0].LedgerBalance.Amount)
}

func TestInvoiceLedgerReconciliationIntegration_Divergence_MismatchExactDelta(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID, renterID, leaseID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	// Ledger says 90_000 owed; invoice says 100_000 outstanding (no allocations
	// recorded against it) -> drift of 10_000.
	reconSeedRenterAccount(t, db, tenantID, renterID, leaseID, 90_000, "XOF")
	inv := reconSeedRentInvoice(t, repos.invoices, tenantID, renterID, leaseID, 100_000, "XOF", financialDomain.InvoiceStatusSent)
	reconCleanupInvoice(t, db, inv.ID)

	result, err := repos.newService().Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, financialSvc.ReconciliationMismatch, row.Status)
	assert.Equal(t, int64(-10_000), row.Delta)
}

func TestInvoiceLedgerReconciliationIntegration_Overpayment_CreditReportedDeltaUnaffected(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID, renterID, leaseID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	reconSeedRenterAccount(t, db, tenantID, renterID, leaseID, 0, "XOF")
	inv := reconSeedRentInvoice(t, repos.invoices, tenantID, renterID, leaseID, 100_000, "XOF", financialDomain.InvoiceStatusPaid)
	reconCleanupInvoice(t, db, inv.ID)
	reconSeedAllocation(t, db, repos.allocations, tenantID, inv.ID, actorID, 100_000, "XOF")

	require.NoError(t, repos.credits.AddCredit(context.Background(), tenantID, renterID,
		sharedDomain.NewMoneyFromMinorUnits(12_000, "XOF"), "overpayment on settlement", actorID))
	reconCleanupCredit(t, db, tenantID, renterID)

	result, err := repos.newService().Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, int64(12_000), row.CreditBalance.Amount)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Status)
}

func TestInvoiceLedgerReconciliationIntegration_MixedSet_SummaryCounts(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	renter1, lease1 := sharedDomain.NewID(), sharedDomain.NewID()
	renter2, lease2 := sharedDomain.NewID(), sharedDomain.NewID()
	renter3, lease3 := sharedDomain.NewID(), sharedDomain.NewID()

	// lease1: match.
	reconSeedRenterAccount(t, db, tenantID, renter1, lease1, 0, "XOF")
	inv1 := reconSeedRentInvoice(t, repos.invoices, tenantID, renter1, lease1, 50_000, "XOF", financialDomain.InvoiceStatusPaid)
	reconCleanupInvoice(t, db, inv1.ID)
	reconSeedAllocation(t, db, repos.allocations, tenantID, inv1.ID, actorID, 50_000, "XOF")

	// lease2: mismatch, delta = 10_000 - 50_000 = -40_000.
	reconSeedRenterAccount(t, db, tenantID, renter2, lease2, 10_000, "XOF")
	inv2 := reconSeedRentInvoice(t, repos.invoices, tenantID, renter2, lease2, 50_000, "XOF", financialDomain.InvoiceStatusSent)
	reconCleanupInvoice(t, db, inv2.ID)

	// lease3: no_invoice.
	reconSeedRenterAccount(t, db, tenantID, renter3, lease3, 30_000, "XOF")

	result, err := repos.newService().Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{})
	require.NoError(t, err)
	require.Len(t, result.Rows, 3)
	assert.Equal(t, 1, result.Summary.Matched)
	assert.Equal(t, 1, result.Summary.Mismatched)
	assert.Equal(t, 1, result.Summary.NoInvoice)
	assert.Equal(t, int64(70_000), result.Summary.TotalAbsDelta) // 40_000 + 30_000
}

// TestInvoiceLedgerReconciliationIntegration_ReadOnly_NoRowsWritten runs the
// full reconciliation sweep twice against a populated tenant and asserts
// every relevant table's row count AND the renter account's own balance are
// byte-identical before/after — i.e. the service performs no writes anywhere.
func TestInvoiceLedgerReconciliationIntegration_ReadOnly_NoRowsWritten(t *testing.T) {
	db := openTransactionTestDB(t)
	repos := newReconRepos(t, db)
	tenantID, renterID, leaseID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()

	acct := reconSeedRenterAccount(t, db, tenantID, renterID, leaseID, 60_000, "XOF")
	inv := reconSeedRentInvoice(t, repos.invoices, tenantID, renterID, leaseID, 100_000, "XOF", financialDomain.InvoiceStatusPartial)
	reconCleanupInvoice(t, db, inv.ID)
	reconSeedAllocation(t, db, repos.allocations, tenantID, inv.ID, actorID, 40_000, "XOF")
	require.NoError(t, repos.credits.AddCredit(context.Background(), tenantID, renterID,
		sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF"), "test credit", actorID))
	reconCleanupCredit(t, db, tenantID, renterID)

	countRows := func(table, where string, args ...interface{}) int64 {
		var n int64
		require.NoError(t, dbQueryRow(db, "SELECT COUNT(*) FROM "+table+" WHERE "+where, args...).Scan(&n))
		return n
	}
	balanceOf := func() int64 {
		refetched, err := repos.renterAccounts.GetByID(context.Background(), acct.GetID(), tenantID)
		require.NoError(t, err)
		return refetched.Balance.Amount
	}

	before := map[string]int64{
		"renter_accounts":     countRows("financial.renter_accounts", "tenant_id = ?", tenantID),
		"invoices":            countRows("financial.invoices", "tenant_id = ?", tenantID),
		"payment_allocations": countRows("financial.payment_allocations", "invoice_id = ?", inv.ID),
		"renter_credit":       countRows("financial.renter_credit_entries", "tenant_id = ? AND client_id = ?", tenantID, renterID),
	}
	balanceBefore := balanceOf()

	svc := repos.newService()
	_, err := svc.Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{})
	require.NoError(t, err)
	_, err = svc.Reconcile(context.Background(), tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)

	after := map[string]int64{
		"renter_accounts":     countRows("financial.renter_accounts", "tenant_id = ?", tenantID),
		"invoices":            countRows("financial.invoices", "tenant_id = ?", tenantID),
		"payment_allocations": countRows("financial.payment_allocations", "invoice_id = ?", inv.ID),
		"renter_credit":       countRows("financial.renter_credit_entries", "tenant_id = ? AND client_id = ?", tenantID, renterID),
	}

	assert.Equal(t, before, after, "reconciliation must not write any rows")
	assert.Equal(t, balanceBefore, balanceOf(), "reconciliation must not mutate the renter account balance")
}

// ---------------------------------------------------------------------------
// IF-1b — owner/agency slices reconcile the real cash-basis legs the poster
// writes (real schema: exercises SumBySource + GetByLease Items preload).
// ---------------------------------------------------------------------------

func TestInvoiceLedgerReconciliationIntegration_OwnerAgencySlices_Match(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 8.0, "XOF")
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 100_000, "XOF")
	reconCleanupInvoice(t, db, inv.ID)
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, _, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	// Fully settle: persist the allocation (so the reconciliation sees it) and
	// post the renter payment + owner/agency legs for it.
	allocRepo := financialRepos.NewPaymentAllocationRepository(sharedPilotPool)
	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())
	require.NoError(t, allocRepo.Create(ctx, &alloc))
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.payment_allocations WHERE id = ?", alloc.ID) })
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))

	// SumBySource reads the posted legs back (owner 92k, agency 8k on 100k rent).
	concreteLedger, ok := financialRepos.NewLedgerRepository(sharedPilotPool).(*financialRepos.LedgerRepository)
	require.True(t, ok)
	ownerPosted, err := concreteLedger.SumBySource(ctx, "owner_rent_collection", alloc.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(92_000), ownerPosted.Amount)
	agencyPosted, err := concreteLedger.SumBySource(ctx, "agency_commission", alloc.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(8_000), agencyPosted.Amount)

	// Reconcile with owner/agency wired — all three slices delta-0.
	rr := newReconRepos(t, db)
	svc := rr.newService().WithOwnerAgencySlices(financialRepos.NewOwnerAccountRepository(sharedPilotPool), concreteLedger)

	result, err := svc.Reconcile(ctx, tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]

	assert.Equal(t, financialSvc.ReconciliationMatch, row.Status, "renter: charge 100k, pay 100k → balance 0 == outstanding 0")
	require.NotNil(t, row.Owner)
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Owner.Status)
	assert.Equal(t, int64(92_000), row.Owner.Expected.Amount)
	assert.Equal(t, int64(92_000), row.Owner.LedgerPosted.Amount)
	assert.Equal(t, int64(0), row.Owner.Delta)
	require.NotNil(t, row.Agency)
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Agency.Status)
	assert.Equal(t, int64(8_000), row.Agency.Expected.Amount)
	assert.Equal(t, 1, result.Summary.OwnerMatched)
	assert.Equal(t, 1, result.Summary.AgencyMatched)
}

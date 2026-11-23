//go:build integration

package integration_tests

// Go-forward invoice-first parity proof (docs/BACKLOG.md §A IF-1/IF-4;
// docs/proposals/agency/financial/invoice/09-invoice-ledger-reconciliation.md,
// 10-target-accounting-model.md, 11-owner-agency-ledger-legs-decision.md).
//
// invoice_ledger_reconciliation_integration_test.go proves the reconciliation
// harness's OWN comparison logic against hand-seeded renter_accounts.Balance
// values (it deliberately bypasses the posting pipeline — see that file's
// header comment). invoice_ledger_posting_g4_test.go and
// invoice_ledger_posting_owner_agency_test.go prove the posting pipeline
// itself (PostCharge / PostPaymentForAllocation) in isolation.
//
// Neither proves the END-TO-END story for a lease where the invoice is the
// SOLE feeder of the ledger: charge posted on invoice issue -> payment
// allocation posted (renter + owner + agency legs) -> reconciliation harness
// reads the SAME rows the real pipeline wrote and reports delta-0. That is
// what this file proves. It is the clean go-forward counterpart to legacy
// KCRA reconciliation, which is coverage-sparse and can't prove this
// end-to-end story (see invoice_ledger_reconciliation_integration_test.go's
// header and docs/proposals/customizations/00-inventory-current-state.md).
//
// Every case here goes through the REAL InvoiceLedgerPoster (flag ON) and the
// REAL PaymentCorrelationService — never a hand-seeded renter_accounts.Balance
// and never a rent_payment / schedule 4-leg posting path. There is nothing
// else feeding the ledger for these leases.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run TestGoForwardParity -v

import (
	"context"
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
// 1. Full payment on a single invoice — renter/owner/agency legs all post
//    through the real pipeline, reconciliation reports delta-0.
// ---------------------------------------------------------------------------

func TestGoForwardParity_FullPayment_ReconcilesToZero(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 10.0, "XOF")
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 150_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// Charge leg: the invoice is the SOLE feeder of the ledger here — no
	// rent_payment / schedule posting path is called anywhere in this test.
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	afterCharge, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(150_000), afterCharge.Balance.Amount, "renter AR balance must equal the invoice total after PostCharge")

	// Full payment, correlated + settled + ledger-posted in one call, via the
	// real PaymentCorrelationService wired to the real poster — exactly the
	// mechanism invoice_ledger_posting_g4_test.go's payment-leg tests use.
	// InvoiceID pins the allocation to this exact invoice (deterministic
	// by-reference allocation) rather than relying on client-FIFO ordering.
	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)

	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(150_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-full", InvoiceID: &inv.ID,
	})
	require.NoError(t, err)

	afterPayment, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), afterPayment.Balance.Amount, "renter AR balance must return to zero once the invoice is fully paid")

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(135_000), updatedOwner.Balance.Amount, "owner credited rent minus 10%% commission = 135_000")

	agencyBal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(15_000), agencyBal.Commission.Amount, "agency credited 10%% commission = 15_000")

	// The clean go-forward proof: the reconciliation harness reads the SAME
	// rows the real pipeline just wrote and reports delta-0.
	repos := newReconRepos(t, db)
	result, err := repos.newService().Reconcile(ctx, tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Status)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, int64(0), row.InvoiceOutstanding.Amount)
	assert.Equal(t, int64(0), row.LedgerBalance.Amount)
}

// ---------------------------------------------------------------------------
// 2. Partial payment — reconciliation must match mid-payment, not just once
//    fully settled. This is the core parity claim: ledger AR must equal
//    invoice outstanding EXACTLY while the invoice is still open.
// ---------------------------------------------------------------------------

func TestGoForwardParity_PartialPayment_ReconcilesToZero(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 5.0, "XOF")
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 200_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	afterCharge, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	require.Equal(t, int64(200_000), afterCharge.Balance.Amount)

	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)

	// Partial: 40% of the invoice total (80_000 of 200_000).
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(80_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-partial", InvoiceID: &inv.ID,
	})
	require.NoError(t, err)

	afterPartial, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(120_000), afterPartial.Balance.Amount, "renter AR balance must equal the remaining 60%% (120_000) after a 40%% payment")

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(76_000), updatedOwner.Balance.Amount, "owner credited 80_000 - 5%% commission = 76_000")

	agencyBal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(4_000), agencyBal.Commission.Amount, "agency credited 5%% of 80_000 = 4_000")

	// Reconciliation mid-payment: ledger AR must equal invoice outstanding
	// exactly — this is the parity claim that matters, not just at zero.
	repos := newReconRepos(t, db)
	result, err := repos.newService().Reconcile(ctx, tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Status)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, int64(120_000), row.LedgerBalance.Amount)
	assert.Equal(t, int64(120_000), row.InvoiceOutstanding.Amount)
}

// ---------------------------------------------------------------------------
// 3. Two invoices, one lease — one fully paid, one partially paid.
//    Reconciliation aggregates across BOTH invoices into a single per-lease
//    row (reconcileAccount sums outstanding over every billed rent invoice on
//    the lease — see invoice_ledger_reconciliation_service.go), still delta-0.
// ---------------------------------------------------------------------------

func TestGoForwardParity_MultipleInvoicesOneLease_ReconcilesToZero(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	clientID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, clientID, leaseID, propertyID, ownerID, actorID, 0, "XOF")
	// IF-9 — InvoiceLedgerPoster only posts for invoice-mode accounts;
	// seedRenterAccount defaults to "schedule" (safe-by-default), so tests
	// exercising this poster must opt the fixture into "invoice" explicitly.
	setBillingMode(t, tenantID, acct.GetID(), financialDomain.BillingModeInvoice)
	ensureTenantOrg(t, tenantID)
	ensureUser(t, tenantID, actorID)
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 10.0, "XOF")

	invA := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 100_000, "XOF")
	invB := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 150_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, invA.ID, acct.GetID())
	cleanupInvoiceLedgerFixtures(t, db, tenantID, invB.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	require.NoError(t, poster.PostCharge(ctx, invA.ID, tenantID, actorID))
	require.NoError(t, poster.PostCharge(ctx, invB.ID, tenantID, actorID))

	afterCharges, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	require.Equal(t, int64(250_000), afterCharges.Balance.Amount, "two charges: 100_000 + 150_000")

	correlation := buildPaymentCorrelationService(t, db)
	correlation.SetLedgerPosting(poster)

	// Fully pay invoice A (100_000 of 100_000), by explicit reference.
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-A-full", InvoiceID: &invA.ID,
	})
	require.NoError(t, err)

	// Partially pay invoice B (60_000 of 150_000), by explicit reference.
	_, err = correlation.CorrelatePayment(ctx, financialSvc.CorrelatePaymentInput{
		PaymentID: sharedDomain.NewID(), TenantID: tenantID, ClientID: clientID, By: actorID,
		Amount: sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF"), At: time.Now().UTC(),
		Method: "mobile_money", ReceiptRef: "R-B-partial", InvoiceID: &invB.ID,
	})
	require.NoError(t, err)

	afterPayments, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(90_000), afterPayments.Balance.Amount, "250_000 charged - 100_000 - 60_000 paid = 90_000 remaining")

	// Owner/agency legs accumulate across both allocations: 100_000 (A, full)
	// + 60_000 (B, partial) = 160_000 collected, 10%% commission.
	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(144_000), updatedOwner.Balance.Amount, "owner credited 160_000 collected - 10%% commission = 144_000")

	// M2: the agency's commission position is the commission BUCKET — the single
	// agency row's scalar now mixes cash/commission/deposit. Project the bucket.
	agencyBal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(16_000), agencyBal.Commission.Amount, "agency credited 10%% of 160_000 collected = 16_000")

	reloadedA, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, invA.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPaid, reloadedA.Status)
	assert.Equal(t, int64(0), reloadedA.OutstandingAmount.Amount)

	reloadedB, err := financialRepos.NewInvoiceRepository(sharedPilotPool).GetByID(ctx, invB.ID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.InvoiceStatusPartial, reloadedB.Status)
	assert.Equal(t, int64(90_000), reloadedB.OutstandingAmount.Amount)

	// Reconciliation aggregates BOTH invoices on this lease into one row:
	// outstanding = 0 (A) + 90_000 (B) = 90_000, matching the single ledger
	// balance for the lease's one renter account.
	repos := newReconRepos(t, db)
	result, err := repos.newService().Reconcile(ctx, tenantID, financialSvc.ReconciliationFilter{LeaseID: &leaseID})
	require.NoError(t, err)
	require.Len(t, result.Rows, 1)
	row := result.Rows[0]
	assert.Equal(t, financialSvc.ReconciliationMatch, row.Status)
	assert.Equal(t, int64(0), row.Delta)
	assert.Equal(t, int64(90_000), row.LedgerBalance.Amount)
	assert.Equal(t, int64(90_000), row.InvoiceOutstanding.Amount, "invoice outstanding must equal the sum across both invoices on the lease")
}

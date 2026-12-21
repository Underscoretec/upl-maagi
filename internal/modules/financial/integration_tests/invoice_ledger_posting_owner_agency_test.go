//go:build integration

package integration_tests

// Owner + agency cash-basis legs — invoice-first close-out (G4), docs/BACKLOG.md
// §A IF-4; decision doc docs/proposals/agency/financial/invoice/
// 11-owner-agency-ledger-legs-decision.md (Option A). These tests extend the
// renter-AR-only G4 coverage in invoice_ledger_posting_g4_test.go: after the
// renter payment leg posts (Cr renter AR), InvoiceLedgerPoster.
// PostPaymentForAllocation also posts the owner-payable + agency-commission
// legs, cash-basis, on the amount actually collected (rent lines first), rent
// portion only — against the real, migrated Postgres testcontainer.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run InvoiceLedgerPosting_OwnerAgency

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// seedOwnerAccountWithCommission persists an active OwnerAccount at the given
// commission rate (a raw percentage, e.g. 8.0 == 8%). Unlike seedOwnerAccount
// (post_payout_alt_b_test.go, hardcoded at 10%), this lets each test pick its
// own rate — needed to verify exact commission math and the 0%-rate case.
func seedOwnerAccountWithCommission(
	t *testing.T, db *sql.DB,
	tenantID, ownerID, actorID sharedDomain.ID,
	rate float64,
	currency string,
) *financialDomain.OwnerAccount {
	t.Helper()
	ensureTenantOrg(t, tenantID)

	acct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID, currency, "percentage", rate,
		"Owner/Agency Split Test Owner", "oa-split-owner@test.local", "+221002",
	)
	require.NoError(t, err)
	insertOwnerAccount(t, acct)
	t.Cleanup(func() { dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", acct.ID) })
	return acct
}

// seedIssuedInvoiceWithDepositLine is like seedIssuedInvoice but additionally
// carries a LineKindDeposit item equal to the rent, so the invoice is mixed
// (rent + deposit): the owner/agency legs apply to the rent portion only, and
// the deposit is a held liability (decision doc 11 / IF-4-rem).
func seedIssuedInvoiceWithDepositLine(
	t *testing.T, db *sql.DB,
	tenantID, clientID, leaseID, propertyID, by sharedDomain.ID,
	rentMinorUnits int64, currency string,
) *financialDomain.Invoice {
	t.Helper()
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, by, rentMinorUnits, currency)
	inv.Items = append(inv.Items, financialDomain.InvoiceItem{
		BaseEntity:  sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, by),
		InvoiceID:   inv.ID,
		Description: "Security deposit",
		Quantity:    1,
		Kind:        financialDomain.LineKindDeposit,
		UnitPrice:   sharedDomain.NewMoneyFromMinorUnits(rentMinorUnits, currency),
		TotalPrice:  sharedDomain.NewMoneyFromMinorUnits(rentMinorUnits, currency),
	})
	return inv
}

func cleanupOwnerAgencyLedgerFixtures(t *testing.T, db *sql.DB, tenantID sharedDomain.ID) {
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
	})
}

// ---------------------------------------------------------------------------
// 1. Full payment — owner + agency credited, commission math exact,
//    double-entry sums to zero.
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_OwnerAgencyLegs_FullPayment_CommissionMathExactAndBalances(t *testing.T) {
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
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 8.0, "XOF")
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 100_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, ledgerRepo := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))

	updatedRenter, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), updatedRenter.Balance.Amount, "charge (100_000) minus payment (100_000) == 0")

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(92_000), updatedOwner.Balance.Amount, "owner credited rent minus 8%% commission = 92_000")

	agencyBal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(8_000), agencyBal.Commission.Amount, "agency credited 8%% commission = 8_000")

	existsOwner, err := ledgerRepo.ExistsBySource(ctx, "owner_rent_collection", alloc.ID, tenantID)
	require.NoError(t, err)
	assert.True(t, existsOwner)
	existsAgency, err := ledgerRepo.ExistsBySource(ctx, "agency_commission", alloc.ID, tenantID)
	require.NoError(t, err)
	assert.True(t, existsAgency)

	// Collection split integrity: under Alt-B the renter payment leg is
	// balance-authoritative (the projector derives no renter ledger row for the
	// payment category — the renter side is verified via the balance == 0 assertion
	// above), so the ledger_entries for this allocation are the owner (+92_000) and
	// agency (+8_000) legs, which together account for the full 100_000 collected.
	// Sum the owner + agency slices for this allocation. Filter by source_type: the
	// renter payment leg now also carries this allocation's source_id
	// (source_type="payment_allocation") so it can be grouped per invoice + deduped,
	// so a bare source_id sum would double-count the settlement. The owner (+92_000)
	// and agency (+8_000) legs together account for the full 100_000 collected.
	var sum int64
	require.NoError(t, dbQueryRow(db, `
		SELECT COALESCE(SUM((amount->>'amount')::bigint), 0)
		FROM financial.ledger_entries
		WHERE tenant_id = ? AND source_id = ?
		  AND source_type IN ('owner_rent_collection', 'agency_commission')`,
		tenantID, alloc.ID,
	).Scan(&sum))
	assert.Equal(t, int64(100_000), sum, "owner + agency legs for this allocation must account for the full collected amount")
}

// ---------------------------------------------------------------------------
// 2. Partial payment — owner/agency legs proportional to the allocation
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_OwnerAgencyLegs_PartialPayment_Proportional(t *testing.T) {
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
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 200_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, _, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	// Partial: 60_000 of the 200_000 invoice.
	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(60_000, "XOF"), time.Now().UTC())
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(54_000), updatedOwner.Balance.Amount, "owner credited 60_000 - 10%% commission = 54_000")

	agencyBal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(6_000), agencyBal.Commission.Amount, "agency credited 10%% of 60_000 = 6_000")
}

// ---------------------------------------------------------------------------
// 3. CommissionRate == 0 — owner gets full amount, no agency leg
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_OwnerAgencyLegs_ZeroCommissionRate_OwnerGetsFullAmount(t *testing.T) {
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
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 0, "XOF")
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 50_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, _, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), time.Now().UTC())
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(50_000), updatedOwner.Balance.Amount, "owner gets the full amount when commission rate is 0")

	_, err = financialRepos.NewAgencyAccountRepository(sharedPilotPool).GetByTenantID(ctx, tenantID)
	assert.Error(t, err, "no agency account should have been created — commission is 0")
}

// ---------------------------------------------------------------------------
// 4. Mixed invoice (rent + deposit) — owner/agency legs post on the RENT
//    portion only; the deposit is a held liability (IF-4-rem).
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_OwnerAgencyLegs_MixedInvoice_PostsOnRentPortion(t *testing.T) {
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
	seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 8.0, "XOF")
	// rent 100k + deposit 100k = 200k of lines; the persisted invoice charges
	// the 100k rent (the raw-appended deposit line is not persisted).
	inv := seedIssuedInvoiceWithDepositLine(t, db, tenantID, clientID, leaseID, propertyID, actorID, 100_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, renterAcctRepo, ledgerRepo := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	// Pay 100k. A payment covers the rent lines first, so the rent portion is
	// the full 100k; the deposit stays open and gets no owner/agency leg.
	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"), time.Now().UTC())
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))

	// Renter leg unaffected (charge 100k, pay 100k).
	updatedRenter, err := renterAcctRepo.GetByID(ctx, acct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), updatedRenter.Balance.Amount, "renter leg posts the full charge/payment")

	// Owner/agency legs post on the 100k rent portion: commission 8% = 8_000,
	// owner = 92_000.
	existsOwner, err := ledgerRepo.ExistsBySource(ctx, "owner_rent_collection", alloc.ID, tenantID)
	require.NoError(t, err)
	assert.True(t, existsOwner, "mixed invoice gets an owner leg on the rent portion")
	existsAgency, err := ledgerRepo.ExistsBySource(ctx, "agency_commission", alloc.ID, tenantID)
	require.NoError(t, err)
	assert.True(t, existsAgency, "mixed invoice gets an agency leg on the rent portion")

	ownerAcct, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByOwnerID(ctx, ownerID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(92_000), ownerAcct.Balance.Amount, "owner credited the rent portion net of commission")

	// M2: assert the commission BUCKET (the single agency row's scalar now mixes
	// in the deposit portion); the commission on the rent portion is the bucket.
	agencyBal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, int64(8_000), agencyBal.Commission.Amount, "agency credited the commission on the rent portion")
}

// ---------------------------------------------------------------------------
// 5. Idempotent replay — re-posting the same allocation never double-posts
//    the owner/agency legs either.
// ---------------------------------------------------------------------------

func TestInvoiceLedgerPosting_OwnerAgencyLegs_Idempotent_SameAllocationTwice(t *testing.T) {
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
	ownerAcc := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 8.0, "XOF")
	inv := seedIssuedInvoice(t, db, tenantID, clientID, leaseID, propertyID, actorID, 50_000, "XOF")
	cleanupInvoiceLedgerFixtures(t, db, tenantID, inv.ID, acct.GetID())
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	poster, _, _ := buildInvoiceLedgerPoster(t, db, flagAlwaysOn)
	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	require.NoError(t, poster.PostCharge(ctx, inv.ID, tenantID, actorID))

	alloc := financialDomain.NewPaymentAllocation(sharedDomain.NewID(), inv.ID, tenantID, actorID,
		sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), time.Now().UTC())

	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc))
	require.NoError(t, poster.PostPaymentForAllocation(ctx, tenantID, actorID, inv, alloc), "re-post of the same allocation id must not error")

	var ownerLegCount, agencyLegCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND source_type = 'owner_rent_collection' AND source_id = ?`,
		tenantID, alloc.ID,
	).Scan(&ownerLegCount))
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ? AND source_type = 'agency_commission' AND source_id = ?`,
		tenantID, alloc.ID,
	).Scan(&agencyLegCount))
	assert.Equal(t, int64(1), ownerLegCount, "reposting must not double-post the owner leg")
	assert.Equal(t, int64(1), agencyLegCount, "reposting must not double-post the agency leg")

	updatedOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcc.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(46_000), updatedOwner.Balance.Amount, "balance must reflect exactly one posting (50_000 - 8%% = 46_000)")
}

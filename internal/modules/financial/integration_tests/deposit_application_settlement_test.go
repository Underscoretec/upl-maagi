//go:build integration

package integration_tests

// Integration tests for Increment 2 — the move-out deposit application at lease
// settlement (deposit-application-final-settlement-statement.md §"Generic platform
// model"). processSettlementAltB now posts ONE deposit_application transaction
// that APPLIES the held deposit against the renter's authoritative outstanding AR
// (A = min(D, AR)); it never re-charges. The projector resolves and balances the
// renter/owner/agency legs (projector-authoritative), while the service writes the
// renter account row to the same absolute AR−A — proving no double-apply.
//
// The two worked examples mirror the design's ETST statement (residual: charges >
// deposit, no cash returned) and its inverse (net refund: deposit > charges).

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

// (seedRenterAccountWithBalance is shared — defined in
// post_rent_double_entry_alt_b_pgx_test.go — and sets the renter account's balance
// to the given minor-units AR before insert.)

// seedOwnerAccountWithRate persists an owner account (10% commission) so the
// deposit application can recognise the owner-net/commission split on arrears.
func seedOwnerAccountWithRate(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
	commissionRate float64,
	currency string,
) *financialDomain.OwnerAccount {
	t.Helper()
	acct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID,
		currency, "percentage", commissionRate,
		"Deposit Settlement Owner", "deposit-owner@test.local", "+221004",
	)
	require.NoError(t, err)
	acct.ClearEvents()
	insertOwnerAccount(t, acct)
	return acct
}

// cleanupSettlement removes all rows a settlement test creates.
func cleanupSettlement(t *testing.T, tenantID, renterAcctID, ownerAcctID sharedDomain.ID) {
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID.String())
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID.String())
		dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", renterAcctID.String())
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", ownerAcctID.String())
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID.String())
	})
}

// TestDepositApplication_Residual mirrors the ETST statement: AR exceeds the
// deposit, so the whole deposit is applied to arrears, owner + commission are
// recognised on the settled arrears portion, NO cash is returned, and the residual
// stays as a standing renter AR of AR−A.
func TestDepositApplication_Residual(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID) // also ensures tenant.organizations

	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const (
		AR       = int64(1_373_775)
		D        = int64(180_000)
		arrears  = int64(824_000)
		restore  = int64(549_775)
		applied  = int64(180_000) // A = min(D, AR)
		settled  = int64(180_000) // R_settled = min(A, arrears)
		commPct  = 10.0
		commMinr = int64(18_000)  // round(10% * 180_000)
		ownerNet = int64(162_000) // settled - commission
		residual = int64(1_193_775)
	)

	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, commPct, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, AR, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	svc := buildRenterAccountServiceAltBSettlement(t)
	req := financialSvc.ProcessSettlementRequest{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		TenantID:            tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(D, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "Loyer impayé", Amount: sharedDomain.NewMoneyFromMinorUnits(arrears, "XOF")},
			{Type: "repair_cost", Description: "Travaux de remise en état", Amount: sharedDomain.NewMoneyFromMinorUnits(restore, "XOF")},
		},
		CalculatedBy: actorID,
	}

	_, err := svc.ProcessSettlement(context.Background(), req)
	require.NoError(t, err)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// Renter AR left at AR − A (residual) — NOT re-charged by the deductions.
	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, residual, gotRenter.Balance.Amount, "renter AR must be AR−A (deposit applied, not re-charged)")

	// Owner payable up by the net (arrears − commission).
	gotOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, ownerNet, gotOwner.Balance.Amount, "owner payable must be arrears net of commission")

	// Agency buckets: deposit_liability −A, commission +commission, NO cash refund.
	bal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, -applied, bal.DepositLiability.Amount, "deposit_liability released by A")
	assert.Equal(t, commMinr, bal.Commission.Amount, "agency commission on arrears")
	assert.Equal(t, int64(0), bal.Cash.Amount, "no cash movement in the residual case")

	// Trust identity: owner + commission recognised = A = −deposit_liability; Δcash = 0.
	assert.Equal(t, applied, gotOwner.Balance.Amount+bal.Commission.Amount,
		"owner net + commission must equal the applied amount (offsets deposit_liability)")

	// The deposit-application legs resolve to REAL account ids (no placeholder =
	// transaction id), and the renter/owner legs hit the seeded accounts.
	assertDepositLegsResolved(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())
}

// TestDepositApplication_NetRefund is the inverse: the deposit exceeds the AR, so
// the AR is fully cleared and the balance is returned as cash.
func TestDepositApplication_NetRefund(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)

	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const (
		AR       = int64(50_000)
		D        = int64(180_000)
		arrears  = int64(50_000)
		applied  = int64(50_000)  // A = min(D, AR)
		refund   = int64(130_000) // D − AR
		commMinr = int64(5_000)   // round(10% * 50_000)
		ownerNet = int64(45_000)
	)

	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, 10.0, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, AR, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	svc := buildRenterAccountServiceAltBSettlement(t)
	req := financialSvc.ProcessSettlementRequest{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		TenantID:            tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(D, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "Loyer impayé", Amount: sharedDomain.NewMoneyFromMinorUnits(arrears, "XOF")},
		},
		CalculatedBy: actorID,
	}

	_, err := svc.ProcessSettlement(context.Background(), req)
	require.NoError(t, err)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	// Renter AR cleared to 0.
	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), gotRenter.Balance.Amount, "renter AR must clear to 0")

	gotOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, ownerNet, gotOwner.Balance.Amount)

	// Agency buckets: deposit_liability −(A+refund) = −D; cash −refund; commission +.
	bal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, -(applied + refund), bal.DepositLiability.Amount, "whole deposit released from liability")
	assert.Equal(t, -refund, bal.Cash.Amount, "net refund paid out as cash")
	assert.Equal(t, commMinr, bal.Commission.Amount)

	// Trust identity: owner + commission + |cash out| = D = −deposit_liability.
	assert.Equal(t, applied+refund, gotOwner.Balance.Amount+bal.Commission.Amount+(-bal.Cash.Amount),
		"recognition + cash out must equal the deposit (offsets deposit_liability)")
}

// TestDepositApplication_NoDoubleCharge proves the settlement only moves the renter
// AR DOWN by A — it does not add the (large) deductions total on top of the
// already-charged AR (the pre-Increment-2 double-charge).
func TestDepositApplication_NoDoubleCharge(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)

	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const (
		AR      = int64(1_373_775)
		D       = int64(180_000)
		applied = int64(180_000)
		// Deductions total equals the whole AR; a double-charge would push the
		// balance to AR + deductions − A. The correct result is AR − A.
		arrears = int64(824_000)
		restore = int64(549_775)
		want    = int64(1_193_775) // AR − A
	)

	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, 10.0, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, AR, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	svc := buildRenterAccountServiceAltBSettlement(t)
	req := financialSvc.ProcessSettlementRequest{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		TenantID:            tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(D, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "Loyer impayé", Amount: sharedDomain.NewMoneyFromMinorUnits(arrears, "XOF")},
			{Type: "repair_cost", Description: "Travaux", Amount: sharedDomain.NewMoneyFromMinorUnits(restore, "XOF")},
		},
		CalculatedBy: actorID,
	}

	_, err := svc.ProcessSettlement(context.Background(), req)
	require.NoError(t, err)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())
	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, want, gotRenter.Balance.Amount,
		"renter AR must only decrease by A (= AR−A); the deductions must NOT be re-charged")
	assert.Equal(t, applied, AR-gotRenter.Balance.Amount, "AR moved down by exactly A")
}

// assertDepositLegsResolved verifies every deposit_application ledger leg carries a
// real account id (not the placeholder = transaction id) and that the renter/owner
// legs point at the seeded accounts.
func assertDepositLegsResolved(t *testing.T, tenantID, renterAcctID, ownerAcctID sharedDomain.ID) {
	t.Helper()
	db := openTransactionTestDB(t)

	var txID string
	require.NoError(t, dbQueryRow(db,
		`SELECT id::text FROM financial.transactions WHERE tenant_id = ? AND category = ?`,
		tenantID, financialDomain.CategoryDepositApplication,
	).Scan(&txID))

	// No leg left with the placeholder account id (= transaction id).
	var placeholderCount int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries WHERE transaction_id = ?::uuid AND account_id = ?::uuid`,
		txID, txID,
	).Scan(&placeholderCount))
	assert.Equal(t, int64(0), placeholderCount, "no deposit_application leg may keep the placeholder account id")

	// Renter leg resolves to the seeded renter account.
	var renterLegID string
	require.NoError(t, dbQueryRow(db,
		`SELECT account_id::text FROM financial.ledger_entries WHERE transaction_id = ?::uuid AND account_type = 'renter' LIMIT 1`,
		txID,
	).Scan(&renterLegID))
	assert.Equal(t, renterAcctID.String(), renterLegID, "renter leg must resolve to the real renter account")

	// Owner leg resolves to the seeded owner account.
	var ownerLegID string
	require.NoError(t, dbQueryRow(db,
		`SELECT account_id::text FROM financial.ledger_entries WHERE transaction_id = ?::uuid AND account_type = 'owner' LIMIT 1`,
		txID,
	).Scan(&ownerLegID))
	assert.Equal(t, ownerAcctID.String(), ownerLegID, "owner leg must resolve to the real owner account")
}

// fakeSettlementPolicyReader is an in-test L2 override source for the
// SettlementPolicyResolver — returns a fixed policy for every tenant.
type fakeSettlementPolicyReader struct{ policy financialDomain.SettlementPolicy }

func (f fakeSettlementPolicyReader) SettlementPolicySettings(_ context.Context, _ sharedDomain.ID) (*financialDomain.SettlementPolicy, error) {
	p := f.policy
	return &p, nil
}

// TestDepositApplication_PolicyCommissionOff proves the per-tenant settlement
// policy is wired end to end: with commission-on-arrears turned OFF, the owner
// receives the FULL settled arrears and no commission leg is posted (contrast the
// Residual case, which takes 10% commission). Same ETST figures otherwise.
func TestDepositApplication_PolicyCommissionOff(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ensureAgencyAccount(t, tenantID)

	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const (
		AR       = int64(1_373_775)
		D        = int64(180_000)
		arrears  = int64(824_000)
		restore  = int64(549_775)
		applied  = int64(180_000) // A = min(D, AR); all arrears (arrears-first)
		residual = int64(1_193_775)
	)

	ownerAcct := seedOwnerAccountWithRate(t, tenantID, ownerID, actorID, 10.0, "XOF")
	renterAcct := seedRenterAccountWithBalance(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, AR, "XOF")
	cleanupSettlement(t, tenantID, renterAcct.GetID(), ownerAcct.GetID())

	// Override the policy: commission OFF (owner keeps the full arrears).
	svc := buildRenterAccountServiceAltBSettlement(t).
		WithSettlementPolicyResolver(financialSvc.NewSettlementPolicyResolver(
			fakeSettlementPolicyReader{policy: financialDomain.SettlementPolicy{
				CommissionOnArrears:        false,
				DepositApplicationPriority: financialDomain.DepositPriorityArrearsFirst,
			}}))

	req := financialSvc.ProcessSettlementRequest{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		TenantID:            tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(D, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "Loyer impayé", Amount: sharedDomain.NewMoneyFromMinorUnits(arrears, "XOF")},
			{Type: "repair_cost", Description: "Travaux", Amount: sharedDomain.NewMoneyFromMinorUnits(restore, "XOF")},
		},
		CalculatedBy: actorID,
	}

	_, err := svc.ProcessSettlement(context.Background(), req)
	require.NoError(t, err)

	ctx := database.ContextWithTenant(context.Background(), tenantID.String())

	gotRenter, err := financialRepos.NewRenterAccountRepository(sharedPilotPool).GetByID(ctx, renterAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, residual, gotRenter.Balance.Amount, "renter AR still AR−A regardless of commission policy")

	gotOwner, err := financialRepos.NewOwnerAccountRepository(sharedPilotPool).GetByID(ctx, ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, applied, gotOwner.Balance.Amount, "commission OFF → owner receives the FULL settled arrears")

	bal, err := financialRepos.NewAgencyBucketBalanceReader(sharedPilotPool).BucketBalances(ctx, tenantID, "XOF")
	require.NoError(t, err)
	assert.Equal(t, -applied, bal.DepositLiability.Amount, "deposit_liability still released by A")
	assert.Equal(t, int64(0), bal.Commission.Amount, "commission OFF → no commission leg")
	assert.Equal(t, int64(0), bal.Cash.Amount, "no cash movement in the residual case")
}

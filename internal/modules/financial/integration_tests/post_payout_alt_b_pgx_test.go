//go:build integration

package integration_tests

// Integration tests for the Phase B (Bundle 5b-5c-i) pgx flip of
// OwnerAccountService.postPayoutAltB. The Alt-B payout unit-of-work now runs on
// the pgx pilot pool (database.RunInTenantTx over sharedPilotPool):
// CreateTransactionOnTx + ProjectInlineOnTx + the owner-account pgx writer +
// outbox.SaveEventOnTx.
//
// postPayoutAltB is a DOUBLE-WRITE method preserved for GORM byte-parity:
//   - The transaction category is owner_period_payout, and ClientID is the owner
//     USER id, so resolveOwnerPeriodPayoutAccounts RESOLVES owner + agency (agency
//     via GetByTenantID, one-per-tenant). ProjectInlineOnTx then locks both
//     FOR UPDATE (sorted: agency < owner) and writes both balances.
//   - The caller is the SOLE authority for the OWNER balance + status: it computes
//     the new owner balance from the PRE-projector in-memory snapshot and its
//     UpdateOnTx OVERWRITES the projector's owner write. The AGENCY balance is left
//     as the projector wrote it (projector-sole authority).
//
// Run with: make test-integration

import (
	"context"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// seedOwnerAccountWithStatus persists an OwnerAccount with the given balance and
// status. When status is payout_processing it walks the legal transition path
// (active → pending_payout → payout_processing) before persisting.
func seedOwnerAccountWithStatus(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
	balanceUnits int64,
	currency string,
	status financialDomain.OwnerAccountStatus,
) *financialDomain.OwnerAccount {
	t.Helper()
	ensureTenantOrg(t, tenantID)

	acct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID,
		currency, "percentage", 10,
		"PostPayout Pgx Owner", "ppowner-pgx@test.local", "+221002",
	)
	require.NoError(t, err)
	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceUnits, currency))

	if status == financialDomain.OwnerAccountStatusPayoutProcessing {
		require.NoError(t, acct.UpdateStatus(financialDomain.OwnerAccountStatusPendingPayout, "seed"))
		require.NoError(t, acct.UpdateStatus(financialDomain.OwnerAccountStatusPayoutProcessing, "seed"))
	}
	acct.ClearEvents()

	insertOwnerAccount(t, acct)
	return acct
}

// seedAgencyAccountForTenant ensures an agency account exists for the tenant so
// resolveOwnerPeriodPayoutAccounts can resolve the agency leg, and returns its
// pre-payout balance in minor units.
func seedAgencyAccountForTenant(t *testing.T, tenantID, actorID sharedDomain.ID, currency string) int64 {
	t.Helper()
	ensureTenantOrg(t, tenantID)
	repo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	_, err := repo.GetOrCreate(context.Background(), tenantID, actorID, currency)
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	agency, err := repo.GetByTenantID(readCtx, tenantID)
	require.NoError(t, err)
	return agency.Balance.Amount
}

func readOwnerAccount(t *testing.T, tenantID, accountID sharedDomain.ID) *financialDomain.OwnerAccount {
	t.Helper()
	repo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, accountID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)
	return row
}

func readAgencyBalance(t *testing.T, tenantID sharedDomain.ID) int64 {
	t.Helper()
	repo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	agency, err := repo.GetByTenantID(readCtx, tenantID)
	require.NoError(t, err)
	return agency.Balance.Amount
}

func cleanupPayoutTenant(t *testing.T, tenantID, ownerID sharedDomain.ID) {
	db := openTransactionTestDB(t)
	dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
	dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID)
	dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?", ownerID, tenantID)
	dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
	dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
}

// ---------------------------------------------------------------------------
// PARITY: owner = caller-authority (pre − amount); agency = projector authority
// ---------------------------------------------------------------------------

// TestPostPayoutAltB_Pgx_Parity_OwnerCallerAuthority_AgencyProjector proves that
// with the agency resolved, the OWNER balance is the caller's pre-projector
// snapshot minus the payout (the caller's UpdateOnTx overwrites the projector's
// owner write) while the AGENCY balance is exactly the projector's derived value
// (pre − amount) — the byte-parity GORM outcome.
func TestPostPayoutAltB_Pgx_Parity_OwnerCallerAuthority_AgencyProjector(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const initial = int64(1_000_000)
	const payout = int64(400_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithStatus(t, tenantID, ownerID, actorID, initial, "XOF", financialDomain.OwnerAccountStatusActive)
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	svc := buildOwnerAccountServiceAltB(t)
	resp, err := svc.PostPayout(context.Background(), financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(payout, "XOF"),
	}, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Owner = caller authority: pre − amount, both in the response and persisted.
	assert.Equal(t, initial-payout, resp.Account.Balance.Amount, "response owner balance = pre − amount")
	assert.Equal(t, initial-payout, readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount,
		"persisted owner balance = pre − amount (caller overwrote the projector's owner write)")

	// Agency = projector authority: pre − amount.
	assert.Equal(t, agencyPre-payout, readAgencyBalance(t, tenantID),
		"agency balance = projector derived value (pre − amount)")

	// Sync projection produced the two disbursement legs.
	assert.GreaterOrEqual(t, countLedgerEntriesByTransactionSubquery(t, tenantID), int64(2),
		"owner + agency legs must be visible immediately")
}

// ---------------------------------------------------------------------------
// STATUS TRANSITIONS (caller authority)
// ---------------------------------------------------------------------------

// TestPostPayoutAltB_Pgx_Status_ProcessingToActive: a payout that leaves a
// non-negative balance transitions payout_processing → active.
func TestPostPayoutAltB_Pgx_Status_ProcessingToActive(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithStatus(t, tenantID, ownerID, actorID, 1_000_000, "XOF",
		financialDomain.OwnerAccountStatusPayoutProcessing)
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	svc := buildOwnerAccountServiceAltB(t)
	resp, err := svc.PostPayout(context.Background(), financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF"),
	}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(600_000), resp.Account.Balance.Amount)

	row := readOwnerAccount(t, tenantID, acct.GetID())
	assert.Equal(t, financialDomain.OwnerAccountStatusActive, row.Status,
		"payout_processing → active when balance stays non-negative")
	assert.Equal(t, int64(600_000), row.Balance.Amount)
}

// TestPostPayoutAltB_Pgx_Status_ProcessingToOverpaid: a payout exceeding the
// balance transitions payout_processing → overpaid, and the owner balance goes
// negative (caller authority).
func TestPostPayoutAltB_Pgx_Status_ProcessingToOverpaid(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithStatus(t, tenantID, ownerID, actorID, 300_000, "XOF",
		financialDomain.OwnerAccountStatusPayoutProcessing)
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	svc := buildOwnerAccountServiceAltB(t)
	resp, err := svc.PostPayout(context.Background(), financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
	}, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, int64(-200_000), resp.Account.Balance.Amount)

	row := readOwnerAccount(t, tenantID, acct.GetID())
	assert.Equal(t, financialDomain.OwnerAccountStatusOverpaid, row.Status,
		"payout_processing → overpaid when payout exceeds balance")
	assert.Equal(t, int64(-200_000), row.Balance.Amount)
}

// ---------------------------------------------------------------------------
// IDEMPOTENCY: owner_period_payout / manual_payout is NOT covered by the partial
// unique index (source_type IN ('invoice','payment_allocation')), so a re-post is
// a NEW payout — a second transaction + a second decrement. This guards that
// documented real behavior.
// ---------------------------------------------------------------------------

func TestPostPayoutAltB_Pgx_RePost_CreatesSecondPayout(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const initial = int64(1_000_000)
	const payout = int64(200_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithStatus(t, tenantID, ownerID, actorID, initial, "XOF",
		financialDomain.OwnerAccountStatusActive)
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	svc := buildOwnerAccountServiceAltB(t)
	req := financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(payout, "XOF"),
	}

	_, err := svc.PostPayout(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.PostPayout(context.Background(), req, tenantID, actorID)
	require.NoError(t, err, "re-post must succeed — manual_payout is not idempotency-guarded")

	// Two owner_payout transactions were created.
	db := openTransactionTestDB(t)
	var txCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID).Scan(&txCount)
	assert.Equal(t, int64(2), txCount, "re-post creates a second owner_payout transaction")

	// Agency (projector authority) decremented twice.
	assert.Equal(t, agencyPre-2*payout, readAgencyBalance(t, tenantID),
		"agency balance decremented once per payout")

	// Owner (caller authority): each call read the current committed balance
	// before its own write, so serial re-posts decrement twice.
	assert.Equal(t, initial-2*payout, readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount,
		"serial re-posts decrement the owner balance twice")
}

// ---------------------------------------------------------------------------
// CONCURRENCY (agency resolved): two payouts on the same owner+agency must not
// deadlock. The projector's FOR-UPDATE locks are taken in the global sorted order
// (agency < owner) and the caller adds no lock of its own, so the two txs
// serialize cleanly. The AGENCY balance (projector authority, FOR-UPDATE
// serialized) must reflect BOTH payouts with no lost update.
// ---------------------------------------------------------------------------

func TestPostPayoutAltB_Pgx_Concurrent_NoDeadlock(t *testing.T) {
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const initial = int64(1_000_000)
	const payout = int64(150_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithStatus(t, tenantID, ownerID, actorID, initial, "XOF",
		financialDomain.OwnerAccountStatusActive)
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	svc := buildOwnerAccountServiceAltB(t)
	req := financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(payout, "XOF"),
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = svc.PostPayout(context.Background(), req, tenantID, actorID)
		}(i)
	}
	wg.Wait()

	// No deadlock / serialization failure: both payouts commit.
	require.NoError(t, errs[0], "first concurrent payout must not deadlock")
	require.NoError(t, errs[1], "second concurrent payout must not deadlock")

	// Agency = projector authority, FOR-UPDATE serialized → no lost update.
	assert.Equal(t, agencyPre-2*payout, readAgencyBalance(t, tenantID),
		"agency balance reflects both payouts (no lost update on the FOR-UPDATE-serialized side)")

	// Two owner_payout transactions were created (both committed).
	db := openTransactionTestDB(t)
	var txCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID).Scan(&txCount)
	assert.Equal(t, int64(2), txCount, "both concurrent payouts committed a transaction row")

	// Owner = caller authority. The non-locking pre-read + overwrite is a
	// last-writer-wins design (byte-parity with GORM): the final owner balance is
	// decremented by one or both payouts depending on whether the second tx's
	// pre-read observed the first commit. Assert it lands on one of the two valid
	// caller-authority outcomes — never inflated, never untouched.
	ownerBal := readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount
	assert.Contains(t, []int64{initial - payout, initial - 2*payout}, ownerBal,
		"owner balance is a valid caller-authority outcome (last-writer-wins)")
}

//go:build integration

package integration_tests

// Integration tests for P4.4 — OwnerAccountService.PostPayout Alt-B path.
//
// The critical property under test is SYNC PROJECTION:  after PostPayout
// returns with event_driven_ledger_for_owner_payouts = true, the corresponding ledger
// entries must already be visible in financial.ledger_entries with no
// eventual-consistency window.
//
// These tests require a running PostgreSQL instance with the MAAGI schema.
// Run with:
//
//	make test-integration
//
// or:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/...
//
// The DATABASE_URL environment variable overrides the default local DSN.

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialEvents "maagi/internal/modules/financial/infrastructure/events"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// buildOwnerAccountServiceAltB wires a full OwnerAccountService with
// event_driven_ledger_for_owner_payouts = true and the real LedgerProjector for
// sync-mode projection.
//
// Phase B (Bundle 5b-5c-i): postPayoutAltB now runs its unit-of-work on the pgx
// pilot pool (database.RunInTenantTx over sharedPilotPool) — CreateTransactionOnTx
// + ProjectInlineOnTx + the owner-account pgx writer + outbox.SaveEventOnTx. The
// repos are built against sharedPilotPool, the projector gets its identity repos
// (for resolveOwnerPeriodPayoutAccounts) plus its pgx tx-writers (so
// ProjectInlineOnTx can lock + write account balances), and the service gets
// WithPilotPool + WithOwnerAccountPgxWriter.
func buildOwnerAccountServiceAltB(t *testing.T) *financialSvc.OwnerAccountService {
	t.Helper()
	db := openTransactionTestDB(t)

	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)

	txSvc := buildTransactionService(t, db)
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, &noopLogger{})
	projector.WithAccountRepositories(
		financialRepos.NewOwnerAccountRepository(sharedPilotPool),
		financialRepos.NewRenterAccountRepository(sharedPilotPool),
		financialRepos.NewAgencyAccountRepository(sharedPilotPool),
	)
	projector.WithPgxTxWriters(
		ledgerRepo.(*financialRepos.LedgerRepository),
		ownerAcctRepo.(*financialRepos.OwnerAccountRepository),
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	svc := financialSvc.NewOwnerAccountService(
		ownerAcctRepo,
		ledgerRepo,
		&noopEventBus{},
		&noopLogger{},
		outboxStore,
	)
	svc.WithAltBPayoutPipeline(txSvc, projector)
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	svc.WithOwnerAccountPgxWriter(ownerAcctRepo.(*financialRepos.OwnerAccountRepository))
	return svc
}

// seedOwnerAccount persists an active OwnerAccount with the given balance and
// returns it. The caller is responsible for cleanup.
func seedOwnerAccount(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
	balanceUnits int64,
	currency string,
) *financialDomain.OwnerAccount {
	t.Helper()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations

	acct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID,
		currency, "percentage", 10,
		"PostPayout Integration Owner", "ppowner@test.local", "+221001",
	)
	require.NoError(t, err)

	acct.UpdateBalance(sharedDomain.NewMoneyFromMinorUnits(balanceUnits, currency))

	insertOwnerAccount(t, acct)
	return acct
}

// countLedgerEntriesByTenantAndOwner counts ledger entries created under a
// tenant / account-owner combination (useful when the transaction ID is not
// known ahead of time).
func countLedgerEntriesByTransactionSubquery(t *testing.T, tenantID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.transaction_type = 'owner_payout'`,
		tenantID,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// ---------------------------------------------------------------------------
// CRITICAL TEST: sync projection — ledger entries visible immediately on return
// ---------------------------------------------------------------------------

// TestPostPayoutAltB_FlagON_LedgerEntriesImmediatelyVisible is the primary
// sync-mode test.  After PostPayout returns the ledger entries MUST be
// queryable with no additional wait.  This validates §4.3 of the redesign
// spec (CreateTransactionInTx + ProjectInline in the same DB transaction).
func TestPostPayoutAltB_FlagON_LedgerEntriesImmediatelyVisible(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedOwnerAccount(t, tenantID, ownerID, actorID, 1_000_000, "XOF")

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?", ownerID, tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acct.GetID())
	}()

	svc := buildOwnerAccountServiceAltB(t)
	req := financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
	}

	_, err := svc.PostPayout(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	// CRITICAL: immediately — no sleep, no polling — query ledger entries.
	count := countLedgerEntriesByTransactionSubquery(t, tenantID)
	assert.GreaterOrEqual(t, count, int64(2),
		"sync projection must produce at least 2 ledger entries visible immediately after PostPayout returns")
}

// ---------------------------------------------------------------------------
// Test: flag ON — exactly one financial.transactions row created per PostPayout
// ---------------------------------------------------------------------------

func TestPostPayoutAltB_FlagON_OneTransactionRowCreated(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedOwnerAccount(t, tenantID, ownerID, actorID, 800_000, "XOF")

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?", ownerID, tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acct.GetID())
	}()

	svc := buildOwnerAccountServiceAltB(t)
	req := financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(400_000, "XOF"),
	}

	_, err := svc.PostPayout(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	var txCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID).Scan(&txCount)
	assert.Equal(t, int64(1), txCount,
		"alt-b PostPayout must create exactly one financial.transactions row")
}

// ---------------------------------------------------------------------------
// Test: flag ON — outbox event (transaction.created) committed in same DB tx
// ---------------------------------------------------------------------------

func TestPostPayoutAltB_FlagON_OutboxCommittedSameDBTx(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedOwnerAccount(t, tenantID, ownerID, actorID, 600_000, "XOF")

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?", ownerID, tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acct.GetID())
	}()

	svc := buildOwnerAccountServiceAltB(t)
	req := financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"),
	}

	_, err := svc.PostPayout(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	var outboxCount int64
	dbQueryRow(db,
		`SELECT COUNT(*) FROM messaging.event_outbox
		 WHERE event_type = 'transaction.created'
		 AND aggregate_id IN (
		   SELECT id FROM financial.transactions
		   WHERE tenant_id = ? AND transaction_type = 'owner_payout'
		 )`,
		tenantID,
	).Scan(&outboxCount)
	assert.GreaterOrEqual(t, outboxCount, int64(1),
		"alt-b PostPayout must commit a transaction.created outbox event in the same DB transaction")
}

// ---------------------------------------------------------------------------
// Test: flag ON — account balance decremented after PostPayout
// ---------------------------------------------------------------------------

func TestPostPayoutAltB_FlagON_BalanceDecremented(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const initialBalanceUnits = 1_000_000
	const payoutUnits = 400_000
	acct := seedOwnerAccount(t, tenantID, ownerID, actorID, initialBalanceUnits, "XOF")

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout')", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ? AND transaction_type = 'owner_payout'", tenantID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?", ownerID, tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", acct.GetID())
	}()

	svc := buildOwnerAccountServiceAltB(t)
	req := financialSvc.PostPayoutRequest{
		AccountID: acct.GetID(),
		Amount:    sharedDomain.NewMoneyFromMinorUnits(payoutUnits, "XOF"),
	}

	resp, err := svc.PostPayout(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.NotNil(t, resp.Account)

	expectedBalance := int64(initialBalanceUnits - payoutUnits)
	assert.Equal(t, expectedBalance, resp.Account.Balance.Amount,
		"account balance must be decremented by the payout amount")
}

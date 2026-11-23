//go:build integration

package integration_tests

// Integration tests for P4.17 — LedgerAdjustmentService.Post Alt-B path.
//
// The critical property under test is SYNC PROJECTION: after Post returns with
// event_driven_ledger_for_ledger_adjustment = true, the corresponding ledger entries must
// already be visible in financial.ledger_entries with no eventual-consistency window.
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

// buildLedgerAdjustmentServiceAltB wires a full LedgerAdjustmentService with
// event_driven_ledger_for_ledger_adjustment = true and the real LedgerProjector for
// sync-mode projection.
//
// Bundle 5b-5b-ii: postAltB's Alt-B path was flipped to pgx, so the service now
// runs its unit-of-work on the pilot pgx pool. The repos are built against
// sharedPilotPool, the projector is given its pgx tx-writers (so ProjectInlineOnTx
// can insert legs), and the service gets WithPilotPool + the four account pgx
// writer ports (postAltB is the sole balance authority for both the target and
// counterparty accounts).
func buildLedgerAdjustmentServiceAltB(t *testing.T) *financialSvc.LedgerAdjustmentService {
	t.Helper()
	db := openTransactionTestDB(t)

	adjRepo := financialRepos.NewLedgerAdjustmentRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)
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

	svc := financialSvc.NewLedgerAdjustmentService(
		adjRepo,
		ledgerRepo,
		renterAcctRepo,
		ownerAcctRepo,
		agencyAcctRepo,
		vendorAcctRepo,
		&noopEventBus{},
		&noopLogger{},
		outboxStore,
	)
	svc.WithAltBPipeline(txSvc, projector)
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithLedgerAdjustmentPgxWriter(adjRepo.(*financialRepos.LedgerAdjustmentRepository)).
		WithLedgerPgxWriter(ledgerRepo.(*financialRepos.LedgerRepository)).
		WithRenterAccountPgxWriter(renterAcctRepo.(*financialRepos.RenterAccountRepository)).
		WithOwnerAccountPgxWriter(ownerAcctRepo.(*financialRepos.OwnerAccountRepository)).
		WithAgencyAccountPgxWriter(agencyAcctRepo.(*financialRepos.AgencyAccountRepository)).
		WithVendorAccountPgxWriter(vendorAcctRepo.(*financialRepos.VendorAccountRepository))
	return svc
}

// seedApprovedAdjustment seeds the following in the database and returns the
// approved LedgerAdjustment ready to be posted:
//   - An OwnerAccount (target) for targetID
//   - An AgencyAccount (counterparty) for tenantID
//   - A LedgerAdjustment in "approved" status targeting the owner account
//
// The caller is responsible for cleanup.
func seedApprovedAdjustment(
	t *testing.T,
	tenantID, actorID, approverID sharedDomain.ID,
) (*financialDomain.LedgerAdjustment, *financialDomain.OwnerAccount, *financialDomain.AgencyAccount) {
	t.Helper()

	// Seed target owner account.
	ownerID := sharedDomain.NewID()
	ownerAcct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID,
		"XOF", "percentage", 10,
		"Adjustment Integration Owner", "adjowner@test.local", "+221003",
	)
	require.NoError(t, err)
	insertOwnerAccount(t, ownerAcct)

	// Seed counterparty agency account.
	agencyAcct, err := financialDomain.NewAgencyAccount(tenantID, actorID, "XOF")
	require.NoError(t, err)
	insertAgencyAccount(t, agencyAcct)

	agencyAccountID := agencyAcct.GetID()
	agencyAccountType := string(financialDomain.AccountTypeAgency)

	// Create a LedgerAdjustment in approved state.
	adj, err := financialDomain.NewLedgerAdjustment(
		tenantID, actorID, ownerAcct.GetID(), string(financialDomain.AccountTypeOwner),
		sharedDomain.NewMoneyFromMinorUnits(50_000, "XOF"), // below 500k threshold
		financialDomain.LedgerEntryTypeCredit,
		"Correction for data entry error integration test run",
		financialDomain.AdjustmentReasonDataEntryError,
	)
	require.NoError(t, err)
	adj.CounterpartyAccountID = &agencyAccountID
	adj.CounterpartyAccountType = &agencyAccountType
	adj.AttachDocument(sharedDomain.NewID())
	require.NoError(t, adj.Submit(actorID))
	require.NoError(t, adj.FirstApprove(approverID))
	adj.UpdatedBy = actorID

	adjRepo := financialRepos.NewLedgerAdjustmentRepository(sharedPilotPool)
	require.NoError(t, adjRepo.Create(context.Background(), adj))

	return adj, ownerAcct, agencyAcct
}

// countLedgerEntriesByTenant counts ledger entries for transactions with the
// given tenant and category.
func countLedgerEntriesByAdjustmentCategory(t *testing.T, tenantID sharedDomain.ID) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.category = ?`,
		tenantID, financialDomain.CategoryManualAdjustment,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// ---------------------------------------------------------------------------
// CRITICAL TEST: sync projection — ledger entries visible immediately on return
// ---------------------------------------------------------------------------

// TestPostAdjustmentAltB_FlagON_LedgerEntriesImmediatelyVisible is the primary
// sync-mode test. After Post returns, ledger entries MUST be queryable immediately.
func TestPostAdjustmentAltB_FlagON_LedgerEntriesImmediatelyVisible(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()

	adj, ownerAcct, agencyAcct := seedApprovedAdjustment(t, tenantID, actorID, approverID)

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", ownerAcct.GetID())
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE id = ?", agencyAcct.GetID())
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	}()

	svc := buildLedgerAdjustmentServiceAltB(t)

	_, err := svc.Post(context.Background(), adj.ID, tenantID, actorID)
	require.NoError(t, err)

	// CRITICAL: immediately — no sleep, no polling.
	count := countLedgerEntriesByAdjustmentCategory(t, tenantID)
	assert.GreaterOrEqual(t, count, int64(1),
		"sync projection must produce at least 1 ledger entry immediately after Post returns")
}

// ---------------------------------------------------------------------------
// Test: flag ON — adjustment status transitions to posted
// ---------------------------------------------------------------------------

// TestPostAdjustmentAltB_FlagON_AdjustmentMarkedPosted verifies that Alt-B
// correctly marks the LedgerAdjustment as posted (status = "posted") in the DB.
func TestPostAdjustmentAltB_FlagON_AdjustmentMarkedPosted(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()

	adj, ownerAcct, agencyAcct := seedApprovedAdjustment(t, tenantID, actorID, approverID)

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE id = ?", ownerAcct.GetID())
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE id = ?", agencyAcct.GetID())
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	}()

	svc := buildLedgerAdjustmentServiceAltB(t)

	posted, err := svc.Post(context.Background(), adj.ID, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, posted)

	assert.Equal(t, financialDomain.AdjustmentStatusPosted, posted.Status,
		"Alt-B Post must transition the adjustment to status=posted")
	assert.NotNil(t, posted.PostedTransactionID,
		"PostedTransactionID must be set after a successful Alt-B post")

	// Confirm it is also persisted in the DB.
	adjRepo := financialRepos.NewLedgerAdjustmentRepository(sharedPilotPool)
	reloaded, err := adjRepo.GetByID(context.Background(), adj.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdjustmentStatusPosted, reloaded.Status,
		"persisted adjustment must have status=posted")
}

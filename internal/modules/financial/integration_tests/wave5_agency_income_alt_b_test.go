//go:build integration

package integration_tests

// Integration tests for P4.12 — AgencyAccountService.PostIncome Alt-B path.
//
// The critical property under test is SYNC PROJECTION: after PostIncome returns
// with event_driven_ledger_for_agency_income = true, the corresponding ledger entries must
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
	"time"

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

// buildAgencyAccountServiceAltBIncome wires a full AgencyAccountService with
// event_driven_ledger_for_agency_income = true and the real LedgerProjector for
// sync-mode projection.
//
// Bundle 5b-5a-ii: PostIncome's Alt-B path was flipped to pgx, so the service now
// runs its unit-of-work on the pilot pgx pool. The repos are built against
// sharedPilotPool, the projector is given its pgx tx-writers (so ProjectInlineOnTx
// can insert legs), and the service gets WithPilotPool + WithAgencyAccountPgxWriter.
func buildAgencyAccountServiceAltBIncome(t *testing.T) *financialSvc.AgencyAccountService {
	t.Helper()
	db := openTransactionTestDB(t)

	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	renterRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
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
		ownerRepo.(*financialRepos.OwnerAccountRepository),
		renterRepo.(*financialRepos.RenterAccountRepository),
		agencyAcctRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	svc := financialSvc.NewAgencyAccountService(
		agencyAcctRepo,
		ledgerRepo,
		&noopEventBus{},
		&noopLogger{},
		outboxStore,
	)
	svc.WithAltBPipeline(txSvc, projector)
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	svc.WithAgencyAccountPgxWriter(agencyAcctRepo.(*financialRepos.AgencyAccountRepository))
	return svc
}

// countLedgerEntriesByTenantAndCategory counts ledger entries in
// financial.ledger_entries for transactions matching a given tenant + category.
func countLedgerEntriesByTenantAndCategory(t *testing.T, tenantID sharedDomain.ID, category string) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.category = ?`,
		tenantID, category,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// ---------------------------------------------------------------------------
// CRITICAL TEST: sync projection — ledger entries visible immediately on return
// ---------------------------------------------------------------------------

// TestPostIncomeAltB_FlagON_LedgerEntriesImmediatelyVisible is the primary
// sync-mode test. After PostIncome returns, ledger entries MUST be queryable
// immediately (no sleep / no polling).
func TestPostIncomeAltB_FlagON_LedgerEntriesImmediatelyVisible(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	actorID := sharedDomain.NewID()

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	}()

	svc := buildAgencyAccountServiceAltBIncome(t)
	req := financialSvc.PostIncomeRequest{
		Amount:      sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		Category:    "agency_commission_earned",
		Description: "commission from lease renewal",
		OccurredAt:  time.Now().UTC(),
	}

	_, err := svc.PostIncome(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	// CRITICAL: immediately — no sleep, no polling.
	count := countLedgerEntriesByTenantAndCategory(t, tenantID, string(financialDomain.CategoryAgencyCommissionEarned))
	assert.GreaterOrEqual(t, count, int64(1),
		"sync projection must produce at least 1 ledger entry immediately after PostIncome returns")
}

// ---------------------------------------------------------------------------
// Test: flag ON — correct transaction row persisted in DB
// ---------------------------------------------------------------------------

// TestPostIncomeAltB_FlagON_OneTransactionRowCreated verifies that PostIncome in
// Alt-B mode creates exactly one financial.transactions row per call.
func TestPostIncomeAltB_FlagON_OneTransactionRowCreated(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	actorID := sharedDomain.NewID()

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	}()

	svc := buildAgencyAccountServiceAltBIncome(t)
	req := financialSvc.PostIncomeRequest{
		Amount:      sharedDomain.NewMoneyFromMinorUnits(300_000, "XOF"),
		Category:    "agency_commission_earned",
		Description: "quarterly commission earned",
		OccurredAt:  time.Now().UTC(),
	}

	_, err := svc.PostIncome(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	var txCount int64
	err = dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions
		 WHERE tenant_id = ? AND category = ? AND transaction_type = 'agency_income'`,
		tenantID, financialDomain.CategoryAgencyCommissionEarned,
	).Scan(&txCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), txCount,
		"exactly one transaction row must be created per PostIncome call")
}

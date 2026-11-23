//go:build integration

package integration_tests

// Integration tests for P4.10 — RenterAccountService.ProcessSettlement Alt-B path.
//
// The critical property under test is SYNC PROJECTION: after ProcessSettlement
// returns with event_driven_ledger_for_renter_settlement = true, the corresponding ledger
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

// buildRenterAccountServiceAltBSettlement wires a full RenterAccountService with
// event_driven_ledger_for_renter_settlement = true and the real LedgerProjector for
// sync-mode projection.
//
// Bundle 5b-5c-iii: processSettlementAltB's Alt-B path was flipped to pgx, so the
// service now runs its unit-of-work on the pilot pgx pool. The repos are built
// against sharedPilotPool, the projector is given its pgx tx-writers (so
// ProjectInlineOnTx can insert legs), and the service gets WithPilotPool +
// WithRenterAccountPgxWriter.
//
// Increment 2 (deposit-application-final-settlement-statement.md): the settlement
// now posts ONE deposit_application transaction (replacing the old re-charging
// manual_adjustment deduction leg + the renter_refund full-deposit leg). That
// category IS resolved by the projector (resolveDepositApplicationAccounts →
// projector-authoritative), so the owner reader is wired here too.
func buildRenterAccountServiceAltBSettlement(t *testing.T) *financialSvc.RenterAccountService {
	t.Helper()
	db := openTransactionTestDB(t)

	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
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
		renterAcctRepo.(*financialRepos.RenterAccountRepository),
		agencyRepo.(*financialRepos.AgencyAccountRepository),
		financialRepos.NewVendorAccountRepository(sharedPilotPool).(*financialRepos.VendorAccountRepository),
	)

	svc := financialSvc.NewRenterAccountService(
		renterAcctRepo,
		ledgerRepo,
		&noopEventBus{},
		&noopLogger{},
		outboxStore,
	)
	svc.WithAltBPipeline(txSvc, projector)
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	svc.WithRenterAccountPgxWriter(renterAcctRepo.(*financialRepos.RenterAccountRepository)).
		WithLeaseBillingModeReader(financialRepos.NewLeaseBillingModeReader(sharedPilotPool)).
		WithRenterLanguageReader(financialRepos.NewRenterLanguageReader(sharedPilotPool)).
		WithOwnerAccountReader(financialRepos.NewOwnerAccountRepository(sharedPilotPool).(*financialRepos.OwnerAccountRepository))
	return svc
}

// seedRenterAccount persists an active RenterAccount with a security deposit and
// returns it. The caller is responsible for cleanup.
func seedRenterAccount(
	t *testing.T,
	tenantID, renterID, leaseID, propertyID, ownerID, actorID sharedDomain.ID,
	securityDepositUnits int64,
	currency string,
) *financialDomain.RenterAccount {
	t.Helper()

	acct, err := financialDomain.NewRenterAccount(
		renterID, leaseID, propertyID, ownerID, tenantID, actorID,
		nil, // unitID
		sharedDomain.NewMoneyFromMinorUnits(securityDepositUnits, currency),
		currency,
		"Settlement Test Renter", "renter@test.local", "+221002",
	)
	require.NoError(t, err)

	insertRenterAccount(t, acct)
	return acct
}

// countLedgerEntriesByTenantAndType counts ledger entries under a given tenant
// for transactions of a specific transaction_type.
func countLedgerEntriesByTenantAndType(t *testing.T, tenantID sharedDomain.ID, txType string) int64 {
	t.Helper()
	db := openTransactionTestDB(t)
	var count int64
	err := dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.transaction_type = ?`,
		tenantID, txType,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// ---------------------------------------------------------------------------
// CRITICAL TEST: sync projection — ledger entries visible immediately on return
// ---------------------------------------------------------------------------

// TestProcessSettlementAltB_FlagON_LedgerEntriesImmediatelyVisible is the primary
// sync-mode test. After ProcessSettlement returns, ledger entries MUST be queryable
// immediately. This validates §4.3 of the redesign spec for P4.10.
func TestProcessSettlementAltB_FlagON_LedgerEntriesImmediatelyVisible(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 500_000, "XOF")

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", acct.GetID())
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	}()

	svc := buildRenterAccountServiceAltBSettlement(t)
	req := financialSvc.ProcessSettlementRequest{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		TenantID:            tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "unpaid_rent", Description: "March rent", Amount: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF")},
		},
		DeductionsTotal: sharedDomain.NewMoneyFromMinorUnits(200_000, "XOF"),
		NetBalance:      sharedDomain.NewMoneyFromMinorUnits(-300_000, "XOF"),
		CalculatedBy:    actorID,
	}

	_, err := svc.ProcessSettlement(context.Background(), req)
	require.NoError(t, err)

	// CRITICAL: immediately — no sleep, no polling — query ledger entries.
	// Increment 2: the single deposit_application transaction projects multiple
	// legs under source_type 'renter_settlement'. Here AR = 0 (fresh account), so
	// A = 0 and the whole 500k deposit is refunded → deposit_liability −500k +
	// agency_cash −500k = 2 legs. (No agency account is seeded in this test, so the
	// legs carry placeholder ids and no balance is applied — the count assertion
	// still holds.) Count by source_type, not transaction_type.
	var count int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.ledger_entries le
		 JOIN financial.transactions tx ON le.transaction_id = tx.id
		 WHERE tx.tenant_id = ? AND tx.source_type = 'renter_settlement'`,
		tenantID,
	).Scan(&count))
	assert.GreaterOrEqual(t, count, int64(2),
		"sync projection must produce at least 2 ledger entries immediately after ProcessSettlement returns")
}

// ---------------------------------------------------------------------------
// Test: flag ON — correct transaction category persisted in DB
// ---------------------------------------------------------------------------

// TestProcessSettlementAltB_FlagON_CorrectTransactionCategories verifies that
// Alt-B (Increment 2) creates ONE deposit_application transaction — and NO
// manual_adjustment / renter_refund transactions (the old re-charging deduction
// leg and full-deposit refund leg are gone).
func TestProcessSettlementAltB_FlagON_CorrectTransactionCategories(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	renterID := sharedDomain.NewID()
	leaseID := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	acct := seedRenterAccount(t, tenantID, renterID, leaseID, propertyID, ownerID, actorID, 500_000, "XOF")

	defer func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE tenant_id = ?)", tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM financial.renter_accounts WHERE id = ?", acct.GetID())
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE tenant_id = ?", tenantID)
	}()

	svc := buildRenterAccountServiceAltBSettlement(t)
	req := financialSvc.ProcessSettlementRequest{
		LeaseID:             leaseID,
		RenterID:            renterID,
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		TenantID:            tenantID,
		TerminationDate:     time.Now().UTC(),
		SecurityDepositHeld: sharedDomain.NewMoneyFromMinorUnits(500_000, "XOF"),
		Deductions: []financialSvc.SettlementDeductionItem{
			{Type: "repair_cost", Description: "Wall repair", Amount: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF")},
		},
		DeductionsTotal: sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		NetBalance:      sharedDomain.NewMoneyFromMinorUnits(-400_000, "XOF"),
		CalculatedBy:    actorID,
	}

	_, err := svc.ProcessSettlement(context.Background(), req)
	require.NoError(t, err)

	// Verify exactly one deposit_application transaction is created.
	var depositAppCount int64
	err = dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions
		 WHERE tenant_id = ? AND category = ?`,
		tenantID, financialDomain.CategoryDepositApplication,
	).Scan(&depositAppCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), depositAppCount,
		"settlement must create exactly one deposit_application transaction")

	// Verify the OLD categories are no longer produced.
	var legacyCount int64
	err = dbQueryRow(db,
		`SELECT COUNT(*) FROM financial.transactions
		 WHERE tenant_id = ? AND category IN (?, ?)`,
		tenantID, financialDomain.CategoryManualAdjustment, financialDomain.CategoryRenterRefund,
	).Scan(&legacyCount)
	require.NoError(t, err)
	assert.Equal(t, int64(0), legacyCount,
		"settlement must NOT create manual_adjustment or renter_refund transactions (double-charge removed)")
}

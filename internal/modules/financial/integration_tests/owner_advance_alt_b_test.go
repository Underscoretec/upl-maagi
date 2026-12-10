//go:build integration

package integration_tests

// Integration tests for P4.3 — OwnerAdvanceService.ApproveAndDisburse Alt-B path.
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
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// buildOwnerAdvanceServiceAltB wires a full OwnerAdvanceService with the Alt-B
// flag enabled (event_driven_ledger_for_owner_advances = true).
func buildOwnerAdvanceServiceAltB(t *testing.T) (*financialSvc.OwnerAdvanceService, *financialSvc.TransactionService) {
	t.Helper()
	db := openTransactionTestDB(t)

	// Phase B (Bundle 5b-5d): the advance repo is bound to the package-shared pgx
	// pool so GetByID reads via sqlc and the concrete repo backs the
	// OwnerAdvancePgxWriter (UpdateOnTx) inside the flipped pgx unit-of-work.
	advanceRepo := financialRepos.NewOwnerAdvanceRepository(sharedPilotPool)
	// Phase B: owner_advance_recoupments is GORM-free — bound to the
	// package-shared pgx pool (sharedPilotPool, opened in main_test.go over the
	// same testcontainer DSN as sharedTestDB/db). No execution role is set for
	// this package, so RunInTenantTx connects as the testcontainer superuser (no
	// SET LOCAL ROLE), matching the GORM path's superuser-bypasses-RLS posture
	// these tests were written against.
	recoupRepo := financialRepos.NewAdvanceRecoupmentEntryRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	txSvc := buildTransactionService(t, db)

	svc := financialSvc.NewOwnerAdvanceService(
		advanceRepo,
		recoupRepo,
		ownerAcctRepo,
		agencyAcctRepo,
		ledgerRepo,
		&noopEventBus{},
		&noopLogger{},
		outboxStore,
	)
	svc.WithTransactionService(txSvc)
	// Wire the pgx write path the flipped approveAndDisburseAltB runs on: the
	// TxManager (unit-of-work over the pilot pool), advance pgx writer (UpdateCtx),
	// and the agency-account pgx writer (GetOrCreateCtx).
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	svc.WithOwnerAdvancePgxWriter(advanceRepo.(financialSvc.OwnerAdvancePgxWriter))
	svc.WithAgencyAccountPgxWriter(agencyAcctRepo.(*financialRepos.AgencyAccountRepository))
	svc.WithAdvancePolicy(trustAllowed)
	return svc, txSvc
}

// seedAdvanceFixtures persists the minimum DB rows required for
// ApproveAndDisburse: a tenant, an owner account, and a requested advance.
// Returns the advance ID, ownerID, and tenantID that were persisted.
func seedAdvanceFixtures(
	t *testing.T,
	db any,
	realDB any,
) (advanceID, ownerID, tenantID sharedDomain.ID) {
	t.Helper()
	return sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
}

// createAndSeedAdvance persists an owner account and a requested advance to the
// database, returning the advance (in "requested" state). The caller must clean
// up after itself.
func createAndSeedAdvance(
	t *testing.T,
	tenantID, ownerID, actorID sharedDomain.ID,
) (*financialDomain.OwnerAdvance, func()) {
	t.Helper()
	db := openTransactionTestDB(t)
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations

	// Persist owner account (needed by ApproveAndDisburse to validate account status).
	ownerAcct, err := financialDomain.NewOwnerAccount(
		ownerID, tenantID, actorID,
		"XOF", "percentage", 10,
		"Integration Owner", "owner@test.local", "+221001",
	)
	require.NoError(t, err)
	insertOwnerAccount(t, ownerAcct)

	// Build advance in "requested" state.
	principal, err := sharedDomain.NewMoney(200_000, "XOF")
	require.NoError(t, err)
	advance, err := financialDomain.NewOwnerAdvance(
		ownerID,
		nil, // no property
		principal,
		nil, // no fee
		financialDomain.RecoupmentPercentage,
		func() *int { v := 10; return &v }(),
		nil,
		"Integration test — owner advance disburse altb", // ≥ 20 chars
		"",
		nil,
		tenantID, actorID,
	)
	require.NoError(t, err)

	// These tests cover the trust-funded payout posting (agency-funded advances
	// post nothing at payout), so fund this one from trust.
	advance.FundingSource = financialDomain.FundingTrust
	advanceRepo := financialRepos.NewOwnerAdvanceRepository(sharedPilotPool)
	require.NoError(t, advanceRepo.Create(context.Background(), advance))

	cleanup := func() {
		dbExec(db, "DELETE FROM financial.owner_advances WHERE id = ?", advance.ID)
		dbExec(db, "DELETE FROM financial.owner_accounts WHERE owner_id = ? AND tenant_id = ?", ownerID, tenantID)
		dbExec(db, "DELETE FROM financial.transactions WHERE source_id = ?", advance.ID)
		dbExec(db, "DELETE FROM financial.agency_accounts WHERE tenant_id = ?", tenantID)
		dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", advance.ID)
	}
	return advance, cleanup
}

// ---------------------------------------------------------------------------
// Test: flag ON — Alt-B creates a real Transaction row; DisbursementTransactionID
// references that transaction (P4.5 semantic fix).
// ---------------------------------------------------------------------------

func TestOwnerAdvanceAltB_FlagON_TransactionRowCreated(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	advance, cleanup := createAndSeedAdvance(t, tenantID, ownerID, actorID)
	defer cleanup()
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)

	svc, _ := buildOwnerAdvanceServiceAltB(t)
	result, err := svc.ApproveAndDisburse(approverCtx(), advance.ID, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, financialDomain.AdvanceDisbursed, result.Status, "advance must be in disbursed state")

	// A real transaction row must exist.
	var txCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE source_id = ?", advance.ID).Scan(&txCount)
	assert.Equal(t, int64(1), txCount, "alt-b path must create exactly one financial.transactions row")

	// Retrieve the transaction ID stored in the DB.
	var txID string
	dbQueryRow(db, "SELECT id FROM financial.transactions WHERE source_id = ?", advance.ID).Scan(&txID)
	require.NotEmpty(t, txID, "transaction id must be non-empty")

	// P4.5: DisbursementTransactionID must match the real transaction ID, not a ledger entry ID.
	assert.Equal(t, txID, result.DisbursementTransactionID.String(),
		"DisbursementTransactionID must equal the real Transaction.ID (P4.5)")
}

// ---------------------------------------------------------------------------
// Test: flag ON — outbox row committed in the same DB transaction as advance.
// ---------------------------------------------------------------------------

func TestOwnerAdvanceAltB_FlagON_OutboxCommittedSameDBTx(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	advance, cleanup := createAndSeedAdvance(t, tenantID, ownerID, actorID)
	defer cleanup()
	defer dbExec(db, "DELETE FROM financial.transactions WHERE source_id = ?", advance.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", advance.ID)

	svc, _ := buildOwnerAdvanceServiceAltB(t)
	_, err := svc.ApproveAndDisburse(approverCtx(), advance.ID, tenantID, actorID)
	require.NoError(t, err)

	// At least one outbox event (transaction.created) must have been committed.
	var outboxCount int64
	dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE event_type = 'transaction.created' AND aggregate_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)",
		advance.ID,
	).Scan(&outboxCount)
	assert.GreaterOrEqual(t, outboxCount, int64(1),
		"alt-b path must commit a transaction.created outbox event in the same DB transaction")
}

// ---------------------------------------------------------------------------
// Test: flag ON — category on the created transaction is owner_advance_disbursement
// ---------------------------------------------------------------------------

func TestOwnerAdvanceAltB_FlagON_CategoryIsOwnerAdvanceDisburse(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	advance, cleanup := createAndSeedAdvance(t, tenantID, ownerID, actorID)
	defer cleanup()
	defer dbExec(db, "DELETE FROM financial.transactions WHERE source_id = ?", advance.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)

	svc, _ := buildOwnerAdvanceServiceAltB(t)
	_, err := svc.ApproveAndDisburse(approverCtx(), advance.ID, tenantID, actorID)
	require.NoError(t, err)

	var category string
	dbQueryRow(db, "SELECT category FROM financial.transactions WHERE source_id = ?", advance.ID).Scan(&category)
	assert.Equal(t, string(financialDomain.CategoryOwnerAdvanceDisburse), category,
		"transaction must carry the owner_advance_disbursement category")
}

// approverCtx is a request context whose caller holds financial:advance_approve,
// so advances above the approval threshold can be approved.
func approverCtx() context.Context {
	return financialSvc.WithAdvanceApprover(context.Background(), true)
}

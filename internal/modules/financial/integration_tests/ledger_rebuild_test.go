//go:build integration

package integration_tests

// Integration tests for LedgerRebuildService (Phase P5).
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
// DATABASE_URL overrides the default local DSN.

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
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func buildRebuildService(t *testing.T, db *sql.DB) *financialSvc.LedgerRebuildService {
	t.Helper()
	// Phase B: RebuildForTenant runs its wipe+replay on a single tenant-scoped pgx
	// tx (pilot pool). Build the concrete repos against sharedPilotPool, wire them
	// as the ledger/transaction pgx ports, and reuse buildLedgerProjector — which
	// already carries WithPgxTxWriters + WithPilotPool so ProjectInlineOnTx can
	// insert legs + apply balances on the rebuild's tx.
	txRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	logger := &noopLogger{}
	projector := buildLedgerProjector(t, db)

	ledgerPgx, ok := ledgerRepo.(*financialRepos.LedgerRepository)
	require.True(t, ok, "LedgerRepository must expose the pgx rebuild port")
	txnPgx, ok := txRepo.(*financialRepos.TransactionRepository)
	require.True(t, ok, "TransactionRepository must expose the pgx rebuild port")

	return financialSvc.NewLedgerRebuildService(txRepo, projector, logger).
		WithLedgerPgx(ledgerPgx).
		WithTransactionPgx(txnPgx).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool))
}

// seedTransactions creates N transactions for the given tenant and returns them.
func seedTransactions(t *testing.T, db *sql.DB, tenantID, createdBy sharedDomain.ID, n int) []*financialDomain.Transaction {
	t.Helper()
	svc := buildTransactionServiceForProjection(t, db)

	var txns []*financialDomain.Transaction
	// Alternate between two categories to exercise multiple projector paths.
	categories := []financialDomain.FinancialMovementCategory{
		financialDomain.CategoryOwnerPeriodPayout,
		financialDomain.CategorySalesCommission,
		financialDomain.CategoryRentCollection,
		financialDomain.CategoryRenterRefund,
		financialDomain.CategoryOwnerAdvanceDisburse,
	}
	for i := 0; i < n; i++ {
		cat := categories[i%len(categories)]
		req := makeProjTxRequest(tenantID, createdBy, cat)
		tx, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
		require.NoError(t, err, "failed to seed transaction %d", i)
		txns = append(txns, tx)
	}
	return txns
}

// countLedgerRowsForTenant returns the total ledger_entries count for a tenant.
func countLedgerRowsForTenant(t *testing.T, db *sql.DB, tenantID sharedDomain.ID) int64 {
	t.Helper()
	var count int64
	err := dbQueryRow(db,
		"SELECT COUNT(*) FROM financial.ledger_entries WHERE tenant_id = ?",
		tenantID,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// ---------------------------------------------------------------------------
// Test: Rebuild restores deleted ledger entries
// ---------------------------------------------------------------------------

// TestLedgerRebuild_RestoresDeletedEntries verifies the primary rebuild path:
//  1. Seed 10 transactions for a tenant.
//  2. Run the projector once to populate ledger entries — assert N rows present.
//  3. Manually delete half the projected rows.
//  4. Call RebuildForTenant — assert original N rows restored.
func TestLedgerRebuild_RestoresDeletedEntries(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Seed 10 transactions.
	txns := seedTransactions(t, db, tenantID, createdBy, 10)
	require.Len(t, txns, 10)

	// Cleanup helper — remove everything we touched.
	defer func() {
		for _, tx := range txns {
			dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
			dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
			dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
		}
		dbExec(db, "DELETE FROM messaging.event_inbox WHERE tenant_id = ?", tenantID)
	}()

	// Project all transactions into ledger entries.
	projector := buildLedgerProjector(t, db)
	for _, tx := range txns {
		event := financialDomain.NewTransactionCreatedEvent(tx, createdBy)
		err := projector.Handle(context.Background(), event)
		require.NoError(t, err, "projection failed for transaction %s", tx.ID)
	}

	initialCount := countLedgerRowsForTenant(t, db, tenantID)
	require.Greater(t, initialCount, int64(0), "expected ledger entries after projection")
	t.Logf("initial ledger row count: %d", initialCount)

	// Corrupt the ledger: delete half the entries (those with transaction_id set).
	result := dbExec(db,
		"DELETE FROM financial.ledger_entries WHERE tenant_id = ? AND transaction_id IN "+
			"(SELECT id FROM financial.transactions WHERE tenant_id = ? LIMIT 5)",
		tenantID, tenantID,
	)
	require.NoError(t, result.Error)
	corruptedCount := countLedgerRowsForTenant(t, db, tenantID)
	assert.Less(t, corruptedCount, initialCount, "row count should be lower after corruption")
	t.Logf("row count after corruption: %d", corruptedCount)

	// Run rebuild.
	rebuildSvc := buildRebuildService(t, db)
	rebuildResult, err := rebuildSvc.RebuildForTenant(context.Background(), tenantID)
	require.NoError(t, err)
	require.NotNil(t, rebuildResult)

	t.Logf("rebuild result: deleted=%d replayed=%d created=%d errors=%d",
		rebuildResult.LedgerRowsDeleted, rebuildResult.TransactionsReplayed,
		rebuildResult.LedgerRowsCreated, len(rebuildResult.Errors))

	// After rebuild the count must match the initial projection.
	restoredCount := countLedgerRowsForTenant(t, db, tenantID)
	assert.Equal(t, initialCount, restoredCount, "rebuild should restore original row count")
	assert.Equal(t, int64(10), rebuildResult.TransactionsReplayed)
	assert.Empty(t, rebuildResult.Errors)
}

// ---------------------------------------------------------------------------
// Test: Rebuild is idempotent (no duplicates on re-run)
// ---------------------------------------------------------------------------

// TestLedgerRebuild_Idempotent verifies that running RebuildForTenant twice
// produces the same ledger row count and no duplicate entries.
func TestLedgerRebuild_Idempotent(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Seed 5 transactions.
	txns := seedTransactions(t, db, tenantID, createdBy, 5)
	require.Len(t, txns, 5)

	defer func() {
		for _, tx := range txns {
			dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
			dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
			dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
		}
		dbExec(db, "DELETE FROM messaging.event_inbox WHERE tenant_id = ?", tenantID)
	}()

	rebuildSvc := buildRebuildService(t, db)

	// First rebuild (from empty ledger).
	result1, err := rebuildSvc.RebuildForTenant(context.Background(), tenantID)
	require.NoError(t, err)
	require.NotNil(t, result1)
	count1 := countLedgerRowsForTenant(t, db, tenantID)
	t.Logf("after first rebuild: %d rows", count1)

	// Second rebuild (should produce identical result — no duplicates).
	result2, err := rebuildSvc.RebuildForTenant(context.Background(), tenantID)
	require.NoError(t, err)
	require.NotNil(t, result2)
	count2 := countLedgerRowsForTenant(t, db, tenantID)
	t.Logf("after second rebuild: %d rows", count2)

	assert.Equal(t, count1, count2, "idempotent rebuild must not create duplicate rows")
	assert.Empty(t, result2.Errors, "no errors on re-run")

	// Verify no duplicate (transaction_id, leg_index) pairs.
	var dupCount int64
	err = dbQueryRow(db, `
		SELECT COUNT(*) FROM (
			SELECT transaction_id, leg_index, COUNT(*) as cnt
			FROM financial.ledger_entries
			WHERE tenant_id = ?
			  AND transaction_id IS NOT NULL
			GROUP BY transaction_id, leg_index
			HAVING COUNT(*) > 1
		) AS dups
	`, tenantID).Scan(&dupCount)
	require.NoError(t, err)
	assert.Equal(t, int64(0), dupCount, "no duplicate (transaction_id, leg_index) pairs after re-run")
}

// ---------------------------------------------------------------------------
// Test: pgx discriminator — RebuildForTenant runs with a nil GORM *db
// ---------------------------------------------------------------------------

// TestLedgerRebuild_NilGormDB_UsesPgx proves the rebuild path is fully pgx: the
// LedgerRebuildService is constructed with a nil GORM *sql.DB and RebuildForTenant
// still deletes + replays correctly. A regressed GORM rebuild (s.db.Transaction)
// would nil-panic here.
func TestLedgerRebuild_NilGormDB_UsesPgx(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	// Seed 6 transactions (seeding still needs a real db — the DISCRIMINATOR is
	// on the rebuild service's db, not the harness's).
	txns := seedTransactions(t, db, tenantID, createdBy, 6)
	require.Len(t, txns, 6)

	defer func() {
		for _, tx := range txns {
			dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
			dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
			dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
		}
		dbExec(db, "DELETE FROM messaging.event_inbox WHERE tenant_id = ?", tenantID)
	}()

	// Project once so there are pre-existing legs for the rebuild to delete.
	projector := buildLedgerProjector(t, db)
	for _, tx := range txns {
		event := financialDomain.NewTransactionCreatedEvent(tx, createdBy)
		require.NoError(t, projector.Handle(context.Background(), event))
	}
	preCount := countLedgerRowsForTenant(t, db, tenantID)
	require.Greater(t, preCount, int64(0))

	// Build the rebuild service with NO gorm db — the pgx TxManager + ctx-only
	// ports are the only persistence path (a regression to GORM would fail to
	// construct, proving the driver-free rebuild).
	txRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ledgerPgx := ledgerRepo.(*financialRepos.LedgerRepository)
	txnPgx := txRepo.(*financialRepos.TransactionRepository)
	rebuildSvc := financialSvc.NewLedgerRebuildService(txRepo, buildLedgerProjector(t, db), &noopLogger{}).
		WithLedgerPgx(ledgerPgx).
		WithTransactionPgx(txnPgx).
		WithTxManager(database.NewPgxTxManager(sharedPilotPool))

	result, err := rebuildSvc.RebuildForTenant(context.Background(), tenantID)
	require.NoError(t, err, "pgx rebuild must succeed on the TxManager + ctx-only ports")
	require.NotNil(t, result)

	assert.Equal(t, preCount, result.LedgerRowsDeleted, "must delete the pre-existing projected legs")
	assert.Equal(t, int64(6), result.TransactionsReplayed)
	assert.Empty(t, result.Errors)
	assert.Equal(t, preCount, countLedgerRowsForTenant(t, db, tenantID), "rebuild restores the original leg count")
}

// ---------------------------------------------------------------------------
// Verify inline outbox event wiring used by seedTransactions
// ---------------------------------------------------------------------------

// TestLedgerRebuild_OutboxStore_IsSeeded is a guard that confirms seedTransactions
// produces outbox events (confirming the transaction service is correctly configured).
func TestLedgerRebuild_OutboxStore_IsSeeded(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()

	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	_ = outboxStore // referenced to confirm the import compiles

	txns := seedTransactions(t, db, tenantID, createdBy, 2)

	defer func() {
		for _, tx := range txns {
			dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
			dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
		}
	}()

	var count int64
	err := dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ANY(?) AND event_type = 'transaction.created'",
		[]string{txns[0].ID.String(), txns[1].ID.String()},
	).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count, "seedTransactions must create one outbox event per transaction")

	_ = time.Now() // suppress unused import warning
}

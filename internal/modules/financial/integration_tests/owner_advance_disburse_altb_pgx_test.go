//go:build integration

package integration_tests

// Integration tests for the Phase B (Bundle 5b-5d) pgx flip of
// OwnerAdvanceService.approveAndDisburseAltB. The Alt-B disburse unit-of-work now
// runs on the pgx pilot pool (database.RunInTenantTx over sharedPilotPool):
// the advance load + owner-account guard stay as reads, the agency account is
// ensured via the pgx writer's GetOrCreateOnTx, the disbursement Transaction is
// created via CreateTransactionOnTx, the advance aggregate is persisted via
// UpdateOnTx, and domain events are written via outbox.SaveEventOnTx.
//
// This is a LOWER-risk flip: it does NOT project inline and writes NO account
// balances. The disbursement Transaction's paired ledger legs materialise
// ASYNCHRONOUSLY via the projector's Handle path (still GORM, out of scope), so
// after this method returns there must be ZERO ledger entries for the created
// transaction — the no-sync-legs invariant these tests pin.
//
// Run with: make test-integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ---------------------------------------------------------------------------
// PARITY: pgx disburse creates exactly one transaction, links it, ensures the
// agency account, commits the advance event — and writes NO ledger legs synchronously.
// ---------------------------------------------------------------------------

func TestOwnerAdvanceDisburseAltB_Pgx_Parity(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	advance, cleanup := createAndSeedAdvance(t, tenantID, ownerID, actorID)
	defer cleanup()
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)

	svc, _ := buildOwnerAdvanceServiceAltB(t)
	result, err := svc.ApproveAndDisburse(context.Background(), advance.ID, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Status → disbursed.
	assert.Equal(t, financialDomain.AdvanceDisbursed, result.Status, "advance must be disbursed")

	// Exactly one owner_advance transaction row with the disburse category.
	var txCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE source_id = ?", advance.ID).Scan(&txCount)
	assert.Equal(t, int64(1), txCount, "pgx path must create exactly one financial.transactions row")

	var txID, category, txType string
	dbQueryRow(db, "SELECT id, category, transaction_type FROM financial.transactions WHERE source_id = ?", advance.ID).Scan(&txID, &category, &txType)
	require.NotEmpty(t, txID, "transaction id must be non-empty")
	assert.Equal(t, string(financialDomain.CategoryOwnerAdvanceDisburse), category,
		"transaction must carry the owner_advance_disbursement category")
	assert.Equal(t, "owner_advance", txType, "transaction_type must be owner_advance")

	// DisbursementTransactionID references the created Transaction (P4.5).
	require.NotNil(t, result.DisbursementTransactionID, "DisbursementTransactionID must be set")
	assert.Equal(t, txID, result.DisbursementTransactionID.String(),
		"DisbursementTransactionID must equal the created Transaction.ID")

	// NO ledger entries written synchronously — the legs are async (projector Handle).
	var ledgerCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.ledger_entries WHERE transaction_id = ?", txID).Scan(&ledgerCount)
	assert.Equal(t, int64(0), ledgerCount,
		"disburse must NOT project inline — ledger legs materialise asynchronously")

	// Agency account was ensured (GetOrCreate).
	var agencyCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.agency_accounts WHERE tenant_id = ?", tenantID).Scan(&agencyCount)
	assert.GreaterOrEqual(t, agencyCount, int64(1), "agency account must exist after GetOrCreateOnTx")

	// The advance disbursed event was committed to the outbox in the same pgx tx.
	var advEventCount int64
	dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ? AND event_type = 'owner_advance.disbursed'",
		advance.ID,
	).Scan(&advEventCount)
	assert.GreaterOrEqual(t, advEventCount, int64(1),
		"pgx path must commit the owner_advance.disbursed outbox event in the same DB transaction")
}

// ---------------------------------------------------------------------------
// GUARD / idempotency: re-disbursing a non-pending (already disbursed) advance is
// rejected by advance.Approve's invalid_transition guard; the second call must
// error and must NOT create a second transaction row.
// ---------------------------------------------------------------------------

func TestOwnerAdvanceDisburseAltB_Pgx_ReApprove_Rejected(t *testing.T) {
	db := openTransactionTestDB(t)
	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	advance, cleanup := createAndSeedAdvance(t, tenantID, ownerID, actorID)
	defer cleanup()
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id IN (SELECT id FROM financial.transactions WHERE source_id = ?)", advance.ID)

	svc, _ := buildOwnerAdvanceServiceAltB(t)

	// First disburse succeeds.
	_, err := svc.ApproveAndDisburse(context.Background(), advance.ID, tenantID, actorID)
	require.NoError(t, err)

	// Second call: advance is now disbursed, so advance.Approve's guard rejects it.
	_, err = svc.ApproveAndDisburse(context.Background(), advance.ID, tenantID, actorID)
	require.Error(t, err, "re-disbursing a non-pending advance must be rejected by the Approve guard")

	// The guard runs before any transaction is created, so still exactly one row.
	var txCount int64
	dbQueryRow(db, "SELECT COUNT(*) FROM financial.transactions WHERE source_id = ?", advance.ID).Scan(&txCount)
	assert.Equal(t, int64(1), txCount, "the rejected re-disburse must NOT create a second transaction row")
}

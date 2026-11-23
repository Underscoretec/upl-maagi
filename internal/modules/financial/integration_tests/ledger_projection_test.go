//go:build integration

package integration_tests

// Integration tests for the LedgerProjector (Phase P3).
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
	"database/sql"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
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
// Test helpers
// ---------------------------------------------------------------------------

func buildLedgerProjector(t *testing.T, db *sql.DB) *financialEvents.LedgerProjector {
	t.Helper()
	// The async Handle path now writes on a tenant-scoped pgx tx opened from the
	// pilot pool (Phase B — projector Handle flip), so build the concrete repos
	// against sharedPilotPool, wire the pgx tx-writers + identity repos, and give
	// the projector the pilot pool. Without WithPilotPool, Handle's RunInTenantTx
	// would fail with a nil-pool error.
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	inboxStore := inbox.NewInboxStorePgx(sharedPilotPool)
	logger := &noopLogger{}
	projector := financialEvents.NewLedgerProjector(ledgerRepo, inboxStore, logger)
	// Identity repos on the pilot pool (matching the production factory wiring):
	// resolveAccountIDs reads GetByOwnerID / GetByTenantID etc. through the SQLC
	// path, each opening its own RunInTenantTx scoped to the EXPLICIT tenantID
	// argument — so cross-tenant resolution is fenced by RLS, deterministically.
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
	projector.WithPilotPool(sharedPilotPool)
	return projector
}

// buildTransactionServiceForProjection creates a minimal TransactionService for
// testing the projection pipeline.
func buildTransactionServiceForProjection(t *testing.T, db *sql.DB) *financialSvc.TransactionService {
	t.Helper()
	// The async CreateTransaction write path runs on pgx (Phase B — Bundle 5b-1),
	// so build the concrete repo against sharedPilotPool and wire it as the
	// TransactionPgxWriter + pilot pool.
	txRepo := financialRepos.NewTransactionRepository(sharedPilotPool)
	commRepo := financialRepos.NewCommissionRepository(sharedPilotPool)
	payRepo := financialRepos.NewPaymentRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)
	logger := &noopLogger{}
	cfg := financialSvc.TransactionConfig{
		DefaultCommissionRate: 0,
		CommissionDueDays:     30,
		AutoApproveThreshold:  0,
		RequireApprovalAbove:  0,
		MaxCommissionRate:     100,
		EnableAutoCalculation: false,
	}
	svc := financialSvc.NewTransactionService(txRepo, commRepo, payRepo, &noopEventBus{}, logger, cfg, outboxStore)
	writer, ok := txRepo.(financialSvc.TransactionPgxWriter)
	require.True(t, ok, "TransactionRepository must implement TransactionPgxWriter")
	svc.WithTransactionPgxWriter(writer).WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	return svc
}

// makeProjTxRequest is a helper for building a CreateTransactionRequest.
func makeProjTxRequest(tenantID, createdBy sharedDomain.ID, category financialDomain.FinancialMovementCategory) financialSvc.CreateTransactionRequest {
	return financialSvc.CreateTransactionRequest{
		TransactionType: "owner_disbursement",
		Category:        category,
		Description:     "Projection integration test",
		Amount:          sharedDomain.Money{Amount: 100_000, Currency: "XOF"},
		ClientID:        sharedDomain.NewID(),
		ClientName:      "Integration Owner",
		AgentID:         sharedDomain.NewID(),
		AgentName:       "Integration Agent",
		PropertyID:      sharedDomain.NewID(),
		PropertyTitle:   "Integration Property",
	}
}

// countLedgerEntriesForTx returns the number of ledger entries linked to txID.
func countLedgerEntriesForTx(t *testing.T, db *sql.DB, txID sharedDomain.ID) int64 {
	t.Helper()
	var count int64
	err := dbQueryRow(db,
		"SELECT COUNT(*) FROM financial.ledger_entries WHERE transaction_id = ?",
		txID,
	).Scan(&count)
	require.NoError(t, err)
	return count
}

// ---------------------------------------------------------------------------
// Test: CreateTransaction → outbox row committed in same DB tx (P2 coverage)
// ---------------------------------------------------------------------------

func TestLedgerProjection_TransactionAndOutboxSameDBTx(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionServiceForProjection(t, db)

	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	createdBy := sharedDomain.NewID()

	tx, err := svc.CreateTransaction(context.Background(),
		makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout),
		tenantID, createdBy)
	require.NoError(t, err)
	require.NotNil(t, tx)

	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)

	var outboxCount int64
	err = dbQueryRow(db,
		"SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id = ? AND event_type = 'transaction.created'",
		tx.ID,
	).Scan(&outboxCount)
	require.NoError(t, err)
	assert.Equal(t, int64(1), outboxCount, "exactly 1 transaction.created outbox event must be committed in same tx")
}

// ---------------------------------------------------------------------------
// Test: Projector produces LedgerEntries for owner_period_payout
// ---------------------------------------------------------------------------

func TestLedgerProjection_OwnerPeriodPayout_ProducesEntries(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionServiceForProjection(t, db)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	createdBy := sharedDomain.NewID()

	tx, err := svc.CreateTransaction(context.Background(),
		makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout),
		tenantID, createdBy)
	require.NoError(t, err)

	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_inbox WHERE message_id IN (SELECT id::text FROM messaging.event_outbox WHERE aggregate_id = ?)", tx.ID)

	// Construct the domain event from the transaction
	event := financialDomain.NewTransactionCreatedEvent(tx, createdBy)

	// Invoke projector
	err = projector.Handle(context.Background(), event)
	require.NoError(t, err)

	// Assert 2 LedgerEntry rows with correct transaction_id and leg_index
	count := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(2), count, "owner_period_payout must produce 2 ledger entries")

	type legEntry struct {
		TransactionID string
		LegIndex      *int16
	}
	var entries []legEntry
	entryRows, err := dbQuery(db,
		"SELECT transaction_id, leg_index FROM financial.ledger_entries WHERE transaction_id = ? ORDER BY leg_index",
		tx.ID,
	)
	require.NoError(t, err)
	defer entryRows.Close()
	for entryRows.Next() {
		var e legEntry
		require.NoError(t, entryRows.Scan(&e.TransactionID, &e.LegIndex))
		entries = append(entries, e)
	}
	require.NoError(t, entryRows.Err())

	require.Len(t, entries, 2)
	require.NotNil(t, entries[0].LegIndex)
	require.NotNil(t, entries[1].LegIndex)
	assert.Equal(t, int16(0), *entries[0].LegIndex, "first entry must have leg_index = 0")
	assert.Equal(t, int16(1), *entries[1].LegIndex, "second entry must have leg_index = 1")
}

// ---------------------------------------------------------------------------
// Test: Projector is idempotent — calling Handle twice produces same entries
// ---------------------------------------------------------------------------

func TestLedgerProjection_Idempotency_HandleTwiceSameEntries(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionServiceForProjection(t, db)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	createdBy := sharedDomain.NewID()

	tx, err := svc.CreateTransaction(context.Background(),
		makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout),
		tenantID, createdBy)
	require.NoError(t, err)

	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_inbox WHERE message_id IN (SELECT id::text FROM messaging.event_outbox WHERE aggregate_id = ?)", tx.ID)

	event := financialDomain.NewTransactionCreatedEvent(tx, createdBy)

	// First invocation — should insert 2 entries
	err = projector.Handle(context.Background(), event)
	require.NoError(t, err)

	countAfterFirst := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(2), countAfterFirst)

	// Second invocation with the SAME event — inbox dedup prevents re-processing
	err = projector.Handle(context.Background(), event)
	require.NoError(t, err, "second Handle call must not error (inbox dedup)")

	countAfterSecond := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(2), countAfterSecond, "no additional entries after second Handle call")
}

// ---------------------------------------------------------------------------
// Test: ProjectInline inserts entries within the caller's tx (sync mode)
// ---------------------------------------------------------------------------

func TestLedgerProjection_ProjectInline_SyncMode(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	createdBy := sharedDomain.NewID()
	propertyID := sharedDomain.NewID()

	// Build a Transaction object in memory (no DB write yet)
	tx := &financialDomain.Transaction{
		AggregateRoot:   sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Category:        financialDomain.CategoryOwnerPeriodPayout,
		Amount:          sharedDomain.Money{Amount: 250_000, Currency: "XOF"},
		PropertyID:      propertyID,
		Description:     "Inline projection test",
		TransactionDate: time.Now().UTC(),
	}

	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)

	// Call ProjectInlineOnTx inside a tenant-scoped pgx transaction opened from
	// the pilot pool (the GORM ProjectInline path was removed in the Phase B
	// projector GORM-body deletion; the pgx OnTx twin is the sole sync path).
	var projectionErr error
	dbErr := database.RunInTenantTx(context.Background(), sharedPilotPool, tenantID.String(), "", func(txCtx context.Context, pgxTx pgx.Tx) error {
		projectionErr = projector.ProjectInlineOnTx(txCtx, pgxTx, tx)
		return projectionErr
	})
	require.NoError(t, dbErr)
	require.NoError(t, projectionErr)

	// After commit, entries must be visible
	count := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(2), count, "ProjectInline must write 2 entries for owner_period_payout")
}

// NOTE: The former TestLedgerProjection_StubCategory_ErrorReturnedForDLQ was
// removed. It asserted that an unimplemented ("stub") category made
// projector.Handle return `category_projection_not_implemented` so the event
// went to the DLQ. As of P4 Wave 3 that contract is gone: previously-stubbed
// categories (e.g. owner_advance_recoupment) are now fully implemented, and
// genuinely unmapped categories degrade gracefully (no ledger entries, no
// error) rather than erroring. The error string no longer exists in the
// projector, and owner_advance_recoupment projection is covered by
// TestLedgerProjector_OwnerAdvanceRecoupment_TwoLegs (unit test). The real DLQ
// mechanism is still covered by projector_dlq_test.go.

// ---------------------------------------------------------------------------
// Test: rent_collection → 3 ledger entries
// ---------------------------------------------------------------------------

func TestLedgerProjection_RentCollection_ThreeEntries(t *testing.T) {
	db := openTransactionTestDB(t)
	svc := buildTransactionServiceForProjection(t, db)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID) // agency_accounts FK -> tenant.organizations
	createdBy := sharedDomain.NewID()

	req := makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryRentCollection)
	req.TransactionType = "rent_payment"
	tx, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)

	defer dbExec(db, "DELETE FROM financial.transactions WHERE id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_outbox WHERE aggregate_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM financial.ledger_entries WHERE transaction_id = ?", tx.ID)
	defer dbExec(db, "DELETE FROM messaging.event_inbox WHERE message_id IN (SELECT id::text FROM messaging.event_outbox WHERE aggregate_id = ?)", tx.ID)

	event := financialDomain.NewTransactionCreatedEvent(tx, createdBy)
	err = projector.Handle(context.Background(), event)
	require.NoError(t, err)

	count := countLedgerEntriesForTx(t, db, tx.ID)
	assert.Equal(t, int64(4), count, "rent_collection must produce 4 ledger entries (renter charge + renter payment + owner credit + agency commission credit) — Gap D legacy parity")

	// Verify leg_index values 0, 1, 2 are present
	var legIndexes []int16
	legRows, err := dbQuery(db,
		"SELECT leg_index FROM financial.ledger_entries WHERE transaction_id = ? ORDER BY leg_index",
		tx.ID,
	)
	require.NoError(t, err)
	defer legRows.Close()
	for legRows.Next() {
		var li int16
		require.NoError(t, legRows.Scan(&li))
		legIndexes = append(legIndexes, li)
	}
	require.NoError(t, legRows.Err())
	assert.Equal(t, []int16{0, 1, 2, 3}, legIndexes)
}

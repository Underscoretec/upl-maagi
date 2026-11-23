//go:build integration

package integration_tests

// Integration tests for the async LedgerProjector.Handle path AFTER it was
// flipped from GORM (RunInBackgroundRLSContext + insertEntries) to pgx
// (database.RunInTenantTx + insertEntriesOnTx). Handle is the ONLY asynchronous
// financial writer (many outbox workers, redelivery, cross-tenant RLS), so these
// tests exercise the four highest-risk properties of the flip:
//
//   - Parity: the pgx Handle path writes the same legs + moves the same balances
//     the pre-flip GORM path did (leg count, entry types, amount signs, running
//     balances, sorted persistence) — for a resolving category (owner_period_payout)
//     and a non-resolving one (sales_commission → placeholder ids, no balance move).
//   - Idempotency / re-delivery: the inbox dedups a re-delivered event (zero net
//     effect); and a transaction already projected inline via ProjectInlineOnTx
//     replays through Handle without duplicate legs (PostEntriesOnTx SAVEPOINT skip).
//   - Concurrency (KCRA): two workers projecting distinct events that touch the
//     SAME accounts serialize on the FOR-UPDATE row lock — final balance == serial
//     sum, no lost update, no deadlock.
//   - Cross-tenant RLS negative (headline): a tenant-A projection writes ONLY
//     tenant-A rows and cannot resolve or touch tenant-B accounts/balances under
//     tenant-A's GUC.
//
// PRODUCTION FIDELITY: in production the outbox stores json.Marshal(event) (the
// FULL struct) and the outbox processor rehydrates it into a generic Payload map
// before publishing; Handle then marshals GetPayload() and unmarshals it into a
// TransactionCreatedEvent — so client_id / metadata / commission_amount all reach
// the projector and resolution can run. buildDeliverableTxEvent reproduces that
// round-trip; without it the sparse Payload map NewTransactionCreatedEvent seeds
// would drop client_id and resolution would never move balances.
//
// Run with:
//
//	make test-integration
//
// or:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/...

import (
	"context"
	"database/sql"
	"encoding/json"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// projLegRow is a lightweight read-model of a ledger_entries row for assertions.
// amount / balance are JSONB Money columns; the ->>'amount' extract yields the
// signed minor-unit value the projector wrote.
type projLegRow struct {
	LegIndex    int16
	AccountType string
	EntryType   string
	AccountID   string
	TenantID    string
	Amount      int64
	Balance     int64
}

func readLegsForTx(t *testing.T, db *sql.DB, txID sharedDomain.ID) []projLegRow {
	t.Helper()
	var rows []projLegRow
	sqlRows, err := dbQuery(db,
		`SELECT leg_index,
		        account_type,
		        entry_type,
		        account_id::text        AS account_id,
		        tenant_id::text         AS tenant_id,
		        (amount->>'amount')::bigint  AS amount,
		        (balance->>'amount')::bigint AS balance
		 FROM financial.ledger_entries
		 WHERE transaction_id = ?
		 ORDER BY leg_index`, txID,
	)
	require.NoError(t, err)
	defer sqlRows.Close()
	for sqlRows.Next() {
		var r projLegRow
		require.NoError(t, sqlRows.Scan(&r.LegIndex, &r.AccountType, &r.EntryType, &r.AccountID, &r.TenantID, &r.Amount, &r.Balance))
		rows = append(rows, r)
	}
	require.NoError(t, sqlRows.Err())
	return rows
}

// buildDeliverableTxEvent constructs the event exactly as the outbox processor
// delivers it: the full struct marshaled into a generic Payload map. Deliver the
// returned event to projector.Handle. Re-use the SAME returned value across
// multiple Handle calls to test inbox dedup (stable EventID).
func buildDeliverableTxEvent(t *testing.T, tx *financialDomain.Transaction, createdBy sharedDomain.ID) financialDomain.TransactionCreatedEvent {
	t.Helper()
	ev := financialDomain.NewTransactionCreatedEvent(tx, createdBy)
	full, err := json.Marshal(ev)
	require.NoError(t, err)
	var payloadMap map[string]interface{}
	require.NoError(t, json.Unmarshal(full, &payloadMap))
	ev.Payload = payloadMap
	return ev
}

// createOwnerPayoutTx persists an owner_period_payout transaction whose ClientID
// is the owner's user id (so resolveOwnerPeriodPayoutAccounts can find the owner
// account) via the pgx write path. It does NOT project — the caller drives the
// projector explicitly.
func createOwnerPayoutTx(t *testing.T, db *sql.DB, tenantID, ownerUserID, createdBy sharedDomain.ID, amount int64) *financialDomain.Transaction {
	t.Helper()
	svc := buildTransactionServiceForProjection(t, db)
	req := makeProjTxRequest(tenantID, createdBy, financialDomain.CategoryOwnerPeriodPayout)
	req.TransactionType = "owner_payout"
	req.ClientID = ownerUserID
	req.Amount = sharedDomain.Money{Amount: amount, Currency: "XOF"}
	tx, err := svc.CreateTransaction(context.Background(), req, tenantID, createdBy)
	require.NoError(t, err)
	return tx
}

// ---------------------------------------------------------------------------
// PARITY — resolving category (owner_period_payout): 2 legs + balances move
// ---------------------------------------------------------------------------

func TestProjectorHandlePgx_Parity_OwnerPayout_MovesBalances(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	const initial = int64(500_000)
	const payout = int64(120_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, initial, "XOF")
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	tx := createOwnerPayoutTx(t, db, tenantID, ownerID, actorID, payout)
	ev := buildDeliverableTxEvent(t, tx, actorID)
	require.NoError(t, projector.Handle(context.Background(), ev))

	// Leg shape: owner payment + agency payment, both stored NEGATED (payout
	// leaves both balances), leg_index 0/1.
	legs := readLegsForTx(t, db, tx.ID)
	require.Len(t, legs, 2, "owner_period_payout must produce exactly 2 legs")
	assert.Equal(t, int16(0), legs[0].LegIndex)
	assert.Equal(t, int16(1), legs[1].LegIndex)
	assert.Equal(t, string(financialDomain.AccountTypeOwner), legs[0].AccountType)
	assert.Equal(t, string(financialDomain.AccountTypeAgency), legs[1].AccountType)
	assert.Equal(t, string(financialDomain.LedgerEntryTypePayment), legs[0].EntryType)
	assert.Equal(t, string(financialDomain.LedgerEntryTypePayment), legs[1].EntryType)
	// Payout amounts are negated (legacy sign convention).
	assert.Equal(t, -payout, legs[0].Amount, "owner leg amount must be negated payout")
	assert.Equal(t, -payout, legs[1].Amount, "agency leg amount must be negated payout")

	// Running balances stamped on each entry = post-write account balance.
	assert.Equal(t, initial-payout, legs[0].Balance, "owner running balance")
	assert.Equal(t, agencyPre-payout, legs[1].Balance, "agency running balance")

	// Persisted account balances moved down by the payout (resolution succeeded).
	ownerAfter := readOwnerAccount(t, tenantID, acct.GetID())
	assert.Equal(t, initial-payout, ownerAfter.Balance.Amount, "owner account balance persisted")
	assert.Equal(t, agencyPre-payout, readAgencyBalance(t, tenantID), "agency account balance persisted")
}

// ---------------------------------------------------------------------------
// PARITY — non-resolving category (sales_commission): legs write, no balance move
// ---------------------------------------------------------------------------

func TestProjectorHandlePgx_Parity_NonResolvingCategory_PlaceholderNoBalance(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	defer cleanupPayoutTenant(t, tenantID, sharedDomain.NewID())

	svc := buildTransactionServiceForProjection(t, db)
	req := makeProjTxRequest(tenantID, actorID, financialDomain.CategorySalesCommission)
	req.TransactionType = "sales_commission"
	req.Amount = sharedDomain.Money{Amount: 90_000, Currency: "XOF"}
	tx, err := svc.CreateTransaction(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)

	ev := buildDeliverableTxEvent(t, tx, actorID)
	require.NoError(t, projector.Handle(context.Background(), ev))

	// sales_commission is not handled by resolveAccountIDs → placeholder account
	// ids (= transaction id), balances skipped. Both legs still write.
	legs := readLegsForTx(t, db, tx.ID)
	require.Len(t, legs, 2, "sales_commission must produce 2 legs")
	for _, leg := range legs {
		assert.Equal(t, tx.ID.String(), leg.AccountID, "unresolved leg keeps placeholder account id")
		assert.Equal(t, tenantID.String(), leg.TenantID, "leg is tenant-scoped")
	}
	// Agency balance untouched — resolution failed, no persistAccountBalances.
	assert.Equal(t, agencyPre, readAgencyBalance(t, tenantID), "no balance movement for a non-resolving category")
}

// ---------------------------------------------------------------------------
// IDEMPOTENCY — re-delivery of the SAME event: inbox dedup → zero net effect
// ---------------------------------------------------------------------------

func TestProjectorHandlePgx_Idempotency_Redelivery_ZeroNetEffect(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	const initial = int64(400_000)
	const payout = int64(75_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, initial, "XOF")
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	tx := createOwnerPayoutTx(t, db, tenantID, ownerID, actorID, payout)
	ev := buildDeliverableTxEvent(t, tx, actorID)

	// First delivery — moves balances once.
	require.NoError(t, projector.Handle(context.Background(), ev))
	assert.Equal(t, int64(2), countLedgerEntriesForTx(t, db, tx.ID))
	assert.Equal(t, initial-payout, readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount)
	assert.Equal(t, agencyPre-payout, readAgencyBalance(t, tenantID))

	// Re-delivery with the SAME event id — the inbox skips the callback entirely,
	// so no extra legs and NO second balance movement.
	require.NoError(t, projector.Handle(context.Background(), ev), "re-delivery must not error")
	assert.Equal(t, int64(2), countLedgerEntriesForTx(t, db, tx.ID), "no duplicate legs on re-delivery")
	assert.Equal(t, initial-payout, readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount, "owner balance unchanged on re-delivery")
	assert.Equal(t, agencyPre-payout, readAgencyBalance(t, tenantID), "agency balance unchanged on re-delivery")
}

// ---------------------------------------------------------------------------
// IDEMPOTENCY — inline (ProjectInlineOnTx) then async (Handle): no duplicate legs
// ---------------------------------------------------------------------------

func TestProjectorHandlePgx_InlineThenAsync_NoDuplicateLegs(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	const initial = int64(600_000)
	const payout = int64(50_000)

	seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, initial, "XOF")
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	tx := createOwnerPayoutTx(t, db, tenantID, ownerID, actorID, payout)

	// Inline projection on a pgx tx (sync-visibility path) writes the 2 legs.
	err := database.RunInTenantTx(context.Background(), sharedPilotPool, tenantID.String(), "",
		func(txCtx context.Context, tx2 pgx.Tx) error {
			return projector.ProjectInlineOnTx(txCtx, tx2, tx)
		})
	require.NoError(t, err)
	require.Equal(t, int64(2), countLedgerEntriesForTx(t, db, tx.ID), "inline projection writes 2 legs")

	// Async Handle for the SAME transaction — PostEntriesOnTx's per-leg SAVEPOINT
	// absorbs the (transaction_id, leg_index) unique-violation, so the ledger is
	// unchanged (no duplicate legs) and Handle returns cleanly.
	ev := buildDeliverableTxEvent(t, tx, actorID)
	require.NoError(t, projector.Handle(context.Background(), ev), "async replay of an inline-projected tx must not error")
	assert.Equal(t, int64(2), countLedgerEntriesForTx(t, db, tx.ID), "async replay must not duplicate the inline legs")
}

// ---------------------------------------------------------------------------
// CONCURRENCY (KCRA) — two workers, same accounts, distinct events: no lost update
// ---------------------------------------------------------------------------

func TestProjectorHandlePgx_Concurrency_SameAccounts_NoLostUpdate(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	const initial = int64(1_000_000)
	const payout = int64(100_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, initial, "XOF")
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	// Two DISTINCT transactions (distinct event ids, no inbox dedup) that both
	// touch the SAME owner + agency accounts.
	tx1 := createOwnerPayoutTx(t, db, tenantID, ownerID, actorID, payout)
	tx2 := createOwnerPayoutTx(t, db, tenantID, ownerID, actorID, payout)
	ev1 := buildDeliverableTxEvent(t, tx1, actorID)
	ev2 := buildDeliverableTxEvent(t, tx2, actorID)

	var wg sync.WaitGroup
	errs := make([]error, 2)
	wg.Add(2)
	go func() { defer wg.Done(); errs[0] = projector.Handle(context.Background(), ev1) }()
	go func() { defer wg.Done(); errs[1] = projector.Handle(context.Background(), ev2) }()
	wg.Wait()
	require.NoError(t, errs[0], "worker 1 must not deadlock/error")
	require.NoError(t, errs[1], "worker 2 must not deadlock/error")

	// Both projections applied — final balance == serial sum (no lost update).
	assert.Equal(t, initial-2*payout, readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount,
		"owner balance must reflect BOTH payouts (FOR-UPDATE serialized, no lost update)")
	assert.Equal(t, agencyPre-2*payout, readAgencyBalance(t, tenantID),
		"agency balance must reflect BOTH payouts")
	assert.Equal(t, int64(4), countLedgerEntriesForTx(t, db, tx1.ID)+countLedgerEntriesForTx(t, db, tx2.ID),
		"each transaction must contribute its 2 legs")
}

// ---------------------------------------------------------------------------
// CROSS-TENANT WRITE FENCE (headline) — tenant-A projection cannot touch tenant B
// ---------------------------------------------------------------------------
//
// TESTCONTAINER CAVEAT: this suite's pilot pool connects as a role that owns the
// financial tables, so Postgres does NOT enforce the tenant RLS policies here
// (RLS is skipped for table owners unless FORCE ROW LEVEL SECURITY + a non-owner
// role are in play — the production posture). Consequently the RLS-only reads
// (e.g. AgencyAccountRepository.GetByTenantID, which carries no tenant predicate
// and relies on app.current_tenant()) can cross tenants in-container. The true
// GUC-level RLS fence (a tenant-A RunInTenantTx cannot even SELECT a tenant-B
// row) MUST be validated on the populated dev DB in the live smoke, where FORCE
// RLS + the non-owner app role are active.
//
// What this test CAN and does prove in-container, independent of RLS:
//   - write-side tenant binding: every ledger row a tenant-A projection writes
//     carries tenant_id = A (the pgx tx GUC + the entry's tenant), and
//   - the account WRITE fence: the row-locked balance fetch/update is explicitly
//     (id, tenant_id)-scoped, so a tenant-A projection can NEVER read-modify-write
//     a tenant-B account — it fails closed, leaving tenant B's owner untouched
//     even when resolution (RLS-only) leaks the tenant-B account id in-container.
func TestProjectorHandlePgx_CrossTenant_WriteFence(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	// Two independent tenants, each with an owner + agency account. owner_id
	// values are globally-unique random UUIDs, so owner resolution/lookup by
	// owner id is unambiguous across tenants even without RLS.
	tenantA := sharedDomain.NewID()
	ownerA := sharedDomain.NewID()
	tenantB := sharedDomain.NewID()
	ownerB := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	const initA = int64(500_000)
	const initB = int64(900_000)
	const payout = int64(100_000)

	seedAgencyAccountForTenant(t, tenantA, actorID, "XOF")
	acctA := seedOwnerAccountWithBalance(t, tenantA, ownerA, actorID, initA, "XOF")
	seedAgencyAccountForTenant(t, tenantB, actorID, "XOF")
	acctB := seedOwnerAccountWithBalance(t, tenantB, ownerB, actorID, initB, "XOF")
	defer cleanupPayoutTenant(t, tenantA, ownerA)
	defer cleanupPayoutTenant(t, tenantB, ownerB)

	// (1) Legitimate tenant-A payout: writes only tenant-A legs; tenant-B owner
	// (looked up by its unique account id) is untouched.
	txA := createOwnerPayoutTx(t, db, tenantA, ownerA, actorID, payout)
	require.NoError(t, projector.Handle(context.Background(), buildDeliverableTxEvent(t, txA, actorID)))

	legsA := readLegsForTx(t, db, txA.ID)
	require.Len(t, legsA, 2)
	for _, leg := range legsA {
		assert.Equal(t, tenantA.String(), leg.TenantID, "tenant-A projection must stamp tenant_id = A on every leg")
	}
	assert.Equal(t, initA-payout, readOwnerAccount(t, tenantA, acctA.GetID()).Balance.Amount, "tenant-A owner moved")
	assert.Equal(t, initB, readOwnerAccount(t, tenantB, acctB.GetID()).Balance.Amount, "tenant-B owner untouched by tenant-A projection")

	// (2) Cross-tenant negative: a tenant-A transaction whose ClientID is tenant-B's
	// owner user id. The write path's row-locked balance fetch is explicitly
	// (id, tenant_id)-scoped, so under tenant A it cannot fetch/update tenant B's
	// owner account — the projection fails closed. (In production the RLS fence
	// blocks it one step earlier, at resolution.) Either way tenant B stays intact.
	txCross := createOwnerPayoutTx(t, db, tenantA, ownerB /* tenant-B owner! */, actorID, payout)
	crossErr := projector.Handle(context.Background(), buildDeliverableTxEvent(t, txCross, actorID))
	_ = crossErr // fail-closed (error) or resolve-to-nothing (nil) — both are acceptable; the invariant below is what matters.

	// HEADLINE: tenant B's owner account is untouched by the cross-tenant attempt,
	// and tenant A's owner is unchanged from step (1) (this tx moved no balance).
	assert.Equal(t, initB, readOwnerAccount(t, tenantB, acctB.GetID()).Balance.Amount, "tenant-B owner still untouched after cross-tenant attempt")
	assert.Equal(t, initA-payout, readOwnerAccount(t, tenantA, acctA.GetID()).Balance.Amount, "cross-tenant attempt moved no tenant-A balance either")
}

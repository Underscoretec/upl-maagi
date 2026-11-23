//go:build integration

package integration_tests

// Integration regression test for the KCRA production defect: Σ
// financial.owner_accounts.balance drifted massively negative against Σ owner
// ledger legs (+145,451,797 vs. -268,585,727) because
// LedgerService.applyRentCollectionSplit's owner-balance maintenance did not
// accumulate across multiple rent_income legs posted for the same owner
// within one ambient transaction — exactly the shape of a bulk invoice-first
// rent-collection import, which holds one whole-job tx open across many
// PostRentCollectionSplit calls.
//
// Root cause: applyRentCollectionSplit used to read the owner account via
// OwnerAccountRepository.GetByID, which (getByIDSQLC) ALWAYS opens a brand
// new database.RunInTenantTx transaction regardless of any ambient tx already
// carried on ctx. A fresh RunInTenantTx transaction cannot see another,
// still-open transaction's uncommitted writes (ordinary MVCC), so every
// sibling call in the same ambient tx read the SAME pre-job balance and
// OVERWROTE the account instead of accumulating.
//
// Fix: applyRentCollectionSplit now reads via ownerAcctPgx.GetByIDForUpdate
// (enlists in ctx's ambient tx via database.InTenantTx) and, after the leg is
// posted, persists the LEDGER-DERIVED recompute
// (ledgerPgx.RecomputeOwnerBalanceFromLedger — Σ every ledger_entries row for
// this owner account) rather than an in-memory incremental Add(). This test
// drives three PostRentCollectionSplit calls for the SAME owner from inside
// ONE shared ambient transaction (via database.PgxTxManager.WithinTenantTx),
// reproducing the exact production shape, and asserts the final
// owner_accounts.balance equals the sum of all three legs — not just the
// last one.
//
// Run with:
//
//	go test -tags=integration ./internal/modules/financial/integration_tests/... -run OwnerRentIncomeAccumulation

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

func TestOwnerRentIncomeAccumulation_MultipleLegsInOneAmbientTx(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	db := openTransactionTestDB(t)

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Zero commission rate keeps this test focused on the owner leg only (no
	// agency account needed — applyRentCollectionSplit skips the agency leg
	// entirely when CommissionAmount is zero).
	ownerAcct := seedOwnerAccountWithCommission(t, db, tenantID, ownerID, actorID, 0.0, "XOF")
	cleanupOwnerAgencyLedgerFixtures(t, db, tenantID)

	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	outboxStore := outbox.NewOutboxStorePgx(sharedPilotPool)

	ledgerSvc := financialSvc.NewLedgerService(
		ledgerRepo, nil, ownerAcctRepo, nil, nil,
		&noopEventBus{}, &noopLogger{}, outboxStore,
	)
	txMgr := database.NewPgxTxManager(sharedPilotPool)
	ledgerSvc.WithTxManager(txMgr).
		WithOwnerAccountPgxWriter(ownerAcctRepo.(*financialRepos.OwnerAccountRepository)).
		WithLedgerPgxWriter(ledgerRepo.(*financialRepos.LedgerRepository))

	// Three rent_income legs for the SAME owner, posted from inside ONE
	// ambient transaction — mirrors the bulk invoice-first import's whole-job
	// tx wrapping many PostRentCollectionSplit calls for the same owner.
	legAmounts := []int64{405_000, 270_000, 180_000}
	var wantTotal int64

	err := txMgr.WithinTenantTx(context.Background(), tenantID.String(), func(txCtx context.Context) error {
		for _, amt := range legAmounts {
			wantTotal += amt
			allocID := sharedDomain.NewID()
			_, splitErr := ledgerSvc.PostRentCollectionSplit(txCtx, financialSvc.PostRentCollectionSplitRequest{
				OwnerAccountID:   ownerAcct.GetID(),
				OwnerAmount:      sharedDomain.NewMoneyFromMinorUnits(amt, "XOF"),
				CommissionAmount: sharedDomain.NewMoneyFromMinorUnits(0, "XOF"),
				OwnerSourceType:  "owner_rent_collection",
				SourceID:         &allocID,
				OccurredAt:       time.Now().UTC(),
			}, tenantID, actorID)
			if splitErr != nil {
				return splitErr
			}
		}
		return nil
	})
	require.NoError(t, err)

	// (a) owner_accounts.balance (the maintained cache) must equal the sum of
	// every leg, not just the last one.
	updatedOwner, err := ownerAcctRepo.GetByID(context.Background(), ownerAcct.GetID(), tenantID)
	require.NoError(t, err)
	assert.Equal(t, wantTotal, updatedOwner.Balance.Amount,
		"owner_accounts.balance must be the SUM of every rent_income leg posted in the same ambient tx, not just the last one (the KCRA non-accumulation defect)")

	// (b) the ledger itself must carry all three legs, and their own SUM must
	// match owner_accounts.balance exactly — i.e. the cache is a faithful
	// projection of the ledger, per the fix's design goal.
	var legCount int
	var ledgerSum int64
	require.NoError(t, dbQueryRow(db,
		`SELECT COUNT(*), COALESCE(SUM((amount->>'amount')::bigint), 0)
		 FROM financial.ledger_entries
		 WHERE tenant_id = ? AND account_type = 'owner' AND account_id = ?`,
		tenantID.String(), ownerAcct.GetID().String(),
	).Scan(&legCount, &ledgerSum))
	assert.Equal(t, len(legAmounts), legCount, "one owner leg per rent collection (zero commission ⇒ no agency leg)")
	assert.Equal(t, wantTotal, ledgerSum, "ledger legs must sum to the same total as owner_accounts.balance")
	assert.Equal(t, ledgerSum, updatedOwner.Balance.Amount,
		"owner_accounts.balance must exactly match Σ(ledger_entries) for this owner account")
}

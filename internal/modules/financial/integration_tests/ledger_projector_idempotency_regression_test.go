//go:build integration

package integration_tests

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// REGRESSION: an owner_period_payout transaction
// that is projected INLINE (ProjectInlineOnTx) and then ALSO delivered async via
// Handle re-apply the balance delta? Measures owner + agency before/after each
// pass. If afterAsync moves further than afterInline, the balance persist is not
// skip-aware and double-counts.
func TestProjectorHandle_InlineThenAsync_NoBalanceDoubleApply(t *testing.T) {
	db := openTransactionTestDB(t)
	projector := buildLedgerProjector(t, db)

	tenantID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	const initial = int64(500_000)
	const payout = int64(100_000)

	agencyPre := seedAgencyAccountForTenant(t, tenantID, actorID, "XOF")
	acct := seedOwnerAccountWithBalance(t, tenantID, ownerID, actorID, initial, "XOF")
	defer cleanupPayoutTenant(t, tenantID, ownerID)

	tx := createOwnerPayoutTx(t, db, tenantID, ownerID, actorID, payout)
	ev := buildDeliverableTxEvent(t, tx, actorID)
	ctx := context.Background()

	// (1) INLINE projection on a pgx tx (the projector-write half of the
	// postPayoutAltB inline path).
	require.NoError(t, database.RunInTenantTx(ctx, sharedPilotPool, tenantID.String(), "",
		func(txCtx context.Context, ptx pgx.Tx) error {
			return projector.ProjectInlineOnTx(txCtx, ptx, tx)
		}))
	ownerAfterInline := readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount
	agencyAfterInline := readAgencyBalance(t, tenantID)

	// (2) ASYNC Handle on the SAME event (first delivery — inbox does NOT dedup
	// against the inline call, which never touched the inbox).
	require.NoError(t, projector.Handle(ctx, ev))
	ownerAfterAsync := readOwnerAccount(t, tenantID, acct.GetID()).Balance.Amount
	agencyAfterAsync := readAgencyBalance(t, tenantID)

	t.Logf("OWNER : initial=%d afterInline=%d afterAsync=%d (delta each pass = %d expected)", initial, ownerAfterInline, ownerAfterAsync, payout)
	t.Logf("AGENCY: pre=%d afterInline=%d afterAsync=%d", agencyPre, agencyAfterInline, agencyAfterAsync)
	if ownerAfterAsync != ownerAfterInline || agencyAfterAsync != agencyAfterInline {
		t.Errorf("DOUBLE-APPLY: async Handle re-applied balances after inline projection (owner %d->%d, agency %d->%d)",
			ownerAfterInline, ownerAfterAsync, agencyAfterInline, agencyAfterAsync)
	}
}

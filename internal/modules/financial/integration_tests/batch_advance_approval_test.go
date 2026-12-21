//go:build integration

package integration_tests

// Advances prepared in a disbursement batch: approval commits agency funds without paying (the
// advance leaves with the owner's disbursement when the batch is sent), and no agency-funded
// advance is approved beyond the agency funds available.
//
// Run with: make test-integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// seedAgencyCommission gives the tenant agency funds: commission earned and kept.
func seedAgencyCommission(t *testing.T, tenantID, actorID sharedDomain.ID, amount int64) {
	t.Helper()
	db := openTransactionTestDB(t)
	_, err := db.Exec(`INSERT INTO financial.ledger_entries
		(tenant_id, created_by, updated_by, account_id, account_type, entry_type, category, description,
		 amount, balance, transaction_id, occurred_at, agency_bucket)
		SELECT $1, $2, $2, aa.id, 'agency', 'credit', 'commission', 'Commission',
		 jsonb_build_object('amount', $3::bigint, 'currency', 'XOF'), jsonb_build_object('amount', $3::bigint, 'currency', 'XOF'),
		 gen_random_uuid(), now(), 'commission'
		FROM financial.agency_accounts aa WHERE aa.tenant_id = $1`,
		tenantID.String(), actorID.String(), amount)
	require.NoError(t, err)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.ledger_entries WHERE tenant_id = ? AND account_type = 'agency' AND category = 'commission'", tenantID.String())
	})
}

func TestBatchAdvance_ApprovalCommitsAgencyFundsAndTheBatchPaysIt(t *testing.T) {
	ctx := financialSvc.WithAdvanceApprover(context.Background(), true)
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	seedAdvanceOwnerAccount(t, tenantID, ownerID, actorID)
	seedAgencyCommission(t, tenantID, actorID, 100_000)

	batches := financialRepos.NewDisbursementBatchRepository(sharedPilotPool)
	svc := buildAdvanceRegisterService(t).WithAgencyFundsGuard(batches)
	db := openTransactionTestDB(t)
	t.Cleanup(func() {
		dbExec(db, "DELETE FROM financial.payment_batch_rows WHERE tenant_id = ?", tenantID.String())
		dbExec(db, "DELETE FROM financial.payment_batches WHERE tenant_id = ?", tenantID.String())
	})

	inBatch, err := svc.Request(ctx, advanceRequest(ownerID, 80_000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	disbursementID := sharedDomain.NewID()
	draft := financialSvc.DisbursementBatchDraft{
		ID: sharedDomain.NewID(), TenantID: tenantID, Reference: "B20261207-01", CreatedBy: actorID,
		Rows: []financialSvc.DisbursementBatchDraftRow{{ID: sharedDomain.NewID(), OwnerID: ownerID, OwnerName: "Akpes",
			Currency: "XOF", Amount: 170_000, FromFunds: 90_000, Advance: 80_000, Method: "mobile_money"}},
	}
	require.NoError(t, batches.CreateBatch(ctx, draft))
	require.NoError(t, batches.SettleRow(ctx, tenantID, draft.Rows[0].ID, financialSvc.DisbursementBatchRowPrepared, &disbursementID, &inBatch.ID, ""))

	pending, err := batches.HasPendingBatchAdvance(ctx, tenantID, disbursementID)
	require.NoError(t, err)
	assert.True(t, pending, "the disbursement waits for its advance")

	_, err = svc.ApproveAndDisburse(context.Background(), inBatch.ID, tenantID, actorID)
	assert.Equal(t, "advance_approval_required", errCode(err), "a batch advance needs the agency owner, whatever its amount")
	approved, err := svc.ApproveAndDisburse(ctx, inBatch.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceApproved, approved.Status, "a batch advance is paid when the batch is sent")
	assert.Nil(t, approved.DisbursedAt)

	funds, err := batches.AgencyAdvanceFunds(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(80_000), funds.ApprovedUnpaid, "approval commits the agency funds")

	// 20,000 left: a 30,000 advance cannot be approved.
	other, err := svc.Request(ctx, advanceRequest(ownerID, 30_000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.ApproveAndDisburse(ctx, other.ID, tenantID, actorID)
	assert.Equal(t, "agency_funds_insufficient", errCode(err))
	stillRequested, err := svc.GetByID(ctx, other.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceRequested, stillRequested.Status)

	// The batch is sent: the advance is paid, and the disbursement may now go out.
	sent, err := svc.SendApproved(ctx, inBatch.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceDisbursed, sent.Status)
	assert.Equal(t, int64(80_000), sent.OutstandingAmount.Amount)
	assert.Empty(t, agencyBucketsFor(t, inBatch.ID), "an agency-funded advance posts nothing when paid")

	pending, err = batches.HasPendingBatchAdvance(ctx, tenantID, disbursementID)
	require.NoError(t, err)
	assert.False(t, pending)
	funds, err = batches.AgencyAdvanceFunds(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(80_000), funds.Outstanding)
	assert.Equal(t, int64(0), funds.ApprovedUnpaid)

	// A standalone advance inside what is left is approved and paid at once, as before.
	small, err := svc.Request(ctx, advanceRequest(ownerID, 20_000, financialDomain.AdvanceTerms{}), tenantID, actorID)
	require.NoError(t, err)
	paid, err := svc.ApproveAndDisburse(ctx, small.ID, tenantID, actorID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceDisbursed, paid.Status)
}

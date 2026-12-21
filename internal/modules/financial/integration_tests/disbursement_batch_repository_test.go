//go:build integration

package integration_tests

// Disbursement batches with a funding plan: the repository writes the batch and its rows, links
// each row to its disbursement and advance, and reads the batch's progress back from them. Also
// pins the agency funds available for advances.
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

func (f *fundsFixture) ownerAdvance(t *testing.T, principal, outstanding int64, status, funding string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := f.db.Exec(`INSERT INTO financial.owner_advances
		(id, tenant_id, owner_id, principal_amount, outstanding_amount, status, funding_source, reason, created_by, updated_by)
		VALUES ($1, $2, $3, jsonb_build_object('amount', $4::bigint, 'currency', 'XOF'),
		 jsonb_build_object('amount', $5::bigint, 'currency', 'XOF'), $6, $7, 'Disbursement batch integration test', $8, $8)`,
		id.String(), f.tenantID.String(), f.ownerID.String(), principal, outstanding, status, funding, f.actorID.String())
	require.NoError(t, err)
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM financial.owner_advances WHERE id = ?", id.String()) })
	return id
}

func TestDisbursementBatchRepository_ProgressFollowsDisbursementsAndAdvances(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	repo := financialRepos.NewDisbursementBatchRepository(sharedPilotPool)
	t.Cleanup(func() {
		dbExec(f.db, "DELETE FROM financial.payment_batch_rows WHERE tenant_id = ?", f.tenantID.String())
		dbExec(f.db, "DELETE FROM financial.payment_batches WHERE tenant_id = ?", f.tenantID.String())
	})

	draft := financialSvc.DisbursementBatchDraft{
		ID: sharedDomain.NewID(), TenantID: f.tenantID, Reference: "B20261207-01", Notes: "December", CreatedBy: f.actorID,
		Rows: []financialSvc.DisbursementBatchDraftRow{
			{ID: sharedDomain.NewID(), OwnerID: f.ownerID, OwnerName: "Aya Koné", Currency: "XOF", Amount: 504_000, FromFunds: 504_000, Method: "bank_transfer"},
			{ID: sharedDomain.NewID(), OwnerID: f.ownerID, OwnerName: "Jean-Marc Aney", Currency: "XOF", Amount: 400_000, FromFunds: 324_000, Advance: 76_000, Method: "mobile_money"},
			{ID: sharedDomain.NewID(), OwnerID: f.ownerID, OwnerName: "Refused", Currency: "XOF", Amount: 90_000, FromFunds: 90_000, Method: "cash"},
		},
	}
	require.NoError(t, repo.CreateBatch(ctx, draft))
	n, err := repo.CountBatchesSince(ctx, f.tenantID, fundsDay("2026-01-01"))
	require.NoError(t, err)
	assert.Equal(t, 1, n)

	sent := f.disbursement(t, 504_000, "2026-12-07", "confirmed", "confirmed_at", "2026-12-08")
	drafted := f.disbursement(t, 324_000, "2026-12-07", "draft", "", "")
	advance := f.ownerAdvance(t, 76_000, 76_000, "requested", "agency_funds")
	require.NoError(t, repo.SettleRow(ctx, f.tenantID, draft.Rows[0].ID, financialSvc.DisbursementBatchRowPrepared, &sent, nil, ""))
	require.NoError(t, repo.SettleRow(ctx, f.tenantID, draft.Rows[1].ID, financialSvc.DisbursementBatchRowPrepared, &drafted, &advance, ""))
	require.NoError(t, repo.SettleRow(ctx, f.tenantID, draft.Rows[2].ID, financialSvc.DisbursementBatchRowFailed, nil, nil, "insufficient_funds"))
	require.NoError(t, repo.SettleBatch(ctx, f.tenantID, draft.ID, 2, 1))

	raws, err := repo.ListBatches(ctx, f.tenantID, nil, 10)
	require.NoError(t, err)
	require.Len(t, raws, 1)
	raw := raws[0]
	assert.Equal(t, "B20261207-01", raw.Reference)
	assert.Equal(t, 3, raw.RowsTotal)
	assert.Equal(t, 1, raw.RowsFailed)
	assert.Equal(t, int64(828_000), raw.FromFundsTotal, "a failed row's amounts are left out")
	assert.Equal(t, int64(76_000), raw.AdvanceTotal)
	assert.Equal(t, 1, raw.RowsAwaitingApproval)
	assert.Equal(t, 1, raw.RowsPaid, "the confirmed disbursement with no advance is paid")
	assert.Equal(t, 1, raw.RowsSending)
	batch := financialSvc.BuildDisbursementBatch(raw)
	assert.Equal(t, financialSvc.DisbursementBatchAwaitingApproval, batch.Status)
	assert.True(t, batch.HasIssues)

	rows, err := repo.ListRows(ctx, f.tenantID, draft.ID)
	require.NoError(t, err)
	byName := map[string]financialSvc.DisbursementBatchRow{}
	for _, r := range rows {
		byName[r.OwnerName] = r
	}
	assert.Equal(t, "confirmed", byName["Aya Koné"].DisbursementStatus)
	assert.Equal(t, "requested", byName["Jean-Marc Aney"].AdvanceStatus)
	assert.Equal(t, int64(76_000), byName["Jean-Marc Aney"].Advance)
	assert.Equal(t, financialSvc.DisbursementBatchRowFailed, byName["Refused"].State)
	assert.Equal(t, "insufficient_funds", byName["Refused"].ErrorCode)

	// The agency owner rejects the advance: the batch no longer waits for approval.
	_, err = f.db.Exec(`UPDATE financial.owner_advances SET status = 'rejected' WHERE id = $1`, advance.String())
	require.NoError(t, err)
	raws, err = repo.ListBatches(ctx, f.tenantID, &draft.ID, 1)
	require.NoError(t, err)
	assert.Equal(t, financialSvc.DisbursementBatchSending, financialSvc.BuildDisbursementBatch(raws[0]).Status)
	assert.Equal(t, 1, raws[0].RowsAdvanceRejected)
	assert.Equal(t, 0, raws[0].RowsStopped, "the funds part of that row still goes ahead")
}

func TestDisbursementBatchRepository_AgencyAdvanceFunds(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	repo := financialRepos.NewDisbursementBatchRepository(sharedPilotPool)

	f.ownerAdvance(t, 300_000, 120_000, "partially_recouped", "agency_funds") // still owes 120,000
	f.ownerAdvance(t, 50_000, 50_000, "approved", "agency_funds")             // committed, not paid
	f.ownerAdvance(t, 75_000, 75_000, "requested", "agency_funds")            // not decided
	f.ownerAdvance(t, 999_000, 999_000, "disbursed", "trust")                 // trust-funded: not agency money

	got, err := repo.AgencyAdvanceFunds(ctx, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), got.Commission, "no agency commission legs in this tenant")
	assert.Equal(t, int64(120_000), got.Outstanding)
	assert.Equal(t, int64(50_000), got.ApprovedUnpaid)
	assert.Equal(t, int64(75_000), got.AwaitingApproval)
}

func TestDisbursementFunding_AndPayablesByStatus(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	batches := financialRepos.NewDisbursementBatchRepository(sharedPilotPool)
	t.Cleanup(func() {
		dbExec(f.db, "DELETE FROM financial.payment_batch_rows WHERE tenant_id = ?", f.tenantID.String())
		dbExec(f.db, "DELETE FROM financial.payment_batches WHERE tenant_id = ?", f.tenantID.String())
	})

	inBatch := f.disbursement(t, 90_000, "2026-12-07", "pending_signature", "", "")
	alone := f.disbursement(t, 70_000, "2026-12-07", "draft", "", "")
	f.disbursement(t, 80_000, "2026-12-01", "confirmed", "confirmed_at", "2026-12-02")
	advance := f.ownerAdvance(t, 50_000, 50_000, "approved", "agency_funds")
	draft := financialSvc.DisbursementBatchDraft{
		ID: sharedDomain.NewID(), TenantID: f.tenantID, Reference: "B20261207-04", CreatedBy: f.actorID,
		Rows: []financialSvc.DisbursementBatchDraftRow{{ID: sharedDomain.NewID(), OwnerID: f.ownerID, OwnerName: "Akpes",
			Currency: "XOF", Amount: 140_000, FromFunds: 90_000, Advance: 50_000, Method: "mobile_money"}},
	}
	require.NoError(t, batches.CreateBatch(ctx, draft))
	require.NoError(t, batches.SettleRow(ctx, f.tenantID, draft.Rows[0].ID, financialSvc.DisbursementBatchRowPrepared, &inBatch, &advance, ""))

	// Sending instructions name the account: the owner's default one for the method when the
	// disbursement has none.
	_, err := f.db.Exec(`INSERT INTO financial.party_accounts (tenant_id, created_by, updated_by, holder_type, holder_id, kind, is_primary, label)
		VALUES ($1, $2, $2, 'owner', $3, 'mobile_money', true, 'Orange Money ••78')`, f.tenantID.String(), f.actorID.String(), f.ownerID.String())
	require.NoError(t, err)
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM financial.party_accounts WHERE tenant_id = ?", f.tenantID.String()) })
	rows, err := batches.ListRows(ctx, f.tenantID, draft.ID)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "Orange Money ••78", rows[0].DestinationLabel)

	funding, err := batches.ForDisbursements(ctx, f.tenantID, []sharedDomain.ID{inBatch, alone})
	require.NoError(t, err)
	assert.Equal(t, financialSvc.DisbursementFunding{Source: "owner_funds", Advance: 50_000, AdvanceStatus: "approved",
		BatchID: funding[inBatch.String()].BatchID, BatchReference: "B20261207-04"}, funding[inBatch.String()])
	require.NotNil(t, funding[inBatch.String()].BatchID)
	assert.Equal(t, draft.ID.String(), *funding[inBatch.String()].BatchID)
	assert.Equal(t, financialSvc.DisbursementFunding{Source: "owner_funds"}, funding[alone.String()])

	payables, total, err := financialRepos.NewDisbursementRepository(sharedPilotPool).List(ctx, financialDomain.DisbursementFilters{
		Statuses: []financialDomain.DisbursementStatus{"draft", "pending_signature", "deposited"},
	}, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "the confirmed one has left: History, not Payables")
	assert.Len(t, payables, 2)
}

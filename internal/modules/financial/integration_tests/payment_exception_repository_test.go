//go:build integration

package integration_tests

// Approvals and exceptions: which advances and disbursements the queue lists, and who handles them.
//
// Run with: make test-integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestPaymentExceptionRepository_RecordsAndAssignments(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	repo := financialRepos.NewPaymentExceptionRepository(sharedPilotPool)
	t.Cleanup(func() {
		dbExec(f.db, "DELETE FROM financial.payment_exception_assignments WHERE tenant_id = ?", f.tenantID.String())
	})
	set := func(id sharedDomain.ID, sql string, args ...any) {
		_, err := f.db.Exec(sql, append([]any{id.String()}, args...)...)
		require.NoError(t, err)
	}

	noBank := f.disbursement(t, 100_000, "2026-12-01", "draft", "", "") // bank transfer, no bank details
	toSign := f.disbursement(t, 200_000, "2026-12-02", "pending_signature", "", "")
	set(toSign, `UPDATE financial.disbursement SET method = 'mobile_money', signature_requested_at = $2 WHERE id = $1`, fundsDay("2026-12-03"))
	mobileDraft := f.disbursement(t, 300_000, "2026-12-02", "draft", "", "")
	set(mobileDraft, `UPDATE financial.disbursement SET method = 'mobile_money' WHERE id = $1`)
	failed := f.disbursement(t, 400_000, "2026-11-20", "failed", "", "")
	set(failed, `UPDATE financial.disbursement SET failed_at = $2, failure_reason = 'Compte clôturé' WHERE id = $1`, fundsDay("2026-11-25"))
	oldFail := f.disbursement(t, 500_000, "2026-06-01", "failed", "", "")
	set(oldFail, `UPDATE financial.disbursement SET failed_at = $2 WHERE id = $1`, fundsDay("2026-06-02"))
	advance := f.ownerAdvance(t, 50_000, 50_000, "requested", "agency_funds")
	f.ownerAdvance(t, 60_000, 60_000, "approved", "agency_funds") // decided: not in the queue

	records, err := repo.ListRecords(ctx, f.tenantID, fundsDay("2026-10-01"))
	require.NoError(t, err)
	byEntity := map[string]financialSvc.PaymentException{}
	for _, r := range records {
		byEntity[r.EntityID] = r
	}
	require.Len(t, records, 4, "mobile money draft, old failure and decided advance are left out")
	assert.Equal(t, financialSvc.PaymentExceptionMissingBank, byEntity[noBank.String()].Kind)
	assert.Equal(t, financialSvc.PaymentExceptionSignature, byEntity[toSign.String()].Kind)
	assert.Equal(t, int64(200_000), byEntity[toSign.String()].Amount)
	assert.Equal(t, "2026-12-03", byEntity[toSign.String()].Since.Format("2006-01-02"), "waiting since the signature was requested")
	assert.Equal(t, financialSvc.PaymentExceptionFailedPayment, byEntity[failed.String()].Kind)
	assert.Equal(t, "Compte clôturé", byEntity[failed.String()].Detail)
	assert.Equal(t, financialSvc.PaymentExceptionAdvanceApproval, byEntity[advance.String()].Kind)
	assert.Equal(t, f.ownerID.String(), byEntity[advance.String()].PayeeID)

	// The owner adds a bank account: the draft will be sent to it, so it no longer needs attention.
	_, err = f.db.Exec(`INSERT INTO financial.party_accounts (tenant_id, created_by, updated_by, holder_type, holder_id, kind, is_primary, label)
		VALUES ($1, $2, $2, 'owner', $3, 'bank_transfer', true, 'SGBCI')`, f.tenantID.String(), f.actorID.String(), f.ownerID.String())
	require.NoError(t, err)
	t.Cleanup(func() { dbExec(f.db, "DELETE FROM financial.party_accounts WHERE tenant_id = ?", f.tenantID.String()) })
	records, err = repo.ListRecords(ctx, f.tenantID, fundsDay("2026-10-01"))
	require.NoError(t, err)
	for _, r := range records {
		assert.NotEqual(t, financialSvc.PaymentExceptionMissingBank, r.Kind, "the owner now has a bank account")
	}
	assert.Len(t, records, 3)

	summaries, err := f.repo.ListOwnerFundsSummaries(ctx, f.tenantID, &f.ownerID, time.Now().UTC())
	require.NoError(t, err)
	require.Len(t, summaries, 1)
	assert.True(t, summaries[0].HasPrimaryBank, "the funds read sees the bank account too")

	who := sharedDomain.NewID()
	key := "signature:" + toSign.String()
	require.NoError(t, repo.Assign(ctx, f.tenantID, key, f.actorID, f.actorID))
	require.NoError(t, repo.Assign(ctx, f.tenantID, key, who, f.actorID), "reassigning replaces the assignee")
	got, err := repo.ListStates(ctx, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, who.String(), got[key].AssigneeID)

	require.NoError(t, repo.SetNote(ctx, f.tenantID, key, "Signataire absent jusqu'à lundi", f.actorID))
	require.NoError(t, repo.Unassign(ctx, f.tenantID, key))
	got, err = repo.ListStates(ctx, f.tenantID)
	require.NoError(t, err)
	assert.Empty(t, got[key].AssigneeID, "back to the agency queue")
	assert.Equal(t, "Signataire absent jusqu'à lundi", got[key].Note, "the note stays")
	require.NotNil(t, got[key].NoteAt)

	require.NoError(t, repo.SetResolution(ctx, f.tenantID, key, "dismissed", 200_000, f.actorID))
	got, err = repo.ListStates(ctx, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, "dismissed", got[key].Resolution)
	require.NotNil(t, got[key].ResolvedAmount)
	assert.Equal(t, int64(200_000), *got[key].ResolvedAmount)
	require.NotNil(t, got[key].ResolvedAt)

	require.NoError(t, repo.SetResolution(ctx, f.tenantID, key, "", 0, f.actorID))
	got, err = repo.ListStates(ctx, f.tenantID)
	require.NoError(t, err)
	assert.Empty(t, got[key].Resolution, "reopened")
	assert.Nil(t, got[key].ResolvedAmount)

	// A note can be the first thing stored for an item (no assignee yet).
	other := "missing_bank:" + noBank.String()
	require.NoError(t, repo.SetNote(ctx, f.tenantID, other, "IBAN demandé par e-mail", f.actorID))
	got, err = repo.ListStates(ctx, f.tenantID)
	require.NoError(t, err)
	assert.Equal(t, "IBAN demandé par e-mail", got[other].Note)
}

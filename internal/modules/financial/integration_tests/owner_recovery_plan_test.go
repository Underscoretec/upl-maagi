//go:build integration

package integration_tests

// Owner recovery plans: once the agency owner approves a plan, the owner funds read model leaves
// the instalments not yet due out of what the owner owes now (deferred), and stops when the plan is
// cancelled. A plan waiting for approval is in the Approvals queue.
//
// Run with: make test-integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

func TestOwnerRecoveryPlan_DefersInstalmentsNotYetDue(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	plans := financialRepos.NewOwnerRecoveryPlanRepository(sharedPilotPool)
	t.Cleanup(func() {
		dbExec(f.db, "DELETE FROM financial.owner_recovery_plans WHERE tenant_id = ?", f.tenantID.String())
	})
	today := time.Now().UTC().Truncate(24 * time.Hour)
	deferred := func(at time.Time) int64 {
		rows, err := f.repo.ListOwnerFundsSummaries(ctx, f.tenantID, &f.ownerID, at)
		require.NoError(t, err)
		require.Len(t, rows, 1)
		return rows[0].Deferred
	}

	// One instalment already due, one due today, two to come.
	id, err := plans.Create(ctx, f.tenantID, services.NewRecoveryPlan{
		OwnerID: f.ownerID, Currency: "XOF", Total: 400_000, Debt: 500_000, AgreementRef: "AG-7", CreatedBy: f.actorID,
		Instalments: []services.RecoveryPlanInstalment{
			{Seq: 1, DueOn: today.AddDate(0, -1, 0), Amount: 100_000},
			{Seq: 2, DueOn: today, Amount: 100_000},
			{Seq: 3, DueOn: today.AddDate(0, 1, 0), Amount: 100_000},
			{Seq: 4, DueOn: today.AddDate(0, 2, 0), Amount: 100_000},
		},
	})
	require.NoError(t, err)
	planID := sharedDomain.MustParseID(id)

	open, err := plans.HasOpenPlan(ctx, f.tenantID, f.ownerID)
	require.NoError(t, err)
	assert.True(t, open)
	assert.Zero(t, deferred(time.Now().UTC()), "nothing deferred before approval")

	// Waiting for approval: in the Approvals queue, the detail being the number of instalments.
	records, err := financialRepos.NewPaymentExceptionRepository(sharedPilotPool).ListRecords(ctx, f.tenantID, time.Now().Add(-time.Hour))
	require.NoError(t, err)
	var found *services.PaymentException
	for i := range records {
		if records[i].Kind == services.PaymentExceptionRecoveryPlan && records[i].EntityID == id {
			found = &records[i]
		}
	}
	require.NotNil(t, found)
	assert.Equal(t, int64(400_000), found.Amount)
	assert.Equal(t, "AG-7", found.Reference)
	assert.Equal(t, "4", found.Detail)

	locked, err := plans.Lock(ctx, f.tenantID, planID)
	require.NoError(t, err)
	assert.Equal(t, services.RecoveryPlanRequested, locked.Status)
	assert.Equal(t, int64(400_000), locked.Total)
	assert.Equal(t, f.actorID.String(), locked.CreatedBy)

	require.NoError(t, plans.Decide(ctx, f.tenantID, planID, services.RecoveryPlanApproved, "", f.actorID))
	// A minute on: the database stamps the approval with its own clock, which may run a little
	// ahead of the test's (a container VM).
	assert.Equal(t, int64(200_000), deferred(time.Now().UTC().Add(time.Minute)), "the two instalments still to come")
	assert.Zero(t, deferred(today.AddDate(0, 0, -1)), "not yet approved the day before")
	assert.Equal(t, int64(100_000), deferred(today.AddDate(0, 1, 0).Add(time.Hour)), "one left once the third falls due")

	list, err := plans.List(ctx, f.tenantID, &f.ownerID, nil)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, services.RecoveryPlanApproved, list[0].Status)
	require.Len(t, list[0].Instalments, 4)
	assert.Equal(t, today.AddDate(0, 2, 0), list[0].Instalments[3].DueOn)
	assert.NotNil(t, list[0].DecidedAt)

	require.NoError(t, plans.Cancel(ctx, f.tenantID, planID, "agreement ended", f.actorID))
	assert.Zero(t, deferred(time.Now().UTC().Add(time.Minute)), "the whole debt is due again")
	open, err = plans.HasOpenPlan(ctx, f.tenantID, f.ownerID)
	require.NoError(t, err)
	assert.False(t, open)
}

func TestOwnerRecoveryPlan_FinishedPlanIsNotOpen(t *testing.T) {
	f := newFundsFixture(t)
	ctx := context.Background()
	plans := financialRepos.NewOwnerRecoveryPlanRepository(sharedPilotPool)
	t.Cleanup(func() {
		dbExec(f.db, "DELETE FROM financial.owner_recovery_plans WHERE tenant_id = ?", f.tenantID.String())
	})
	today := time.Now().UTC().Truncate(24 * time.Hour)
	id, err := plans.Create(ctx, f.tenantID, services.NewRecoveryPlan{
		OwnerID: f.ownerID, Currency: "XOF", Total: 100_000, Debt: 100_000, CreatedBy: f.actorID,
		Instalments: []services.RecoveryPlanInstalment{{Seq: 1, DueOn: today, Amount: 100_000}},
	})
	require.NoError(t, err)
	require.NoError(t, plans.Decide(ctx, f.tenantID, sharedDomain.MustParseID(id), services.RecoveryPlanApproved, "", f.actorID))
	open, err := plans.HasOpenPlan(ctx, f.tenantID, f.ownerID)
	require.NoError(t, err)
	assert.False(t, open, "its last instalment has fallen due: a new plan can be set up")
}

//go:build integration

package integration_tests

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// The agency's go-live is the billing_starts (or the hold) of its latest
// completed import reconciliation; the daily sweep uses it as a floor.
func TestReconciliationRuns_GoLiveIsTheLatestCompletedBillingStarts(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	ensureTenantOrg(t, tenantID)
	repo := financialRepos.NewReconciliationRunRepository(sharedPilotPool).(*financialRepos.ReconciliationRunRepository)
	t.Cleanup(func() {
		dbExec(openTransactionTestDB(t), "DELETE FROM financial.reconciliation_runs WHERE tenant_id = ?", tenantID.String())
	})

	gl, err := repo.GoLiveForTenant(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialServices.GoLive{}, gl, "no reconciliation yet: no go-live")

	complete := func(report string) {
		run := &financialDomain.ReconciliationRun{ID: sharedDomain.NewID(), TenantID: tenantID}
		require.NoError(t, repo.Create(ctx, run))
		require.NoError(t, repo.MarkCompleted(ctx, tenantID, run.ID, json.RawMessage(report)))
		time.Sleep(10 * time.Millisecond) // distinct completed_at
	}
	complete(`{"to":"2026-08","billing_starts":"2026-12"}`)
	complete(`{"to":"2026-09"}`) // a run without a go-live or hold does not clear it

	gl, err = repo.GoLiveForTenant(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialServices.GoLive{Month: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}, gl)

	complete(`{"to":"2026-09","billing_hold":true}`) // a validation reimport puts it on hold
	gl, err = repo.GoLiveForTenant(ctx, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialServices.GoLive{Hold: true}, gl)
}

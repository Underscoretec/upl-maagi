package jobs

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

type fakeActivationTenants []domain.ID

func (f fakeActivationTenants) ListActiveTenantIDs(context.Context) ([]domain.ID, error) {
	return f, nil
}

type fakeActivator struct {
	seen    []domain.ID
	asOf    time.Time
	tenants []string
	fail    domain.ID
}

func (f *fakeActivator) ActivateDue(ctx context.Context, tenantID domain.ID, asOf time.Time) (int, error) {
	f.seen = append(f.seen, tenantID)
	f.asOf = asOf
	f.tenants = append(f.tenants, database.TenantFromContext(ctx))
	if tenantID == f.fail {
		return 0, errors.New("boom")
	}
	return 1, nil
}

func TestRunFundingPlanActivation_EveryAgencyInItsOwnTenantContext(t *testing.T) {
	a, b, c := domain.NewID(), domain.NewID(), domain.NewID()
	act := &fakeActivator{fail: b}
	today := time.Date(2027, 2, 1, 0, 10, 0, 0, time.UTC)

	require.NoError(t, RunFundingPlanActivation(context.Background(), act, fakeActivationTenants{a, b, c}, today, nil))

	assert.Equal(t, []domain.ID{a, b, c}, act.seen, "a failing agency does not stop the others")
	assert.Equal(t, today, act.asOf)
	assert.Equal(t, []string{a.String(), b.String(), c.String()}, act.tenants)
}

func TestFundingPlanActivationJobConfig_DailyCronAndRejectsBadCron(t *testing.T) {
	cfg, err := FundingPlanActivationJobConfig(river.NewWorkers(), &fakeActivator{}, fakeActivationTenants{}, "", nil)
	require.NoError(t, err)
	require.Len(t, cfg.PeriodicJobs, 1)
	assert.Equal(t, "tax_funding_plan_activation", FundingPlanActivationJobArgs{}.Kind())

	_, err = FundingPlanActivationJobConfig(river.NewWorkers(), &fakeActivator{}, fakeActivationTenants{}, "not a cron", nil)
	assert.Error(t, err)
}

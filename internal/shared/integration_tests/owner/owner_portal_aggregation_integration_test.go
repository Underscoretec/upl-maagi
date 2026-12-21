//go:build integration

package owner

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
)

// Smoke-tests the slice-5 aggregation reads now on hand-pgx: each must execute
// against the real schema (catching column/type/placeholder mistakes) and return
// empty/zero for an owner with no data. Deeper behaviour is covered by the
// service-level suites; this guards the raw SQL conversion.

func TestPortalAggregationReads_Smoke(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Agg", "Owner", "", "agg@test.local", "")
	ctx := ctxFor(f.tenA)
	repo := repos.NewOwnerPortalRepository(f.pool)

	dash, err := repo.GetOwnerHomeDashboard(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 0, dash.OwnerProfile.TotalProperties)

	props, err := repo.GetOwnerProperties(ctx, f.tenA, ownerID, ownerDomain.PropertyFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 0, props.Total)

	bal, err := repo.GetOwnerFinancialBalance(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.NotNil(t, bal)

	summary, err := repo.GetOwnerFinancialSummary(ctx, f.tenA, ownerID, ownerDomain.FinancialSummaryFilters{})
	require.NoError(t, err)
	assert.NotNil(t, summary)

	stmts, err := repo.GetOwnerStatements(ctx, f.tenA, ownerID, ownerDomain.PortalStatementFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 0, stmts.Total)

	agrs, err := repo.GetOwnerAgreements(ctx, f.tenA, ownerID, ownerDomain.PortalAgreementFilters{})
	require.NoError(t, err)
	assert.EqualValues(t, 0, agrs.Total)

	engs, err := repo.GetEngagementsByOwner(ctx, f.tenA, ownerID, ownerDomain.OwnerEngagementFilter{})
	require.NoError(t, err)
	assert.Empty(t, engs)

	analytics, err := repo.GetOwnerAnalytics(ctx, f.tenA, ownerID)
	require.NoError(t, err)
	assert.EqualValues(t, 0, analytics.TotalProperties)
	assert.Len(t, analytics.RevenueTrend, 6)
	assert.Len(t, analytics.OccupancyTrend, 6)

	maint, err := repo.GetMaintenanceByOwner(ctx, f.tenA, ownerID, nil)
	require.NoError(t, err)
	assert.Empty(t, maint)

	annual, err := repo.GetAnnualStatement(ctx, f.tenA, ownerID, 2026)
	require.NoError(t, err)
	require.NotNil(t, annual)
	assert.Equal(t, 2026, annual.Year)
	assert.Equal(t, "Agg Owner", annual.Owner.Name)

	_ = shared.NewID()
}

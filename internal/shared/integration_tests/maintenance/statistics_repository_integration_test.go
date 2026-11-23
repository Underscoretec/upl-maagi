//go:build integration

package maintenance

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/maintenance/domain"
	repos "maagi/internal/modules/maintenance/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// TestStatistics_Aggregations validates that the read-only aggregation queries
// execute against the real schema (the retired GORM repo referenced phantom
// columns — actual_amount, estimated_cost_amount, has_insurance, total_reviews,
// is_active — that would error) and return sensible values for seeded data.
func TestStatistics_Aggregations(t *testing.T) {
	f := newContractorFixture(t) // reuse pool + app_user role + tenA
	pool := f.pool
	tenant := f.tenA
	ctx := database.ContextWithTenant(context.Background(), tenant.String())

	stats := repos.NewMaintenanceStatisticsRepository(pool)
	contractorRepo := repos.NewContractorRepository(pool)
	woRepo := repos.NewWorkOrderRepository(pool)
	mrRepo := repos.NewMaintenanceRequestRepository(pool)

	// seed one of each
	c := fullContractor(tenant, shared.NewID())
	require.NoError(t, contractorRepo.Create(ctx, c))
	wo := fullWorkOrder(tenant, shared.NewID())
	require.NoError(t, woRepo.Create(ctx, wo))
	mr := fullMR(tenant, shared.NewID())
	require.NoError(t, mrRepo.Create(ctx, mr))

	dr := &domain.DateRange{StartDate: time.Now().AddDate(-1, 0, 0), EndDate: time.Now().AddDate(1, 0, 0)}

	t.Run("GetRequestStatistics", func(t *testing.T) {
		s, err := stats.GetRequestStatistics(ctx, tenant, nil)
		require.NoError(t, err)
		assert.EqualValues(t, 1, s.TotalRequests)
		assert.EqualValues(t, 1, s.RequestsByStatus[domain.MaintenanceRequestStatusInProgress])
		// actual_cost jsonb aggregation (was phantom actual_amount)
		assert.EqualValues(t, 72000, s.TotalCost.Amount)
	})

	t.Run("GetWorkOrderStatistics", func(t *testing.T) {
		s, err := stats.GetWorkOrderStatistics(ctx, tenant, dr)
		require.NoError(t, err)
		assert.EqualValues(t, 1, s.TotalWorkOrders)
		// estimated/actual cost jsonb aggregation (was phantom *_cost_amount)
		assert.EqualValues(t, 95000, s.TotalCost.Amount)
	})

	t.Run("GetContractorStatistics", func(t *testing.T) {
		s, err := stats.GetContractorStatistics(ctx, tenant)
		require.NoError(t, err)
		assert.EqualValues(t, 1, s.TotalContractors)
		assert.EqualValues(t, 1, s.ActiveContractors)
		// rating column (was phantom average_rating); insurance_info jsonb (was phantom has_insurance)
		assert.InDelta(t, 4.25, s.AverageRating, 0.01)
		assert.EqualValues(t, 1, s.ContractorsWithInsurance)
	})

	t.Run("trends + performance execute", func(t *testing.T) {
		_, err := stats.GetRequestsTrend(ctx, tenant, *dr, "day")
		require.NoError(t, err)
		_, err = stats.GetCostTrend(ctx, tenant, *dr, "month")
		require.NoError(t, err)
		_, err = stats.GetCategoryPerformance(ctx, tenant, nil)
		require.NoError(t, err)
		_, err = stats.GetContractorPerformance(ctx, tenant, dr)
		require.NoError(t, err)
		_, err = stats.GetMaintenanceForecast(ctx, tenant, 30)
		require.NoError(t, err)
	})
}

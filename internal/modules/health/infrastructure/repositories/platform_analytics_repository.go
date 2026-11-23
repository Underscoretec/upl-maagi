package repositories

import (
	"context"
	"time"

	healthServices "maagi/internal/modules/health/application/services"
	healthdb "maagi/internal/modules/health/infrastructure/sqlc/gen"
)

var _ healthServices.PlatformAnalyticsStore = (*TenantHealthRepository)(nil)

// All platform-analytics reads are cross-tenant roll-ups → run on the RLS-bypassing
// migration_role SuperPgxPool via the healthdb sqlc querier. The queries are
// schema-validated by make sqlc-gen (see health.sql).

func (r *TenantHealthRepository) TenantGrowth(ctx context.Context, since time.Time) (healthServices.GrowthTenantCounts, error) {
	row, err := healthdb.New(r.superPool).TenantGrowthCounts(ctx, pgTimestamptz(since))
	if err != nil {
		return healthServices.GrowthTenantCounts{}, err
	}
	return healthServices.GrowthTenantCounts{
		CurrentTotal:  int(row.CurrentTotal),
		NewCount:      int(row.NewCount),
		ChurnedCount:  int(row.ChurnedCount),
		ActiveCount:   int(row.ActiveCount),
		PreviousTotal: int(row.PreviousTotal),
	}, nil
}

func (r *TenantHealthRepository) UserGrowth(ctx context.Context, since time.Time) (healthServices.GrowthUserCounts, error) {
	row, err := healthdb.New(r.superPool).UserGrowthCounts(ctx, pgTimestamptz(since))
	if err != nil {
		return healthServices.GrowthUserCounts{}, err
	}
	return healthServices.GrowthUserCounts{
		CurrentTotal:  int(row.CurrentTotal),
		NewCount:      int(row.NewCount),
		ActiveCount:   int(row.ActiveCount),
		PreviousTotal: int(row.PreviousTotal),
	}, nil
}

func (r *TenantHealthRepository) PropertyGrowth(ctx context.Context, since time.Time) (healthServices.GrowthPropertyCounts, error) {
	row, err := healthdb.New(r.superPool).PropertyGrowthCounts(ctx, pgTimestamptz(since))
	if err != nil {
		return healthServices.GrowthPropertyCounts{}, err
	}
	return healthServices.GrowthPropertyCounts{
		CurrentTotal:  int(row.CurrentTotal),
		NewCount:      int(row.NewCount),
		PreviousTotal: int(row.PreviousTotal),
	}, nil
}

func (r *TenantHealthRepository) UsageStats(ctx context.Context, since time.Time) (healthServices.UsageCounts, error) {
	row, err := healthdb.New(r.superPool).UsageStatsCounts(ctx, pgTimestamptz(since))
	if err != nil {
		return healthServices.UsageCounts{}, err
	}
	return healthServices.UsageCounts{
		TenantCount:  row.TenantCount,
		TotalStorage: row.TotalStorage,
		AvgStorage:   row.AvgStorage,
		ActiveUsers:  row.ActiveUsers,
		Properties:   row.Properties,
		Leases:       row.Leases,
		Maintenance:  row.Maintenance,
		Payments:     row.Payments,
	}, nil
}

func (r *TenantHealthRepository) HealthStatusDistribution(ctx context.Context) (map[string]int, error) {
	rows, err := healthdb.New(r.superPool).HealthStatusDistribution(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.Category] = int(row.Cnt)
	}
	return out, nil
}

func (r *TenantHealthRepository) SizeDistribution(ctx context.Context) (map[string]int, error) {
	rows, err := healthdb.New(r.superPool).SizeDistribution(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.Category] = int(row.Cnt)
	}
	return out, nil
}

func (r *TenantHealthRepository) ActivityDistribution(ctx context.Context) (map[string]int, error) {
	rows, err := healthdb.New(r.superPool).ActivityDistribution(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.Category] = int(row.Cnt)
	}
	return out, nil
}

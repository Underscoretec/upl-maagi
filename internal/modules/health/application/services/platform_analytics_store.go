package services

import (
	"context"
	"time"
)

// PlatformAnalyticsStore is the persistence port for platform analytics. All reads
// are cross-tenant platform roll-ups; the pgx implementation runs them on the
// RLS-bypassing migration_role pool. The application service stays driver-free.
type PlatformAnalyticsStore interface {
	TenantGrowth(ctx context.Context, since time.Time) (GrowthTenantCounts, error)
	UserGrowth(ctx context.Context, since time.Time) (GrowthUserCounts, error)
	PropertyGrowth(ctx context.Context, since time.Time) (GrowthPropertyCounts, error)
	HealthStatusDistribution(ctx context.Context) (map[string]int, error)
	SizeDistribution(ctx context.Context) (map[string]int, error)
	ActivityDistribution(ctx context.Context) (map[string]int, error)
	UsageStats(ctx context.Context, since time.Time) (UsageCounts, error)
}

type GrowthTenantCounts struct {
	CurrentTotal  int
	NewCount      int
	ChurnedCount  int
	ActiveCount   int
	PreviousTotal int
}

type GrowthUserCounts struct {
	CurrentTotal  int
	NewCount      int
	ActiveCount   int
	PreviousTotal int
}

type GrowthPropertyCounts struct {
	CurrentTotal  int
	NewCount      int
	PreviousTotal int
}

type UsageCounts struct {
	TenantCount  int64
	TotalStorage int64
	AvgStorage   int64
	ActiveUsers  int64
	Properties   int64
	Leases       int64
	Maintenance  int64
	Payments     int64
}

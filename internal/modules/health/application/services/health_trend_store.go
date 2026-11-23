package services

import (
	"context"
	"time"
)

// HealthTrendStore is the persistence port for trend analysis. Implemented by the
// pgx repository in infrastructure; the application service stays driver-free.
// `window` is an interval string (e.g. "24 hours", "7 days") from parseInterval.
type HealthTrendStore interface {
	// Per-tenant time series (routes via app_user + RLS).
	TrendDataPoints(ctx context.Context, tenantID, window string) ([]HealthTrendDataPoint, error)
	DimensionalTrendPoints(ctx context.Context, tenantID, window string) ([]DimensionalTrendPoint, error)
	// Cross-tenant (routes via the RLS-bypassing migration_role pool).
	CompareTenants(ctx context.Context, tenantIDs []string, window string) ([]TenantHealthComparison, error)
	PlatformTrendStats(ctx context.Context, window string) (PlatformTrendStats, error)
}

// DimensionalTrendPoint is one timestamped row of the five dimension scores.
type DimensionalTrendPoint struct {
	Timestamp   time.Time
	Performance int
	Resource    int
	Activity    int
	Security    int
	Business    int
}

// PlatformTrendStats is the cross-tenant trend roll-up (latest score per tenant).
type PlatformTrendStats struct {
	TotalTenants int
	AvgScore     float64
	AvgChange    float64
	Improving    int
	Stable       int
	Declining    int
	Healthy      int
	Warning      int
	Critical     int
}

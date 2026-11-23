package services

import (
	"context"
	"time"
)

// TenantHealthStore is the persistence port for health scoring. The application
// service depends on this interface only; the pgx/sqlc implementation lives in
// infrastructure, keeping the application layer free of DB-driver imports (the
// persistence-abstraction architecture guardrail). database/sql is not a driver
// in that sense — sql.NullInt64 is used purely as a nullable value type here.
type TenantHealthStore interface {
	// Per-tenant (implementation routes via app_user + RLS).
	GetLatestTenantScore(ctx context.Context, tenantID string) (*TenantHealthScore, bool, error)
	UpsertTenantScore(ctx context.Context, in UpsertTenantScoreInput) (string, error)
	// ScoreAgo returns the overall score recorded in the window ending `window`
	// ago ("24h" or "7d"); found=false when there is no such prior score.
	ScoreAgo(ctx context.Context, tenantID, window string) (score int, found bool, err error)
	PerformanceMetrics(ctx context.Context, tenantID string) (totalCalls, successfulCalls int64, avgResponseMs float64, err error)
	SecurityEventCounts(ctx context.Context, tenantID string) (failed24h, suspicious7d, violations7d int64, err error)
	ActivityCounts(ctx context.Context, tenantID string) (totalUsers, active24h, active7d int64, err error)
	BusinessCounts(ctx context.Context, tenantID string) (properties, activeLeases, payments30d int64, err error)

	// Cross-tenant platform (implementation routes via the migration_role pool,
	// which bypasses RLS and holds the health-table grants).
	GetLatestPlatformAggregate(ctx context.Context) (*PlatformHealthAggregate, bool, error)
	CountTenantScores(ctx context.Context) (int64, error)
	AggregateLatestScores(ctx context.Context) (PlatformAggregateStats, error)
	InsertPlatformAggregate(ctx context.Context, in PlatformAggregateInput) (string, error)
}

// UpsertTenantScoreInput carries a computed tenant score for persistence.
type UpsertTenantScoreInput struct {
	TenantID              string
	OverallScore          int
	OverallStatus         string
	PerformanceScore      int
	ResourceScore         int
	ActivityScore         int
	SecurityScore         int
	BusinessScore         int
	TrendDirection        string
	ScoreChange24h        float64
	ScoreChange7d         float64
	CalculatedAt          time.Time
	CalculationDurationMs int
	DataPointsUsed        int
}

// PlatformAggregateStats is the computed cross-tenant roll-up.
type PlatformAggregateStats struct {
	TotalTenants        int
	HealthyTenants      int
	WarningTenants      int
	CriticalTenants     int
	UnknownTenants      int
	AvgHealthScore      float64
	MedianHealthScore   float64
	AvgPerformanceScore float64
	AvgResourceScore    float64
	AvgActivityScore    float64
	AvgSecurityScore    float64
	AvgBusinessScore    float64
}

// PlatformAggregateInput carries a platform aggregate for persistence. HasData
// false stores a zero aggregate (counts/averages default; median/avg_* NULL).
type PlatformAggregateInput struct {
	Stats                 PlatformAggregateStats
	TrendDirection        string
	SnapshotTime          time.Time
	CalculationDurationMs int
	HasData               bool
}

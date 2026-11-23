package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	healthServices "maagi/internal/modules/health/application/services"
	healthdb "maagi/internal/modules/health/infrastructure/sqlc/gen"
	"maagi/internal/shared/infrastructure/database"
)

// TenantHealthRepository is the pgx/sqlc implementation of the health-scoring
// persistence port (healthServices.TenantHealthStore). Per-tenant reads/writes
// run on the RLS-fenced pilot pool via RunInTenantTx (SET LOCAL ROLE app_user +
// tenant GUC); cross-tenant platform aggregates run on the migration_role
// SuperPgxPool, which bypasses RLS and holds the health.* grants.
type TenantHealthRepository struct {
	pilotPool *pgxpool.Pool
	superPool *pgxpool.Pool
}

// NewTenantHealthRepository wires the repository to the two pools.
func NewTenantHealthRepository(pilotPool, superPool *pgxpool.Pool) *TenantHealthRepository {
	return &TenantHealthRepository{pilotPool: pilotPool, superPool: superPool}
}

var _ healthServices.TenantHealthStore = (*TenantHealthRepository)(nil)

// ── pgtype helpers ────────────────────────────────────────────────────────────

func pgUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	_ = u.Scan(s)
	return u
}
func pgInt4(v int) pgtype.Int4         { return pgtype.Int4{Int32: int32(v), Valid: true} }
func pgFloat8(v float64) pgtype.Float8 { return pgtype.Float8{Float64: v, Valid: true} }
func pgText(v string) pgtype.Text      { return pgtype.Text{String: v, Valid: v != ""} }
func pgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
func f8(v pgtype.Float8) float64 {
	if v.Valid {
		return v.Float64
	}
	return 0
}
func i4(v pgtype.Int4) int {
	if v.Valid {
		return int(v.Int32)
	}
	return 0
}
func txt(v pgtype.Text) string {
	if v.Valid {
		return v.String
	}
	return ""
}
func uuidString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	b := u.Bytes
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// ── per-tenant (app_user + RLS via the pilot pool) ────────────────────────────

func (r *TenantHealthRepository) GetLatestTenantScore(ctx context.Context, tenantID string) (*healthServices.TenantHealthScore, bool, error) {
	var out *healthServices.TenantHealthScore
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := healthdb.New(tx).GetLatestTenantHealthScore(ctx, pgUUID(tenantID))
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			out = &healthServices.TenantHealthScore{
				ID:                 uuidString(row.ID),
				TenantID:           uuidString(row.TenantID),
				OverallScore:       int(row.OverallScore),
				OverallStatus:      row.OverallStatus,
				PerformanceScore:   i4(row.PerformanceScore),
				ResourceScore:      i4(row.ResourceScore),
				ActivityScore:      i4(row.ActivityScore),
				SecurityScore:      i4(row.SecurityScore),
				BusinessScore:      i4(row.BusinessScore),
				PerformanceDetails: map[string]interface{}{},
				ResourceDetails:    map[string]interface{}{},
				ActivityDetails:    map[string]interface{}{},
				SecurityDetails:    map[string]interface{}{},
				BusinessDetails:    map[string]interface{}{},
				TrendDirection:     txt(row.TrendDirection),
				ScoreChange24h:     f8(row.ScoreChange24h),
				ScoreChange7d:      f8(row.ScoreChange7d),
				CalculatedAt:       row.CalculatedAt.Time,
			}
			return nil
		})
	if err != nil {
		return nil, false, err
	}
	return out, out != nil, nil
}

func (r *TenantHealthRepository) UpsertTenantScore(ctx context.Context, in healthServices.UpsertTenantScoreInput) (string, error) {
	var id string
	err := database.RunInTenantTx(ctx, r.pilotPool, in.TenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			got, err := healthdb.New(tx).UpsertTenantHealthScore(ctx, healthdb.UpsertTenantHealthScoreParams{
				TenantID:              pgUUID(in.TenantID),
				OverallScore:          int32(in.OverallScore),
				OverallStatus:         in.OverallStatus,
				PerformanceScore:      pgInt4(in.PerformanceScore),
				ResourceScore:         pgInt4(in.ResourceScore),
				ActivityScore:         pgInt4(in.ActivityScore),
				SecurityScore:         pgInt4(in.SecurityScore),
				BusinessScore:         pgInt4(in.BusinessScore),
				PerformanceDetails:    []byte("{}"),
				ResourceDetails:       []byte("{}"),
				ActivityDetails:       []byte("{}"),
				SecurityDetails:       []byte("{}"),
				BusinessDetails:       []byte("{}"),
				TrendDirection:        pgText(in.TrendDirection),
				ScoreChange24h:        pgFloat8(in.ScoreChange24h),
				ScoreChange7d:         pgFloat8(in.ScoreChange7d),
				CalculatedAt:          pgtype.Timestamp{Time: in.CalculatedAt, Valid: true},
				CalculationDurationMs: pgInt4(in.CalculationDurationMs),
				DataPointsUsed:        pgInt4(in.DataPointsUsed),
			})
			if err != nil {
				return err
			}
			id = uuidString(got)
			return nil
		})
	return id, err
}

func (r *TenantHealthRepository) ScoreAgo(ctx context.Context, tenantID, window string) (int, bool, error) {
	var score int
	found := false
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			q := healthdb.New(tx)
			var (
				v   int32
				err error
			)
			if window == "7d" {
				v, err = q.GetTenantScore7dAgo(ctx, pgUUID(tenantID))
			} else {
				v, err = q.GetTenantScore24hAgo(ctx, pgUUID(tenantID))
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			score, found = int(v), true
			return nil
		})
	return score, found, err
}

func (r *TenantHealthRepository) PerformanceMetrics(ctx context.Context, tenantID string) (totalCalls, successfulCalls int64, avgResponseMs float64, err error) {
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			m, e := healthdb.New(tx).GetPerformanceMetrics(ctx, pgUUID(tenantID))
			if e != nil {
				return e
			}
			totalCalls, successfulCalls, avgResponseMs = m.TotalCalls, m.SuccessfulCalls, m.AvgResponseTime
			return nil
		})
	return
}

func (r *TenantHealthRepository) SecurityEventCounts(ctx context.Context, tenantID string) (failed24h, suspicious7d, violations7d int64, err error) {
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			c, e := healthdb.New(tx).GetSecurityEventCounts(ctx, pgUUID(tenantID))
			if e != nil {
				return e
			}
			failed24h, suspicious7d, violations7d = c.FailedLogins24h, c.SuspiciousEvents7d, c.PermissionViolations7d
			return nil
		})
	return
}

func (r *TenantHealthRepository) ActivityCounts(ctx context.Context, tenantID string) (totalUsers, active24h, active7d int64, err error) {
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := healthdb.New(tx).TenantActivityCounts(ctx, pgUUID(tenantID))
			if e != nil {
				return e
			}
			totalUsers, active24h, active7d = row.TotalUsers, row.ActiveUsers24h, row.ActiveUsers7d
			return nil
		})
	return
}

func (r *TenantHealthRepository) BusinessCounts(ctx context.Context, tenantID string) (properties, activeLeases, payments30d int64, err error) {
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			row, e := healthdb.New(tx).TenantBusinessCounts(ctx, pgUUID(tenantID))
			if e != nil {
				return e
			}
			properties, activeLeases, payments30d = row.PropertiesManaged, row.ActiveLeases, row.Payments30d
			return nil
		})
	return
}

// ── cross-tenant platform (migration_role SuperPgxPool, bypasses RLS) ──────────

func (r *TenantHealthRepository) GetLatestPlatformAggregate(ctx context.Context) (*healthServices.PlatformHealthAggregate, bool, error) {
	row, err := healthdb.New(r.superPool).GetLatestPlatformHealthAggregate(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	agg := healthServices.PlatformHealthAggregate{
		ID:                  uuidString(row.ID),
		TotalTenants:        int(row.TotalTenants),
		HealthyTenants:      int(row.HealthyTenants),
		WarningTenants:      int(row.WarningTenants),
		CriticalTenants:     int(row.CriticalTenants),
		UnknownTenants:      int(row.UnknownTenants),
		AverageHealthScore:  row.AverageHealthScore,
		MedianHealthScore:   f8(row.MedianHealthScore),
		AvgPerformanceScore: f8(row.AvgPerformanceScore),
		AvgResourceScore:    f8(row.AvgResourceScore),
		AvgActivityScore:    f8(row.AvgActivityScore),
		AvgSecurityScore:    f8(row.AvgSecurityScore),
		AvgBusinessScore:    f8(row.AvgBusinessScore),
		TrendDirection:      txt(row.TrendDirection),
		ScoreChange24h:      f8(row.ScoreChange24h),
		ScoreChange7d:       f8(row.ScoreChange7d),
		SnapshotTime:        row.SnapshotTime.Time,
	}
	return &agg, true, nil
}

func (r *TenantHealthRepository) CountTenantScores(ctx context.Context) (int64, error) {
	return healthdb.New(r.superPool).CountTenantHealthScores(ctx)
}

func (r *TenantHealthRepository) AggregateLatestScores(ctx context.Context) (healthServices.PlatformAggregateStats, error) {
	a, err := healthdb.New(r.superPool).AggregateLatestTenantScores(ctx)
	if err != nil {
		return healthServices.PlatformAggregateStats{}, err
	}
	return healthServices.PlatformAggregateStats{
		TotalTenants:        int(a.TotalTenants),
		HealthyTenants:      int(a.HealthyTenants),
		WarningTenants:      int(a.WarningTenants),
		CriticalTenants:     int(a.CriticalTenants),
		UnknownTenants:      int(a.UnknownTenants),
		AvgHealthScore:      a.AvgHealthScore,
		MedianHealthScore:   a.MedianHealthScore,
		AvgPerformanceScore: a.AvgPerformanceScore,
		AvgResourceScore:    a.AvgResourceScore,
		AvgActivityScore:    a.AvgActivityScore,
		AvgSecurityScore:    a.AvgSecurityScore,
		AvgBusinessScore:    a.AvgBusinessScore,
	}, nil
}

func (r *TenantHealthRepository) InsertPlatformAggregate(ctx context.Context, in healthServices.PlatformAggregateInput) (string, error) {
	params := healthdb.InsertPlatformHealthAggregateParams{
		TrendDirection:        pgText(in.TrendDirection),
		SnapshotTime:          pgtype.Timestamp{Time: in.SnapshotTime, Valid: true},
		CalculationDurationMs: pgInt4(in.CalculationDurationMs),
	}
	if in.HasData {
		s := in.Stats
		params.TotalTenants = int32(s.TotalTenants)
		params.HealthyTenants = int32(s.HealthyTenants)
		params.WarningTenants = int32(s.WarningTenants)
		params.CriticalTenants = int32(s.CriticalTenants)
		params.UnknownTenants = int32(s.UnknownTenants)
		params.AverageHealthScore = s.AvgHealthScore
		params.MedianHealthScore = pgFloat8(s.MedianHealthScore)
		params.AvgPerformanceScore = pgFloat8(s.AvgPerformanceScore)
		params.AvgResourceScore = pgFloat8(s.AvgResourceScore)
		params.AvgActivityScore = pgFloat8(s.AvgActivityScore)
		params.AvgSecurityScore = pgFloat8(s.AvgSecurityScore)
		params.AvgBusinessScore = pgFloat8(s.AvgBusinessScore)
	}
	id, err := healthdb.New(r.superPool).InsertPlatformHealthAggregate(ctx, params)
	if err != nil {
		return "", err
	}
	return uuidString(id), nil
}

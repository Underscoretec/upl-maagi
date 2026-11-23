package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"

	healthServices "maagi/internal/modules/health/application/services"
	"maagi/internal/shared/infrastructure/database"
)

var _ healthServices.HealthTrendStore = (*TenantHealthRepository)(nil)

const trendDataPointsSQL = `
	SELECT calculated_at, overall_score, overall_status, trend_direction
	FROM health.tenant_health_scores
	WHERE tenant_id = $1 AND calculated_at >= NOW() - $2::interval
	ORDER BY calculated_at ASC`

func (r *TenantHealthRepository) TrendDataPoints(ctx context.Context, tenantID, window string) ([]healthServices.HealthTrendDataPoint, error) {
	var out []healthServices.HealthTrendDataPoint
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, trendDataPointsSQL, tenantID, window)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var dp healthServices.HealthTrendDataPoint
				if err := rows.Scan(&dp.Timestamp, &dp.OverallScore, &dp.OverallStatus, &dp.TrendDirection); err != nil {
					return err
				}
				out = append(out, dp)
			}
			return rows.Err()
		})
	return out, err
}

const dimensionalTrendSQL = `
	SELECT calculated_at, performance_score, resource_score, activity_score, security_score, business_score
	FROM health.tenant_health_scores
	WHERE tenant_id = $1 AND calculated_at >= NOW() - $2::interval
	ORDER BY calculated_at ASC`

func (r *TenantHealthRepository) DimensionalTrendPoints(ctx context.Context, tenantID, window string) ([]healthServices.DimensionalTrendPoint, error) {
	var out []healthServices.DimensionalTrendPoint
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, database.RoleAppUser,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := tx.Query(ctx, dimensionalTrendSQL, tenantID, window)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var dp healthServices.DimensionalTrendPoint
				if err := rows.Scan(&dp.Timestamp, &dp.Performance, &dp.Resource, &dp.Activity, &dp.Security, &dp.Business); err != nil {
					return err
				}
				out = append(out, dp)
			}
			return rows.Err()
		})
	return out, err
}

// compareTenantsSQL ranks the supplied tenants over the window. Cross-tenant, so it
// runs on the RLS-bypassing pool; $1 is cast to uuid[] (pgx sends []string as text[]).
const compareTenantsSQL = `
	WITH tenant_stats AS (
		SELECT
			tenant_id,
			AVG(overall_score) AS avg_score,
			MAX(CASE WHEN rn = 1 THEN overall_score END) AS current_score,
			MAX(CASE WHEN rn = 1 THEN trend_direction END) AS trend_direction,
			MAX(CASE WHEN rn = 1 THEN overall_score END) - MIN(overall_score) AS score_change
		FROM (
			SELECT tenant_id, overall_score, trend_direction,
				ROW_NUMBER() OVER (PARTITION BY tenant_id ORDER BY calculated_at DESC) AS rn
			FROM health.tenant_health_scores
			WHERE tenant_id = ANY($1::uuid[]) AND calculated_at >= NOW() - $2::interval
		) ranked
		GROUP BY tenant_id
	)
	SELECT
		tenant_id,
		COALESCE(current_score, 0),
		COALESCE(avg_score, 0)::float8,
		COALESCE(trend_direction, 'unknown'),
		COALESCE(score_change, 0)::float8,
		RANK() OVER (ORDER BY COALESCE(current_score, 0) DESC)
	FROM tenant_stats
	ORDER BY rank`

func (r *TenantHealthRepository) CompareTenants(ctx context.Context, tenantIDs []string, window string) ([]healthServices.TenantHealthComparison, error) {
	rows, err := r.superPool.Query(ctx, compareTenantsSQL, tenantIDs, window)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []healthServices.TenantHealthComparison
	for rows.Next() {
		var c healthServices.TenantHealthComparison
		if err := rows.Scan(&c.TenantID, &c.CurrentScore, &c.AverageScore, &c.TrendDirection, &c.ScoreChange, &c.Rank); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// platformTrendStatsSQL rolls up the latest score per tenant. Cross-tenant. The
// jsonb top/at-risk arrays from the original query were never consumed, so they are
// dropped here (behaviour-preserving).
const platformTrendStatsSQL = `
	WITH latest_scores AS (
		SELECT DISTINCT ON (tenant_id)
			tenant_id, overall_score, overall_status, trend_direction, score_change_7d
		FROM health.tenant_health_scores
		WHERE calculated_at >= NOW() - $1::interval
		ORDER BY tenant_id, calculated_at DESC
	)
	SELECT
		COUNT(*),
		AVG(overall_score)::float8,
		AVG(score_change_7d)::float8,
		COUNT(*) FILTER (WHERE trend_direction = 'improving'),
		COUNT(*) FILTER (WHERE trend_direction = 'stable'),
		COUNT(*) FILTER (WHERE trend_direction = 'declining'),
		COUNT(*) FILTER (WHERE overall_status = 'healthy'),
		COUNT(*) FILTER (WHERE overall_status = 'warning'),
		COUNT(*) FILTER (WHERE overall_status = 'critical')
	FROM latest_scores`

func (r *TenantHealthRepository) PlatformTrendStats(ctx context.Context, window string) (healthServices.PlatformTrendStats, error) {
	var (
		s                                              healthServices.PlatformTrendStats
		total                                          int64
		avgScore, avgChange                            pgFloat8Null
		improving, stable, declining, hh, ww, cc       int64
	)
	err := r.superPool.QueryRow(ctx, platformTrendStatsSQL, window).Scan(
		&total, &avgScore, &avgChange, &improving, &stable, &declining, &hh, &ww, &cc,
	)
	if err != nil {
		return s, err
	}
	s.TotalTenants = int(total)
	s.AvgScore = avgScore.v
	s.AvgChange = avgChange.v
	s.Improving = int(improving)
	s.Stable = int(stable)
	s.Declining = int(declining)
	s.Healthy = int(hh)
	s.Warning = int(ww)
	s.Critical = int(cc)
	return s, nil
}

// pgFloat8Null scans a nullable float8 (AVG over an empty set) into a plain float,
// defaulting to 0 — avoids a scan error when there are no tenants.
type pgFloat8Null struct{ v float64 }

func (n *pgFloat8Null) Scan(src any) error {
	if src == nil {
		n.v = 0
		return nil
	}
	switch t := src.(type) {
	case float64:
		n.v = t
	case float32:
		n.v = float64(t)
	}
	return nil
}

-- Health scoring queries (pgx sqlc). Replaces the raw database/sql QueryContext
-- calls in the health application services. Per-tenant reads/writes run under
-- database.InTenantTx (SET LOCAL ROLE app_user + tenant GUC → RLS); platform /
-- cross-tenant aggregates run under database.RunInSuperTx (bypasses RLS). The
-- queries are schema-qualified against health.* (post files/import/health renames).

-- name: GetLatestTenantHealthScore :one
SELECT
    id, tenant_id, overall_score, overall_status,
    performance_score, resource_score, activity_score, security_score, business_score,
    performance_details, resource_details, activity_details, security_details, business_details,
    trend_direction, score_change_24h, score_change_7d, calculated_at
FROM health.tenant_health_scores
WHERE tenant_id = $1
ORDER BY calculated_at DESC
LIMIT 1;

-- name: GetTenantScore24hAgo :one
SELECT overall_score
FROM health.tenant_health_scores
WHERE tenant_id = $1
    AND calculated_at >= NOW() - INTERVAL '24 hours'
    AND calculated_at <  NOW() - INTERVAL '23 hours'
ORDER BY calculated_at DESC
LIMIT 1;

-- name: GetTenantScore7dAgo :one
SELECT overall_score
FROM health.tenant_health_scores
WHERE tenant_id = $1
    AND calculated_at >= NOW() - INTERVAL '7 days'
    AND calculated_at <  NOW() - INTERVAL '6 days 23 hours'
ORDER BY calculated_at DESC
LIMIT 1;

-- name: UpsertTenantHealthScore :one
INSERT INTO health.tenant_health_scores (
    tenant_id, overall_score, overall_status,
    performance_score, resource_score, activity_score, security_score, business_score,
    performance_details, resource_details, activity_details, security_details, business_details,
    trend_direction, score_change_24h, score_change_7d,
    calculated_at, calculation_duration_ms, data_points_used
) VALUES (
    sqlc.arg(tenant_id), sqlc.arg(overall_score), sqlc.arg(overall_status),
    sqlc.narg(performance_score), sqlc.narg(resource_score), sqlc.narg(activity_score), sqlc.narg(security_score), sqlc.narg(business_score),
    sqlc.arg(performance_details), sqlc.arg(resource_details), sqlc.arg(activity_details), sqlc.arg(security_details), sqlc.arg(business_details),
    sqlc.narg(trend_direction), sqlc.narg(score_change_24h), sqlc.narg(score_change_7d),
    sqlc.arg(calculated_at), sqlc.narg(calculation_duration_ms), sqlc.narg(data_points_used)
)
ON CONFLICT (tenant_id, date_trunc('hour', calculated_at))
DO UPDATE SET
    overall_score = EXCLUDED.overall_score,
    overall_status = EXCLUDED.overall_status,
    performance_score = EXCLUDED.performance_score,
    resource_score = EXCLUDED.resource_score,
    activity_score = EXCLUDED.activity_score,
    security_score = EXCLUDED.security_score,
    business_score = EXCLUDED.business_score,
    trend_direction = EXCLUDED.trend_direction,
    score_change_24h = EXCLUDED.score_change_24h,
    score_change_7d = EXCLUDED.score_change_7d,
    updated_at = NOW()
RETURNING id;

-- name: CountTenantHealthScores :one
SELECT COUNT(*) AS n FROM health.tenant_health_scores;

-- name: AggregateLatestTenantScores :one
SELECT
    COUNT(*) AS total_tenants,
    COUNT(*) FILTER (WHERE overall_status = 'healthy')  AS healthy_tenants,
    COUNT(*) FILTER (WHERE overall_status = 'warning')  AS warning_tenants,
    COUNT(*) FILTER (WHERE overall_status = 'critical') AS critical_tenants,
    COUNT(*) FILTER (WHERE overall_status = 'unknown')  AS unknown_tenants,
    AVG(overall_score)::float8 AS avg_health_score,
    PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY overall_score)::float8 AS median_health_score,
    AVG(performance_score)::float8 AS avg_performance_score,
    AVG(resource_score)::float8   AS avg_resource_score,
    AVG(activity_score)::float8   AS avg_activity_score,
    AVG(security_score)::float8   AS avg_security_score,
    AVG(business_score)::float8   AS avg_business_score
FROM (
    SELECT DISTINCT ON (tenant_id)
        tenant_id, overall_score, overall_status,
        performance_score, resource_score, activity_score, security_score, business_score
    FROM health.tenant_health_scores
    ORDER BY tenant_id, calculated_at DESC
) AS latest_scores;

-- name: GetLatestPlatformHealthAggregate :one
SELECT
    id, total_tenants, healthy_tenants, warning_tenants, critical_tenants, unknown_tenants,
    average_health_score, median_health_score,
    avg_performance_score, avg_resource_score, avg_activity_score, avg_security_score, avg_business_score,
    trend_direction, score_change_24h, score_change_7d,
    top_performers, bottom_performers, snapshot_time
FROM health.platform_health_aggregates
ORDER BY snapshot_time DESC
LIMIT 1;

-- name: InsertPlatformHealthAggregate :one
INSERT INTO health.platform_health_aggregates (
    total_tenants, healthy_tenants, warning_tenants, critical_tenants, unknown_tenants,
    average_health_score, median_health_score,
    avg_performance_score, avg_resource_score, avg_activity_score, avg_security_score, avg_business_score,
    trend_direction, snapshot_time, calculation_duration_ms
) VALUES (
    sqlc.arg(total_tenants), sqlc.arg(healthy_tenants), sqlc.arg(warning_tenants), sqlc.arg(critical_tenants), sqlc.arg(unknown_tenants),
    sqlc.arg(average_health_score), sqlc.narg(median_health_score),
    sqlc.narg(avg_performance_score), sqlc.narg(avg_resource_score), sqlc.narg(avg_activity_score), sqlc.narg(avg_security_score), sqlc.narg(avg_business_score),
    sqlc.narg(trend_direction), sqlc.arg(snapshot_time), sqlc.narg(calculation_duration_ms)
)
RETURNING id;

-- name: GetPerformanceMetrics :one
SELECT
    COUNT(*) AS total_calls,
    COUNT(*) FILTER (WHERE status_code >= 200 AND status_code < 300) AS successful_calls,
    AVG(response_time_ms)::float8 AS avg_response_time
FROM health.api_call_logs
WHERE tenant_id = $1
    AND created_at >= NOW() - INTERVAL '24 hours';

-- name: GetSecurityEventCounts :one
SELECT
    COUNT(*) FILTER (WHERE event_type = 'failed_login'        AND created_at >= NOW() - INTERVAL '24 hours') AS failed_logins_24h,
    COUNT(*) FILTER (WHERE event_type = 'suspicious_activity' AND created_at >= NOW() - INTERVAL '7 days')  AS suspicious_events_7d,
    COUNT(*) FILTER (WHERE event_type = 'permission_violation' AND created_at >= NOW() - INTERVAL '7 days') AS permission_violations_7d
FROM health.security_events
WHERE tenant_id = $1;

-- ── platform analytics / scoring inputs (cross-tenant; run on the super pool) ──
-- Columns are table-qualified so sqlc's analyzer doesn't see created_at/tenant_id
-- as ambiguous across the cross-joined CTEs. make sqlc-gen validates every table +
-- column against schema.sql, so schema drift fails generation (not at runtime).

-- name: TenantGrowthCounts :one
WITH current_tenants AS (SELECT COUNT(*) AS total FROM tenant.organizations o WHERE o.deleted_at IS NULL),
     new_tenants     AS (SELECT COUNT(*) AS cnt FROM tenant.organizations o WHERE o.created_at >= sqlc.arg(since) AND o.deleted_at IS NULL),
     churned_tenants AS (SELECT COUNT(*) AS cnt FROM tenant.organizations o WHERE o.deleted_at >= sqlc.arg(since)),
     active_tenants  AS (SELECT COUNT(DISTINCT u.tenant_id) AS cnt FROM identity.users u WHERE u.last_login_at >= sqlc.arg(since)),
     previous_total  AS (SELECT COUNT(*) AS cnt FROM tenant.organizations o WHERE o.created_at < sqlc.arg(since) AND (o.deleted_at IS NULL OR o.deleted_at >= sqlc.arg(since)))
SELECT ct.total AS current_total, nt.cnt AS new_count, ch.cnt AS churned_count, ac.cnt AS active_count, pt.cnt AS previous_total
FROM current_tenants ct
CROSS JOIN new_tenants nt CROSS JOIN churned_tenants ch CROSS JOIN active_tenants ac CROSS JOIN previous_total pt;

-- name: UserGrowthCounts :one
WITH current_users  AS (SELECT COUNT(*) AS total FROM identity.users u),
     new_users      AS (SELECT COUNT(*) AS cnt FROM identity.users u WHERE u.created_at >= sqlc.arg(since)),
     active_users   AS (SELECT COUNT(*) AS cnt FROM identity.users u WHERE u.last_login_at >= sqlc.arg(since)),
     previous_users AS (SELECT COUNT(*) AS cnt FROM identity.users u WHERE u.created_at < sqlc.arg(since))
SELECT cu.total AS current_total, nu.cnt AS new_count, au.cnt AS active_count, pu.cnt AS previous_total
FROM current_users cu CROSS JOIN new_users nu CROSS JOIN active_users au CROSS JOIN previous_users pu;

-- name: PropertyGrowthCounts :one
WITH current_props  AS (SELECT COUNT(*) AS total FROM property.properties p),
     new_props      AS (SELECT COUNT(*) AS cnt FROM property.properties p WHERE p.created_at >= sqlc.arg(since)),
     previous_props AS (SELECT COUNT(*) AS cnt FROM property.properties p WHERE p.created_at < sqlc.arg(since))
SELECT cp.total AS current_total, np.cnt AS new_count, pp.cnt AS previous_total
FROM current_props cp CROSS JOIN new_props np CROSS JOIN previous_props pp;

-- name: UsageStatsCounts :one
WITH tenant_count  AS (SELECT COUNT(*) AS cnt FROM tenant.organizations o WHERE o.deleted_at IS NULL),
     storage_stats AS (SELECT COALESCE(SUM(s.used_bytes), 0)::bigint AS total_storage, COALESCE(AVG(s.used_bytes), 0)::bigint AS avg_storage FROM storage.tenant_storage_usage s),
     active_users  AS (SELECT COUNT(*) AS cnt FROM identity.users u WHERE u.last_login_at >= sqlc.arg(since)),
     props         AS (SELECT COUNT(*) AS cnt FROM property.properties p),
     leases        AS (SELECT COUNT(*) AS cnt FROM rental.leases l WHERE l.status = 'active'),
     maint         AS (SELECT COUNT(*) AS cnt FROM maintenance.maintenance_requests m WHERE m.created_at >= sqlc.arg(since)),
     pays          AS (SELECT COUNT(*) AS cnt FROM financial.payments f WHERE f.payment_date >= sqlc.arg(since))
SELECT tc.cnt AS tenant_count, ss.total_storage, ss.avg_storage, au.cnt AS active_users,
       p.cnt AS properties, l.cnt AS leases, m.cnt AS maintenance, pay.cnt AS payments
FROM tenant_count tc
CROSS JOIN storage_stats ss CROSS JOIN active_users au CROSS JOIN props p
CROSS JOIN leases l CROSS JOIN maint m CROSS JOIN pays pay;

-- name: HealthStatusDistribution :many
SELECT latest.overall_status AS category, COUNT(DISTINCT latest.tenant_id) AS cnt
FROM (
    SELECT DISTINCT ON (ths.tenant_id) ths.tenant_id, ths.overall_status
    FROM health.tenant_health_scores ths
    ORDER BY ths.tenant_id, ths.calculated_at DESC
) latest
GROUP BY latest.overall_status;

-- name: SizeDistribution :many
SELECT (CASE WHEN ts.user_count < 10 THEN 'small' WHEN ts.user_count <= 50 THEN 'medium' ELSE 'large' END)::text AS category, COUNT(*) AS cnt
FROM (
    SELECT o.id, COUNT(u.id) AS user_count
    FROM tenant.organizations o
    LEFT JOIN identity.users u ON u.tenant_id = o.id
    WHERE o.deleted_at IS NULL
    GROUP BY o.id
) ts
GROUP BY category;

-- name: ActivityDistribution :many
SELECT (CASE
    WHEN ta.last_active >= NOW() - INTERVAL '24 hours' THEN 'very_active'
    WHEN ta.last_active >= NOW() - INTERVAL '7 days'  THEN 'active'
    WHEN ta.last_active >= NOW() - INTERVAL '30 days' THEN 'inactive'
    ELSE 'dormant' END)::text AS category, COUNT(*) AS cnt
FROM (
    SELECT o.id, MAX(u.last_login_at) AS last_active
    FROM tenant.organizations o
    LEFT JOIN identity.users u ON u.tenant_id = o.id
    WHERE o.deleted_at IS NULL
    GROUP BY o.id
) ta
GROUP BY category;

-- name: TenantBusinessCounts :one
SELECT
    (SELECT COUNT(*) FROM property.properties p WHERE p.tenant_id = sqlc.arg(tenant_id)) AS properties_managed,
    (SELECT COUNT(*) FROM rental.leases l WHERE l.tenant_id = sqlc.arg(tenant_id) AND l.status = 'active') AS active_leases,
    (SELECT COUNT(*) FROM financial.payments f WHERE f.tenant_id = sqlc.arg(tenant_id) AND f.payment_date >= NOW() - INTERVAL '30 days') AS payments_30d;

-- name: TenantActivityCounts :one
SELECT
    COUNT(DISTINCT u.id) AS total_users,
    COUNT(DISTINCT u.id) FILTER (WHERE u.last_login_at >= NOW() - INTERVAL '24 hours') AS active_users_24h,
    COUNT(DISTINCT u.id) FILTER (WHERE u.last_login_at >= NOW() - INTERVAL '7 days')  AS active_users_7d
FROM identity.users u
WHERE u.tenant_id = sqlc.arg(tenant_id);

-- ── B2: population writes (api_call_logs via batched CopyFrom; security_events sync) ──

-- name: InsertApiCallLogs :copyfrom
INSERT INTO health.api_call_logs (tenant_id, method, path, status_code, response_time_ms, user_id, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: InsertSecurityEvent :exec
INSERT INTO health.security_events (tenant_id, event_type, user_id, ip_address, details)
VALUES (sqlc.arg(tenant_id), sqlc.arg(event_type), sqlc.narg(user_id), sqlc.narg(ip_address), sqlc.narg(details));

-- name: DeleteApiCallLogsOlderThan :execrows
DELETE FROM health.api_call_logs WHERE created_at < sqlc.arg(cutoff);

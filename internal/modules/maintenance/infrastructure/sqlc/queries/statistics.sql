-- maintenance statistics — read-only aggregation over the maintenance entity
-- tables (contractors, maintenance_requests, work_orders), all FORCE row-level
-- security, so every query is bound to a tx from database.InTenantTx. There is no
-- statistics table. Costs live in the estimated_cost/actual_cost jsonb; contractor
-- availability/insurance live in the availability_schedule/insurance_info jsonb.
-- Optional date ranges are carried as nullable args (NULL ⇒ unfiltered).

-- ===== Request statistics ====================================================

-- name: StatCountRequests :one
SELECT count(*) FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'));

-- name: StatRequestsByStatus :many
SELECT status, COUNT(*) AS count FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
GROUP BY status;

-- name: StatCountEmergencyRequests :one
SELECT count(*) FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
  AND priority = 'emergency';

-- name: StatRequestsByCategory :many
SELECT category, COUNT(*) AS count FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
GROUP BY category;

-- name: StatRequestsByPriority :many
SELECT priority, COUNT(*) AS count FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
GROUP BY priority;

-- name: StatCountOverdueRequests :one
SELECT count(*) FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
  AND status NOT IN ('completed','cancelled')
  AND (urgent_by < now() OR requested_at < now() - interval '7 days');

-- name: StatRequestAvgResolution :one
SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - requested_at))/3600), 0)::float8 AS value
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
  AND status = 'completed' AND completed_at IS NOT NULL;

-- name: StatRequestAvgResponse :one
SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (assigned_at - requested_at))/3600), 0)::float8 AS value
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
  AND assigned_at IS NOT NULL;

-- name: StatRequestAvgSatisfaction :one
SELECT COALESCE(AVG(satisfaction_rating), 0)::float8 AS value
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
  AND satisfaction_rating IS NOT NULL;

-- name: StatRequestCosts :one
SELECT
    COALESCE(SUM((actual_cost->>'amount')::numeric), 0)::float8 AS total,
    COALESCE(AVG((actual_cost->>'amount')::numeric), 0)::float8 AS avg
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
  AND actual_cost IS NOT NULL;

-- ===== Work order statistics =================================================

-- name: StatCountWorkOrders :one
SELECT count(*) FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'));

-- name: StatWorkOrdersByStatus :many
SELECT status, COUNT(*) AS count FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
GROUP BY status;

-- name: StatCountOverdueWorkOrders :one
SELECT count(*) FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
  AND scheduled_end_date IS NOT NULL AND scheduled_end_date < now()
  AND status NOT IN ('completed','cancelled');

-- name: StatWorkOrdersByType :many
SELECT type, COUNT(*) AS count FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
GROUP BY type;

-- name: StatWorkOrdersByCategory :many
SELECT category, COUNT(*) AS count FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
GROUP BY category;

-- name: StatWorkOrderAvgCompletion :one
SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (actual_end_date - actual_start_date))/3600), 0)::float8 AS value
FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
  AND actual_start_date IS NOT NULL AND actual_end_date IS NOT NULL;

-- name: StatWorkOrderOnTime :one
SELECT
    COUNT(*) AS total,
    COALESCE(SUM(CASE WHEN actual_end_date <= scheduled_end_date THEN 1 ELSE 0 END), 0)::bigint AS on_time
FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
  AND scheduled_end_date IS NOT NULL AND actual_end_date IS NOT NULL;

-- name: StatWorkOrderAvgQuality :one
SELECT COALESCE(AVG(quality_rating), 0)::float8 AS value
FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'))
  AND quality_rating IS NOT NULL;

-- name: StatWorkOrderCosts :one
SELECT
    COALESCE(SUM((estimated_cost->>'amount')::numeric), 0)::float8 AS total_estimated,
    COALESCE(SUM((actual_cost->>'amount')::numeric), 0)::float8 AS total_actual,
    COALESCE(AVG((actual_cost->>'amount')::numeric), 0)::float8 AS avg_actual
FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR created_at <= sqlc.narg('end'));

-- ===== Contractor statistics =================================================

-- name: StatCountContractors :one
SELECT count(*) FROM maintenance.contractors WHERE tenant_id = $1;

-- name: StatCountActiveContractors :one
SELECT count(*) FROM maintenance.contractors WHERE tenant_id = $1 AND status = 'active';

-- name: StatCountAvailableContractors :one
SELECT count(*) FROM maintenance.contractors
WHERE tenant_id = $1 AND status = 'active'
  AND (availability_schedule->>'is_active')::boolean IS TRUE
  AND COALESCE((availability_schedule->>'current_workload')::int, 0) < COALESCE((availability_schedule->>'max_concurrent_jobs')::int, 0)
  AND (availability_schedule->>'booked_until' IS NULL OR (availability_schedule->>'booked_until')::timestamptz <= now());

-- name: StatContractorsByStatus :many
SELECT status, COUNT(*) AS count FROM maintenance.contractors
WHERE tenant_id = $1 GROUP BY status;

-- name: StatContractorAvgRating :one
SELECT COALESCE(AVG(rating), 0)::float8 AS value FROM maintenance.contractors
WHERE tenant_id = $1 AND rating > 0;

-- name: StatCountPreferredVendors :one
SELECT count(*) FROM maintenance.contractors WHERE tenant_id = $1 AND preferred_vendor = true;

-- name: StatCountContractorsWithInsurance :one
SELECT count(*) FROM maintenance.contractors
WHERE tenant_id = $1 AND (insurance_info->>'has_insurance')::boolean IS TRUE;

-- name: StatCountExpiringInsurance :one
SELECT count(*) FROM maintenance.contractors
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (insurance_info->>'has_insurance')::boolean IS TRUE
  AND insurance_info->>'expiry_date' IS NOT NULL
  AND (insurance_info->>'expiry_date')::timestamptz <= sqlc.arg('cutoff')::timestamptz
  AND (insurance_info->>'expiry_date')::timestamptz > now();

-- ===== Trends ================================================================

-- name: StatRequestsTrend :many
SELECT date_trunc(sqlc.arg('unit')::text, requested_at)::timestamptz AS d, 0::float8 AS v, COUNT(*) AS c
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id') AND requested_at BETWEEN sqlc.arg('start') AND sqlc.arg('end')
GROUP BY d ORDER BY d;

-- name: StatCompletionTrend :many
SELECT date_trunc(sqlc.arg('unit')::text, actual_end_date)::timestamptz AS d, 0::float8 AS v, COUNT(*) AS c
FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id') AND status = 'completed' AND actual_end_date BETWEEN sqlc.arg('start') AND sqlc.arg('end')
GROUP BY d ORDER BY d;

-- name: StatCostTrend :many
SELECT date_trunc(sqlc.arg('unit')::text, actual_end_date)::timestamptz AS d,
       COALESCE(SUM((actual_cost->>'amount')::numeric), 0)::float8 AS v,
       COUNT(*) AS c
FROM maintenance.work_orders
WHERE tenant_id = sqlc.arg('tenant_id') AND status = 'completed'
  AND actual_end_date BETWEEN sqlc.arg('start') AND sqlc.arg('end') AND actual_cost IS NOT NULL
GROUP BY d ORDER BY d;

-- name: StatSatisfactionTrend :many
SELECT date_trunc(sqlc.arg('unit')::text, completed_at)::timestamptz AS d,
       COALESCE(AVG(satisfaction_rating), 0)::float8 AS v,
       COUNT(*) AS c
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id') AND status = 'completed'
  AND completed_at BETWEEN sqlc.arg('start') AND sqlc.arg('end') AND satisfaction_rating IS NOT NULL
GROUP BY d ORDER BY d;

-- ===== Category / contractor performance =====================================

-- name: StatCategoryPerformance :many
SELECT category,
       COUNT(*) AS total,
       COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0)::bigint AS completed,
       COALESCE(AVG(CASE WHEN completed_at IS NOT NULL THEN EXTRACT(EPOCH FROM (completed_at - requested_at))/3600 END), 0)::float8 AS avg_resolution,
       COALESCE(AVG((actual_cost->>'amount')::numeric), 0)::float8 AS avg_cost,
       COALESCE(AVG(satisfaction_rating), 0)::float8 AS avg_satisfaction
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('start')::timestamptz IS NULL OR requested_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR requested_at <= sqlc.narg('end'))
GROUP BY category;

-- name: StatContractorPerformance :many
SELECT wo.contractor_id AS contractor_id,
       COALESCE(c.company_name, '') AS company_name,
       COUNT(*) AS total,
       COALESCE(SUM(CASE WHEN wo.status = 'completed' THEN 1 ELSE 0 END), 0)::bigint AS completed,
       COALESCE(AVG(CASE WHEN wo.actual_start_date IS NOT NULL AND wo.actual_end_date IS NOT NULL THEN EXTRACT(EPOCH FROM (wo.actual_end_date - wo.actual_start_date))/3600 END), 0)::float8 AS avg_completion,
       COALESCE(AVG(CASE WHEN wo.scheduled_end_date IS NOT NULL AND wo.actual_end_date IS NOT NULL THEN CASE WHEN wo.actual_end_date <= wo.scheduled_end_date THEN 1 ELSE 0 END END) * 100, 0)::float8 AS on_time,
       COALESCE(AVG(wo.quality_rating), 0)::float8 AS avg_quality,
       COALESCE(SUM((wo.actual_cost->>'amount')::numeric), 0)::float8 AS total_cost,
       COALESCE(AVG((wo.actual_cost->>'amount')::numeric), 0)::float8 AS avg_cost
FROM maintenance.work_orders wo
LEFT JOIN maintenance.contractors c ON wo.contractor_id = c.id
WHERE wo.tenant_id = sqlc.arg('tenant_id') AND wo.contractor_id IS NOT NULL
  AND (sqlc.narg('start')::timestamptz IS NULL OR wo.created_at >= sqlc.narg('start'))
  AND (sqlc.narg('end')::timestamptz IS NULL OR wo.created_at <= sqlc.narg('end'))
GROUP BY wo.contractor_id, c.company_name;

-- ===== Forecast ==============================================================

-- name: StatCountHistoricalRequests :one
SELECT count(*) FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id') AND requested_at >= sqlc.arg('since');

-- name: StatAvgHistoricalCost :one
SELECT COALESCE(AVG((actual_cost->>'amount')::numeric), 0)::float8 AS value
FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id') AND actual_cost IS NOT NULL AND requested_at >= sqlc.arg('since');

-- name: StatHighRiskCategories :many
SELECT category, COUNT(*) AS count FROM maintenance.maintenance_requests
WHERE tenant_id = sqlc.arg('tenant_id') AND requested_at >= sqlc.arg('since')
GROUP BY category
HAVING COUNT(*) > sqlc.arg('threshold')::bigint
ORDER BY COUNT(*) DESC;

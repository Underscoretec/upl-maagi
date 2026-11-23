-- messaging.schedule_execution_history — GLOBAL execution log (no tenant_id / no
-- RLS). Every query is bound to a tx from database.RunInSystemTx. Mirrors the
-- GORM PostgresScheduleExecutionRepository.

-- name: CreateScheduleExecution :exec
INSERT INTO messaging.schedule_execution_history (
    id, tenant_schedule_id, executed_at, completed_at, duration_ms,
    status, items_processed, items_successful, items_failed,
    error_message, execution_errors, event_id, event_type, metadata
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9,
    $10, $11, $12, $13, $14
);

-- name: GetScheduleExecutionByID :one
SELECT * FROM messaging.schedule_execution_history
WHERE id = $1;

-- name: GetLatestScheduleExecution :one
SELECT * FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1
ORDER BY executed_at DESC
LIMIT 1;

-- name: UpdateScheduleExecution :execrows
-- Full-column rewrite of the mutable columns WHERE id (correct load-modify-save;
-- GORM's Updates() skipped zero-value fields).
UPDATE messaging.schedule_execution_history SET
    tenant_schedule_id = $2,
    executed_at = $3,
    completed_at = $4,
    duration_ms = $5,
    status = $6,
    items_processed = $7,
    items_successful = $8,
    items_failed = $9,
    error_message = $10,
    execution_errors = $11,
    event_id = $12,
    event_type = $13,
    metadata = $14
WHERE id = $1;

-- name: DeleteScheduleExecution :execrows
DELETE FROM messaging.schedule_execution_history WHERE id = $1;

-- name: DeleteScheduleExecutionsOlderThan :execrows
DELETE FROM messaging.schedule_execution_history WHERE executed_at < $1;

-- name: ListScheduleExecutions :many
-- Dynamic filter + sort, mirroring applyFilters. All filters optional (narg).
-- only_successful/only_failed are additive predicates matching the GORM path.
SELECT * FROM messaging.schedule_execution_history
WHERE (sqlc.narg('tenant_schedule_id')::uuid IS NULL OR tenant_schedule_id = sqlc.narg('tenant_schedule_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('executed_after')::timestamptz IS NULL OR executed_at > sqlc.narg('executed_after'))
  AND (sqlc.narg('executed_before')::timestamptz IS NULL OR executed_at < sqlc.narg('executed_before'))
  AND (sqlc.narg('min_duration')::int IS NULL OR duration_ms >= sqlc.narg('min_duration'))
  AND (sqlc.narg('max_duration')::int IS NULL OR duration_ms <= sqlc.narg('max_duration'))
  AND (NOT sqlc.arg('only_successful')::bool OR status = 'completed')
  AND (NOT sqlc.arg('only_failed')::bool OR status = 'failed')
ORDER BY
    CASE WHEN sqlc.arg('sort_by') = 'executed_at'     AND sqlc.arg('sort_order') = 'asc'  THEN executed_at END ASC,
    CASE WHEN sqlc.arg('sort_by') = 'executed_at'     AND sqlc.arg('sort_order') = 'desc' THEN executed_at END DESC,
    CASE WHEN sqlc.arg('sort_by') = 'duration_ms'     AND sqlc.arg('sort_order') = 'asc'  THEN duration_ms END ASC,
    CASE WHEN sqlc.arg('sort_by') = 'duration_ms'     AND sqlc.arg('sort_order') = 'desc' THEN duration_ms END DESC,
    CASE WHEN sqlc.arg('sort_by') = 'items_processed' AND sqlc.arg('sort_order') = 'asc'  THEN items_processed END ASC,
    CASE WHEN sqlc.arg('sort_by') = 'items_processed' AND sqlc.arg('sort_order') = 'desc' THEN items_processed END DESC,
    executed_at DESC
LIMIT sqlc.narg('lim')::int OFFSET COALESCE(sqlc.narg('off')::int, 0);

-- name: CountScheduleExecutions :one
SELECT COUNT(*) FROM messaging.schedule_execution_history
WHERE (sqlc.narg('tenant_schedule_id')::uuid IS NULL OR tenant_schedule_id = sqlc.narg('tenant_schedule_id'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('executed_after')::timestamptz IS NULL OR executed_at > sqlc.narg('executed_after'))
  AND (sqlc.narg('executed_before')::timestamptz IS NULL OR executed_at < sqlc.narg('executed_before'))
  AND (sqlc.narg('min_duration')::int IS NULL OR duration_ms >= sqlc.narg('min_duration'))
  AND (sqlc.narg('max_duration')::int IS NULL OR duration_ms <= sqlc.narg('max_duration'))
  AND (NOT sqlc.arg('only_successful')::bool OR status = 'completed')
  AND (NOT sqlc.arg('only_failed')::bool OR status = 'failed');

-- name: GetScheduleExecutionStats :one
-- Combined aggregation for one schedule (percentile_cont/AVG/MIN/MAX/SUM ignore
-- NULL duration_ms automatically). Rates + trend are computed in Go.
SELECT
    COUNT(*)                                                                    AS total_executions,
    COUNT(*) FILTER (WHERE status = 'completed')                                AS successful_executions,
    COUNT(*) FILTER (WHERE status = 'failed')                                   AS failed_executions,
    COALESCE(SUM(items_processed), 0)::bigint                                   AS total_items_processed,
    COALESCE(SUM(items_successful), 0)::bigint                                  AS total_items_successful,
    COALESCE(SUM(items_failed), 0)::bigint                                     AS total_items_failed,
    COALESCE(AVG(duration_ms), 0)::float8                                       AS avg_duration_ms,
    COALESCE(MIN(duration_ms), 0)::float8                                       AS min_duration_ms,
    COALESCE(MAX(duration_ms), 0)::float8                                       AS max_duration_ms,
    COALESCE(SUM(duration_ms), 0)::float8                                       AS total_duration_ms,
    MAX(executed_at)::timestamptz                                               AS last_execution_at,
    MIN(executed_at)::timestamptz                                               AS first_execution_at,
    COALESCE(percentile_cont(0.95) WITHIN GROUP (ORDER BY duration_ms), 0)::float8 AS p95_duration_ms,
    COALESCE(percentile_cont(0.5)  WITHIN GROUP (ORDER BY duration_ms), 0)::float8 AS median_duration_ms
FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1;

-- name: ListRecentScheduleExecutionStatuses :many
-- Last N statuses (any status), newest first — backs the recent-success-rate calc.
SELECT status FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1
ORDER BY executed_at DESC
LIMIT sqlc.arg('lim')::int;

-- name: ListTerminalScheduleExecutionStatuses :many
-- Last N completed/failed statuses, newest first — backs the consecutive calc.
SELECT status FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1
  AND status IN ('completed', 'failed')
ORDER BY executed_at DESC
LIMIT sqlc.arg('lim')::int;

-- name: ListRecentScheduleExecutions :many
SELECT * FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1
ORDER BY executed_at DESC
LIMIT sqlc.arg('lim')::int;

-- name: ListFailedScheduleExecutions :many
-- limit <= 0 ⇒ no limit (LIMIT NULL); matches the GORM guard.
SELECT * FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1 AND status = 'failed'
ORDER BY executed_at DESC
LIMIT sqlc.narg('lim')::int;

-- name: ListLongRunningScheduleExecutions :many
SELECT * FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1 AND duration_ms > sqlc.arg('threshold_ms')::int
ORDER BY duration_ms DESC
LIMIT 100;

-- name: GetScheduleExecutionAvgDurationByHour :many
SELECT
    EXTRACT(HOUR FROM executed_at)::int AS hour,
    AVG(duration_ms)::float8            AS average_duration
FROM messaging.schedule_execution_history
WHERE tenant_schedule_id = $1 AND duration_ms IS NOT NULL
GROUP BY EXTRACT(HOUR FROM executed_at)
ORDER BY hour;

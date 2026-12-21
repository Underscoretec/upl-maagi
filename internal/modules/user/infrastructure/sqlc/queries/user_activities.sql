-- identity.user_activities — FORCE row-level security. Every query is
-- bound to a tx from database.InTenantTx (SET LOCAL ROLE + app.current_tenant_id).
-- jsonb columns (changes, old_values, new_values, location, device_info,
-- security_flags, metadata, audit_trail) round-trip as raw bytes; text[] columns
-- (tags, compliance_flags) map to []string; duration is a BIGINT (nanoseconds).
-- Mirrors UserActivityRepository.
--
-- NOTE: compliance_flags is text[] (NOT jsonb — see the creating migration), so
-- its "has flags" predicate uses array_length(), not jsonb_array_length() (which
-- the retired raw SQL used and which errored at runtime — those analytics paths
-- were dead). security_flags is genuinely jsonb and keeps jsonb_array_length().

-- name: CreateUserActivity :exec
INSERT INTO identity.user_activities (
    id, tenant_id, created_at, updated_at, created_by, updated_by, user_id,
    action, resource, resource_id, category, severity,
    description, changes, old_values, new_values,
    ip_address, user_agent, session_id, request_id,
    location, device_info, duration, started_at, completed_at,
    status, error_message, error_code,
    property_id, lease_id, invoice_id, work_order_id,
    risk_score, security_flags, tags, metadata,
    compliance_flags, audit_trail
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18, $19, $20,
    $21, $22, $23, $24, $25,
    $26, $27, $28,
    $29, $30, $31, $32,
    $33, $34, $35, $36,
    $37, $38
);

-- name: GetActivityByID :many
SELECT * FROM identity.user_activities
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: UpdateUserActivity :execrows
-- Immutable: id, tenant_id, created_at, created_by. updated_at is passed by the
-- repo (time.Now().UTC()).
UPDATE identity.user_activities SET
    updated_at = sqlc.arg('updated_at'),
    updated_by = sqlc.arg('updated_by'),
    user_id = sqlc.arg('user_id'),
    action = sqlc.arg('action'),
    resource = sqlc.arg('resource'),
    resource_id = sqlc.arg('resource_id'),
    category = sqlc.arg('category'),
    severity = sqlc.arg('severity'),
    description = sqlc.arg('description'),
    changes = sqlc.arg('changes'),
    old_values = sqlc.arg('old_values'),
    new_values = sqlc.arg('new_values'),
    ip_address = sqlc.arg('ip_address'),
    user_agent = sqlc.arg('user_agent'),
    session_id = sqlc.arg('session_id'),
    request_id = sqlc.arg('request_id'),
    location = sqlc.arg('location'),
    device_info = sqlc.arg('device_info'),
    duration = sqlc.arg('duration'),
    started_at = sqlc.arg('started_at'),
    completed_at = sqlc.arg('completed_at'),
    status = sqlc.arg('status'),
    error_message = sqlc.arg('error_message'),
    error_code = sqlc.arg('error_code'),
    property_id = sqlc.arg('property_id'),
    lease_id = sqlc.arg('lease_id'),
    invoice_id = sqlc.arg('invoice_id'),
    work_order_id = sqlc.arg('work_order_id'),
    risk_score = sqlc.arg('risk_score'),
    security_flags = sqlc.arg('security_flags'),
    tags = sqlc.arg('tags'),
    metadata = sqlc.arg('metadata'),
    compliance_flags = sqlc.arg('compliance_flags'),
    audit_trail = sqlc.arg('audit_trail')
WHERE id = sqlc.arg('id') AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteUserActivity :execrows
DELETE FROM identity.user_activities
WHERE id = $1 AND tenant_id = $2;

-- --- simple finders (ORDER BY started_at DESC, paginated) ---

-- name: GetActivitiesByUserID :many
SELECT * FROM identity.user_activities
WHERE user_id = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByAction :many
SELECT * FROM identity.user_activities
WHERE action = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByResource :many
SELECT * FROM identity.user_activities
WHERE resource = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByCategory :many
SELECT * FROM identity.user_activities
WHERE category = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesBySeverity :many
SELECT * FROM identity.user_activities
WHERE severity = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByStatus :many
SELECT * FROM identity.user_activities
WHERE status = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByDateRange :many
SELECT * FROM identity.user_activities
WHERE started_at >= $1 AND started_at <= $2 AND tenant_id = $3
ORDER BY started_at DESC LIMIT $4 OFFSET $5;

-- name: GetActivitiesByResourceID :many
SELECT * FROM identity.user_activities
WHERE resource_id = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByPropertyIDs :many
-- Portfolio-scoped read for Home/My Work's "portfolio activity" block (Phase 3):
-- activities whose property_id is in the caller's managed-property set
-- (property.properties.manager_id — resolved by the caller before this query).
SELECT * FROM identity.user_activities
WHERE property_id = ANY($1::uuid[]) AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesByIPAddress :many
SELECT * FROM identity.user_activities
WHERE ip_address = $1 AND tenant_id = $2
ORDER BY started_at DESC LIMIT $3 OFFSET $4;

-- name: GetHighRiskActivities :many
SELECT * FROM identity.user_activities
WHERE risk_score >= $1 AND tenant_id = $2
ORDER BY risk_score DESC, started_at DESC LIMIT $3 OFFSET $4;

-- name: GetActivitiesWithSecurityFlags :many
SELECT * FROM identity.user_activities
WHERE jsonb_array_length(security_flags) > 0 AND tenant_id = $1
ORDER BY started_at DESC LIMIT $2 OFFSET $3;

-- --- non-paged finders ---

-- name: GetSuspiciousActivities :many
SELECT * FROM identity.user_activities
WHERE (risk_score > 50 OR jsonb_array_length(security_flags) > 0)
  AND started_at >= $1 AND tenant_id = $2
ORDER BY risk_score DESC, started_at DESC;

-- name: GetFailedActivities :many
SELECT * FROM identity.user_activities
WHERE status = $1 AND started_at >= $2 AND tenant_id = $3
ORDER BY started_at DESC;

-- name: GetActivitiesBySessionID :many
SELECT * FROM identity.user_activities
WHERE session_id = $1 AND tenant_id = $2
ORDER BY started_at ASC;

-- name: GetActivityAuditTrail :many
-- resource_id compared as text so the caller can pass the raw string exactly as
-- the retired raw-pgx path did (it bound a Go string against the uuid column).
SELECT * FROM identity.user_activities
WHERE resource = sqlc.arg('resource')
  AND resource_id::text = sqlc.arg('resource_id_text')::text
  AND tenant_id = sqlc.arg('tenant_id')
ORDER BY started_at ASC;

-- name: GetComplianceReport :many
SELECT * FROM identity.user_activities
WHERE array_length(compliance_flags, 1) > 0
  AND started_at >= $1 AND started_at <= $2 AND tenant_id = $3
ORDER BY started_at DESC;

-- name: GetUserAccessLog :many
SELECT * FROM identity.user_activities
WHERE user_id = $1 AND category = $2 AND started_at >= $3 AND started_at <= $4 AND tenant_id = $5
ORDER BY started_at DESC;

-- name: DistinctIPsForUserSince :many
SELECT DISTINCT ip_address FROM identity.user_activities
WHERE user_id = $1 AND started_at >= $2 AND tenant_id = $3 AND ip_address IS NOT NULL;

-- --- dynamic filters ---

-- name: SearchActivities :many
SELECT * FROM identity.user_activities
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('search')::text IS NULL
       OR app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
       OR app.search_key(action) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
       OR app.search_key(resource) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%')
  AND (sqlc.narg('user_id')::uuid IS NULL OR user_id = sqlc.narg('user_id'))
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('severity')::text IS NULL OR severity = sqlc.narg('severity'))
ORDER BY started_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: GetActivitiesByFilters :many
SELECT * FROM identity.user_activities
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('user_ids')::uuid[] IS NULL OR user_id = ANY(sqlc.narg('user_ids')::uuid[]))
  AND (sqlc.narg('actions')::text[] IS NULL OR action = ANY(sqlc.narg('actions')::text[]))
  AND (sqlc.narg('resources')::text[] IS NULL OR resource = ANY(sqlc.narg('resources')::text[]))
  AND (sqlc.narg('categories')::text[] IS NULL OR category = ANY(sqlc.narg('categories')::text[]))
  AND (sqlc.narg('severities')::text[] IS NULL OR severity = ANY(sqlc.narg('severities')::text[]))
  AND (sqlc.narg('statuses')::text[] IS NULL OR status = ANY(sqlc.narg('statuses')::text[]))
  AND (sqlc.narg('min_risk_score')::double precision IS NULL OR risk_score >= sqlc.narg('min_risk_score'))
  AND (sqlc.narg('max_risk_score')::double precision IS NULL OR risk_score <= sqlc.narg('max_risk_score'))
  AND (NOT sqlc.arg('has_security_flags')::boolean OR jsonb_array_length(security_flags) > 0)
  AND (NOT sqlc.arg('has_compliance_flags')::boolean OR array_length(compliance_flags, 1) > 0)
  AND (sqlc.narg('start_date')::timestamptz IS NULL OR started_at >= sqlc.narg('start_date'))
  AND (sqlc.narg('end_date')::timestamptz IS NULL OR started_at <= sqlc.narg('end_date'))
  AND (sqlc.narg('tags')::text[] IS NULL OR tags && sqlc.narg('tags')::text[])
ORDER BY started_at DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- --- bulk / maintenance ---

-- name: BulkUpdateActivityStatus :exec
UPDATE identity.user_activities
SET status = sqlc.arg('status'), updated_at = sqlc.arg('updated_at')
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');

-- name: DeleteOldActivities :execrows
DELETE FROM identity.user_activities
WHERE started_at < $1 AND tenant_id = $2;

-- name: ArchiveActivities :exec
UPDATE identity.user_activities
SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{archived}', 'true'::jsonb)
WHERE id = ANY(sqlc.arg('ids')::uuid[]) AND tenant_id = sqlc.arg('tenant_id');

-- --- analytics (GROUP BY aggregations) ---

-- name: CountActivitiesByCategoryForUserSince :many
SELECT category, count(*) AS count
FROM identity.user_activities
WHERE user_id = $1 AND started_at >= $2 AND tenant_id = $3
GROUP BY category;

-- name: TopActionsForUserSince :many
SELECT action, count(*) AS count
FROM identity.user_activities
WHERE user_id = $1 AND started_at >= $2 AND tenant_id = $3
GROUP BY action
ORDER BY count(*) DESC
LIMIT 10;

-- name: AvgRiskScoreForUserSince :one
-- COALESCE(...,0) so an empty match set yields 0.0 (non-null), matching the
-- retired repo which left avgRisk at 0 when AVG returned SQL NULL.
SELECT COALESCE(AVG(risk_score), 0)::double precision AS avg
FROM identity.user_activities
WHERE user_id = $1 AND started_at >= $2 AND tenant_id = $3;

-- name: CountActivitiesBySeveritySince :many
SELECT severity, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY severity;

-- name: CountHighRiskActivitiesSince :one
SELECT count(*)
FROM identity.user_activities
WHERE risk_score >= 50 AND started_at >= $1 AND tenant_id = $2;

-- name: AvgActivityDurationSince :one
-- COALESCE(...,0) so an empty match set yields 0.0 (non-null), matching the
-- retired repo which reported 0.0 when AVG returned SQL NULL.
SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - started_at))), 0)::double precision AS avg
FROM identity.user_activities
WHERE completed_at IS NOT NULL AND started_at >= $1 AND tenant_id = $2;

-- name: CountActivitiesByActionSince :many
SELECT action, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY action;

-- name: CountActivitiesByResourceSince :many
SELECT resource, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY resource;

-- name: CountActivitiesByCategorySince :many
SELECT category, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY category;

-- name: CountActivitiesByStatusSince :many
SELECT status, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY status;

-- name: TopActionsSince :many
SELECT action, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY action
ORDER BY count(*) DESC
LIMIT $3;

-- name: TopResourcesSince :many
SELECT resource, count(*) AS count
FROM identity.user_activities
WHERE started_at >= $1 AND tenant_id = $2
GROUP BY resource
ORDER BY count(*) DESC
LIMIT $3;

-- name: ActivityDailyTrendsForUserSince :many
SELECT to_char(DATE(started_at), 'YYYY-MM-DD') AS day, count(*) AS count
FROM identity.user_activities
WHERE user_id = $1 AND started_at >= $2 AND tenant_id = $3
GROUP BY DATE(started_at)
ORDER BY DATE(started_at) ASC;

-- owner.owner_activities — portal activity feed CRUD + recent/urgent (sqlc).
-- RLS-forced; bound via RunInTenantTx/InTenantTx. metadata jsonb → json.RawMessage.
-- Domain embeds Entity (no Version field); the version column keeps its DB default.

-- name: GetActivityByID :one
SELECT id, owner_id, activity_type, activity_description,
       COALESCE(activity_title,'') AS activity_title,
       COALESCE(related_entity_type,'') AS related_entity_type, related_entity_id,
       related_property_id, COALESCE(metadata,'{}'::jsonb) AS metadata,
       COALESCE(severity,'info') AS severity, COALESCE(created_at,now()) AS created_at,
       created_by, tenant_id
FROM owner.owner_activities
WHERE id = $1 AND tenant_id = $2;

-- name: GetRecentActivities :many
SELECT id, owner_id, activity_type, activity_description,
       COALESCE(activity_title,'') AS activity_title,
       COALESCE(related_entity_type,'') AS related_entity_type, related_entity_id,
       related_property_id, COALESCE(metadata,'{}'::jsonb) AS metadata,
       COALESCE(severity,'info') AS severity, COALESCE(created_at,now()) AS created_at,
       created_by, tenant_id
FROM owner.owner_activities
WHERE tenant_id = $1 AND owner_id = $2
ORDER BY created_at DESC
LIMIT $3;

-- name: GetUrgentActivities :many
SELECT id, owner_id, activity_type, activity_description,
       COALESCE(activity_title,'') AS activity_title,
       COALESCE(related_entity_type,'') AS related_entity_type, related_entity_id,
       related_property_id, COALESCE(metadata,'{}'::jsonb) AS metadata,
       COALESCE(severity,'info') AS severity, COALESCE(created_at,now()) AS created_at,
       created_by, tenant_id
FROM owner.owner_activities
WHERE tenant_id = $1 AND owner_id = $2 AND severity IN ('warning','error')
ORDER BY created_at DESC
LIMIT 50;

-- name: CountActivitiesByOwner :one
SELECT COUNT(*)
FROM owner.owner_activities
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('activity_type')::text IS NULL OR activity_type = sqlc.narg('activity_type'))
  AND (sqlc.narg('severity')::text IS NULL OR severity = sqlc.narg('severity'))
  AND (sqlc.narg('related_property_id')::uuid IS NULL OR related_property_id = sqlc.narg('related_property_id'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'));

-- name: ListActivitiesByOwner :many
SELECT id, owner_id, activity_type, activity_description,
       COALESCE(activity_title,'') AS activity_title,
       COALESCE(related_entity_type,'') AS related_entity_type, related_entity_id,
       related_property_id, COALESCE(metadata,'{}'::jsonb) AS metadata,
       COALESCE(severity,'info') AS severity, COALESCE(created_at,now()) AS created_at,
       created_by, tenant_id
FROM owner.owner_activities
WHERE tenant_id = @tenant_id AND owner_id = @owner_id
  AND (sqlc.narg('activity_type')::text IS NULL OR activity_type = sqlc.narg('activity_type'))
  AND (sqlc.narg('severity')::text IS NULL OR severity = sqlc.narg('severity'))
  AND (sqlc.narg('related_property_id')::uuid IS NULL OR related_property_id = sqlc.narg('related_property_id'))
  AND (sqlc.narg('date_from')::timestamptz IS NULL OR created_at >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR created_at <= sqlc.narg('date_to'))
ORDER BY
  CASE WHEN @sort_by::text = 'severity' AND @sort_desc::bool     THEN severity END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'severity' AND NOT @sort_desc::bool THEN severity END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'created_at' AND NOT @sort_desc::bool THEN created_at END ASC NULLS LAST,
  created_at DESC
LIMIT @lim OFFSET @off;

-- name: CreateActivity :exec
INSERT INTO owner.owner_activities (
    id, owner_id, activity_type, activity_description, activity_title,
    related_entity_type, related_entity_id, related_property_id, metadata, severity,
    created_at, created_by, tenant_id
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13);

-- name: DeleteActivity :execrows
DELETE FROM owner.owner_activities WHERE id = $1 AND tenant_id = $2;

-- messaging.schedule_definitions — GLOBAL schedule templates (no tenant_id / no
-- RLS). Every query is bound to a tx from database.RunInSystemTx. Mirrors the
-- GORM PostgresScheduleDefinitionRepository exactly.

-- name: CreateScheduleDefinition :exec
INSERT INTO messaging.schedule_definitions (
    id, schedule_type, name, description, category,
    event_type, event_stream, default_cron_expression,
    default_config, available_channels, configurable_fields,
    is_system_schedule, is_active, tags, metadata,
    created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8,
    $9, $10, $11,
    $12, $13, $14, $15,
    $16, $17
);

-- name: GetScheduleDefinitionByID :one
SELECT * FROM messaging.schedule_definitions
WHERE id = $1;

-- name: GetScheduleDefinitionByType :one
SELECT * FROM messaging.schedule_definitions
WHERE schedule_type = $1;

-- name: UpdateScheduleDefinition :execrows
-- Mirrors GORM Update: full-column rewrite of the mutable columns WHERE id.
-- (GORM's struct-based Updates() skipped zero-value fields; this rewrites every
-- column, which is the correct load-modify-save behavior the service layer uses.)
UPDATE messaging.schedule_definitions SET
    schedule_type = $2,
    name = $3,
    description = $4,
    category = $5,
    event_type = $6,
    event_stream = $7,
    default_cron_expression = $8,
    default_config = $9,
    available_channels = $10,
    configurable_fields = $11,
    is_system_schedule = $12,
    is_active = $13,
    tags = $14,
    metadata = $15,
    updated_at = $16
WHERE id = $1;

-- name: DeleteScheduleDefinition :execrows
DELETE FROM messaging.schedule_definitions
WHERE id = $1;

-- name: ExistsScheduleDefinitionByType :one
SELECT EXISTS (
    SELECT 1 FROM messaging.schedule_definitions
    WHERE schedule_type = $1
);

-- name: ListScheduleDefinitions :many
-- Optional filters via the sqlc.narg "NULL OR" idiom (all AND-ed), dynamic sort
-- over the whitelisted columns via CASE (default name ASC, matching GORM), and
-- optional pagination (nil limit ⇒ all rows; matches GORM's "only apply Limit
-- when > 0").
SELECT * FROM messaging.schedule_definitions
WHERE (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
  AND (sqlc.narg('is_system')::boolean IS NULL OR is_system_schedule = sqlc.narg('is_system'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR app.search_key(name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(schedule_type) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
  )
ORDER BY
  CASE WHEN sqlc.arg('sort_by')::text IN ('name','schedule_type','category') AND sqlc.arg('sort_order')::text = 'desc'
       THEN (CASE sqlc.arg('sort_by')::text WHEN 'name' THEN name WHEN 'schedule_type' THEN schedule_type WHEN 'category' THEN category END) END DESC,
  CASE WHEN sqlc.arg('sort_by')::text IN ('name','schedule_type','category') AND sqlc.arg('sort_order')::text <> 'desc'
       THEN (CASE sqlc.arg('sort_by')::text WHEN 'name' THEN name WHEN 'schedule_type' THEN schedule_type WHEN 'category' THEN category END) END ASC,
  CASE WHEN sqlc.arg('sort_by')::text = 'created_at' AND sqlc.arg('sort_order')::text = 'desc' THEN created_at END DESC,
  CASE WHEN sqlc.arg('sort_by')::text = 'created_at' AND sqlc.arg('sort_order')::text <> 'desc' THEN created_at END ASC,
  name ASC
LIMIT sqlc.narg('lim')::int OFFSET COALESCE(sqlc.narg('off')::int, 0);

-- name: CountScheduleDefinitions :one
SELECT COUNT(*) FROM messaging.schedule_definitions
WHERE (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
  AND (sqlc.narg('is_system')::boolean IS NULL OR is_system_schedule = sqlc.narg('is_system'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR app.search_key(name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(description) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(schedule_type) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
  );

-- name: ListScheduleDefinitionsByIDs :many
SELECT * FROM messaging.schedule_definitions
WHERE id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListScheduleDefinitionsByCategory :many
SELECT * FROM messaging.schedule_definitions
WHERE category = $1 AND is_active = true
ORDER BY name ASC;

-- name: ListActiveScheduleDefinitions :many
SELECT * FROM messaging.schedule_definitions
WHERE is_active = true
ORDER BY category ASC, name ASC;

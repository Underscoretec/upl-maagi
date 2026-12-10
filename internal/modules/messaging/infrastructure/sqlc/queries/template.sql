-- Messaging template sqlc queries (GORM-exit sibling move to sqlc). messaging.message_templates is
-- tenant-scoped (messaging.* RLS); every query runs inside database.InTenantTx. variables/tags/
-- metadata are jsonb (override → json.RawMessage; the repo (un)marshals the domain TemplateVariables
-- / Tags / JSONMap). Templates are soft-deleted (deleted_at); system templates cannot be deleted.

-- name: CreateTemplate :exec
INSERT INTO messaging.message_templates (
    id, tenant_id, name, slug, category, description, subject, content, content_type,
    variables, is_active, is_system, usage_count, tags, metadata,
    created_at, updated_at, deleted_at, created_by, updated_by, version
) VALUES (
    @id, @tenant_id, @name, @slug, @category, @description, @subject, @content, @content_type,
    COALESCE(@variables, '[]'::jsonb), @is_active, @is_system, @usage_count,
    COALESCE(@tags, '[]'::jsonb), COALESCE(@metadata, '{}'::jsonb),
    @created_at, @updated_at, @deleted_at, @created_by, @updated_by, @version
);

-- name: GetTemplateByID :one
SELECT * FROM messaging.message_templates
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: GetTemplateBySlug :one
SELECT * FROM messaging.message_templates
WHERE slug = @slug AND tenant_id = @tenant_id AND deleted_at IS NULL;

-- name: UpdateTemplate :exec
UPDATE messaging.message_templates SET
    name = @name, slug = @slug, category = @category, description = @description, subject = @subject,
    content = @content, content_type = @content_type, variables = COALESCE(@variables, '[]'::jsonb),
    is_active = @is_active, is_system = @is_system, usage_count = @usage_count,
    tags = COALESCE(@tags, '[]'::jsonb), metadata = COALESCE(@metadata, '{}'::jsonb),
    updated_at = @updated_at, updated_by = @updated_by, version = @version
WHERE id = @id;

-- name: SoftDeleteTemplate :execrows
UPDATE messaging.message_templates SET deleted_at = @ts
WHERE id = @id AND tenant_id = @tenant_id AND deleted_at IS NULL AND is_system = false;

-- name: IncrementTemplateUsage :exec
UPDATE messaging.message_templates SET usage_count = usage_count + 1
WHERE id = @id AND deleted_at IS NULL;

-- name: GetTemplatesByCategory :many
SELECT * FROM messaging.message_templates
WHERE tenant_id = @tenant_id AND category = @category AND is_active = true AND deleted_at IS NULL
ORDER BY name ASC;

-- name: GetActiveTemplates :many
SELECT * FROM messaging.message_templates
WHERE tenant_id = @tenant_id AND is_active = true AND deleted_at IS NULL
ORDER BY category ASC, name ASC;

-- name: CountTemplateSlug :one
SELECT COUNT(*) FROM messaging.message_templates
WHERE slug = @slug AND tenant_id = @tenant_id AND deleted_at IS NULL
  AND (sqlc.narg('exclude_id')::uuid IS NULL OR id != sqlc.narg('exclude_id'));

-- name: ListTemplates :many
SELECT * FROM messaging.message_templates
WHERE tenant_id = @tenant_id AND deleted_at IS NULL
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR app.search_key(name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(slug) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(COALESCE(description, '')) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
  )
  AND (cardinality(@tags::text[]) = 0 OR jsonb_exists_any(tags, @tags))
ORDER BY name ASC
LIMIT @lim OFFSET @off;

-- name: CountTemplates :one
SELECT COUNT(*) FROM messaging.message_templates
WHERE tenant_id = @tenant_id AND deleted_at IS NULL
  AND (sqlc.narg('category')::text IS NULL OR category = sqlc.narg('category'))
  AND (sqlc.narg('is_active')::boolean IS NULL OR is_active = sqlc.narg('is_active'))
  AND (
    sqlc.narg('search')::text IS NULL
    OR app.search_key(name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(slug) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
    OR app.search_key(COALESCE(description, '')) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
  )
  AND (cardinality(@tags::text[]) = 0 OR jsonb_exists_any(tags, @tags));

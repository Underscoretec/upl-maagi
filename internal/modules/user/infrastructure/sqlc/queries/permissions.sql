-- identity.permissions — FORCE row-level security. Tenant-scoped queries
-- are bound to a tx from database.InTenantTx (SET LOCAL ROLE +
-- app.current_tenant_id), so RLS scopes every row exactly like the retired
-- raw-pgx path. FindPermissionBySlugBypassRLS reads via the
-- app.find_permission_by_slug SECURITY DEFINER function (bound to
-- database.RunInSystemTx) so global catalog rows (tenant_id IS NULL) are visible.
-- Mirrors PermissionRepositoryImpl.

-- name: GetPermissionByID :many
SELECT id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
FROM identity.permissions
WHERE id = $1
LIMIT 1;

-- name: GetPermissionBySlug :many
SELECT id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
FROM identity.permissions
WHERE slug = $1
LIMIT 1;

-- name: FindPermissionBySlugBypassRLS :many
-- RETURNS identity.permissions (composite). When the slug is not found the
-- function yields a NULL composite; the id IS NOT NULL guard drops that row so
-- the caller sees zero rows (⇒ not found) rather than an all-NULL record.
SELECT id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
FROM app.find_permission_by_slug($1)
WHERE id IS NOT NULL
LIMIT 1;

-- name: ListPermissionsByCategory :many
SELECT id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
FROM identity.permissions
WHERE category = $1;

-- name: ListPermissions :many
SELECT id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
FROM identity.permissions
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CreatePermission :exec
INSERT INTO identity.permissions (
    id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
);

-- name: UpdatePermission :exec
-- Immutable: id, created_at, created_by (matches the retired buildUpdate).
UPDATE identity.permissions SET
    tenant_id = $2,
    name = $3,
    slug = $4,
    description = $5,
    category = $6,
    scope = $7,
    updated_at = $8,
    updated_by = $9
WHERE id = $1;

-- name: DeletePermission :exec
DELETE FROM identity.permissions WHERE id = $1;

-- identity.roles — FORCE row-level security (tenant_isolation on
-- tenant_id = app.current_tenant(); plus platform_admin_readonly SELECT). Tenant
-- reads/writes are bound to a tx from database.InTenantTx (enlist-or-open) so RLS
-- scopes every row exactly like the retired GORM path. The role<->permission M2M
-- lives in identity.role_permissions; ListRolePermissionsBypass reads via
-- the app.list_role_permissions SECURITY DEFINER function (RETURNS SETOF
-- identity.permissions) so a role's effective permissions incl. global
-- (tenant_id IS NULL) catalog rows are visible from inside a tenant RLS context.
-- The legacy roles.permissions jsonb column is unused by the domain M2M and left
-- at its default. Mirrors RoleRepositoryImpl.

-- name: CreateRole :exec
INSERT INTO identity.roles (
    id, tenant_id, name, slug, description, is_system_role, version,
    created_at, updated_at, created_by, updated_by,
    category, ui_profile, organization_level, parent_role_id, department, metadata,
    is_custom
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11,
    $12, $13, $14, $15, $16, $17,
    $18
);

-- name: CountCustomRolesByTenant :one
-- Counts the tenant's user-added custom roles (is_custom), for the config.plan_quotas
-- "custom_roles" cap. Template-provisioned roles (is_custom=false) are free.
SELECT COUNT(*) FROM identity.roles
WHERE tenant_id = $1 AND is_custom;

-- name: UpdateRole :execrows
UPDATE identity.roles SET
    name = $2,
    slug = $3,
    description = $4,
    is_system_role = $5,
    version = $6,
    updated_at = $7,
    updated_by = $8,
    category = $9,
    ui_profile = $10,
    organization_level = $11,
    parent_role_id = $12,
    department = $13,
    metadata = $14
WHERE id = $1;

-- name: DeleteRole :execrows
DELETE FROM identity.roles WHERE id = $1;

-- name: GetRoleByID :many
SELECT *
FROM identity.roles
WHERE id = $1
LIMIT 1;

-- name: GetRoleByName :many
SELECT *
FROM identity.roles
WHERE name = $1
LIMIT 1;

-- name: GetRoleBySlugTenant :many
SELECT *
FROM identity.roles
WHERE slug = $1 AND tenant_id = $2
LIMIT 1;

-- name: ListRolesByTenant :many
SELECT *
FROM identity.roles
WHERE tenant_id = $1
ORDER BY created_at;

-- name: ListRolesByCategory :many
SELECT *
FROM identity.roles
WHERE tenant_id = $1 AND category = $2
ORDER BY created_at;

-- name: ListGlobalRoles :many
SELECT *
FROM identity.roles
WHERE tenant_id IS NULL
ORDER BY created_at;

-- name: ListSystemRoles :many
SELECT *
FROM identity.roles
WHERE is_system_role = true
ORDER BY created_at;

-- name: ListRoles :many
SELECT *
FROM identity.roles
ORDER BY created_at
LIMIT $1 OFFSET $2;

-- name: ListPermissionsByRoleID :many
-- The role's directly-attached permissions via the join table (M2M Preload).
SELECT p.id, p.tenant_id, p.name, p.slug, p.description, p.category, p.scope,
    p.created_at, p.updated_at, p.created_by, p.updated_by
FROM identity.permissions p
JOIN identity.role_permissions rp ON p.id = rp.permission_id
WHERE rp.role_id = $1
ORDER BY p.created_at;

-- name: ListRolePermissionsBypass :many
-- Effective permissions (incl. parent-inherited + global catalog rows) via the
-- SECURITY DEFINER function; bypasses RLS. Guard drops any all-NULL composite.
SELECT id, tenant_id, name, slug, description, category, scope,
    created_at, updated_at, created_by, updated_by
FROM app.list_role_permissions($1)
WHERE id IS NOT NULL;

-- name: AttachPermissionToRole :exec
-- Direct join insert, bypassing GORM's many2many parent-upsert (Bug #461).
INSERT INTO identity.role_permissions (role_id, permission_id, granted_at)
VALUES ($1, $2, NOW())
ON CONFLICT DO NOTHING;

-- name: DeleteRolePermission :execrows
DELETE FROM identity.role_permissions
WHERE role_id = $1 AND permission_id = $2;

-- name: ListAttachedPermissionIDs :many
SELECT permission_id FROM identity.role_permissions
WHERE role_id = $1;

-- name: CountUsersByRoleIDs :many
SELECT ur.role_id, COUNT(DISTINCT u.id) AS user_count
FROM identity.user_roles ur
JOIN identity.users u ON ur.user_id = u.id
WHERE ur.role_id = ANY($1::uuid[]) AND u.tenant_id = $2 AND u.status = 'active'
GROUP BY ur.role_id;

-- name: CountPermissionsByRoleIDs :many
SELECT role_id, COUNT(*) AS permission_count
FROM identity.role_permissions
WHERE role_id = ANY($1::uuid[])
GROUP BY role_id;

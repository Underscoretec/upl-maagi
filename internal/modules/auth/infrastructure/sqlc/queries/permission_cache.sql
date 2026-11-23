-- identity.permission_cache — UNLOGGED per-user permission cache.
-- expires_at / created_at are "timestamp without time zone". permissions is
-- jsonb (→ json.RawMessage; mapper (un)marshals []services.FlatPermission).

-- name: GetPermissionCache :one
SELECT user_id, tenant_id, permissions, ui_profile, role_slugs,
       is_platform_admin, expires_at
FROM identity.permission_cache
WHERE user_id = $1 AND expires_at > NOW();

-- name: UpsertPermissionCache :exec
INSERT INTO identity.permission_cache (
    user_id, tenant_id, permissions, ui_profile, role_slugs,
    is_platform_admin, expires_at, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, NOW()
)
ON CONFLICT (user_id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id,
    permissions = EXCLUDED.permissions,
    ui_profile = EXCLUDED.ui_profile,
    role_slugs = EXCLUDED.role_slugs,
    is_platform_admin = EXCLUDED.is_platform_admin,
    expires_at = EXCLUDED.expires_at,
    created_at = NOW();

-- name: DeletePermissionCacheByUser :exec
DELETE FROM identity.permission_cache WHERE user_id = $1;

-- name: DeletePermissionCacheByTenant :exec
DELETE FROM identity.permission_cache WHERE tenant_id = $1;

-- name: DeleteAllPermissionCache :exec
DELETE FROM identity.permission_cache;

-- name: DeleteExpiredPermissionCache :execrows
DELETE FROM identity.permission_cache WHERE expires_at < NOW();

-- name: CountPermissionCache :one
SELECT count(*) FROM identity.permission_cache;

-- name: CountExpiredPermissionCache :one
SELECT count(*) FROM identity.permission_cache WHERE expires_at < NOW();

-- name: CountPlatformAdminPermissionCache :one
SELECT count(*) FROM identity.permission_cache WHERE is_platform_admin = true;

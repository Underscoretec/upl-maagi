-- identity.cross_tenant_access — a SYSTEM/cross-tenant table (source
-- tenant is always the system tenant; NO row-level security). Every query is
-- bound to a tx from database.RunInSystemTx (platform-admin / tenant-switching
-- context). Timestamps are `timestamp without time zone` -> pgtype.Timestamp.
-- Mirrors CrossTenantAccessRepository.

-- name: CreateCrossTenantAccess :exec
INSERT INTO identity.cross_tenant_access (
    id, user_id, source_tenant_id, target_tenant_id, access_type, permissions,
    granted_by, granted_at, expires_at, revoked_at, revoked_by, is_active,
    metadata, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11, $12,
    $13, $14, $15
);

-- name: UpdateCrossTenantAccess :execrows
UPDATE identity.cross_tenant_access SET
    user_id = $2,
    source_tenant_id = $3,
    target_tenant_id = $4,
    access_type = $5,
    permissions = $6,
    granted_by = $7,
    granted_at = $8,
    expires_at = $9,
    revoked_at = $10,
    revoked_by = $11,
    is_active = $12,
    metadata = $13,
    updated_at = $14
WHERE id = $1;

-- name: GetCrossTenantAccessByID :many
SELECT * FROM identity.cross_tenant_access WHERE id = $1 LIMIT 1;

-- name: GetActiveCrossTenantAccessByUserTarget :many
SELECT * FROM identity.cross_tenant_access
WHERE user_id = $1 AND target_tenant_id = $2 AND is_active = true
  AND (expires_at IS NULL OR expires_at > NOW())
ORDER BY granted_at DESC
LIMIT 1;

-- name: ListActiveCrossTenantAccessByUser :many
SELECT * FROM identity.cross_tenant_access
WHERE user_id = $1 AND is_active = true
  AND (expires_at IS NULL OR expires_at > NOW())
ORDER BY granted_at DESC;

-- name: ListCrossTenantAccessByTarget :many
SELECT * FROM identity.cross_tenant_access
WHERE target_tenant_id = $1
ORDER BY is_active DESC, granted_at DESC;

-- name: RevokeExpiredCrossTenantAccess :execrows
UPDATE identity.cross_tenant_access SET
    is_active = false,
    revoked_at = NOW(),
    updated_at = NOW()
WHERE is_active = true AND expires_at IS NOT NULL AND expires_at < NOW();

-- name: DeleteCrossTenantAccess :execrows
DELETE FROM identity.cross_tenant_access WHERE id = $1;

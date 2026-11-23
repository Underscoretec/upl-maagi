-- Cross-schema portal reads for OwnerPortalService (sqlc). Bound via InTenantTx so
-- the tenant RLS GUC is set (tenant.organizations + identity.* are RLS-fenced).

-- name: GetTenantAdminUserID :one
SELECT admin_user_id FROM tenant.organizations WHERE id = $1;

-- name: FindActiveAdminUser :one
SELECT u.id
FROM identity.users u
JOIN identity.user_roles ur ON u.id = ur.user_id
JOIN identity.roles r ON ur.role_id = r.id
WHERE u.tenant_id = $1
  AND (r.name ILIKE '%admin%' OR r.slug ILIKE '%admin%')
  AND u.status = 'active'
LIMIT 1;

-- identity.tenant_memberships — FORCE row-level security. Tenant-scoped
-- queries are bound to a tx from database.InTenantTx (SET LOCAL ROLE +
-- app.current_tenant_id). FindUserMembershipsByEmail reads refs via the
-- identity.find_user_memberships_by_email SECURITY DEFINER function (bound
-- to database.RunInSystemTx — cross-tenant login lookup before tenant context);
-- each full record is then fetched in its own per-tenant tx. Mirrors
-- TenantMembershipRepositoryImpl.

-- name: CreateTenantMembership :exec
INSERT INTO identity.tenant_memberships (
    id, user_id, tenant_id, role_id, status, preferred_language,
    joined_at, invited_by, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
);

-- name: FindMembershipsByUserID :many
SELECT id, user_id, tenant_id, role_id, status, preferred_language,
    joined_at, invited_by, created_at, updated_at
FROM identity.tenant_memberships
WHERE user_id = $1
ORDER BY joined_at DESC;

-- name: FindMembershipByUserAndTenant :many
SELECT id, user_id, tenant_id, role_id, status, preferred_language,
    joined_at, invited_by, created_at, updated_at
FROM identity.tenant_memberships
WHERE user_id = $1 AND tenant_id = $2
LIMIT 1;

-- name: FindActiveMembershipsByUserAndTenant :many
SELECT id, user_id, tenant_id, role_id, status, preferred_language,
    joined_at, invited_by, created_at, updated_at
FROM identity.tenant_memberships
WHERE user_id = $1 AND tenant_id = $2 AND status = $3
ORDER BY joined_at DESC;

-- NOTE: identity.find_user_memberships_by_email is a SECURITY DEFINER
-- function whose RETURNS TABLE(...) shape sqlc cannot type (it emits
-- interface{}); FindActiveByEmail therefore reads its (user_id, tenant_id) refs
-- with raw pgx inside database.RunInSystemTx, then fetches each full record via
-- FindActiveMembershipsByUserAndTenant above (per-tenant tx). See the repo.

-- name: UpdateMembershipStatus :execrows
UPDATE identity.tenant_memberships
SET status = $1, updated_at = NOW()
WHERE id = $2;

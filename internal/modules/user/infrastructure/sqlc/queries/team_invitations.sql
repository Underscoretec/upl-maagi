-- identity.team_invitations — FORCE row-level security. Tenant-scoped
-- queries are bound to a tx from database.InTenantTx (SET LOCAL ROLE +
-- app.current_tenant_id). LookupInvitationTenant reads via the
-- identity.lookup_invitation_tenant SECURITY DEFINER function (bound to
-- database.RunInSystemTx — the public invitation endpoint has no tenant context
-- yet). NOTE: the time columns are `timestamp WITHOUT time zone`. Mirrors
-- PostgresTeamInvitationRepository.

-- name: CreateTeamInvitation :exec
INSERT INTO identity.team_invitations (
    id, tenant_id, email, role, invited_by, token, status,
    expires_at, accepted_at, revoked_at, revoked_by,
    created_at, updated_at, created_by, updated_by, metadata, locale
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11,
    $12, $13, $14, $15, $16, $17
);

-- name: GetTeamInvitationByID :many
SELECT id, tenant_id, email, role, invited_by, token, status,
    expires_at, accepted_at, revoked_at, revoked_by,
    created_at, updated_at, created_by, updated_by, metadata, locale
FROM identity.team_invitations
WHERE id = $1 AND tenant_id = $2
LIMIT 1;

-- name: FindTeamInvitationByToken :many
SELECT id, tenant_id, email, role, invited_by, token, status,
    expires_at, accepted_at, revoked_at, revoked_by,
    created_at, updated_at, created_by, updated_by, metadata, locale
FROM identity.team_invitations
WHERE token = $1
LIMIT 1;

-- name: FindTeamInvitationsByEmailAndTenant :many
SELECT id, tenant_id, email, role, invited_by, token, status,
    expires_at, accepted_at, revoked_at, revoked_by,
    created_at, updated_at, created_by, updated_by, metadata, locale
FROM identity.team_invitations
WHERE email = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: FindPendingTeamInvitationsByTenant :many
SELECT id, tenant_id, email, role, invited_by, token, status,
    expires_at, accepted_at, revoked_at, revoked_by,
    created_at, updated_at, created_by, updated_by, metadata, locale
FROM identity.team_invitations
WHERE tenant_id = $1 AND status = $2 AND expires_at > $3
ORDER BY created_at DESC;

-- name: ListTeamInvitations :many
SELECT id, tenant_id, email, role, invited_by, token, status,
    expires_at, accepted_at, revoked_at, revoked_by,
    created_at, updated_at, created_by, updated_by, metadata, locale
FROM identity.team_invitations
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (sqlc.narg('email')::text IS NULL OR email = sqlc.narg('email'))
  AND (sqlc.narg('invited_by')::uuid IS NULL OR invited_by = sqlc.narg('invited_by'))
  AND (sqlc.narg('role')::text IS NULL OR role = sqlc.narg('role'))
ORDER BY created_at DESC
LIMIT sqlc.narg('lim')
OFFSET COALESCE(sqlc.narg('off')::int, 0);

-- NOTE: identity.lookup_invitation_tenant is a SECURITY DEFINER function
-- whose RETURNS TABLE(...) shape sqlc cannot type (it emits interface{}); the
-- repo's LookupInvitationTenant reads (tenant_id, invitation_id) with raw pgx
-- inside database.RunInSystemTx. See the repo.

-- name: UpdateTeamInvitation :exec
-- Immutable: id, created_at, created_by (matches the retired buildUpdate).
UPDATE identity.team_invitations SET
    tenant_id = $2,
    email = $3,
    role = $4,
    invited_by = $5,
    token = $6,
    status = $7,
    expires_at = $8,
    accepted_at = $9,
    revoked_at = $10,
    revoked_by = $11,
    updated_at = $12,
    updated_by = $13,
    metadata = $14,
    locale = $15
WHERE id = $1;

-- name: DeleteTeamInvitation :execrows
DELETE FROM identity.team_invitations
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteExpiredTeamInvitations :exec
DELETE FROM identity.team_invitations
WHERE expires_at < $1 OR created_at < $2;

-- name: CountPendingTeamInvitationsByEmail :one
SELECT count(*)
FROM identity.team_invitations
WHERE email = $1 AND tenant_id = $2 AND status = $3 AND expires_at > $4;

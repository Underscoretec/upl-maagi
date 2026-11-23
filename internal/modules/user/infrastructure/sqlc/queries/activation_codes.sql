-- identity.activation_codes — FORCE row-level security. Tenant-scoped
-- queries are bound to a tx from database.InTenantTx (SET LOCAL ROLE +
-- app.current_tenant_id). LookupActivationCode reads via the
-- identity.lookup_activation_code SECURITY DEFINER function (bound to
-- database.RunInSystemTx — the public activation endpoint has no tenant context
-- yet). Mirrors ActivationCodeRepositoryImpl.

-- name: SaveActivationCode :exec
-- Upsert by primary key (GORM Save semantics). Immutable on conflict: id,
-- created_at, created_by.
INSERT INTO identity.activation_codes (
    id, tenant_id, created_at, updated_at, created_by, updated_by, version,
    user_email, code_hash, expires_at, used_at, status, attempt_count, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13, $14
)
ON CONFLICT (id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id,
    updated_at = EXCLUDED.updated_at,
    updated_by = EXCLUDED.updated_by,
    version = EXCLUDED.version,
    user_email = EXCLUDED.user_email,
    code_hash = EXCLUDED.code_hash,
    expires_at = EXCLUDED.expires_at,
    used_at = EXCLUDED.used_at,
    status = EXCLUDED.status,
    attempt_count = EXCLUDED.attempt_count,
    metadata = EXCLUDED.metadata;

-- name: FindActivationCodeByUserEmail :many
SELECT id, tenant_id, user_email, code_hash, expires_at, used_at, status,
    attempt_count, metadata, created_at, updated_at, created_by, updated_by, version
FROM identity.activation_codes
WHERE user_email = $1 AND tenant_id = $2
ORDER BY created_at DESC
LIMIT 1;

-- NOTE: identity.lookup_activation_code is a SECURITY DEFINER function
-- whose RETURNS TABLE(...) shape sqlc cannot type (it emits interface{}); the
-- repo's FindByCodeHash reads the full record with raw pgx inside
-- database.RunInSystemTx. See the repo.

-- name: DeleteExpiredActivationCodes :exec
DELETE FROM identity.activation_codes
WHERE expires_at < $1 OR status IN ('used', 'expired', 'revoked');

-- name: FindActiveActivationCodesByTenant :many
SELECT id, tenant_id, user_email, code_hash, expires_at, used_at, status,
    attempt_count, metadata, created_at, updated_at, created_by, updated_by, version
FROM identity.activation_codes
WHERE tenant_id = sqlc.arg('tenant_id')
  AND status = sqlc.arg('status')
  AND expires_at > sqlc.arg('now')
ORDER BY created_at DESC
LIMIT sqlc.narg('lim')
OFFSET COALESCE(sqlc.narg('off')::int, 0);

-- name: CountActiveActivationCodesByTenant :one
SELECT count(*)
FROM identity.activation_codes
WHERE tenant_id = $1 AND status = $2 AND expires_at > $3;

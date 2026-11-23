-- identity.magic_links — passwordless magic-link tokens.
-- Timestamps are "timestamp without time zone" (pgtype.Timestamp). email maps to
-- domain.Email via the sqlc override. Save() is GORM upsert-by-PK semantics ⇒
-- INSERT ... ON CONFLICT (id) DO UPDATE.

-- name: GetMagicLinkByToken :one
SELECT * FROM identity.magic_links
WHERE token = $1 AND used_at IS NULL AND expires_at > $2;

-- name: GetMagicLinkByIDScoped :one
SELECT * FROM identity.magic_links
WHERE id = $1
  AND ((sqlc.narg('tenant_id')::uuid IS NULL AND tenant_id IS NULL)
        OR tenant_id = sqlc.narg('tenant_id'));

-- name: ListMagicLinksByEmailAndTenant :many
SELECT * FROM identity.magic_links
WHERE email = $1 AND tenant_id = $2 AND created_at > $3
ORDER BY created_at DESC;

-- name: ListMagicLinksByEmail :many
SELECT * FROM identity.magic_links
WHERE email = $1 AND created_at > $2
ORDER BY created_at DESC;

-- name: CountUnusedMagicLinksByEmail :one
SELECT count(*) FROM identity.magic_links
WHERE email = $1 AND tenant_id = $2 AND used_at IS NULL
  AND expires_at > $3 AND created_at > $4;

-- name: UpsertMagicLink :exec
INSERT INTO identity.magic_links (
    id, tenant_id, email, token, expires_at, used_at,
    user_agent, ip_address, created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, now(), $10, $11
)
ON CONFLICT (id) DO UPDATE SET
    tenant_id = EXCLUDED.tenant_id,
    email = EXCLUDED.email,
    token = EXCLUDED.token,
    expires_at = EXCLUDED.expires_at,
    used_at = EXCLUDED.used_at,
    user_agent = EXCLUDED.user_agent,
    ip_address = EXCLUDED.ip_address,
    updated_at = now(),
    updated_by = EXCLUDED.updated_by;

-- name: DeleteMagicLink :exec
DELETE FROM identity.magic_links WHERE id = $1;

-- name: DeleteExpiredMagicLinks :exec
DELETE FROM identity.magic_links
WHERE expires_at < $1 OR created_at < $2;

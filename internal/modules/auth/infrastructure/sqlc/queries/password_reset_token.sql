-- identity.password_reset_tokens — bcrypt-hashed reset tokens.
-- ip_address is inet (projected ::text on read, NULLIF($n,'')::inet on write);
-- all reads share one projection ⇒ a single row struct.

-- name: GetPasswordResetTokenByID :one
SELECT id, tenant_id, user_id, token_hash, email, expires_at, used_at,
       attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address, user_agent,
       created_at, updated_at
FROM identity.password_reset_tokens
WHERE id = $1;

-- name: GetPasswordResetTokenByHash :one
SELECT id, tenant_id, user_id, token_hash, email, expires_at, used_at,
       attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address, user_agent,
       created_at, updated_at
FROM identity.password_reset_tokens
WHERE token_hash = $1;

-- name: GetActivePasswordResetTokenByUser :one
SELECT id, tenant_id, user_id, token_hash, email, expires_at, used_at,
       attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address, user_agent,
       created_at, updated_at
FROM identity.password_reset_tokens
WHERE user_id = $1 AND used_at IS NULL AND expires_at > $2
ORDER BY created_at DESC
LIMIT 1;

-- name: ListRecentUnusedPasswordResetTokens :many
SELECT id, tenant_id, user_id, token_hash, email, expires_at, used_at,
       attempts, max_attempts, COALESCE(ip_address::text, '')::text AS ip_address, user_agent,
       created_at, updated_at
FROM identity.password_reset_tokens
WHERE used_at IS NULL AND expires_at > $1
ORDER BY created_at DESC
LIMIT $2;

-- name: CreatePasswordResetToken :exec
INSERT INTO identity.password_reset_tokens (
    id, tenant_id, user_id, token_hash, email, expires_at, used_at,
    attempts, max_attempts, ip_address, user_agent, created_at, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10::text, '')::inet, $11, $12, $13
);

-- name: UpdatePasswordResetToken :exec
UPDATE identity.password_reset_tokens SET
    tenant_id = $2,
    user_id = $3,
    token_hash = $4,
    email = $5,
    expires_at = $6,
    used_at = $7,
    attempts = $8,
    max_attempts = $9,
    ip_address = NULLIF($10::text, '')::inet,
    user_agent = $11,
    updated_at = now()
WHERE id = $1;

-- name: MarkPasswordResetTokenUsed :execrows
UPDATE identity.password_reset_tokens
SET used_at = now(), updated_at = now()
WHERE id = $1;

-- name: InvalidatePasswordResetTokensForUser :exec
UPDATE identity.password_reset_tokens
SET used_at = now(), updated_at = now()
WHERE user_id = $1 AND used_at IS NULL;

-- name: CountPasswordResetTokensByEmailSince :one
SELECT count(*) FROM identity.password_reset_tokens
WHERE email = $1 AND created_at > $2;

-- name: DeleteExpiredPasswordResetTokens :execrows
DELETE FROM identity.password_reset_tokens
WHERE expires_at < $1 OR (used_at IS NOT NULL AND created_at < $2);

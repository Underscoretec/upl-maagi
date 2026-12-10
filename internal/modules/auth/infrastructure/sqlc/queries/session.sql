-- identity.sessions — user session persistence (refresh tokens).
-- Bound via authsqlc.NewQuerier to a RunInSuperTx tx (superuser, bypasses RLS),
-- matching the retired GORM SuperDB path: the /auth/refresh endpoint is public
-- and carries no tenant context.

-- name: GetSessionByID :one
SELECT * FROM identity.sessions WHERE id = $1;

-- name: GetSessionByRefreshToken :one
SELECT * FROM identity.sessions WHERE refresh_token = $1;

-- name: ListSessionsByUser :many
SELECT * FROM identity.sessions WHERE user_id = $1;

-- name: ListActiveSessionsByUser :many
-- Returns a user's non-expired, non-revoked sessions. The is_active predicate is
-- the method's contract (FindActiveSessions); the retired GORM path omitted it
-- and only "worked" because gorm's default:true + Go zero-value omission stored
-- revoke-on-create sessions as active — pgx persists is_active faithfully, so the
-- filter is now explicit (it also fixes revoked-via-Update sessions leaking).
SELECT * FROM identity.sessions WHERE user_id = $1 AND expires_at > $2 AND is_active = true;

-- name: CreateSession :exec
INSERT INTO identity.sessions (
    id, tenant_id, user_id, session_id, refresh_token, expires_at, is_active,
    user_agent, ip_address, last_used_at, created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
);

-- name: UpdateSession :exec
UPDATE identity.sessions SET
    tenant_id = $2,
    user_id = $3,
    session_id = $4,
    refresh_token = $5,
    expires_at = $6,
    is_active = $7,
    user_agent = $8,
    ip_address = $9,
    last_used_at = $10,
    updated_at = now(),
    updated_by = $11
WHERE id = $1;

-- name: DeleteSession :execrows
DELETE FROM identity.sessions WHERE id = $1;

-- name: DeleteSessionsByUser :exec
DELETE FROM identity.sessions WHERE user_id = $1;

-- name: DeleteSessionsByTenant :execrows
DELETE FROM identity.sessions WHERE tenant_id = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM identity.sessions WHERE expires_at < $1;

-- name: CountSessions :one
SELECT count(*) FROM identity.sessions;

-- name: CountSessionsByUser :one
SELECT count(*) FROM identity.sessions WHERE user_id = $1;

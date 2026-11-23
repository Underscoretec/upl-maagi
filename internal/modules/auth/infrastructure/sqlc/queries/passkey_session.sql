-- identity.passkey_sessions — in-flight WebAuthn challenge sessions. session_data is
-- jsonb (→ json.RawMessage, mapper (un)marshals JSONMap). No updated_at column.

-- name: GetPasskeySessionByID :one
SELECT * FROM identity.passkey_sessions WHERE id = $1;

-- name: GetPasskeySessionByChallenge :one
SELECT * FROM identity.passkey_sessions WHERE challenge = $1;

-- name: GetPasskeySessionByInvitationToken :one
SELECT * FROM identity.passkey_sessions
WHERE invitation_token = $1 AND operation = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: ListPasskeySessionsByEmail :many
SELECT * FROM identity.passkey_sessions WHERE email = $1 ORDER BY created_at DESC;

-- name: CreatePasskeySession :exec
INSERT INTO identity.passkey_sessions (
    id, user_id, email, tenant_id, challenge, session_data, operation,
    invitation_token, first_name, last_name, expires_at, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
);

-- name: DeletePasskeySession :execrows
DELETE FROM identity.passkey_sessions WHERE id = $1;

-- name: DeletePasskeySessionByChallenge :exec
DELETE FROM identity.passkey_sessions WHERE challenge = $1;

-- name: DeleteExpiredPasskeySessions :execrows
DELETE FROM identity.passkey_sessions WHERE expires_at < $1;

-- name: DeletePasskeySessionsByInvitationToken :exec
DELETE FROM identity.passkey_sessions WHERE invitation_token = $1;

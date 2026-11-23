-- identity.passkey_credentials — WebAuthn credentials. bytea columns round-trip as
-- []byte; transport is jsonb (→ json.RawMessage, mapper (un)marshals JSONMap).

-- name: GetPasskeyCredentialByID :one
SELECT * FROM identity.passkey_credentials WHERE id = $1;

-- name: GetPasskeyCredentialByCredentialID :one
SELECT * FROM identity.passkey_credentials WHERE credential_id = $1;

-- name: ListPasskeyCredentialsByUser :many
SELECT * FROM identity.passkey_credentials WHERE user_id = $1 ORDER BY created_at DESC;

-- name: ListActivePasskeyCredentialsByUser :many
SELECT * FROM identity.passkey_credentials
WHERE user_id = $1 AND is_active = true
ORDER BY created_at DESC;

-- name: ListPasskeyCredentialsByUserAndTenant :many
SELECT * FROM identity.passkey_credentials
WHERE user_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: CreatePasskeyCredential :exec
INSERT INTO identity.passkey_credentials (
    id, user_id, tenant_id, credential_id, public_key, attestation_type,
    transport, sign_count, aaguid, clone_warning, name, created_at, updated_at,
    last_used_at, created_by, updated_by, is_active, backup_eligible, backup_state
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19
);

-- name: UpdatePasskeyCredential :exec
UPDATE identity.passkey_credentials SET
    user_id = $2,
    tenant_id = $3,
    credential_id = $4,
    public_key = $5,
    attestation_type = $6,
    transport = $7,
    sign_count = $8,
    aaguid = $9,
    clone_warning = $10,
    name = $11,
    updated_at = now(),
    last_used_at = $12,
    updated_by = $13,
    is_active = $14,
    backup_eligible = $15,
    backup_state = $16
WHERE id = $1;

-- name: DeletePasskeyCredential :execrows
DELETE FROM identity.passkey_credentials WHERE id = $1;

-- name: DeactivatePasskeyCredential :execrows
UPDATE identity.passkey_credentials SET is_active = false, updated_at = now()
WHERE id = $1;

-- name: CountPasskeyCredentialsByUser :one
SELECT count(*) FROM identity.passkey_credentials WHERE user_id = $1;

-- name: CountActivePasskeyCredentialsByUser :one
SELECT count(*) FROM identity.passkey_credentials
WHERE user_id = $1 AND is_active = true;

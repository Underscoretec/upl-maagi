-- Mobile-money Phase 0: payment_provider_credentials. RLS on the RunInTenantTx
-- connection scopes every row to the caller's tenant, so the SELECT/UPDATE
-- queries carry no tenant_id predicate. The INSERT sets tenant_id explicitly so
-- the inserted row satisfies the tenant_isolation policy. The encrypted_* columns
-- are BYTEA holding the FieldEncryptor JSON envelope — the repository encrypts on
-- write and decrypts on read; sqlc only moves opaque bytes.

-- name: GetEnabledProviderCredential :one
-- Mirrors PaymentProviderCredentialRepository.GetEnabled: the enabled credential
-- for a provider/environment (RLS scopes tenant).
SELECT * FROM financial.payment_provider_credentials
WHERE provider = $1 AND environment = $2 AND enabled = true;

-- name: ListProviderCredentials :many
-- Mirrors List: all credential rows for the tenant (RLS scopes tenant).
SELECT * FROM financial.payment_provider_credentials
ORDER BY provider ASC, environment ASC;

-- name: UpsertProviderCredential :exec
-- Mirrors Upsert: insert or update the row for (tenant_id, provider, environment).
INSERT INTO financial.payment_provider_credentials (
    id, tenant_id, provider, environment,
    merchant_id, base_url,
    encrypted_api_key, encrypted_secret, encrypted_webhook_secret,
    enabled, rotated_at,
    created_at, updated_at, created_by, updated_by,
    settings, encrypted_extra_secrets
) VALUES (
    $1, $2, $3, $4,
    $5, $6,
    $7, $8, $9,
    $10, $11,
    $12, $13, $14, $15,
    $16, $17
)
ON CONFLICT (tenant_id, provider, environment) DO UPDATE SET
    merchant_id              = EXCLUDED.merchant_id,
    base_url                 = EXCLUDED.base_url,
    encrypted_api_key        = EXCLUDED.encrypted_api_key,
    encrypted_secret         = EXCLUDED.encrypted_secret,
    encrypted_webhook_secret = EXCLUDED.encrypted_webhook_secret,
    enabled                  = EXCLUDED.enabled,
    rotated_at               = EXCLUDED.rotated_at,
    updated_at               = EXCLUDED.updated_at,
    updated_by               = EXCLUDED.updated_by,
    settings                 = EXCLUDED.settings,
    encrypted_extra_secrets  = EXCLUDED.encrypted_extra_secrets;

-- name: DisableProviderCredential :execrows
-- Mirrors Disable: turn a credential off without deleting it (RLS scopes tenant).
UPDATE financial.payment_provider_credentials
SET enabled = false, updated_at = $3, updated_by = $4
WHERE provider = $1 AND environment = $2;

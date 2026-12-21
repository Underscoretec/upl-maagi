-- organization.sql — sqlc queries for the tenant.organizations aggregate
-- (the agency/tenant root) and its onboarding-analytics reads.
--
-- Soft-delete parity: the GORM model carried a gorm.DeletedAt field, so every
-- model-scoped read/count/update auto-appended `deleted_at IS NULL`. These
-- queries reproduce that filter explicitly. The narrow country lookup
-- intentionally omits it, matching the GORM .Table()/.Select() bypass.

-- name: GetTenantByID :one
SELECT * FROM tenant.organizations
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetTenantByDomain :one
SELECT * FROM tenant.organizations
WHERE domain = $1 AND deleted_at IS NULL;

-- name: ListTenants :many
SELECT * FROM tenant.organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountTenants :one
SELECT COUNT(*) FROM tenant.organizations
WHERE deleted_at IS NULL;

-- name: ListTenantsByStatusPaged :many
SELECT * FROM tenant.organizations
WHERE status = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountTenantsByStatus :one
SELECT COUNT(*) FROM tenant.organizations
WHERE status = $1 AND deleted_at IS NULL;

-- name: ListTenantsByStatus :many
SELECT * FROM tenant.organizations
WHERE status = $1 AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: ListTenantsByOnboardingStage :many
SELECT * FROM tenant.organizations
WHERE onboarding_state->>'stage' = $1::text AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: SearchTenants :many
SELECT * FROM tenant.organizations
WHERE (app.search_key(name) LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
    OR app.search_key(domain) LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
    OR app.search_key(company_info->>'legal_name') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%')
  AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountSearchTenants :one
SELECT COUNT(*) FROM tenant.organizations
WHERE (app.search_key(name) LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
    OR app.search_key(domain) LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%'
    OR app.search_key(company_info->>'legal_name') LIKE '%' || app.search_pattern(sqlc.arg('query')::text) || '%')
  AND deleted_at IS NULL;

-- name: CountTenantsByDomainActive :one
SELECT COUNT(*) FROM tenant.organizations
WHERE domain = $1 AND status != 'inactive' AND deleted_at IS NULL;

-- name: CountTenantsByDomainActiveExcludingID :one
SELECT COUNT(*) FROM tenant.organizations
WHERE domain = $1 AND id != $2 AND status != 'inactive' AND deleted_at IS NULL;

-- name: CountTenantsBySlug :one
SELECT COUNT(*) FROM tenant.organizations
WHERE slug = $1 AND deleted_at IS NULL;

-- name: GetTenantStatusByID :one
-- Narrow status read for the middleware status cache. Callers scope it with the
-- tenant GUC set to this id (RunInTenantTx), so tenant_isolation resolves it
-- without needing platform-admin role — the pgx equivalent of the retired
-- SuperDB pluck. No deleted_at filter, matching the old .Table().Pluck() bypass.
SELECT status FROM tenant.organizations
WHERE id = $1;

-- name: GetTenantCountry :one
SELECT country FROM tenant.organizations
WHERE id = $1
LIMIT 1;

-- name: InsertTenant :exec
-- CFG.5c+3c: the settings blob column was dropped — tenant L2 config lives in
-- config.tenant_settings (written via the repo's syncSettingsToStore after insert).
INSERT INTO tenant.organizations (
    id, tenant_id, name, slug, domain, country, agency_type, admin_user_id, status,
    subscription, onboarding_state, company_info, billing_info,
    payment_methods, localization, branding, integrations, plan_code,
    created_at, updated_at, created_by, updated_by, deleted_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9,
    $10, $11, $12, $13,
    $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23
);

-- name: UpdateTenant :exec
UPDATE tenant.organizations SET
    name = $2,
    slug = $3,
    domain = $4,
    country = $5,
    agency_type = $6,
    admin_user_id = $7,
    status = $8,
    subscription = $9,
    onboarding_state = $10,
    company_info = $11,
    billing_info = $12,
    payment_methods = $13,
    localization = $14,
    branding = $15,
    integrations = $16,
    plan_code = $17,
    updated_at = $18,
    updated_by = $19,
    deleted_at = $20
WHERE id = $1;

-- name: UpdateTenantOnboardingState :exec
UPDATE tenant.organizations SET
    onboarding_state = $2,
    updated_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- name: SoftDeleteTenant :execrows
UPDATE tenant.organizations SET
    deleted_at = now()
WHERE id = $1 AND deleted_at IS NULL;

-- Onboarding analytics ------------------------------------------------------

-- name: CountTenantsWithOnboardingState :one
SELECT COUNT(*) FROM tenant.organizations
WHERE onboarding_state IS NOT NULL AND deleted_at IS NULL;

-- name: CountTenantsByOnboardingStage :one
SELECT COUNT(*) FROM tenant.organizations
WHERE onboarding_state->>'stage' = $1::text AND deleted_at IS NULL;

-- name: CountStuckOnboarding :one
SELECT COUNT(*) FROM tenant.organizations
WHERE status = $1
  AND onboarding_state->>'stage' != $2::text
  AND (onboarding_state->>'started_at')::timestamp < $3::timestamp
  AND deleted_at IS NULL;

-- name: FindTenantsInOnboarding :many
SELECT * FROM tenant.organizations
WHERE (status = $1 OR onboarding_state->>'stage' != $2::text)
  AND deleted_at IS NULL
ORDER BY onboarding_state->>'started_at' ASC;

-- name: FindStuckOnboarding :many
SELECT * FROM tenant.organizations
WHERE status = $1
  AND onboarding_state->>'stage' != $2::text
  AND (onboarding_state->>'started_at')::timestamp < $3::timestamp
  AND deleted_at IS NULL
ORDER BY onboarding_state->>'started_at' ASC;

-- name: GetAverageOnboardingTime :one
SELECT COALESCE(
    AVG(
        EXTRACT(EPOCH FROM (onboarding_state->>'completed_at')::timestamp
                          - (onboarding_state->>'started_at')::timestamp) / 3600.0
    ),
    0
)::float8 AS avg_hours
FROM tenant.organizations
WHERE onboarding_state->>'stage' = $1::text
  AND onboarding_state->>'completed_at' IS NOT NULL
  AND onboarding_state->>'started_at' IS NOT NULL
  AND deleted_at IS NULL;

-- name: GetTenantNameByID :one
-- Narrow name read for the login-time tenant-name resolver. Callers scope it with
-- the tenant GUC set to this id (RunInTenantTx), so tenant_isolation resolves it
-- without needing platform-admin role — the pgx equivalent of the retired SuperDB
-- pluck (login runs before any tenant context is set).
SELECT name FROM tenant.organizations
WHERE id = $1;

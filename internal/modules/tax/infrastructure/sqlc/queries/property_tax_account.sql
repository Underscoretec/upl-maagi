-- property_tax_account.sql — sqlc queries for tax.property_tax_accounts, the
-- owner-level property-tax registration aggregate (NCC / tax-id per owner per
-- jurisdiction). account_number_encrypted is bytea (AES at rest); the repository
-- encrypts/decrypts around these queries. There is no deleted_at column, so Delete
-- is a hard DELETE (matching the GORM model, which has no gorm.DeletedAt field).
-- version has a DB default and is not written on insert (the domain treats it as
-- in-memory only, gorm:"-").

-- name: CreatePropertyTaxAccount :exec
INSERT INTO tax.property_tax_accounts (
    id, tenant_id, owner_id, owner_code, account_number_encrypted,
    tax_center, accounting_post, jurisdiction_code, status, registration_date,
    current_management_type, created_at, updated_at, created_by, updated_by,
    taxpayer_type, tax_regime, origin,
    declaration_fee_policy, declaration_fee_discount_percent, taxpayer_subcategory
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15,
    $16, $17, $18,
    $19, $20, $21
);

-- name: GetPropertyTaxAccountByID :one
SELECT * FROM tax.property_tax_accounts
WHERE id = $1 AND tenant_id = $2;

-- name: GetPropertyTaxAccountByOwnerAndJurisdiction :one
SELECT * FROM tax.property_tax_accounts
WHERE tenant_id = $1 AND owner_id = $2 AND jurisdiction_code = $3;

-- name: GetPropertyTaxAccountByOwnerCode :one
SELECT * FROM tax.property_tax_accounts
WHERE tenant_id = $1 AND owner_code = $2;

-- name: ListPropertyTaxAccountsByOwner :many
SELECT * FROM tax.property_tax_accounts
WHERE tenant_id = $1 AND owner_id = $2
ORDER BY jurisdiction_code ASC;

-- name: CountPropertyTaxAccountsByTenant :one
SELECT COUNT(*) FROM tax.property_tax_accounts
WHERE tenant_id = $1;

-- name: ListPropertyTaxAccountsByTenant :many
SELECT * FROM tax.property_tax_accounts
WHERE tenant_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountPropertyTaxAccountsBySearch :one
-- Taxpayer profiles whose owner's name or code matches the search (accent- and case-insensitive).
SELECT COUNT(*) FROM tax.property_tax_accounts pta
LEFT JOIN owner.owners o ON o.id = pta.owner_id AND o.tenant_id = pta.tenant_id
WHERE pta.tenant_id = sqlc.arg('tenant_id')
  AND app.search_key(COALESCE(o.company_name, '') || ' ' || COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')
                     || ' ' || COALESCE(o.owner_code, '') || ' ' || COALESCE(pta.owner_code, ''))
      LIKE '%' || app.search_pattern(sqlc.arg('search')::text) || '%';

-- name: ListPropertyTaxAccountsBySearch :many
SELECT pta.* FROM tax.property_tax_accounts pta
LEFT JOIN owner.owners o ON o.id = pta.owner_id AND o.tenant_id = pta.tenant_id
WHERE pta.tenant_id = sqlc.arg('tenant_id')
  AND app.search_key(COALESCE(o.company_name, '') || ' ' || COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')
                     || ' ' || COALESCE(o.owner_code, '') || ' ' || COALESCE(pta.owner_code, ''))
      LIKE '%' || app.search_pattern(sqlc.arg('search')::text) || '%'
ORDER BY COALESCE(NULLIF(o.company_name, ''), o.last_name || ' ' || o.first_name, ''), pta.created_at DESC
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: ListPropertyTaxAccountsByStatus :many
SELECT * FROM tax.property_tax_accounts
WHERE tenant_id = $1 AND status = $2
ORDER BY created_at DESC;

-- name: ListPropertyTaxAccountsByJurisdiction :many
SELECT * FROM tax.property_tax_accounts
WHERE tenant_id = $1 AND jurisdiction_code = $2
ORDER BY created_at DESC;

-- name: UpdatePropertyTaxAccount :execrows
UPDATE tax.property_tax_accounts SET
    owner_code = $3,
    account_number_encrypted = $4,
    tax_center = $5,
    accounting_post = $6,
    jurisdiction_code = $7,
    status = $8,
    registration_date = $9,
    current_management_type = $10,
    updated_at = $11,
    updated_by = $12,
    taxpayer_type = $13,
    tax_regime = $14,
    origin = $15,
    declaration_fee_policy = $16,
    declaration_fee_discount_percent = $17,
    taxpayer_subcategory = $18
WHERE id = $1 AND tenant_id = $2;

-- name: DeletePropertyTaxAccount :execrows
DELETE FROM tax.property_tax_accounts
WHERE id = $1 AND tenant_id = $2;

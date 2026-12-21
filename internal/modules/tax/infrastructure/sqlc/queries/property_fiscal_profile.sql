-- property_fiscal_profile.sql — sqlc queries for tax.property_fiscal_profiles, the
-- effective-dated fiscal facts of a property or unit (DGI reference, land title,
-- cadastral reference, areas, completion date, built or undeveloped, use, exemption
-- notes). A change closes the open row (effective_to set) and inserts a new one; the
-- facts of an existing row are never updated, only closed.

-- name: CreatePropertyFiscalProfile :exec
INSERT INTO tax.property_fiscal_profiles (
    id, tenant_id, property_id, unit_id, effective_from, effective_to,
    authority_fiscal_reference, land_title_number, cadastral_reference,
    land_area_sqm, built_area_sqm, completion_date,
    development_status, property_use, exemption_notes, change_reason,
    created_by, created_at, asset_holding
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11, $12,
    $13, $14, $15, $16,
    $17, $18, $19
);

-- name: GetPropertyFiscalProfileByID :one
SELECT * FROM tax.property_fiscal_profiles
WHERE id = $1 AND tenant_id = $2;

-- name: GetOpenPropertyFiscalProfile :one
SELECT * FROM tax.property_fiscal_profiles
WHERE tenant_id = $1 AND property_id = $2
  AND unit_id IS NOT DISTINCT FROM sqlc.narg('unit_id')::uuid
  AND effective_to IS NULL;

-- name: ListPropertyFiscalProfilesByProperty :many
SELECT * FROM tax.property_fiscal_profiles
WHERE tenant_id = $1 AND property_id = $2
ORDER BY effective_from DESC, created_at DESC;

-- name: ClosePropertyFiscalProfile :execrows
UPDATE tax.property_fiscal_profiles SET
    effective_to = $3,
    closed_by = $4,
    closed_at = $5
WHERE id = $1 AND tenant_id = $2 AND effective_to IS NULL;

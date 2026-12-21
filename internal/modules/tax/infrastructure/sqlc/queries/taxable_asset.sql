-- taxable_asset.sql — sqlc queries for tax.taxable_assets (what the tax authority taxes:
-- a parcel, a building or a unit) and tax.taxable_asset_properties (the MAAGI
-- properties or units an asset covers; an asset can cover several units and a unit can
-- belong to a larger asset).

-- name: CreateTaxableAsset :exec
INSERT INTO tax.taxable_assets (
    id, tenant_id, kind, label, authority_reference, status,
    created_by, created_at, updated_by, updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10
);

-- name: GetTaxableAssetByID :one
SELECT * FROM tax.taxable_assets
WHERE id = $1 AND tenant_id = $2;

-- name: CountTaxableAssets :one
SELECT COUNT(*) FROM tax.taxable_assets
WHERE taxable_assets.tenant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('property_id')::uuid IS NULL OR id IN (
        SELECT tap.asset_id FROM tax.taxable_asset_properties tap
        WHERE tap.tenant_id = $1 AND tap.property_id = sqlc.narg('property_id')::uuid));

-- name: ListTaxableAssets :many
SELECT * FROM tax.taxable_assets
WHERE taxable_assets.tenant_id = $1
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('property_id')::uuid IS NULL OR id IN (
        SELECT tap.asset_id FROM tax.taxable_asset_properties tap
        WHERE tap.tenant_id = $1 AND tap.property_id = sqlc.narg('property_id')::uuid))
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateTaxableAsset :execrows
UPDATE tax.taxable_assets SET
    kind = $3,
    label = $4,
    authority_reference = $5,
    status = $6,
    updated_by = $7,
    updated_at = $8
WHERE id = $1 AND tenant_id = $2;

-- name: DeleteTaxableAsset :execrows
DELETE FROM tax.taxable_assets
WHERE id = $1 AND tenant_id = $2;

-- name: CreateTaxableAssetProperty :exec
INSERT INTO tax.taxable_asset_properties (
    id, tenant_id, asset_id, property_id, unit_id, created_by, created_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
);

-- name: ListTaxableAssetProperties :many
SELECT * FROM tax.taxable_asset_properties
WHERE tenant_id = $1 AND asset_id = $2
ORDER BY created_at ASC, id ASC;

-- name: ListTaxableAssetPropertiesByAssets :many
SELECT * FROM tax.taxable_asset_properties
WHERE tenant_id = $1 AND asset_id = ANY(sqlc.arg('asset_ids')::uuid[])
ORDER BY created_at ASC, id ASC;

-- name: GetTaxableAssetProperty :one
SELECT * FROM tax.taxable_asset_properties
WHERE id = $1 AND asset_id = $2 AND tenant_id = $3;

-- name: DeleteTaxableAssetProperty :execrows
DELETE FROM tax.taxable_asset_properties
WHERE id = $1 AND asset_id = $2 AND tenant_id = $3;

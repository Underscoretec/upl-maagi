-- Property tax redesign P0.4e: the opening position import.

-- name: ListAssetsForProperty :many
-- The taxable assets that cover a property, with their reference at the tax office: where a row's tax file goes.
SELECT a.id, a.kind, COALESCE(a.authority_reference, '')::text AS authority_reference
FROM tax.taxable_assets a
JOIN tax.taxable_asset_properties tap ON tap.asset_id = a.id AND tap.tenant_id = a.tenant_id
WHERE a.tenant_id = sqlc.arg('tenant_id') AND tap.property_id = sqlc.arg('property_id')
ORDER BY a.created_at, a.id;

-- name: GetDossierForAsset :one
-- The tax file of an asset for a taxpayer and fiscal year.
SELECT id FROM tax.annual_dossiers
WHERE tenant_id = sqlc.arg('tenant_id') AND taxpayer_owner_id = sqlc.arg('owner_id') AND taxable_asset_id = sqlc.arg('asset_id')
  AND fiscal_year_id = sqlc.arg('fiscal_year_id');

-- name: ListDossiersByArticle :many
-- The tax files whose notice carries an article number (the tax office's key): a row naming it goes there.
SELECT DISTINCT n.dossier_id, d.taxpayer_owner_id, d.fiscal_year_id
FROM tax.tax_notices n
JOIN tax.annual_dossiers d ON d.id = n.dossier_id AND d.tenant_id = n.tenant_id
WHERE n.tenant_id = sqlc.arg('tenant_id') AND n.article_number = sqlc.arg('article_number') AND n.status <> 'cancelled';

-- name: SetDossierOpening :exec
-- What the opening position sets on a tax file: arrears carried in (net of what was paid towards them), the estimate,
-- last year's tax and the agency's internal note. A null keeps what the file holds.
UPDATE tax.annual_dossiers
SET carried_forward_arrears = COALESCE(sqlc.narg('carried_forward_arrears')::bigint, carried_forward_arrears),
    estimated_total = COALESCE(sqlc.narg('estimated_total')::bigint, estimated_total),
    previous_year_total = COALESCE(sqlc.narg('previous_year_total')::bigint, previous_year_total),
    internal_note = COALESCE(sqlc.narg('internal_note')::text, internal_note),
    updated_by = sqlc.arg('updated_by'), updated_at = now()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: CountImportPenalties :one
-- Penalties the opening position already added to a tax file (an import run again adds none).
SELECT count(*) FROM tax.tax_installments
WHERE tenant_id = sqlc.arg('tenant_id') AND dossier_id = sqlc.arg('dossier_id') AND kind = 'penalty' AND source = 'import'
  AND payment_status <> 'cancelled';

-- name: GetPropertyTitle :one
-- The property's title: the label of a taxable asset the import creates without a cadastral reference.
SELECT COALESCE(NULLIF(title, ''), property_code, '')::text FROM property.properties WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

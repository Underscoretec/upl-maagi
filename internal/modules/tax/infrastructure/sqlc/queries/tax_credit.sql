-- tax_credit.sql — sqlc queries for tax.tax_credits (property tax redesign §6.2 part 7, P1.1 WH-d): credits
-- that reduce what remains to pay on an owner's tax file. FORCE RLS on tenant_id.

-- name: CreateTaxCredit :exec
-- One credit per source and fiscal year; a second insert for the same pair changes nothing.
INSERT INTO tax.tax_credits (
    id, tenant_id, owner_id, property_id, fiscal_year, source, source_id, amount, currency, components, description, created_by, created_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now())
ON CONFLICT (tenant_id, source, source_id, fiscal_year) DO NOTHING;

-- name: ListTaxCreditsBySource :many
SELECT * FROM tax.tax_credits WHERE tenant_id = $1 AND source = $2 AND source_id = $3 ORDER BY fiscal_year;

-- name: ListTaxCreditsForDossier :many
-- The credits of a tax file: same fiscal year and owner, on a property of the file's taxable asset.
SELECT c.* FROM tax.tax_credits c
JOIN tax.annual_dossiers d ON d.id = sqlc.arg(dossier_id)::uuid AND d.tenant_id = c.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id
JOIN tax.taxable_asset_properties tap ON tap.asset_id = d.taxable_asset_id AND tap.property_id = c.property_id
WHERE c.tenant_id = sqlc.arg(tenant_id)
  AND c.fiscal_year = fy.fiscal_year
  AND c.owner_id = d.taxpayer_owner_id
ORDER BY c.created_at, c.id;

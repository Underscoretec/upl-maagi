-- owner_tax_reports.sql — the owner's tax report (property tax redesign P0.5c).

-- name: ListOwnerSetAsidesByMonth :many
-- What the owner's funding plans set aside each month of the fiscal year, and what they could not.
SELECT date_trunc('month', s.period_start)::date AS month, SUM(s.amount)::bigint AS amount, SUM(s.shortfall)::bigint AS shortfall,
       MIN(s.currency)::text AS currency
FROM tax.funding_plan_set_asides s
WHERE s.tenant_id = sqlc.arg('tenant_id') AND s.owner_id = sqlc.arg('owner_id') AND s.fiscal_year = sqlc.arg('fiscal_year')
  AND s.kind IN ('set_aside', 'missed_period')
GROUP BY 1
ORDER BY 1;

-- name: ListOwnersWithTaxFiles :many
-- The owners (taxpayers) with a tax file in the fiscal year, whether any of their taxpayer profiles is a legal entity,
-- and whether their report of the period exists.
SELECT d.taxpayer_owner_id AS owner_id,
       bool_or(COALESCE(pta.taxpayer_type, '') NOT IN ('', 'individual'))::boolean AS legal_entity,
       EXISTS (SELECT 1 FROM tax.owner_tax_reports r WHERE r.tenant_id = d.tenant_id AND r.owner_id = d.taxpayer_owner_id
                 AND r.period_key = ANY (sqlc.arg('period_keys')::text[]))::boolean AS reported
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND fy.fiscal_year = sqlc.arg('fiscal_year')
GROUP BY d.tenant_id, d.taxpayer_owner_id
ORDER BY d.taxpayer_owner_id;

-- name: InsertOwnerTaxReport :execrows
-- Claims the owner's report of a period: nothing is inserted when it exists.
INSERT INTO tax.owner_tax_reports (id, tenant_id, owner_id, fiscal_year, period_key, trigger, created_by, created_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('owner_id'), sqlc.arg('fiscal_year'), sqlc.arg('period_key'), sqlc.arg('trigger'),
        sqlc.narg('created_by'), sqlc.arg('created_at'))
ON CONFLICT (tenant_id, owner_id, period_key) DO NOTHING;

-- name: SetOwnerTaxReportDocument :exec
UPDATE tax.owner_tax_reports SET document_id = sqlc.narg('document_id'), sent_at = sqlc.narg('sent_at'), sent_to = sqlc.arg('sent_to')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: DeleteOwnerTaxReport :exec
-- Frees a period whose report could not be generated, so the next run tries again.
DELETE FROM tax.owner_tax_reports WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND document_id IS NULL;

-- name: ListOwnerTaxReports :many
SELECT * FROM tax.owner_tax_reports WHERE tenant_id = sqlc.arg('tenant_id') AND owner_id = sqlc.arg('owner_id')
ORDER BY created_at DESC LIMIT 50;

-- name: GetOwnerTaxReport :one
SELECT * FROM tax.owner_tax_reports WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListReceiptNumbers :many
SELECT id, number FROM tax.tax_receipts WHERE tenant_id = sqlc.arg('tenant_id') AND id = ANY (sqlc.arg('ids')::uuid[]);

-- name: GetLatestTaxFileYear :one
-- The latest fiscal year, up to max_year, with a tax file (of the owner when given); 0 when none. The report screens
-- open on it, so in January they still show the closing year until the new year's tax files exist.
SELECT COALESCE(MAX(fy.fiscal_year), 0)::int AS fiscal_year
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND fy.fiscal_year <= sqlc.arg('max_year')::int
  AND (sqlc.narg('owner_id')::uuid IS NULL OR d.taxpayer_owner_id = sqlc.narg('owner_id')::uuid);

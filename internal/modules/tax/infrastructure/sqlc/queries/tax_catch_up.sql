-- tax_catch_up.sql — the catch-up schedule (property tax redesign P0.4g): read on every request, never stored.

-- name: ListCatchUpDueDates :many
-- The instalments of the tax files (not cancelled or waived) with what each still owes: the coming ones are the dates
-- the catch-up spreads over.
SELECT i.dossier_id, i.id, i.due_date::date AS due_date,
       GREATEST((i.amount->>'amount')::bigint - COALESCE((i.paid_amount->>'amount')::bigint, 0), 0)::bigint AS outstanding
FROM tax.tax_installments i
WHERE i.tenant_id = sqlc.arg('tenant_id') AND i.dossier_id = ANY (sqlc.arg('dossier_ids')::uuid[])
  AND i.payment_status NOT IN ('cancelled', 'waived')
ORDER BY i.dossier_id, i.due_date, i.id;

-- name: ListDossierArrears :many
-- What each tax file's taxpayer still owes on the same asset for past years, read live: the instalments the past
-- years' tax files still owe, plus what the oldest of them carried in (a migration's or a statement's opening). A tax
-- file with no past-year file keeps the arrears it carried in when it was opened.
SELECT d.id, d.taxpayer_profile_id, d.taxpayer_owner_id,
       (CASE WHEN past.files > 0
             THEN past.unpaid + COALESCE(oldest.carried_forward_arrears, 0)
             ELSE d.carried_forward_arrears END)::bigint AS arrears
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN LATERAL (
    SELECT count(DISTINCT p.id)::bigint AS files,
           COALESCE(SUM(GREATEST((i.amount->>'amount')::bigint - COALESCE((i.paid_amount->>'amount')::bigint, 0), 0))
                    FILTER (WHERE i.payment_status NOT IN ('paid', 'cancelled', 'waived')), 0)::bigint AS unpaid
    FROM tax.annual_dossiers p
    JOIN tax.fiscal_years pfy ON pfy.id = p.fiscal_year_id AND pfy.tenant_id = p.tenant_id
    LEFT JOIN tax.tax_installments i ON i.dossier_id = p.id AND i.tenant_id = p.tenant_id
    WHERE p.tenant_id = d.tenant_id AND p.taxpayer_owner_id = d.taxpayer_owner_id AND p.taxable_asset_id = d.taxable_asset_id
      AND pfy.country_code = fy.country_code AND pfy.fiscal_year < fy.fiscal_year
) past ON true
LEFT JOIN LATERAL (
    SELECT p.carried_forward_arrears
    FROM tax.annual_dossiers p
    JOIN tax.fiscal_years pfy ON pfy.id = p.fiscal_year_id AND pfy.tenant_id = p.tenant_id
    WHERE p.tenant_id = d.tenant_id AND p.taxpayer_owner_id = d.taxpayer_owner_id AND p.taxable_asset_id = d.taxable_asset_id
      AND pfy.country_code = fy.country_code AND pfy.fiscal_year < fy.fiscal_year
    ORDER BY pfy.fiscal_year
    LIMIT 1
) oldest ON true
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.id = ANY (sqlc.arg('dossier_ids')::uuid[]);

-- name: InsertArrearsPlan :exec
INSERT INTO tax.tax_arrears_plans (id, tenant_id, taxpayer_profile_id, owner_id, reference, agreed_on, total, currency, file_id, notes,
    status, created_by, created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('reference'),
        sqlc.arg('agreed_on'), sqlc.arg('total'), sqlc.arg('currency'), sqlc.narg('file_id'), sqlc.arg('notes'), 'active',
        sqlc.narg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at'));

-- name: InsertArrearsPlanDate :exec
INSERT INTO tax.tax_arrears_plan_dates (id, tenant_id, plan_id, due_date, amount)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('plan_id'), sqlc.arg('due_date'), sqlc.arg('amount'));

-- name: ListArrearsPlans :many
SELECT * FROM tax.tax_arrears_plans
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('profile_id')::uuid IS NULL OR taxpayer_profile_id = sqlc.narg('profile_id')::uuid)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid)
ORDER BY agreed_on DESC, created_at DESC;

-- name: ListArrearsPlanDates :many
SELECT * FROM tax.tax_arrears_plan_dates
WHERE tenant_id = sqlc.arg('tenant_id') AND plan_id = ANY (sqlc.arg('plan_ids')::uuid[])
ORDER BY plan_id, due_date;

-- name: GetArrearsPlan :one
SELECT * FROM tax.tax_arrears_plans WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: UpdateArrearsPlan :execrows
UPDATE tax.tax_arrears_plans SET status = sqlc.arg('status'), file_id = sqlc.narg('file_id'), notes = sqlc.arg('notes'),
    reference = sqlc.arg('reference'), updated_at = sqlc.arg('updated_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: SumProfileArrears :many
-- Each taxpayer profile's arrears across its assets, read live as ListDossierArrears does, for its tax files of the
-- given fiscal year: what an arrears payment plan of the profile can cover.
SELECT d.taxpayer_profile_id, d.id AS dossier_id
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND fy.fiscal_year = sqlc.arg('fiscal_year')::int
  AND d.taxpayer_profile_id = ANY (sqlc.arg('profile_ids')::uuid[])
ORDER BY d.taxpayer_profile_id, d.id;

-- name: GetProfileOwner :one
SELECT owner_id FROM tax.property_tax_accounts WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListDossierCatchUpTotals :many
-- Each tax file's own figures for the catch-up, as the register reads them: what its instalments still owe, the
-- credits applied (a credit is held, not applied, while the notice has no line mapped to its components) and what
-- payments being prepared hold.
SELECT d.id, fy.fiscal_year::int AS fiscal_year,
       COALESCE((SELECT SUM(GREATEST((ti.amount->>'amount')::bigint - COALESCE((ti.paid_amount->>'amount')::bigint, 0), 0))
                 FROM tax.tax_installments ti
                 WHERE ti.tenant_id = d.tenant_id AND ti.dossier_id = d.id AND ti.payment_status NOT IN ('cancelled', 'waived')), 0)::bigint AS outstanding,
       COALESCE((SELECT SUM(a.amount) FROM tax.tax_payment_allocations a
                 WHERE a.tenant_id = d.tenant_id AND a.dossier_id = d.id AND a.status = 'planned'), 0)::bigint AS drafts,
       COALESCE((
           SELECT SUM(c.amount)
           FROM tax.tax_credits c
           WHERE c.tenant_id = d.tenant_id AND c.owner_id = d.taxpayer_owner_id AND c.fiscal_year = fy.fiscal_year
             AND c.property_id IN (SELECT tap.property_id FROM tax.taxable_asset_properties tap
                                   WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id)
             AND NOT (cardinality(c.components) > 0
                      AND EXISTS (SELECT 1 FROM tax.tax_notices tn
                                  WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled')
                      AND NOT EXISTS (SELECT 1 FROM tax.tax_notices tn
                                      JOIN tax.tax_notice_lines nl ON nl.notice_id = tn.id AND nl.tenant_id = tn.tenant_id
                                      WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled'
                                        AND nl.component_code = ANY(c.components)))), 0)::bigint AS credits_applied
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.id = ANY (sqlc.arg('dossier_ids')::uuid[]);

-- name: ListLatestDossiersForAssets :many
-- For each (taxpayer, asset) of the given tax files, its latest tax file up to max_year: the file whose catch-up
-- covers the asset's arrears.
SELECT DISTINCT ON (d.taxpayer_owner_id, d.taxable_asset_id) d.taxpayer_owner_id, d.taxable_asset_id, d.id, fy.fiscal_year::int AS fiscal_year
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND fy.fiscal_year <= sqlc.arg('max_year')::int
  AND (d.taxpayer_owner_id, d.taxable_asset_id) IN (
      SELECT x.taxpayer_owner_id, x.taxable_asset_id FROM tax.annual_dossiers x
      WHERE x.tenant_id = sqlc.arg('tenant_id') AND x.id = ANY (sqlc.arg('dossier_ids')::uuid[]))
ORDER BY d.taxpayer_owner_id, d.taxable_asset_id, fy.fiscal_year DESC;

-- name: ListOwnerYearDossiersForProperties :many
-- The owner's tax files of a fiscal year whose asset covers one of the properties: the files a spread plan funds.
SELECT d.id
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_owner_id = sqlc.arg('owner_id') AND fy.fiscal_year = sqlc.arg('fiscal_year')::int
  AND EXISTS (SELECT 1 FROM tax.taxable_asset_properties tap
              WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
                AND tap.property_id = ANY (sqlc.arg('property_ids')::uuid[]))
ORDER BY d.id;

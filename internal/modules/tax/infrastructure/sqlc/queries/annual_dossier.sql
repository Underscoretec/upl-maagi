-- Fiscal years, yearly tax files (dossiers), DGI notices (assessments on tax.tax_notices) and instalments
-- (obligations on tax.tax_installments) for property tax increment P0.2. Every table is FORCE RLS; every
-- query runs inside a tenant transaction and also filters on tenant_id.

-- name: GetFiscalYear :one
SELECT id, tenant_id, country_code, fiscal_year, rule_set_id, status, opened_by, opened_at, closed_by, closed_at
FROM tax.fiscal_years
WHERE tenant_id = sqlc.arg('tenant_id') AND country_code = sqlc.arg('country_code') AND fiscal_year = sqlc.arg('fiscal_year');

-- name: GetFiscalYearByID :one
SELECT id, tenant_id, country_code, fiscal_year, rule_set_id, status, opened_by, opened_at, closed_by, closed_at
FROM tax.fiscal_years
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListFiscalYears :many
SELECT fy.id, fy.tenant_id, fy.country_code, fy.fiscal_year, fy.rule_set_id, fy.status, fy.opened_by, fy.opened_at,
       fy.closed_by, fy.closed_at,
       (SELECT count(*) FROM tax.annual_dossiers d WHERE d.tenant_id = fy.tenant_id AND d.fiscal_year_id = fy.id)::bigint AS dossier_count
FROM tax.fiscal_years fy
WHERE fy.tenant_id = sqlc.arg('tenant_id') AND fy.country_code = sqlc.arg('country_code')
ORDER BY fy.fiscal_year DESC;

-- name: InsertFiscalYear :exec
INSERT INTO tax.fiscal_years (id, tenant_id, country_code, fiscal_year, rule_set_id, status, opened_by, opened_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('country_code'), sqlc.arg('fiscal_year'), sqlc.arg('rule_set_id'),
        sqlc.arg('status'), sqlc.arg('opened_by'), sqlc.arg('opened_at'));

-- name: ListTaxMandatesForYear :many
-- Active tax engagements whose property has an owner, with the owner's taxpayer profile in the country and
-- the taxable asset already linked to the property, when there are ones. One row per engagement.
SELECT e.id AS engagement_id,
       e.property_id,
       COALESCE(e.owner_id, p.owner_id)::uuid AS owner_id,
       COALESCE(NULLIF(p.title, ''), p.property_code, '')::text AS property_label,
       (SELECT pta.id FROM tax.property_tax_accounts pta
         WHERE pta.tenant_id = e.tenant_id AND pta.owner_id = COALESCE(e.owner_id, p.owner_id)
           AND pta.jurisdiction_code = sqlc.arg('country_code')::text
         ORDER BY pta.created_at LIMIT 1) AS taxpayer_profile_id,
       (SELECT tap.asset_id FROM tax.taxable_asset_properties tap
          JOIN tax.taxable_assets ta ON ta.id = tap.asset_id AND ta.status = 'active'
         WHERE tap.tenant_id = e.tenant_id AND tap.property_id = e.property_id
         ORDER BY tap.created_at LIMIT 1) AS taxable_asset_id
FROM engagement.engagements e
JOIN property.properties p ON p.id = e.property_id AND p.tenant_id = e.tenant_id
JOIN owner.owners o ON o.id = COALESCE(e.owner_id, p.owner_id) AND o.tenant_id = e.tenant_id AND o.deleted_at IS NULL
WHERE e.tenant_id = sqlc.arg('tenant_id')
  AND e.engagement_type = 'tax'
  AND e.status = 'active'
  AND e.property_id IS NOT NULL
  AND (e.start_date IS NULL OR e.start_date <= make_date(sqlc.arg('fiscal_year')::int, 12, 31))
  AND (e.end_date IS NULL OR e.end_date >= make_date(sqlc.arg('fiscal_year')::int, 1, 1))
ORDER BY e.created_at;

-- name: InsertDossierIfMissing :execrows
-- Creates the tax file of an asset for its 1 January taxpayer unless it exists. carried_forward_arrears is
-- what the same taxpayer still owed on the same asset at the end of the previous fiscal year (its
-- instalments not paid, plus the arrears it carried in).
INSERT INTO tax.annual_dossiers (id, tenant_id, fiscal_year_id, taxable_asset_id, taxpayer_profile_id, taxpayer_owner_id,
                                 current_owner_id, registered_taxpayer_owner_id, funding_party_owner_id, mutation_status,
                                 engagement_id, status, currency, carried_forward_arrears, origin, created_by)
SELECT sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('fiscal_year_id'), sqlc.arg('taxable_asset_id'),
       sqlc.narg('taxpayer_profile_id'), sqlc.arg('taxpayer_owner_id'), sqlc.arg('taxpayer_owner_id'),
       sqlc.arg('taxpayer_owner_id'), sqlc.arg('taxpayer_owner_id'), 'not_started', sqlc.narg('engagement_id'), 'open',
       sqlc.arg('currency'),
       COALESCE((
           SELECT prev.carried_forward_arrears
                  + COALESCE((SELECT SUM(GREATEST((i.amount->>'amount')::bigint - COALESCE((i.paid_amount->>'amount')::bigint, 0), 0))
                              FROM tax.tax_installments i
                              WHERE i.tenant_id = prev.tenant_id AND i.dossier_id = prev.id
                                AND i.payment_status NOT IN ('cancelled', 'waived')), 0)
           FROM tax.annual_dossiers prev
           JOIN tax.fiscal_years pfy ON pfy.id = prev.fiscal_year_id AND pfy.tenant_id = prev.tenant_id
           JOIN tax.fiscal_years cfy ON cfy.id = sqlc.arg('fiscal_year_id') AND cfy.tenant_id = prev.tenant_id
           WHERE prev.tenant_id = sqlc.arg('tenant_id')
             AND prev.taxpayer_owner_id = sqlc.arg('taxpayer_owner_id')
             AND prev.taxable_asset_id = sqlc.arg('taxable_asset_id')
             AND pfy.country_code = cfy.country_code
             AND pfy.fiscal_year = cfy.fiscal_year - 1
           LIMIT 1), 0)::bigint,
       sqlc.arg('origin'), sqlc.narg('created_by')
ON CONFLICT (tenant_id, taxpayer_owner_id, taxable_asset_id, fiscal_year_id) DO NOTHING;

-- name: ListDossiers :many
-- One page of tax files of a fiscal year with what the screens show. search is accent- and
-- case-insensitive on the owner's name or code, the property's title or code and the asset's label or DGI
-- reference. notice_state: 'missing' (no DGI notice recorded yet) or 'recorded'.
SELECT d.id, d.fiscal_year_id, d.taxable_asset_id, d.taxpayer_profile_id, d.taxpayer_owner_id, d.engagement_id,
       d.status, d.currency, d.carried_forward_arrears, d.mutation_status, d.origin, d.created_at,
       ta.label AS asset_label, ta.authority_reference AS asset_authority_reference,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') = 'individual'
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       COALESCE(pta.taxpayer_type, '')::text AS taxpayer_type,
       COALESCE(prop.title, '')::text AS property_title,
       COALESCE(prop.property_code, '')::text AS property_code,
       COALESCE(n.assessed, 0)::bigint AS assessed,
       COALESCE(n.notice_count, 0)::bigint AS notice_count,
       COALESCE(i.due_total, 0)::bigint AS obligations_total,
       COALESCE(i.paid_total, 0)::bigint AS paid_total,
       i.next_due_date::timestamptz AS next_due_date,
       COALESCE(i.overdue_count, 0)::bigint AS overdue_count,
       COALESCE(cr.credits_total, 0)::bigint AS credits_total,
       count(*) OVER () AS total_count
FROM tax.annual_dossiers d
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
JOIN owner.owners o ON o.id = d.taxpayer_owner_id AND o.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
LEFT JOIN LATERAL (
    SELECT p.title, p.property_code
    FROM tax.taxable_asset_properties tap
    JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
    WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
    ORDER BY tap.created_at LIMIT 1
) prop ON true
LEFT JOIN LATERAL (
    SELECT SUM((SELECT COALESCE(SUM(nl.amount), 0) FROM tax.tax_notice_lines nl
                 WHERE nl.tenant_id = tn.tenant_id AND nl.notice_id = tn.id)) AS assessed,
           count(*) AS notice_count
    FROM tax.tax_notices tn
    WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled'
) n ON true
LEFT JOIN LATERAL (
    SELECT SUM((ti.amount->>'amount')::bigint) AS due_total,
           SUM(COALESCE((ti.paid_amount->>'amount')::bigint, 0)) AS paid_total,
           MIN(ti.due_date) FILTER (WHERE ti.payment_status NOT IN ('paid', 'cancelled', 'waived')) AS next_due_date,
           count(*) FILTER (WHERE ti.payment_status = 'overdue'
                               OR (ti.payment_status IN ('pending', 'due', 'partial') AND ti.due_date::date < CURRENT_DATE)) AS overdue_count
    FROM tax.tax_installments ti
    WHERE ti.tenant_id = d.tenant_id AND ti.dossier_id = d.id AND ti.payment_status NOT IN ('cancelled', 'waived')
) i ON true
LEFT JOIN LATERAL (
    -- Credits on the owner's tax for this year on a property of the file's asset (renter withholding).
    SELECT SUM(c.amount) AS credits_total
    FROM tax.tax_credits c
    JOIN tax.fiscal_years cfy ON cfy.id = d.fiscal_year_id
    WHERE c.tenant_id = d.tenant_id AND c.owner_id = d.taxpayer_owner_id AND c.fiscal_year = cfy.fiscal_year
      AND c.property_id IN (SELECT tap.property_id FROM tax.taxable_asset_properties tap
                            WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id)
) cr ON true
WHERE d.tenant_id = sqlc.arg('tenant_id')
  AND d.fiscal_year_id = sqlc.arg('fiscal_year_id')
  AND (sqlc.narg('status')::text IS NULL OR d.status = sqlc.narg('status')::text)
  AND (sqlc.narg('owner_id')::uuid IS NULL OR d.taxpayer_owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('notice_state')::text IS NULL
       OR (sqlc.narg('notice_state')::text = 'missing' AND COALESCE(n.notice_count, 0) = 0)
       OR (sqlc.narg('notice_state')::text = 'recorded' AND COALESCE(n.notice_count, 0) > 0))
  AND (sqlc.narg('search')::text IS NULL
       OR app.search_key(COALESCE(o.company_name, '') || ' ' || COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')
                         || ' ' || COALESCE(o.owner_code, '') || ' ' || COALESCE(prop.title, '') || ' ' || COALESCE(prop.property_code, '')
                         || ' ' || ta.label || ' ' || ta.authority_reference)
          LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%')
ORDER BY owner_name, ta.label, d.id
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

-- name: GetDossier :one
SELECT d.id, d.tenant_id, d.fiscal_year_id, d.taxable_asset_id, d.taxpayer_profile_id, d.taxpayer_owner_id,
       d.current_owner_id, d.registered_taxpayer_owner_id, d.funding_party_owner_id, d.mutation_status, d.engagement_id,
       d.status, d.currency, d.carried_forward_arrears, d.origin, d.created_by, d.created_at, d.updated_at,
       fy.fiscal_year, fy.country_code, fy.rule_set_id, fy.status AS fiscal_year_status,
       ta.label AS asset_label, ta.authority_reference AS asset_authority_reference, ta.kind AS asset_kind,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') = 'individual'
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       COALESCE(pta.taxpayer_type, '')::text AS taxpayer_type
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
JOIN owner.owners o ON o.id = d.taxpayer_owner_id AND o.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.id = sqlc.arg('id');

-- name: ListDossierProperties :many
SELECT p.id, COALESCE(p.title, '')::text AS title, COALESCE(p.property_code, '')::text AS property_code
FROM tax.taxable_asset_properties tap
JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
WHERE tap.tenant_id = sqlc.arg('tenant_id') AND tap.asset_id = sqlc.arg('asset_id')
ORDER BY tap.created_at;

-- name: InsertAssessment :exec
INSERT INTO tax.tax_notices (id, tenant_id, tax_account_id, dossier_id, notice_number, notice_type, status, issue_date,
                             due_date, title, amount, document_url, response_required, notes, currency, source,
                             verification, created_by, created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('tax_account_id'), sqlc.arg('dossier_id'), sqlc.arg('notice_number'),
        'assessment', sqlc.arg('status'), sqlc.arg('issue_date'), sqlc.narg('due_date'), sqlc.arg('title'),
        jsonb_build_object('amount', sqlc.arg('total')::bigint, 'currency', sqlc.arg('currency')::text),
        sqlc.narg('document_url'), false, sqlc.narg('notes'), sqlc.arg('currency'), sqlc.arg('source'),
        sqlc.arg('verification'), sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at'));

-- name: InsertNoticeLine :exec
INSERT INTO tax.tax_notice_lines (tenant_id, notice_id, component_code, amount)
VALUES (sqlc.arg('tenant_id'), sqlc.arg('notice_id'), sqlc.arg('component_code'), sqlc.arg('amount'));

-- name: ListNoticeLines :many
-- The lines of the given notices (one amount per tax of the year, and penalties).
SELECT notice_id, component_code, amount
FROM tax.tax_notice_lines
WHERE tenant_id = sqlc.arg('tenant_id') AND notice_id = ANY(sqlc.arg('notice_ids')::uuid[])
ORDER BY notice_id, created_at, component_code;

-- name: ListAssessmentsByDossier :many
SELECT id, dossier_id, notice_number, status, issue_date, due_date, document_url, notes, currency, source, verification,
       created_by, created_at
FROM tax.tax_notices
WHERE tenant_id = sqlc.arg('tenant_id') AND dossier_id = sqlc.arg('dossier_id')
ORDER BY issue_date, created_at;

-- name: GetAssessment :one
SELECT id, dossier_id, tax_account_id, notice_number, status, issue_date, due_date, document_url, notes, currency, source,
       verification, created_by, created_at
FROM tax.tax_notices
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND dossier_id IS NOT NULL;

-- name: CountActiveAssessments :one
SELECT count(*) FROM tax.tax_notices
WHERE tenant_id = sqlc.arg('tenant_id') AND dossier_id = sqlc.arg('dossier_id') AND status <> 'cancelled';

-- name: CancelAssessment :execrows
UPDATE tax.tax_notices SET status = 'cancelled', updated_by = sqlc.arg('updated_by'), updated_at = now()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND status <> 'cancelled';

-- name: CancelUnpaidObligationsOfAssessment :execrows
-- Unpaid instalments of a cancelled notice are cancelled; anything already paid stays as it is.
UPDATE tax.tax_installments SET payment_status = 'cancelled', updated_by = sqlc.arg('updated_by'), updated_at = now()
WHERE tenant_id = sqlc.arg('tenant_id') AND assessment_id = sqlc.arg('assessment_id')
  AND payment_status IN ('pending', 'due', 'overdue')
  AND COALESCE((paid_amount->>'amount')::bigint, 0) = 0;

-- name: InsertObligation :exec
INSERT INTO tax.tax_installments (id, tenant_id, tax_account_id, dossier_id, assessment_id, source, installment_number,
                                  tax_year, quarter, due_date, amount, paid_amount, payment_status, created_at, updated_at,
                                  created_by)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('tax_account_id'), sqlc.arg('dossier_id'), sqlc.arg('assessment_id'),
        sqlc.arg('source'), sqlc.arg('installment_number'), sqlc.arg('tax_year'), sqlc.arg('quarter'), sqlc.arg('due_date'),
        jsonb_build_object('amount', sqlc.arg('amount')::bigint, 'currency', sqlc.arg('currency')::text),
        jsonb_build_object('amount', 0, 'currency', sqlc.arg('currency')::text),
        'pending', sqlc.arg('created_at'), sqlc.arg('created_at'), sqlc.arg('created_by'));

-- name: ListObligations :many
-- Instalments of tax files, with the tax file's owner and asset, for a fiscal year or a tax file. An unpaid
-- instalment past its due date reads as overdue (nothing has to mark it); status filters on that effective
-- status. due_before keeps instalments due on or before a date.
SELECT ti.id, ti.dossier_id, ti.assessment_id, ti.installment_number, ti.quarter, ti.due_date,
       (CASE WHEN ti.payment_status IN ('pending', 'due', 'partial') AND ti.due_date::date < CURRENT_DATE THEN 'overdue' ELSE COALESCE(ti.payment_status, 'pending') END)::text AS payment_status,
       COALESCE((ti.amount->>'amount')::bigint, 0)::bigint AS amount,
       COALESCE((ti.paid_amount->>'amount')::bigint, 0)::bigint AS paid,
       COALESCE(ti.amount->>'currency', '')::text AS currency,
       ti.payment_date, COALESCE(ti.source, '')::text AS source,
       d.taxpayer_owner_id, d.taxable_asset_id, ta.label AS asset_label,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') = 'individual'
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       count(*) OVER () AS total_count
FROM tax.tax_installments ti
JOIN tax.annual_dossiers d ON d.id = ti.dossier_id AND d.tenant_id = ti.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
JOIN owner.owners o ON o.id = d.taxpayer_owner_id AND o.tenant_id = d.tenant_id
WHERE ti.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('fiscal_year_id')::uuid IS NULL OR d.fiscal_year_id = sqlc.narg('fiscal_year_id')::uuid)
  AND (sqlc.narg('dossier_id')::uuid IS NULL OR ti.dossier_id = sqlc.narg('dossier_id')::uuid)
  AND (sqlc.narg('status')::text IS NULL OR (CASE WHEN ti.payment_status IN ('pending', 'due', 'partial') AND ti.due_date::date < CURRENT_DATE THEN 'overdue' ELSE COALESCE(ti.payment_status, 'pending') END) = sqlc.narg('status')::text)
  AND (sqlc.narg('due_before')::date IS NULL OR ti.due_date::date <= sqlc.narg('due_before')::date)
ORDER BY ti.due_date, owner_name, ti.installment_number
LIMIT sqlc.arg('page_limit') OFFSET sqlc.arg('page_offset');

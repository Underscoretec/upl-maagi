-- tax_tasks.sql — the records that need a task (property tax redesign P0.5a). Each query returns what the tax tasks
-- sync wants open; a record that no longer appears has its task closed.

-- name: ListStatementsWithoutFile :many
-- Recorded statements whose file is not attached.
SELECT s.id, s.owner_id, s.taxpayer_profile_id, s.statement_at,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code
FROM tax.dgi_account_statements s
LEFT JOIN owner.owners o ON o.id = s.owner_id AND o.tenant_id = s.tenant_id
WHERE s.tenant_id = sqlc.arg('tenant_id') AND s.status = 'recorded' AND s.file_id IS NULL
ORDER BY s.statement_at, s.id;

-- name: ListOpenStatementDifferences :many
-- Rows of recorded statements with differences not resolved yet.
SELECT r.id, r.statement_id, r.position, r.fiscal_year, r.article_number, r.dossier_id, r.differences,
       s.owner_id, s.statement_at, (s.file_id IS NULL)::boolean AS file_missing,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code
FROM tax.dgi_account_statement_rows r
JOIN tax.dgi_account_statements s ON s.id = r.statement_id AND s.tenant_id = r.tenant_id
LEFT JOIN owner.owners o ON o.id = s.owner_id AND o.tenant_id = s.tenant_id
WHERE r.tenant_id = sqlc.arg('tenant_id') AND s.status = 'recorded'
  AND jsonb_array_length(r.differences) > 0 AND r.resolved_at IS NULL
ORDER BY s.statement_at, r.position;

-- name: ListPaymentCenterPaymentsWithoutReceipt :many
-- Payment Center payments to the tax authority sent without a receipt, one row per disbursement (one payment at one
-- accounting post).
SELECT a.disbursement_id, max(a.accounting_post)::text AS accounting_post, min(a.sent_at)::timestamptz AS sent_at,
       count(*)::bigint AS payment_count, COALESCE(SUM(a.amount), 0)::bigint AS amount, max(a.currency)::text AS currency,
       count(DISTINCT a.owner_id)::bigint AS owner_count,
       min(COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                    trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS first_owner_name,
       -- The title of that same owner (the first by name); none for a company.
       COALESCE((array_agg(COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                                         THEN NULLIF(o.salutation, '') END, '')
                           ORDER BY COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                                             trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')))))[1], '')::text AS first_owner_salutation
FROM tax.tax_payment_allocations a
LEFT JOIN owner.owners o ON o.id = a.owner_id AND o.tenant_id = a.tenant_id
WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.status = 'sent' AND a.receipt_status = 'missing'
GROUP BY a.disbursement_id
ORDER BY min(a.sent_at), a.disbursement_id;

-- name: ListOwnerPaymentsWithoutReceipt :many
-- Payments the owner made to the tax authority that count and have no receipt, one row per payment (a payment over
-- several instalments shares its group).
SELECT COALESCE(p.payment_group_id, p.id)::uuid AS payment_key, min(p.payment_date)::date AS payment_date,
       count(*)::bigint AS payment_count, COALESCE(SUM(p.payment_amount_amount), 0)::bigint AS amount,
       max(p.payment_amount_currency)::text AS currency, max(d.taxpayer_owner_id::text)::text AS owner_id,
       max(COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                    trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       max(COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, ''))::text AS owner_salutation,
       max(p.dossier_id::text)::text AS dossier_id
FROM tax.tax_payments p
LEFT JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = p.tenant_id
LEFT JOIN owner.owners o ON o.id = d.taxpayer_owner_id AND o.tenant_id = p.tenant_id
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.source = 'owner_direct'
  AND COALESCE(p.receipt_status, 'missing') = 'missing'
  AND COALESCE(p.status, '') NOT IN ('cancelled', 'in_progress', 'refunded')
GROUP BY COALESCE(p.payment_group_id, p.id)
ORDER BY min(p.payment_date), COALESCE(p.payment_group_id, p.id);

-- name: ListTaxpayersWithoutAccountNumber :many
-- Taxpayer profiles with a tax file in the fiscal year and no taxpayer account number.
SELECT pta.id, pta.owner_id,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       count(d.id)::bigint AS dossier_count
FROM tax.property_tax_accounts pta
JOIN tax.annual_dossiers d ON d.taxpayer_profile_id = pta.id AND d.tenant_id = pta.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN owner.owners o ON o.id = pta.owner_id AND o.tenant_id = pta.tenant_id
WHERE pta.tenant_id = sqlc.arg('tenant_id') AND fy.fiscal_year = sqlc.arg('fiscal_year')
  AND COALESCE(length(pta.account_number_encrypted), 0) = 0
  AND COALESCE(pta.status, 'active') <> 'closed'
GROUP BY pta.id, pta.owner_id, o.company_name, o.first_name, o.last_name, o.owner_code, o.owner_type, o.salutation
ORDER BY owner_name, pta.id;

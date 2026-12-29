-- tax_documents.sql — the documents a taxpayer's tax calls for and what the agency did about them (property tax
-- redesign P0.5b). Held is read from the records; tax_document_items keep requests and documents not available.

-- name: GetTaxpayerDocumentHeader :one
SELECT pta.id, pta.owner_id, upper(trim(COALESCE(pta.jurisdiction_code, '')))::text AS country_code,
       upper(trim(COALESCE(pta.accounting_post, '')))::text AS accounting_post,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code,
       COALESCE((SELECT SUM(GREATEST((ti.amount->>'amount')::bigint - COALESCE((ti.paid_amount->>'amount')::bigint, 0), 0))
                 FROM tax.tax_installments ti
                 JOIN tax.annual_dossiers d ON d.id = ti.dossier_id AND d.tenant_id = ti.tenant_id
                 WHERE ti.tenant_id = pta.tenant_id AND d.taxpayer_profile_id = pta.id
                   AND ti.payment_status NOT IN ('paid', 'cancelled', 'waived') AND ti.due_date::date < CURRENT_DATE), 0)::bigint AS unpaid_due,
       COALESCE((SELECT MIN(fy.fiscal_year) FROM tax.annual_dossiers d JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
                 WHERE d.tenant_id = pta.tenant_id AND d.taxpayer_profile_id = pta.id), 0)::int AS first_year
FROM tax.property_tax_accounts pta
LEFT JOIN owner.owners o ON o.id = pta.owner_id AND o.tenant_id = pta.tenant_id
WHERE pta.tenant_id = sqlc.arg('tenant_id') AND pta.id = sqlc.arg('id');

-- name: ListTaxpayerDossierDocuments :many
-- The taxpayer's tax files with their notice (the latest not cancelled) and properties.
SELECT d.id, fy.fiscal_year::int AS fiscal_year, ta.label AS asset_label, ta.authority_reference AS asset_authority_reference,
       COALESCE((SELECT string_agg(COALESCE(p.title, ''), ', ' ORDER BY tap.created_at)
                 FROM tax.taxable_asset_properties tap JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
                 WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id), '')::text AS properties,
       nt.id AS notice_id, COALESCE(nt.article_number, '')::text AS article_number,
       (nt.id IS NOT NULL AND COALESCE(nt.document_url, '') <> '')::boolean AS notice_file,
       upper(trim(COALESCE(NULLIF(nt.accounting_post, ''), pta.accounting_post, '')))::text AS accounting_post
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
LEFT JOIN LATERAL (
    SELECT tn.id, tn.article_number, tn.document_url, tn.accounting_post FROM tax.tax_notices tn
    WHERE tn.tenant_id = d.tenant_id AND tn.dossier_id = d.id AND tn.status <> 'cancelled'
    ORDER BY tn.issue_date DESC, tn.created_at DESC LIMIT 1
) nt ON true
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_profile_id = sqlc.arg('profile_id')
ORDER BY fy.fiscal_year DESC, ta.label, d.id;

-- name: ListTaxpayerPaymentReceipts :many
-- The payments of the taxpayer's tax files that need a receipt: sent Payment Center payments (per disbursement) and
-- payments by the owner (per group), with whether every part has its receipt. Statement payments are proven by the
-- statement and not listed.
SELECT x.payment_kind::text AS payment_kind, x.payment_key::uuid AS payment_key, MIN(x.paid_on)::date AS paid_on,
       SUM(x.amount)::bigint AS amount, MAX(x.currency)::text AS currency, MAX(x.fiscal_year)::int AS fiscal_year,
       MAX(x.accounting_post)::text AS accounting_post, bool_and(x.held)::boolean AS held,
       COALESCE(MAX(x.receipt_id::text), '')::text AS receipt_id
FROM (
    SELECT 'payment_center' AS payment_kind, a.disbursement_id AS payment_key, a.sent_at::date AS paid_on, a.amount,
           a.currency, fy.fiscal_year, upper(a.accounting_post) AS accounting_post, (a.receipt_status <> 'missing') AS held, a.receipt_id
    FROM tax.tax_payment_allocations a
    JOIN tax.annual_dossiers d ON d.id = a.dossier_id AND d.tenant_id = a.tenant_id
    JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
    WHERE a.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_profile_id = sqlc.arg('profile_id') AND a.status = 'sent'
    UNION ALL
    SELECT 'owner', COALESCE(p.payment_group_id, p.id), p.payment_date, p.payment_amount_amount, p.payment_amount_currency, fy.fiscal_year,
           upper(''), (COALESCE(p.receipt_status, 'missing') <> 'missing'), p.receipt_id
    FROM tax.tax_payments p
    JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = p.tenant_id
    JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
    WHERE p.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_profile_id = sqlc.arg('profile_id') AND p.source = 'owner_direct'
      AND COALESCE(p.status, '') NOT IN ('cancelled', 'in_progress', 'refunded')
) x
GROUP BY x.payment_kind, x.payment_key
ORDER BY MIN(x.paid_on) DESC;

-- name: ListTaxpayerRecordedStatements :many
SELECT s.id, s.statement_at, s.file_id FROM tax.dgi_account_statements s
WHERE s.tenant_id = sqlc.arg('tenant_id') AND s.taxpayer_profile_id = sqlc.arg('profile_id') AND s.status = 'recorded'
ORDER BY s.statement_at DESC;

-- name: ListTaxpayerDocumentItems :many
SELECT * FROM tax.tax_document_items
WHERE tenant_id = sqlc.arg('tenant_id') AND taxpayer_profile_id = sqlc.arg('profile_id')
ORDER BY fiscal_year DESC, document_key;

-- name: UpsertTaxDocumentItem :exec
INSERT INTO tax.tax_document_items (
    id, tenant_id, taxpayer_profile_id, owner_id, document_key, kind, fiscal_year, dossier_id, accounting_post, status,
    requested_from, request_id, reason, file_id, created_by, created_at, updated_by, updated_at
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('document_key'),
    sqlc.arg('kind'), sqlc.arg('fiscal_year'), sqlc.narg('dossier_id'), sqlc.arg('accounting_post'), sqlc.arg('status'),
    sqlc.narg('requested_from'), sqlc.narg('request_id'), sqlc.arg('reason'), sqlc.narg('file_id'), sqlc.arg('by'), sqlc.arg('at'),
    sqlc.arg('by'), sqlc.arg('at')
)
ON CONFLICT (tenant_id, taxpayer_profile_id, document_key) DO UPDATE SET
    status = EXCLUDED.status, requested_from = EXCLUDED.requested_from, request_id = EXCLUDED.request_id,
    reason = EXCLUDED.reason, accounting_post = EXCLUDED.accounting_post, file_id = EXCLUDED.file_id, owner_note = '', received_at = NULL,
    updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at;

-- name: DeleteTaxDocumentItem :execrows
DELETE FROM tax.tax_document_items
WHERE tenant_id = sqlc.arg('tenant_id') AND taxpayer_profile_id = sqlc.arg('profile_id') AND document_key = sqlc.arg('document_key');

-- name: InsertTaxDocumentRequest :exec
INSERT INTO tax.tax_document_requests (id, tenant_id, taxpayer_profile_id, owner_id, requested_from, status, note, sent_at, created_by, created_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('requested_from'), 'open',
        sqlc.arg('note'), sqlc.narg('sent_at'), sqlc.arg('created_by'), sqlc.arg('created_at'));

-- name: ListOfficeDocumentItems :many
-- Documents requested at the tax office, across taxpayers, with the taxpayer's owner: the tax office tasks group them by
-- accounting post.
SELECT i.id, i.taxpayer_profile_id, i.owner_id, i.document_key, i.kind, i.fiscal_year, i.dossier_id, i.accounting_post, i.created_at,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation
FROM tax.tax_document_items i
LEFT JOIN owner.owners o ON o.id = i.owner_id AND o.tenant_id = i.tenant_id
WHERE i.tenant_id = sqlc.arg('tenant_id') AND i.status = 'requested' AND i.requested_from = 'tax_office'
ORDER BY i.accounting_post, i.created_at;

-- name: ListTaxpayersMissingYearStatement :many
-- Taxpayers with a tax file in the year and no statement recorded in that year, nor one asked for or marked not
-- available: the "statement to request" task (from 1 February, RG3).
SELECT DISTINCT pta.id, pta.owner_id,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       COALESCE(o.owner_code, '')::text AS owner_code
FROM tax.property_tax_accounts pta
JOIN tax.annual_dossiers d ON d.taxpayer_profile_id = pta.id AND d.tenant_id = pta.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id AND fy.fiscal_year = sqlc.arg('fiscal_year')
LEFT JOIN owner.owners o ON o.id = pta.owner_id AND o.tenant_id = pta.tenant_id
WHERE pta.tenant_id = sqlc.arg('tenant_id') AND COALESCE(pta.status, 'active') <> 'closed'
  AND NOT EXISTS (SELECT 1 FROM tax.dgi_account_statements s WHERE s.tenant_id = pta.tenant_id AND s.taxpayer_profile_id = pta.id
                  AND s.status = 'recorded' AND EXTRACT(YEAR FROM s.statement_at) = sqlc.arg('fiscal_year'))
  AND NOT EXISTS (SELECT 1 FROM tax.tax_document_items i WHERE i.tenant_id = pta.tenant_id AND i.taxpayer_profile_id = pta.id
                  AND i.document_key = 'statement:' || sqlc.arg('fiscal_year')::text)
ORDER BY owner_name;

-- name: ListTaxCertificates :many
SELECT * FROM tax.tax_certificates
WHERE tenant_id = sqlc.arg('tenant_id') AND taxpayer_profile_id = sqlc.arg('profile_id')
ORDER BY fiscal_year DESC, created_at DESC;

-- name: GetTaxCertificate :one
SELECT * FROM tax.tax_certificates WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: InsertTaxCertificate :exec
INSERT INTO tax.tax_certificates (id, tenant_id, taxpayer_profile_id, owner_id, kind, fiscal_year, issued_on, issuing_office, valid_until,
                                  file_id, notes, created_by, created_at, updated_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('taxpayer_profile_id'), sqlc.arg('owner_id'), sqlc.arg('kind'), sqlc.arg('fiscal_year'),
        sqlc.narg('issued_on'), sqlc.arg('issuing_office'), sqlc.narg('valid_until'), sqlc.narg('file_id'), sqlc.arg('notes'),
        sqlc.arg('created_by'), sqlc.arg('created_at'), sqlc.arg('created_at'));

-- name: UpdateTaxCertificate :execrows
UPDATE tax.tax_certificates SET kind = sqlc.arg('kind'), fiscal_year = sqlc.arg('fiscal_year'), issued_on = sqlc.narg('issued_on'),
    issuing_office = sqlc.arg('issuing_office'), valid_until = sqlc.narg('valid_until'), file_id = sqlc.narg('file_id'),
    notes = sqlc.arg('notes'), updated_at = sqlc.arg('updated_at')
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: DeleteTaxCertificate :execrows
DELETE FROM tax.tax_certificates WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

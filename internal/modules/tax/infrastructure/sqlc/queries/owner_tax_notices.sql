-- owner_tax_notices.sql — the messages the owner gets about their property tax (property tax redesign P0.4d, R7): when
-- the agency pays from the reserve (tax_payment_notice) and when a receipt is verified (tax_receipt_notice). One row
-- per owner, subject (the disbursement or the receipt) and channel, so a message is sent once whatever the number of
-- events that ask for it. tax.owner_tax_notices is FORCE RLS; every query also filters on tenant_id.

-- name: ClaimOwnerTaxNotice :execrows
-- Takes the right to send one message: 1 row when this call took it, 0 when it was taken before (a redelivery, or the
-- event of another tax file of the same payment). The message is then sent and the row finished.
INSERT INTO tax.owner_tax_notices (tenant_id, kind, owner_id, subject_id, channel, sent_to, status)
VALUES (sqlc.arg('tenant_id'), sqlc.arg('kind'), sqlc.arg('owner_id'), sqlc.arg('subject_id'), sqlc.arg('channel'),
        sqlc.arg('sent_to'), 'sending')
ON CONFLICT (tenant_id, kind, owner_id, subject_id, channel) DO NOTHING;

-- name: FinishOwnerTaxNotice :exec
UPDATE tax.owner_tax_notices
SET status = sqlc.arg('status'), text = sqlc.arg('text'), error = sqlc.narg('error'),
    sent_at = CASE WHEN sqlc.arg('status')::text = 'sent' THEN NOW() ELSE NULL END
WHERE tenant_id = sqlc.arg('tenant_id') AND kind = sqlc.arg('kind') AND owner_id = sqlc.arg('owner_id')
  AND subject_id = sqlc.arg('subject_id') AND channel = sqlc.arg('channel');

-- name: ListOwnerTaxNotices :many
SELECT kind, owner_id, subject_id, channel, sent_to, text, status, COALESCE(error, '')::text AS error, created_at, sent_at
FROM tax.owner_tax_notices
WHERE tenant_id = sqlc.arg('tenant_id') AND subject_id = sqlc.arg('subject_id')
ORDER BY created_at, channel;

-- name: ListOwnerDisbursementAllocations :many
-- What a Payment Center payment paid for one owner, once sent: one row per instalment, with the instalment (number
-- out of how many), the fiscal year, the property (the asset's label when it has none) and the tax file. Allocations
-- not sent (planned, released) are left out.
SELECT a.id, a.dossier_id, a.amount, a.from_reserve_amount, a.advance_amount, a.currency, a.sent_at,
       ti.installment_number,
       (SELECT count(*) FROM tax.tax_installments x
         WHERE x.tenant_id = ti.tenant_id AND x.dossier_id = ti.dossier_id AND x.kind = 'instalment'
           AND x.payment_status NOT IN ('cancelled', 'waived')
           AND (ti.assessment_id IS NULL OR x.assessment_id = ti.assessment_id))::int AS installment_count,
       fy.fiscal_year::int AS fiscal_year,
       COALESCE(NULLIF(prop.title, ''), ta.label)::text AS property_label
FROM tax.tax_payment_allocations a
JOIN tax.tax_installments ti ON ti.id = a.installment_id AND ti.tenant_id = a.tenant_id
JOIN tax.annual_dossiers d ON d.id = a.dossier_id AND d.tenant_id = a.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = a.taxable_asset_id AND ta.tenant_id = a.tenant_id
LEFT JOIN LATERAL (
    SELECT p.title FROM tax.taxable_asset_properties tap
    JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
    WHERE tap.tenant_id = a.tenant_id AND tap.asset_id = a.taxable_asset_id
    ORDER BY tap.created_at, tap.id LIMIT 1
) prop ON true
WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.disbursement_id = sqlc.arg('disbursement_id')
  AND a.owner_id = sqlc.arg('owner_id') AND a.status = 'sent'
ORDER BY fy.fiscal_year, property_label, ti.installment_number, a.id;

-- name: ListReceiptOwnerLines :many
-- The lines of a receipt that prove payments of one owner: the amount, the article number as printed, the fiscal year,
-- the property (the asset's label when it has none) and the instalment the payment paid, when it names one.
SELECT l.id, l.amount, l.article_number, l.position,
       COALESCE(a.dossier_id, p.dossier_id)::uuid AS dossier_id,
       fy.fiscal_year::int AS fiscal_year,
       COALESCE(NULLIF(prop.title, ''), ta.label)::text AS property_label,
       COALESCE(ti.installment_number, 0)::int AS installment_number,
       (SELECT count(*) FROM tax.tax_installments x
         WHERE ti.id IS NOT NULL AND x.tenant_id = ti.tenant_id AND x.dossier_id = ti.dossier_id AND x.kind = 'instalment'
           AND x.payment_status NOT IN ('cancelled', 'waived')
           AND (ti.assessment_id IS NULL OR x.assessment_id = ti.assessment_id))::int AS installment_count
FROM tax.tax_receipt_lines l
LEFT JOIN tax.tax_payment_allocations a ON a.id = l.allocation_id AND a.tenant_id = l.tenant_id
LEFT JOIN tax.tax_payments p ON p.id = l.payment_id AND p.tenant_id = l.tenant_id
JOIN tax.annual_dossiers d ON d.id = COALESCE(a.dossier_id, p.dossier_id) AND d.tenant_id = l.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
LEFT JOIN tax.tax_installments ti ON ti.id = COALESCE(a.installment_id, p.installment_id) AND ti.tenant_id = l.tenant_id
LEFT JOIN LATERAL (
    SELECT pr.title FROM tax.taxable_asset_properties tap
    JOIN property.properties pr ON pr.id = tap.property_id AND pr.tenant_id = tap.tenant_id
    WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
    ORDER BY tap.created_at, tap.id LIMIT 1
) prop ON true
WHERE l.tenant_id = sqlc.arg('tenant_id') AND l.receipt_id = sqlc.arg('receipt_id')
  AND COALESCE(a.owner_id, d.taxpayer_owner_id) = sqlc.arg('owner_id')
ORDER BY l.position, l.id;

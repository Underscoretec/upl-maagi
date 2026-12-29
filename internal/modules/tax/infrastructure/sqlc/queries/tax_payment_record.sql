-- tax_payment_record.sql — payments to the tax authority written outside the Payment Center (property tax redesign
-- P0.4f): a payment by the owner, the opening payment of a DGI account statement, the paid-to-date of the migration.
-- Every such payment is a tax.tax_payments row linked to the instalment it pays (an owner payment writes one row per
-- instalment, grouped by payment_group_id); a mobile payment in progress has no instalment and never counts as paid.
-- tax.tax_payments and tax.tax_installments are FORCE RLS; every query also filters on tenant_id.

-- name: InsertTaxPaymentRecord :execrows
-- The id is derived by the caller where a replay must insert nothing.
INSERT INTO tax.tax_payments (
    id, tenant_id, tax_account_id, installment_id, dossier_id, statement_id, payment_group_id, source, receipt_status,
    payment_number, payment_reference, receipt_number, payment_type, payment_amount_amount, payment_amount_currency,
    payment_date, payment_method, paid_by, status, tax_year, quarter, notes, metadata, created_at, updated_at, created_by
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('tax_account_id'), sqlc.narg('installment_id'), sqlc.arg('dossier_id'),
    sqlc.narg('statement_id'), sqlc.narg('payment_group_id'), sqlc.arg('source'), sqlc.narg('receipt_status'),
    sqlc.arg('payment_number'), sqlc.narg('payment_reference'), sqlc.narg('receipt_number'), 'installment',
    sqlc.arg('amount'), sqlc.arg('currency'), sqlc.arg('payment_date'), 'other', sqlc.arg('paid_by'), sqlc.arg('status'),
    sqlc.arg('tax_year'), sqlc.narg('quarter'), sqlc.narg('notes'), sqlc.arg('metadata'), NOW(), NOW(), sqlc.arg('created_by')
)
ON CONFLICT DO NOTHING;

-- name: ListTaxPaymentRecordsForDossier :many
-- Every payment of a tax file written outside the Payment Center, newest first, with the instalment it pays. A
-- payment belongs to the file through dossier_id or, for older rows, through its instalment. Payments made by the
-- agency's owner expenses before P0.4b (source null) are listed too.
SELECT p.id, p.tax_account_id, p.installment_id, COALESCE(p.dossier_id, ti.dossier_id)::uuid AS dossier_id, p.statement_id,
       p.payment_group_id, p.source, p.receipt_status, p.payment_number, p.receipt_number, p.payment_amount_amount AS amount,
       p.payment_amount_currency AS currency, p.payment_date, p.paid_by, p.status, p.tax_year, p.notes, p.metadata, p.created_at,
       p.created_by, ti.installment_number AS installment_number, ti.due_date AS installment_due_date,
       COALESCE((p.metadata->>'source')::text, '')::text AS metadata_source,
       p.receipt_id AS receipt_id, rc.number AS receipt_record_number
FROM tax.tax_payments p
LEFT JOIN tax.tax_installments ti ON ti.id = p.installment_id AND ti.tenant_id = p.tenant_id
LEFT JOIN tax.tax_receipts rc ON rc.id = p.receipt_id AND rc.tenant_id = p.tenant_id
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.status <> 'refunded'
  AND (p.dossier_id = sqlc.arg('dossier_id') OR (p.dossier_id IS NULL AND ti.dossier_id = sqlc.arg('dossier_id')))
ORDER BY p.payment_date DESC, p.created_at DESC, ti.installment_number
LIMIT 1000;

-- name: ListTaxPaymentRecordsByGroup :many
-- The rows of one payment (a payment by the owner is one row per instalment), locked.
SELECT p.id, p.tax_account_id, p.installment_id, p.dossier_id, p.statement_id, p.payment_group_id, p.source, p.receipt_status,
       p.payment_number, p.receipt_number, p.payment_amount_amount AS amount, p.payment_amount_currency AS currency,
       p.payment_date, p.paid_by, p.status, p.tax_year, p.notes, p.metadata, p.created_at, p.created_by
FROM tax.tax_payments p
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.payment_group_id = sqlc.arg('payment_group_id')
ORDER BY p.payment_number
FOR UPDATE;

-- name: CancelTaxPaymentRecords :many
-- Cancels the payment's rows (they stop counting as paid) and returns the instalments to recompute.
UPDATE tax.tax_payments SET status = 'cancelled', notes = COALESCE(sqlc.narg('reason')::text, notes), updated_by = sqlc.arg('updated_by'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = ANY(sqlc.arg('ids')::uuid[]) AND status <> 'cancelled'
RETURNING installment_id;

-- name: ListInProgressTaxPayments :many
-- The mobile payments awaiting the operator's confirmation that a statement wrote for a tax file.
SELECT id, payment_amount_amount AS amount, payment_amount_currency AS currency
FROM tax.tax_payments
WHERE tenant_id = sqlc.arg('tenant_id') AND dossier_id = sqlc.arg('dossier_id') AND source = 'dgi_statement' AND status = 'in_progress'
ORDER BY created_at
FOR UPDATE;

-- name: ListOpeningPaymentsForReplacement :many
-- The opening payments (written by statements, counted as paid) of a tax file in the order they were applied: by the
-- due date of the instalment they pay, locked. metadata.replaced_by records which later payments already replaced
-- part of them, so a replay replaces nothing twice (cancelled rows included).
SELECT p.id, p.installment_id, p.payment_amount_amount AS amount, p.status, p.metadata,
       COALESCE(ti.due_date, p.created_at) AS applied_order
FROM tax.tax_payments p
LEFT JOIN tax.tax_installments ti ON ti.id = p.installment_id AND ti.tenant_id = p.tenant_id
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.dossier_id = sqlc.arg('dossier_id') AND p.source = 'dgi_statement'
  AND p.installment_id IS NOT NULL AND p.status IN ('completed', 'cancelled')
ORDER BY applied_order, ti.installment_number, p.created_at
FOR UPDATE OF p;

-- name: ReduceOpeningPayment :exec
-- Lowers an opening payment by what a later payment replaced; at zero it is cancelled and keeps its amount (a
-- payment amount is positive). The key and amount are kept in metadata.replaced_by.
UPDATE tax.tax_payments SET
    payment_amount_amount = CASE WHEN sqlc.arg('new_amount')::bigint = 0 THEN payment_amount_amount ELSE sqlc.arg('new_amount')::bigint END,
    status = CASE WHEN sqlc.arg('new_amount')::bigint = 0 THEN 'cancelled' ELSE status END,
    metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{replaced_by}',
                         COALESCE(metadata->'replaced_by', '{}'::jsonb) || jsonb_build_object(sqlc.arg('key')::text, sqlc.arg('replaced')::bigint)),
    updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: ListPayableInstalments :many
-- The instalments of a taxpayer's asset still to pay, of a fiscal year and the years before it, oldest first: the
-- default order of a payment by the owner.
SELECT ti.id, ti.dossier_id, ti.installment_number, ti.due_date, fy.fiscal_year::int AS fiscal_year,
       (COALESCE((ti.amount->>'amount')::bigint, 0) - COALESCE((ti.paid_amount->>'amount')::bigint, 0))::bigint AS room
FROM tax.tax_installments ti
JOIN tax.annual_dossiers d ON d.id = ti.dossier_id AND d.tenant_id = ti.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE ti.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_owner_id = sqlc.arg('owner_id') AND d.taxable_asset_id = sqlc.arg('asset_id')
  AND fy.country_code = sqlc.arg('country_code') AND fy.fiscal_year <= sqlc.arg('max_fiscal_year')
  AND COALESCE(ti.payment_status, 'pending') IN ('pending', 'due', 'partial', 'overdue')
  AND COALESCE((ti.amount->>'amount')::bigint, 0) > COALESCE((ti.paid_amount->>'amount')::bigint, 0)
ORDER BY fy.fiscal_year, ti.due_date, ti.installment_number, ti.id;

-- name: ListDossiersForCredit :many
-- The tax files a credit on an owner's tax for a property and a fiscal year applies to.
SELECT d.id
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_owner_id = sqlc.arg('owner_id') AND fy.fiscal_year = sqlc.arg('fiscal_year')
  AND d.taxable_asset_id IN (SELECT tap.asset_id FROM tax.taxable_asset_properties tap
                              WHERE tap.tenant_id = d.tenant_id AND tap.property_id = sqlc.arg('property_id'))
ORDER BY d.id;

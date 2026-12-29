-- tax_payment_allocation.sql — instalments paid by payments to the tax authority (property tax redesign P0.4b).
-- tax.tax_payment_allocations, tax.tax_installments and tax.annual_dossiers are FORCE RLS; every query also
-- filters on tenant_id.

-- name: LockTaxInstallmentsForAllocation :many
-- The instalments a payment allocates, locked in id order (the fixed lock order: instalments, then owner
-- accounts), with their tax file's owner, asset, fiscal year and the accounting post (the notice's, else the taxpayer profile's).
SELECT ti.id, ti.dossier_id, ti.installment_number, ti.due_date,
       COALESCE(ti.payment_status, 'pending')::text AS payment_status,
       COALESCE((ti.amount->>'amount')::bigint, 0)::bigint AS amount,
       COALESCE((ti.paid_amount->>'amount')::bigint, 0)::bigint AS paid,
       COALESCE(NULLIF(ti.amount->>'currency', ''), NULLIF(d.currency, ''), '')::text AS currency,
       d.taxpayer_owner_id, d.taxable_asset_id, fy.fiscal_year::int AS fiscal_year,
       upper(trim(COALESCE(NULLIF(np.accounting_post, ''), pta.accounting_post, '')))::text AS accounting_post,
       (SELECT tap.property_id FROM tax.taxable_asset_properties tap
         WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
         ORDER BY tap.created_at, tap.id LIMIT 1) AS property_id
FROM tax.tax_installments ti
JOIN tax.annual_dossiers d ON d.id = ti.dossier_id AND d.tenant_id = ti.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN tax.property_tax_accounts pta ON pta.id = d.taxpayer_profile_id AND pta.tenant_id = d.tenant_id
LEFT JOIN LATERAL (
    -- The post belongs to the notice (P0.4f): the file's notice, the taxpayer profile's post when it has none.
    SELECT tn.accounting_post FROM tax.tax_notices tn
    WHERE tn.tenant_id = ti.tenant_id AND tn.dossier_id = ti.dossier_id AND tn.status <> 'cancelled' AND tn.accounting_post <> ''
    ORDER BY (tn.id = ti.assessment_id) DESC, tn.issue_date, tn.created_at LIMIT 1
) np ON true
WHERE ti.tenant_id = sqlc.arg('tenant_id') AND ti.id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY ti.id
FOR UPDATE OF ti;

-- name: SumPlannedAllocationsForInstallments :many
-- What payments not yet sent hold on each instalment.
SELECT installment_id, COALESCE(SUM(amount), 0)::bigint AS allocated
FROM tax.tax_payment_allocations
WHERE tenant_id = sqlc.arg('tenant_id') AND installment_id = ANY(sqlc.arg('ids')::uuid[]) AND status = 'planned'
GROUP BY installment_id;

-- name: FindFundingPlanForAsset :one
-- The owner's plan whose tax mandate's property is covered by the asset: its running version first, else the
-- latest version that ran. The reserve payment is recorded on it.
SELECT p.id AS plan_id, v.id AS version_id
FROM tax.funding_plans p
JOIN engagement.engagements e ON e.id = p.mandate_id AND e.tenant_id = p.tenant_id
JOIN tax.funding_plan_versions v ON v.plan_id = p.id AND v.tenant_id = p.tenant_id
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.owner_id = sqlc.arg('owner_id')
  AND v.status IN ('active', 'superseded', 'terminated')
  AND EXISTS (SELECT 1 FROM tax.taxable_asset_properties tap
              WHERE tap.tenant_id = p.tenant_id AND tap.asset_id = sqlc.arg('asset_id') AND tap.property_id = e.property_id)
ORDER BY (v.status = 'active') DESC, v.version_number DESC
LIMIT 1;

-- name: InsertTaxPaymentAllocation :execrows
-- The id is derived from the tenant, the disbursement and the instalment; a replay inserts nothing.
INSERT INTO tax.tax_payment_allocations (
    id, tenant_id, disbursement_id, dossier_id, installment_id, owner_id, taxable_asset_id, property_id,
    plan_id, plan_version_id, accounting_post, amount, from_reserve_amount, advance_amount, currency, status,
    source, created_by
) VALUES (
    sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('disbursement_id'), sqlc.arg('dossier_id'), sqlc.arg('installment_id'),
    sqlc.arg('owner_id'), sqlc.arg('taxable_asset_id'), sqlc.narg('property_id'), sqlc.narg('plan_id'),
    sqlc.narg('plan_version_id'), sqlc.arg('accounting_post'), sqlc.arg('amount'), sqlc.arg('from_reserve_amount'),
    sqlc.arg('advance_amount'), sqlc.arg('currency'), 'planned', 'payment_center', sqlc.arg('created_by')
)
ON CONFLICT DO NOTHING;

-- name: ListTaxPaymentAllocationsByDisbursement :many
SELECT * FROM tax.tax_payment_allocations
WHERE tenant_id = sqlc.arg('tenant_id') AND disbursement_id = sqlc.arg('disbursement_id')
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY owner_id, installment_id;

-- name: MarkTaxPaymentAllocationSent :execrows
UPDATE tax.tax_payment_allocations
SET status = 'sent', ledger_transaction_id = sqlc.narg('ledger_transaction_id'), sent_at = sqlc.arg('sent_at'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND status = 'planned';

-- name: ReleaseTaxPaymentAllocations :execrows
UPDATE tax.tax_payment_allocations
SET status = 'released', released_at = sqlc.arg('released_at'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND disbursement_id = sqlc.arg('disbursement_id') AND status = 'planned';

-- name: SumPlannedFromReserveForOwners :many
-- The owners' reserve parts held by payments not yet sent, other than one payment.
SELECT owner_id, COALESCE(SUM(from_reserve_amount), 0)::bigint AS from_reserve
FROM tax.tax_payment_allocations
WHERE tenant_id = sqlc.arg('tenant_id') AND owner_id = ANY(sqlc.arg('owner_ids')::uuid[]) AND status = 'planned'
  AND (sqlc.narg('exclude_disbursement_id')::uuid IS NULL OR disbursement_id <> sqlc.narg('exclude_disbursement_id')::uuid)
GROUP BY owner_id;

-- name: ListTaxPaymentAllocationViews :many
-- Allocations with the owner, asset and instalment they pay, for some disbursements or for one tax file,
-- newest first.
SELECT a.id, a.disbursement_id, a.dossier_id, a.installment_id, a.owner_id, a.accounting_post, a.amount,
       a.from_reserve_amount, a.advance_amount, a.currency, a.status, a.receipt_status, a.receipt_id, rc.number AS receipt_number,
       a.sent_at, a.released_at, a.created_at, ta.label AS asset_label, fy.fiscal_year::int AS fiscal_year, ti.installment_number, ti.due_date,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation
FROM tax.tax_payment_allocations a
JOIN tax.tax_installments ti ON ti.id = a.installment_id AND ti.tenant_id = a.tenant_id
JOIN tax.annual_dossiers d ON d.id = a.dossier_id AND d.tenant_id = a.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = a.taxable_asset_id AND ta.tenant_id = a.tenant_id
LEFT JOIN owner.owners o ON o.id = a.owner_id AND o.tenant_id = a.tenant_id
LEFT JOIN tax.tax_receipts rc ON rc.id = a.receipt_id AND rc.tenant_id = a.tenant_id
WHERE a.tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('dossier_id')::uuid IS NULL OR a.dossier_id = sqlc.narg('dossier_id')::uuid)
  AND (cardinality(sqlc.arg('disbursement_ids')::uuid[]) = 0 OR a.disbursement_id = ANY(sqlc.arg('disbursement_ids')::uuid[]))
ORDER BY a.created_at DESC, owner_name, ti.installment_number
LIMIT 1000;

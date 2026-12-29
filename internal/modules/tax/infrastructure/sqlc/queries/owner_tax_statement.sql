-- owner_tax_statement.sql — what the owner statement's "Property tax" section reads from the tax module (property
-- tax redesign P0.4d): the payments the agency made from the owner's reserve (found by their allocation ids, the source
-- of the reserve legs) and the payments the owner made directly. tax.tax_payment_allocations, tax.tax_payments and
-- their joins are FORCE RLS; every query also filters on tenant_id.

-- name: ListAllocationStatementLines :many
-- The allocations a set of reserve legs paid, with the instalment (number out of how many), the fiscal year, the
-- label of the property (the asset's label when it has none) and the receipt. Only the owner's own allocations.
SELECT a.id, a.amount, a.from_reserve_amount, a.currency, a.receipt_status, COALESCE(rc.number, '')::text AS receipt_number,
       a.sent_at, ti.installment_number,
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
LEFT JOIN tax.tax_receipts rc ON rc.id = a.receipt_id AND rc.tenant_id = a.tenant_id
LEFT JOIN LATERAL (
    SELECT p.title FROM tax.taxable_asset_properties tap
    JOIN property.properties p ON p.id = tap.property_id AND p.tenant_id = tap.tenant_id
    WHERE tap.tenant_id = a.tenant_id AND tap.asset_id = a.taxable_asset_id
    ORDER BY tap.created_at, tap.id LIMIT 1
) prop ON true
WHERE a.tenant_id = sqlc.arg('tenant_id') AND a.owner_id = sqlc.arg('owner_id') AND a.id = ANY(sqlc.arg('ids')::uuid[])
ORDER BY a.sent_at, ti.installment_number, a.id;

-- name: ListOwnerDirectPaymentStatementLines :many
-- The owner's own payments to the tax authority (source owner_direct, counted as paid) dated in the period, one per
-- instalment paid, with the receipt that proves them.
SELECT p.id, p.payment_date, p.payment_amount_amount AS amount, COALESCE(p.payment_amount_currency, '')::text AS currency,
       COALESCE(p.receipt_status, 'missing')::text AS receipt_status,
       COALESCE(rc.number, p.receipt_number, '')::text AS receipt_number,
       COALESCE(ti.installment_number, 0)::int AS installment_number,
       (SELECT count(*) FROM tax.tax_installments x
         WHERE ti.id IS NOT NULL AND x.tenant_id = ti.tenant_id AND x.dossier_id = ti.dossier_id AND x.kind = 'instalment'
           AND x.payment_status NOT IN ('cancelled', 'waived')
           AND (ti.assessment_id IS NULL OR x.assessment_id = ti.assessment_id))::int AS installment_count,
       fy.fiscal_year::int AS fiscal_year,
       COALESCE(NULLIF(prop.title, ''), ta.label)::text AS property_label
FROM tax.tax_payments p
JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = p.tenant_id
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
LEFT JOIN tax.tax_installments ti ON ti.id = p.installment_id AND ti.tenant_id = p.tenant_id
LEFT JOIN tax.tax_receipts rc ON rc.id = p.receipt_id AND rc.tenant_id = p.tenant_id
LEFT JOIN LATERAL (
    SELECT pr.title FROM tax.taxable_asset_properties tap
    JOIN property.properties pr ON pr.id = tap.property_id AND pr.tenant_id = tap.tenant_id
    WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id
    ORDER BY tap.created_at, tap.id LIMIT 1
) prop ON true
WHERE p.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_owner_id = sqlc.arg('owner_id')
  AND p.source = 'owner_direct' AND p.status = 'completed'
  AND p.payment_date >= sqlc.arg('date_from')::date AND p.payment_date <= sqlc.arg('date_to')::date
ORDER BY p.payment_date, fy.fiscal_year, ti.installment_number, p.id;

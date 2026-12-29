-- Property tax redesign P0.4e: property tax paid through owner expenses, linked to the owners' tax files.

-- name: ListTaxExpensesForAudit :many
-- The agency's paid property tax expenses borne by an owner (land tax included), outside the old instalment path
-- (source 'tax', already an instalment's payment), with the active link when there is one and what it applied.
-- Money the agency held back for the tax (purpose reserve_held) was not paid to the tax office and is left out.
-- paid_with_advance: the payment was funded by an advance to the owner (recovered from rent on its own).
SELECT e.id AS expense_id, e.bearer_id AS owner_id,
       COALESCE(NULLIF(TRIM(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')), ''), o.company_name, '')::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       e.description, COALESCE((e.total_amount->>'amount')::bigint, (e.amount->>'amount')::bigint, 0)::bigint AS amount,
       COALESCE(e.total_amount->>'currency', e.amount->>'currency', '')::text AS currency,
       COALESCE(e.paid_date, e.incurred_date)::date AS paid_on, e.source_type,
       (COALESCE(e.funded_by, '') = 'agency_advance')::boolean AS paid_with_advance,
       l.id AS link_id, l.dossier_id AS link_dossier_id, l.origin AS link_origin, COALESCE(l.kind, '')::text AS link_kind,
       COALESCE(fy.fiscal_year, 0)::int AS link_fiscal_year,
       COALESCE(a.label, a.authority_reference, '')::text AS link_asset_label,
       COALESCE((SELECT SUM(p.payment_amount_amount) FROM tax.tax_payments p
                 WHERE p.tenant_id = l.tenant_id AND p.payment_group_id = l.id AND p.status = 'completed'), 0)::bigint AS applied
FROM financial.expenses e
LEFT JOIN owner.owners o ON o.id = e.bearer_id AND o.tenant_id = e.tenant_id
LEFT JOIN tax.tax_expense_links l ON l.tenant_id = e.tenant_id AND l.expense_id = e.id AND l.status = 'linked'
LEFT JOIN tax.annual_dossiers d ON d.id = l.dossier_id AND d.tenant_id = l.tenant_id
LEFT JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN tax.taxable_assets a ON a.id = d.taxable_asset_id AND a.tenant_id = d.tenant_id
WHERE e.tenant_id = sqlc.arg('tenant_id') AND e.category IN ('property_tax', 'land_tax') AND e.status = 'paid'
  AND e.bearer_type = 'owner' AND e.bearer_id IS NOT NULL AND COALESCE(e.source_type, '') <> 'tax'
  AND COALESCE(e.purpose, '') <> 'reserve_held'
  AND (sqlc.narg('owner_id')::uuid IS NULL OR e.bearer_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('expense_id')::uuid IS NULL OR e.id = sqlc.narg('expense_id')::uuid)
ORDER BY COALESCE(e.paid_date, e.incurred_date), e.id;

-- name: ListOwnerTaxFilesForExpenses :many
-- The owners' tax files (as taxpayer), with the year, the asset and the properties it covers: where an expense can go.
SELECT d.id, d.taxpayer_owner_id AS owner_id, fy.fiscal_year::int AS fiscal_year, d.status, fy.status AS fiscal_year_status,
       COALESCE(a.label, a.authority_reference, '')::text AS asset_label,
       COALESCE((SELECT array_agg(tap.property_id ORDER BY tap.property_id) FROM tax.taxable_asset_properties tap
                 WHERE tap.tenant_id = d.tenant_id AND tap.asset_id = d.taxable_asset_id), '{}')::uuid[] AS property_ids
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
LEFT JOIN tax.taxable_assets a ON a.id = d.taxable_asset_id AND a.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_owner_id = ANY (sqlc.arg('owner_ids')::uuid[])
ORDER BY fy.fiscal_year DESC, d.id;

-- name: ListOwnerPropertyIDs :many
-- The owners' properties: an owner with a single property tells which tax file an expense without a property pays.
SELECT p.owner_id, p.id FROM property.properties p
WHERE p.tenant_id = sqlc.arg('tenant_id') AND p.owner_id = ANY (sqlc.arg('owner_ids')::uuid[])
ORDER BY p.owner_id, p.id;

-- name: CountLegacyInstalmentsWithoutFile :one
-- Instalments of the old model with no tax file, still open: what the old instalment → expense path works on.
SELECT count(*) FROM tax.tax_installments
WHERE tenant_id = sqlc.arg('tenant_id') AND dossier_id IS NULL AND payment_status IN ('pending', 'due', 'overdue', 'partial');

-- name: InsertExpenseLink :execrows
INSERT INTO tax.tax_expense_links (id, tenant_id, expense_id, kind, dossier_id, owner_id, amount, currency, paid_on, origin, created_by)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('expense_id'), sqlc.arg('kind'), sqlc.narg('dossier_id'), sqlc.arg('owner_id'), sqlc.arg('amount'),
        sqlc.arg('currency'), sqlc.arg('paid_on'), sqlc.arg('origin'), sqlc.narg('created_by'))
ON CONFLICT DO NOTHING;

-- name: GetExpenseLink :one
SELECT id, expense_id, kind, dossier_id, owner_id, amount, currency, paid_on, origin, status
FROM tax.tax_expense_links WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: LockExpenseLink :one
SELECT id FROM tax.tax_expense_links WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND status = 'linked' FOR UPDATE;

-- name: ListPendingExpenseLinks :many
-- A tax file's active links with what they applied, oldest payment first: the part not applied waits for instalments.
SELECT l.id, l.expense_id, l.amount, l.currency, l.paid_on,
       COALESCE((SELECT SUM(p.payment_amount_amount) FROM tax.tax_payments p
                 WHERE p.tenant_id = l.tenant_id AND p.payment_group_id = l.id AND p.status = 'completed'), 0)::bigint AS applied
FROM tax.tax_expense_links l
WHERE l.tenant_id = sqlc.arg('tenant_id') AND l.dossier_id = sqlc.arg('dossier_id') AND l.status = 'linked'
ORDER BY l.paid_on, l.created_at
FOR UPDATE OF l;

-- name: SetExpenseLinkUnlinked :execrows
UPDATE tax.tax_expense_links SET status = 'unlinked', unlinked_by = sqlc.narg('unlinked_by'), unlinked_at = now(), updated_at = now()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND status = 'linked';

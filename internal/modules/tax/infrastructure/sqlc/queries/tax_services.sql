-- tax_services.sql — the expanded tax service (property tax redesign P0.5e).

-- name: ListTaxServicePrices :many
SELECT * FROM tax.tax_service_prices WHERE tenant_id = sqlc.arg('tenant_id') ORDER BY service;

-- name: UpsertTaxServicePrice :exec
INSERT INTO tax.tax_service_prices (tenant_id, service, amount, currency, updated_by, updated_at)
VALUES (sqlc.arg('tenant_id'), sqlc.arg('service'), sqlc.arg('amount'), sqlc.arg('currency'), sqlc.narg('updated_by'), sqlc.arg('updated_at'))
ON CONFLICT (tenant_id, service) DO UPDATE SET amount = EXCLUDED.amount, currency = EXCLUDED.currency,
    updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at;

-- name: ListOwnerTaxServices :many
SELECT * FROM tax.tax_owner_services WHERE tenant_id = sqlc.arg('tenant_id') AND owner_id = sqlc.arg('owner_id') ORDER BY service;

-- name: DeleteOwnerTaxServices :exec
DELETE FROM tax.tax_owner_services WHERE tenant_id = sqlc.arg('tenant_id') AND owner_id = sqlc.arg('owner_id');

-- name: InsertOwnerTaxService :exec
INSERT INTO tax.tax_owner_services (tenant_id, owner_id, service, amount, currency, signed_on, created_by, created_at)
VALUES (sqlc.arg('tenant_id'), sqlc.arg('owner_id'), sqlc.arg('service'), sqlc.arg('amount'), sqlc.arg('currency'), sqlc.arg('signed_on'),
        sqlc.narg('created_by'), sqlc.arg('created_at'));

-- name: InsertTaxServiceItem :execrows
-- Records work done once per owner, service and source.
INSERT INTO tax.tax_service_items (id, tenant_id, owner_id, taxpayer_profile_id, service, fiscal_year, quantity, unit_amount, amount, currency,
    description, source_key, performed_on, created_by, created_at)
VALUES (sqlc.arg('id'), sqlc.arg('tenant_id'), sqlc.arg('owner_id'), sqlc.narg('taxpayer_profile_id'), sqlc.arg('service'), sqlc.arg('fiscal_year'),
        sqlc.arg('quantity'), sqlc.arg('unit_amount'), sqlc.arg('amount'), sqlc.arg('currency'), sqlc.arg('description'), sqlc.arg('source_key'),
        sqlc.arg('performed_on'), sqlc.narg('created_by'), sqlc.arg('created_at'))
ON CONFLICT (tenant_id, owner_id, service, source_key) DO NOTHING;

-- name: SetTaxServiceItemTransaction :exec
UPDATE tax.tax_service_items SET transaction_id = sqlc.arg('transaction_id') WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: GetTaxServiceItem :one
SELECT * FROM tax.tax_service_items WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id');

-- name: DeleteTaxServiceItem :execrows
-- Removes work recorded by mistake, only while it is not charged.
DELETE FROM tax.tax_service_items WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('id') AND transaction_id IS NULL;

-- name: ListTaxServiceItems :many
SELECT * FROM tax.tax_service_items
WHERE tenant_id = sqlc.arg('tenant_id')
  AND (sqlc.narg('owner_id')::uuid IS NULL OR owner_id = sqlc.narg('owner_id')::uuid)
  AND (sqlc.narg('fiscal_year')::int IS NULL OR fiscal_year = sqlc.narg('fiscal_year')::int)
ORDER BY performed_on DESC, created_at DESC;

-- name: SumTaxTaskMinutesByOwner :many
-- Time spent on the agency's tax tasks of a year (tasks created in it), per owner the task names ('' when it names
-- none, as a tax office visit covering many owners).
SELECT COALESCE(t.source_params->>'owner_id', '')::text AS owner_id, COALESCE(SUM(t.time_spent_minutes), 0)::bigint AS minutes,
       COUNT(*) FILTER (WHERE t.status = 'done')::bigint AS done
FROM task.tasks t
WHERE t.tenant_id = sqlc.arg('tenant_id') AND t.source = 'tax'
  AND t.created_at >= make_date(sqlc.arg('fiscal_year')::int, 1, 1) AND t.created_at < make_date(sqlc.arg('fiscal_year')::int + 1, 1, 1)
GROUP BY 1;

-- name: ListOwnerNames :many
SELECT o.id, (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''), trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS name,
       COALESCE(o.owner_code, '')::text AS code,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS salutation
FROM owner.owners o WHERE o.tenant_id = sqlc.arg('tenant_id') AND o.id = ANY (sqlc.arg('ids')::uuid[]);

-- name: GetOwnerTaxProperty :one
-- A property of the owner's tax files (the taxpayer's when given), latest first: where a service charge is booked.
SELECT tap.property_id
FROM tax.annual_dossiers d
JOIN tax.taxable_asset_properties tap ON tap.asset_id = d.taxable_asset_id AND tap.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id') AND d.taxpayer_owner_id = sqlc.arg('owner_id')
  AND (sqlc.narg('profile_id')::uuid IS NULL OR d.taxpayer_profile_id = sqlc.narg('profile_id')::uuid)
ORDER BY d.created_at DESC, tap.created_at
LIMIT 1;

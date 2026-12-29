-- rent_withholding_read.sql — sqlc reads behind renter withholding (property tax redesign §6.2): the
-- lease's withholding period with its property owner, and the rent invoices carrying rent_withholding
-- lines. They read the rental, property, owner and financial tables the tax module does not own, under
-- the same tenant transaction (RLS) as every tax query.

-- name: GetLeaseWithholdingOwner :one
-- The owner's category and subcategory come from the same tax profile (the latest with a category).
SELECT l.withholding_from, l.withholding_to,
       COALESCE(o.owner_type::text, '')::text AS owner_type,
       COALESCE(tp.taxpayer_type, '')::text AS taxpayer_type,
       COALESCE(tp.taxpayer_subcategory, '')::text AS taxpayer_subcategory
FROM rental.leases l
JOIN property.properties p ON p.id = l.property_id
LEFT JOIN owner.owners o ON o.id = p.owner_id
LEFT JOIN LATERAL (SELECT t.taxpayer_type::text AS taxpayer_type, t.taxpayer_subcategory::text AS taxpayer_subcategory
                   FROM tax.property_tax_accounts t
                   WHERE t.owner_id = p.owner_id AND t.taxpayer_type IS NOT NULL
                   ORDER BY t.updated_at DESC LIMIT 1) tp ON true
WHERE l.id = $1 AND l.tenant_id = $2;

-- name: GetCountryLanguage :one
SELECT language FROM config.country_profiles WHERE scope_level = 'country' AND country_code = $1;

-- name: ListWithheldRent :many
-- Issued rent invoices with rent_withholding lines (amount positive), with the lease's property owner.
SELECT i.id AS invoice_id, i.invoice_number, l.id AS lease_id, l.lease_number, l.renter_id, p.id AS property_id,
       p.owner_id,
       COALESCE(o.owner_type::text, '')::text AS owner_type,
       COALESCE((SELECT t.taxpayer_type::text FROM tax.property_tax_accounts t
                  WHERE t.owner_id = p.owner_id AND t.taxpayer_type IS NOT NULL
                  ORDER BY t.updated_at DESC LIMIT 1), '')::text AS taxpayer_type,
       COALESCE(i.period_start, i.due_date)::timestamptz AS period_start,
       COALESCE(i.period_end, i.period_start, i.due_date)::timestamptz AS period_end,
       (-SUM((it.total_price->>'amount')::bigint))::bigint AS amount,
       i.currency,
       TRIM(CASE WHEN rr.renter_type NOT IN ('individual', 'individual_enterprise') THEN COALESCE(rr.company_name, '')
                 ELSE COALESCE(rr.first_name, '') || ' ' || COALESCE(rr.last_name, '') END)::text AS renter_name,
       COALESCE(rr.tax_number, '')::text AS renter_tax_number,
       COALESCE(NULLIF(TRIM(COALESCE(o.company_name, '')), ''),
                TRIM(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')))::text AS owner_name,
       COALESCE(p.title, '')::text AS property_name
FROM financial.invoices i
JOIN financial.invoice_items it ON it.invoice_id = i.id AND it.kind = 'rent_withholding'
JOIN rental.leases l ON l.id = i.lease_id
JOIN property.properties p ON p.id = l.property_id
LEFT JOIN owner.owners o ON o.id = p.owner_id
LEFT JOIN rental.renters rr ON rr.id = l.renter_id
WHERE i.tenant_id = $1
  AND i.status NOT IN ('draft', 'cancelled', 'refunded')
  AND p.owner_id IS NOT NULL
  AND (sqlc.narg('lease_id')::uuid IS NULL OR l.id = sqlc.narg('lease_id')::uuid)
GROUP BY i.id, l.id, p.id, o.id, rr.id
ORDER BY l.id, period_start;

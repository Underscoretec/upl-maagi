-- declaration_fee_report.sql — read side of the declaration fee features: the owner type used to derive
-- a taxpayer profile's type, and the annual rental value per property for a fiscal year.

-- name: GetOwnerTypeByID :one
SELECT owner_type FROM owner.owners
WHERE id = $1 AND tenant_id = $2;

-- name: GetOwnerLegalFormByID :one
-- The owner's legal form ('' when none), for the subcategories a legal form restricts (SCI kinds).
SELECT COALESCE(legal_form, '')::text AS legal_form FROM owner.owners
WHERE id = $1 AND tenant_id = $2;

-- name: ListOwnerNamesByIDs :many
-- The names of a set of owners as screens show them: a company by its name, a person by first and last
-- names, with the title code of an individual owner (empty for a company).
SELECT id,
       COALESCE(owner_type, '')::text AS owner_type,
       (COALESCE(NULLIF(trim(COALESCE(company_name, '')), ''),
                 trim(COALESCE(first_name, '') || ' ' || COALESCE(last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(salutation, '') END, '')::text AS owner_salutation
FROM owner.owners
WHERE tenant_id = sqlc.arg('tenant_id') AND id = ANY(sqlc.arg('ids')::uuid[]);

-- name: GetPropertyOwnerID :one
SELECT owner_id FROM property.properties
WHERE id = $1 AND tenant_id = $2;

-- name: ListPropertyRentalValuesForYear :many
-- Annual rental value of a property for a calendar year = the sum, over its leases that were in force
-- that year (active, renewed, expired or terminated; drafts, pending and cancelled leases excluded), of
-- the monthly rent times the number of calendar months of the year the lease touches (from start_date to
-- the termination date or, without one, the end date). Minor units; only leases whose rent is in the
-- given currency. One query for every property and owner of the tenant: no per-property round trips.
-- Deleted owners are left out; owner_status lets the report set inactive owners apart. matches_search is
-- true when the search text (accent- and case-insensitive) is in the owner's name or code or the
-- property's title or code, or when there is no search text.
WITH lease_values AS (
    SELECT l.property_id,
           ((l.monthly_rent->>'amount')::bigint * (
               SELECT count(*)
               FROM generate_series(make_date(sqlc.arg('year')::int, 1, 1)::timestamp,
                                    make_date(sqlc.arg('year')::int, 12, 1)::timestamp,
                                    interval '1 month') AS m
               WHERE l.start_date <= (m + interval '1 month - 1 day')::date
                 AND COALESCE(l.termination_date, l.end_date) >= m::date
           ))::bigint AS annual_value
    FROM rental.leases l
    WHERE l.tenant_id = sqlc.arg('tenant_id')
      AND l.deleted_at IS NULL
      AND l.status IN ('active', 'renewed', 'expired', 'terminated')
      AND l.monthly_rent->>'currency' = sqlc.arg('currency')::text
)
SELECT p.id AS property_id,
       p.title AS property_title,
       p.property_code,
       p.owner_id,
       (COALESCE(NULLIF(trim(COALESCE(o.company_name, '')), ''),
                 trim(COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))))::text AS owner_name,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
       o.owner_code,
       COALESCE(NULLIF(o.status, ''), 'active')::text AS owner_status,
       (sqlc.narg('search')::text IS NULL
        OR app.search_key(COALESCE(o.company_name, '') || ' ' || COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, '')
                          || ' ' || COALESCE(o.owner_code, '') || ' ' || COALESCE(p.title, '') || ' ' || COALESCE(p.property_code, ''))
           LIKE '%' || app.search_pattern(sqlc.narg('search')::text) || '%')::boolean AS matches_search,
       pta.taxpayer_type,
       pta.declaration_fee_policy,
       pta.declaration_fee_discount_percent,
       SUM(lv.annual_value)::bigint AS annual_rental_value
FROM property.properties p
JOIN lease_values lv ON lv.property_id = p.id
JOIN owner.owners o ON o.id = p.owner_id AND o.tenant_id = p.tenant_id AND o.deleted_at IS NULL
LEFT JOIN tax.property_tax_accounts pta
       ON pta.owner_id = p.owner_id AND pta.tenant_id = p.tenant_id
      AND pta.jurisdiction_code = sqlc.arg('jurisdiction_code')::text
WHERE p.tenant_id = sqlc.arg('tenant_id')
GROUP BY p.id, p.title, p.property_code, p.owner_id, o.company_name, o.first_name, o.last_name, o.owner_type, o.salutation, o.owner_code, o.status,
         pta.taxpayer_type, pta.declaration_fee_policy, pta.declaration_fee_discount_percent
HAVING SUM(lv.annual_value) > 0
ORDER BY owner_name, p.title;

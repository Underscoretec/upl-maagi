-- Titles (salutation codes) of the people behind the denormalized text the
-- financial module keeps, such as account holders and invoice clients.
-- A company or any other non-individual party has no title: the CASE
-- yields NULL for it, so the API shows the company's own label alone.

-- name: ListRenterSalutationsByIDs :many
SELECT r.id,
       COALESCE(CASE WHEN COALESCE(r.renter_type, 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(r.salutation, '') END, '')::text AS salutation
FROM rental.renters r
WHERE r.tenant_id = sqlc.arg('tenant_id')
  AND r.id = ANY(sqlc.arg('ids')::uuid[]);

-- name: ListOwnerSalutationsByIDs :many
SELECT o.id,
       COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(o.salutation, '') END, '')::text AS salutation
FROM owner.owners o
WHERE o.tenant_id = sqlc.arg('tenant_id')
  AND o.id = ANY(sqlc.arg('ids')::uuid[]);

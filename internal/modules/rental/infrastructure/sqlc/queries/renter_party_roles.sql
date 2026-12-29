-- rental.renter_party_roles — the people who act for a renter (owner and renter onboarding redesign §3.4):
-- legal representative, authorized signatory, contact. RLS-forced; bound via the tenant tx.

-- name: ListRenterPartyRoles :many
-- Active roles first (no end date), primaries first, then by name.
SELECT id, tenant_id, renter_id, role, COALESCE(salutation, '')::text AS salutation, full_name,
       COALESCE(phone, '')::text AS phone, COALESCE(email, '')::text AS email, is_primary,
       effective_from, effective_to, verification_status, evidence_file_id, COALESCE(notes, '')::text AS notes,
       created_at, updated_at
FROM rental.renter_party_roles
WHERE tenant_id = $1 AND renter_id = $2
ORDER BY (effective_to IS NULL) DESC, is_primary DESC, role, full_name;

-- name: GetRenterPartyRole :one
SELECT id, tenant_id, renter_id, role, COALESCE(salutation, '')::text AS salutation, full_name,
       COALESCE(phone, '')::text AS phone, COALESCE(email, '')::text AS email, is_primary,
       effective_from, effective_to, verification_status, evidence_file_id, COALESCE(notes, '')::text AS notes,
       created_at, updated_at
FROM rental.renter_party_roles
WHERE tenant_id = $1 AND renter_id = $2 AND id = $3;

-- name: InsertRenterPartyRole :exec
INSERT INTO rental.renter_party_roles (id, tenant_id, renter_id, role, salutation, full_name, phone, email, is_primary,
                               effective_from, effective_to, verification_status, evidence_file_id, notes,
                               created_by, updated_by)
VALUES ($1, $2, $3, $4, sqlc.narg('salutation'), $5, sqlc.narg('phone'), sqlc.narg('email'), $6,
        sqlc.narg('effective_from'), sqlc.narg('effective_to'), $7, sqlc.narg('evidence_file_id'), sqlc.narg('notes'),
        $8, $8);

-- name: UpdateRenterPartyRole :execrows
UPDATE rental.renter_party_roles SET
    salutation = sqlc.narg('salutation'), full_name = $4, phone = sqlc.narg('phone'), email = sqlc.narg('email'),
    is_primary = $5, effective_from = sqlc.narg('effective_from'), effective_to = sqlc.narg('effective_to'),
    verification_status = $6, evidence_file_id = sqlc.narg('evidence_file_id'), notes = sqlc.narg('notes'),
    updated_at = now(), updated_by = $7
WHERE tenant_id = $1 AND renter_id = $2 AND id = $3;

-- name: ClearRenterPartyRolePrimary :exec
-- Before a person becomes the primary of a role, the role's other active primary steps down.
UPDATE rental.renter_party_roles SET is_primary = false, updated_at = now(), updated_by = $4
WHERE tenant_id = $1 AND renter_id = $2 AND role = $3 AND is_primary AND effective_to IS NULL;

-- name: DeleteRenterPartyRole :execrows
DELETE FROM rental.renter_party_roles WHERE tenant_id = $1 AND renter_id = $2 AND id = $3;

-- name: SetRenterContactMirror :exec
-- contact_person_name mirrors the primary legal representative (the primary contact for a natural person),
-- so the naming and documents keep reading it.
UPDATE rental.renters SET contact_person_name = sqlc.narg('contact_person_name'), updated_at = now()
WHERE tenant_id = $1 AND id = $2;

-- name: SetRenterContactMirrorWithTitle :exec
-- An organisation renter's salutation is its contact person's title: it follows the legal representative.
UPDATE rental.renters SET contact_person_name = sqlc.narg('contact_person_name'), salutation = sqlc.narg('salutation'),
    updated_at = now()
WHERE tenant_id = $1 AND id = $2;

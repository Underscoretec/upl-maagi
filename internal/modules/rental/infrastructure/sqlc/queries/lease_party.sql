-- rental.lease_parties — the parties of a lease (owner and renter onboarding redesign §3.4): a renter or a
-- named person in one role. RLS-forced; bound via the tenant tx.

-- name: InsertLeaseParty :exec
INSERT INTO rental.lease_parties (id, tenant_id, lease_id, renter_id, role, responsible_share, is_active, joined_at,
                                  notes, salutation, full_name, phone, email, created_by, created_at, updated_at)
VALUES ($1, $2, $3, sqlc.narg('renter_id'), $4, sqlc.narg('responsible_share'), $5, $6,
        sqlc.narg('notes'), sqlc.narg('salutation'), sqlc.narg('full_name'), sqlc.narg('phone'), sqlc.narg('email'),
        $7, now(), now());

-- name: UpdateLeasePartyDetails :execrows
-- The role, share, notes, signature and person fields of a party (not its renter).
UPDATE rental.lease_parties SET
    role = $4, responsible_share = sqlc.narg('responsible_share'), notes = sqlc.narg('notes'),
    salutation = sqlc.narg('salutation'), full_name = sqlc.narg('full_name'), phone = sqlc.narg('phone'),
    email = sqlc.narg('email'), has_signed = $6, signed_at = sqlc.narg('signed_at'),
    signature_url = sqlc.narg('signature_url'), updated_by = $5, updated_at = now()
WHERE tenant_id = $1 AND lease_id = $2 AND id = $3;

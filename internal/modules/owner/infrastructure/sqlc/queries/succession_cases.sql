-- owner.succession_cases — the succession of a deceased owner (owner and renter onboarding redesign §3.5).
-- One case per owner. RLS-forced; bound via the tenant tx.

-- name: GetOwnerSuccessionCase :one
SELECT id, tenant_id, owner_id, COALESCE(deceased_salutation, '')::text AS deceased_salutation,
       COALESCE(deceased_name, '')::text AS deceased_name, death_date, reported_on, status, heir_count,
       COALESCE(notes, '')::text AS notes, status_changed_at, created_at, updated_at
FROM owner.succession_cases
WHERE tenant_id = $1 AND owner_id = $2;

-- name: UpsertOwnerSuccessionCase :exec
-- Opens the owner's case, or replaces its fields (one case per owner).
INSERT INTO owner.succession_cases (id, tenant_id, owner_id, deceased_salutation, deceased_name, death_date,
                                    reported_on, status, heir_count, notes, status_changed_at, status_changed_by,
                                    created_by, updated_by)
VALUES ($1, $2, $3, sqlc.narg('deceased_salutation'), sqlc.narg('deceased_name'), sqlc.narg('death_date'),
        $4, $5, sqlc.narg('heir_count'), sqlc.narg('notes'), sqlc.narg('status_changed_at'), sqlc.narg('status_changed_by'),
        $6, $6)
ON CONFLICT (owner_id) DO UPDATE SET
    deceased_salutation = EXCLUDED.deceased_salutation, deceased_name = EXCLUDED.deceased_name,
    death_date = EXCLUDED.death_date, reported_on = EXCLUDED.reported_on, status = EXCLUDED.status,
    heir_count = EXCLUDED.heir_count, notes = EXCLUDED.notes,
    status_changed_at = COALESCE(EXCLUDED.status_changed_at, owner.succession_cases.status_changed_at),
    status_changed_by = COALESCE(EXCLUDED.status_changed_by, owner.succession_cases.status_changed_by),
    updated_at = now(), updated_by = EXCLUDED.updated_by;

-- name: ListOpenOwnerSuccessionCases :many
-- The tenant's cases that are not verified.
SELECT id, tenant_id, owner_id, COALESCE(deceased_salutation, '')::text AS deceased_salutation,
       COALESCE(deceased_name, '')::text AS deceased_name, death_date, reported_on, status, heir_count,
       COALESCE(notes, '')::text AS notes, status_changed_at, created_at, updated_at
FROM owner.succession_cases
WHERE tenant_id = $1 AND status <> 'verified'
ORDER BY reported_on, created_at;

-- name: ListSuccessionOwners :many
-- The tenant's succession owners (estates), for the payout restriction lists.
SELECT id, COALESCE(company_name, '')::text AS company_name
FROM owner.owners
WHERE tenant_id = $1 AND owner_type = 'succession' AND deleted_at IS NULL AND status <> 'deleted'
ORDER BY company_name;


-- rental.lease_amendments — lease amendment workflow. FORCE RLS; RunInTenantTx.
-- Money columns (previous_rent, new_rent) + term_changes are jsonb.

-- name: CreateLeaseAmendment :exec
INSERT INTO rental.lease_amendments (
    id, tenant_id, lease_id, amendment_number, effective_date, description,
    amendment_type, previous_rent, new_rent, previous_end_date, new_end_date,
    term_changes, status, approved_by, approved_at, rejected_by, rejected_at,
    rejection_reason, signed_contract_url, created_by, updated_by, created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
    $17, $18, $19, $20, $21, $22, $23
);
-- version is gorm:"-" on the domain (AggregateRoot) — GORM never persisted it, so
-- it is omitted here and the column keeps its DB default. Do not write/increment it.

-- name: GetLeaseAmendmentByID :many
SELECT * FROM rental.lease_amendments WHERE id = $1 LIMIT 1;

-- name: GetLeaseAmendmentByIDTenant :many
SELECT * FROM rental.lease_amendments WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: UpdateLeaseAmendment :exec
UPDATE rental.lease_amendments SET
    amendment_number = $2,
    effective_date = $3,
    description = $4,
    amendment_type = $5,
    previous_rent = $6,
    new_rent = $7,
    previous_end_date = $8,
    new_end_date = $9,
    term_changes = $10,
    status = $11,
    approved_by = $12,
    approved_at = $13,
    rejected_by = $14,
    rejected_at = $15,
    rejection_reason = $16,
    signed_contract_url = $17,
    updated_by = $18,
    updated_at = now()
WHERE id = $1;

-- name: ListLeaseAmendmentsByLease :many
SELECT * FROM rental.lease_amendments
WHERE lease_id = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListLeaseAmendmentsByStatus :many
SELECT * FROM rental.lease_amendments
WHERE status = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: CountLeaseAmendmentsByLease :one
SELECT count(*) FROM rental.lease_amendments
WHERE lease_id = $1 AND tenant_id = $2;

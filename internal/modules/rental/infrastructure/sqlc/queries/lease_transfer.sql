-- rental.lease_transfers — lease transfer/assignment workflow. FORCE RLS; bound
-- via rentalsqlc.NewQuerier to a RunInTenantTx tx. Money columns (new_monthly_rent,
-- transfer_fee) are jsonb → json.RawMessage; the mapper (un)marshals *domain.Money.

-- name: GetMaxTransferNumber :one
SELECT COALESCE(MAX(transfer_number), 0)::int FROM rental.lease_transfers
WHERE tenant_id = $1 AND lease_id = $2;

-- name: CreateLeaseTransfer :exec
INSERT INTO rental.lease_transfers (
    id, tenant_id, lease_id, transfer_number, from_renter_id, to_renter_id,
    transfer_type, status, effective_date, description, deposit_action,
    new_monthly_rent, transfer_fee, approved_by, approved_at, rejected_by,
    rejected_at, rejection_reason, completed_at, signed_contract_url,
    created_by, updated_by, created_at, updated_at, version
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16,
    $17, $18, $19, $20, $21, $22, $23, $24, $25
);

-- name: GetLeaseTransferByID :many
SELECT * FROM rental.lease_transfers WHERE id = $1 LIMIT 1;

-- name: GetLeaseTransferByIDTenant :many
SELECT * FROM rental.lease_transfers WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: UpdateLeaseTransfer :exec
UPDATE rental.lease_transfers SET
    transfer_type = $2,
    status = $3,
    effective_date = $4,
    description = $5,
    deposit_action = $6,
    new_monthly_rent = $7,
    transfer_fee = $8,
    approved_by = $9,
    approved_at = $10,
    rejected_by = $11,
    rejected_at = $12,
    rejection_reason = $13,
    completed_at = $14,
    signed_contract_url = $15,
    updated_by = $16,
    updated_at = now(),
    version = $17
WHERE id = $1;

-- name: ListLeaseTransfersByLease :many
SELECT * FROM rental.lease_transfers
WHERE lease_id = $1 AND tenant_id = $2
ORDER BY transfer_number DESC;

-- name: ListLeaseTransfersByStatus :many
SELECT * FROM rental.lease_transfers
WHERE status = $1 AND tenant_id = $2
ORDER BY created_at DESC;

-- name: ListLeaseTransfersByRenter :many
SELECT * FROM rental.lease_transfers
WHERE (from_renter_id = $1 OR to_renter_id = $1) AND tenant_id = $2
ORDER BY created_at DESC;

-- name: CountLeaseTransfersByLease :one
SELECT count(*) FROM rental.lease_transfers
WHERE lease_id = $1 AND tenant_id = $2;

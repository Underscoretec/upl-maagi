-- Disbursement payments: the payments that settle a payout. Append-only.
-- Runs under database.InTenantTx, so RLS scopes rows to the caller's tenant;
-- the explicit tenant_id predicates are a redundant second layer.

-- name: CreateDisbursementPayment :exec
INSERT INTO financial.disbursement_payments (
    id, tenant_id, disbursement_id, amount, channel, channel_detail,
    recipient_type, recipient_name, paid_at, reference, document_id,
    transaction_id, created_at, created_by
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14
);

-- name: ListDisbursementPayments :many
SELECT * FROM financial.disbursement_payments
WHERE tenant_id = $1 AND disbursement_id = $2
ORDER BY paid_at ASC, created_at ASC;

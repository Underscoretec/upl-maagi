-- rental.rent_payment_events — per-transition audit log for rent payments. FORCE
-- RLS; RunInTenantTx. amount is numeric (domain int64); text fields are NOT NULL
-- DEFAULT ''.

-- name: CreateRentPaymentEvent :exec
INSERT INTO rental.rent_payment_events (
    id, tenant_id, rent_payment_id, event_type, amount, currency,
    payment_method, transaction_id, cheque_bank, cheque_number,
    clearance_reference, reversal_reason, notes, actor_id, occurred_at,
    cleared_at, cleared_by_event_id
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
);

-- name: ListRentPaymentEventsByPayment :many
SELECT * FROM rental.rent_payment_events
WHERE rent_payment_id = $1 AND tenant_id = $2
ORDER BY occurred_at ASC;

-- name: GetRentPaymentEventByID :many
SELECT * FROM rental.rent_payment_events
WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: ListUnsettledPendingByPayment :many
SELECT * FROM rental.rent_payment_events
WHERE rent_payment_id = $1 AND tenant_id = $2
  AND event_type = 'pending_recorded' AND cleared_at IS NULL
ORDER BY occurred_at ASC;

-- name: MarkRentPaymentEventCleared :execrows
UPDATE rental.rent_payment_events
SET cleared_at = $3, cleared_by_event_id = $4
WHERE id = $1 AND tenant_id = $2 AND cleared_at IS NULL;

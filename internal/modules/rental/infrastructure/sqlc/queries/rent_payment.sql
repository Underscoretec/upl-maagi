-- rental.rent_payments — schedule-mode rent payment rows. FORCE RLS; bound via
-- rentalsqlc.NewQuerier to a RunInTenantTx tx. Money columns (amount_due,
-- amount_paid, late_fee_amount, refund_amount) + metadata/line_items/applications
-- are jsonb → json.RawMessage. The domain RentPayment maps a subset of the 59
-- columns (legacy numeric mirrors like rent_amount/total_amount/paid_amount are
-- never written by the domain — GORM ignored them, so we keep their DB defaults).
-- version is gorm:"-" on the aggregate and is omitted from writes.

-- name: CreateRentPayment :exec
INSERT INTO rental.rent_payments (
    id, tenant_id, lease_id, amount_due, amount_paid, due_date, paid_date,
    status, payment_type, payment_method, late_fee_amount, late_fee_applied,
    financial_transaction_id, payment_id, external_transaction_id,
    processor_response, failure_reason, refund_amount, refund_reason, refunded_at,
    payment_notes, metadata, source, ledger_status, import_job_id,
    clearance_status, cleared_at, cleared_by, clearance_reference, reversed_at,
    reversed_by, reversal_reason, unapplied_amount, pending_amount,
    pending_payment_method, pending_transaction_id, payment_kind, line_items,
    period_index, applications, created_by, updated_by, created_at, updated_at
) VALUES (
    $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,
    $21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,
    $39,$40,$41,$42,$43,$44
);

-- name: UpdateRentPayment :exec
UPDATE rental.rent_payments SET
    lease_id = $2, amount_due = $3, amount_paid = $4, due_date = $5, paid_date = $6,
    status = $7, payment_type = $8, payment_method = $9, late_fee_amount = $10,
    late_fee_applied = $11, financial_transaction_id = $12, payment_id = $13,
    external_transaction_id = $14, processor_response = $15, failure_reason = $16,
    refund_amount = $17, refund_reason = $18, refunded_at = $19, payment_notes = $20,
    metadata = $21, source = $22, ledger_status = $23, import_job_id = $24,
    clearance_status = $25, cleared_at = $26, cleared_by = $27, clearance_reference = $28,
    reversed_at = $29, reversed_by = $30, reversal_reason = $31, unapplied_amount = $32,
    pending_amount = $33, pending_payment_method = $34, pending_transaction_id = $35,
    payment_kind = $36, line_items = $37, period_index = $38, applications = $39,
    updated_by = $40, updated_at = $41
WHERE id = $1;

-- name: DeleteRentPayment :exec
DELETE FROM rental.rent_payments WHERE id = $1;

-- name: GetRentPaymentByID :many
SELECT * FROM rental.rent_payments WHERE id = $1 LIMIT 1;

-- name: GetRentPaymentByIDTenant :many
SELECT * FROM rental.rent_payments WHERE id = $1 AND tenant_id = $2 LIMIT 1;

-- name: FindRentPaymentsByLease :many
SELECT * FROM rental.rent_payments WHERE lease_id = $1 AND tenant_id = $2 ORDER BY due_date ASC;

-- name: FindUnlinkedRentPayments :many
SELECT * FROM rental.rent_payments WHERE tenant_id = $1 AND ledger_status = $2 ORDER BY due_date ASC;

-- name: FindRentPaymentsByLeaseAndStatus :many
SELECT * FROM rental.rent_payments WHERE lease_id = $1 AND status = $2 AND tenant_id = $3 ORDER BY due_date ASC;

-- name: FindOverdueRentPayments :many
SELECT * FROM rental.rent_payments
WHERE tenant_id = $1 AND (status = $2 OR (status = $3 AND due_date < $4))
ORDER BY due_date ASC;

-- name: FindPendingRentPayments :many
SELECT * FROM rental.rent_payments WHERE status = $1 AND tenant_id = $2 ORDER BY due_date ASC;

-- name: FindRentPaymentsDueInRange :many
SELECT * FROM rental.rent_payments
WHERE due_date BETWEEN $1 AND $2 AND tenant_id = $3 ORDER BY due_date ASC;

-- name: ListRentPayments :many
SELECT * FROM rental.rent_payments WHERE tenant_id = $1 ORDER BY due_date DESC
LIMIT $2 OFFSET $3;

-- name: CountRentPayments :one
SELECT count(*) FROM rental.rent_payments WHERE tenant_id = $1;

-- name: FindRentPaymentsByImportJobID :many
SELECT * FROM rental.rent_payments WHERE tenant_id = $1 AND import_job_id = $2 ORDER BY due_date ASC;

-- name: FindRentPaymentsByLedgerStatus :many
SELECT * FROM rental.rent_payments WHERE tenant_id = $1 AND ledger_status = $2 ORDER BY due_date ASC;

-- name: FindRentPaymentByLeaseAndDueDate :many
SELECT * FROM rental.rent_payments WHERE lease_id = $1 AND tenant_id = $2 AND due_date = $3 LIMIT 1;

-- name: FindOpeningBalanceByLease :many
SELECT * FROM rental.rent_payments WHERE lease_id = $1 AND tenant_id = $2 AND payment_type = $3 LIMIT 1;

-- name: FindFirstPaymentByLease :many
SELECT * FROM rental.rent_payments WHERE lease_id = $1 AND tenant_id = $2 AND payment_kind = $3 LIMIT 1;

-- name: FindOldestUnpaidRecurring :many
SELECT * FROM rental.rent_payments
WHERE lease_id = $1 AND tenant_id = $2 AND payment_kind = $3
  AND status = ANY($4::text[])
  AND (amount_due->>'currency') = $5::text
  AND period_index IS NOT NULL
ORDER BY period_index ASC
LIMIT 1;

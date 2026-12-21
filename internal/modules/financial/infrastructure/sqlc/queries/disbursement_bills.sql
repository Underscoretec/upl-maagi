-- Vendor disbursements pay approved bills (expenses). A bill is in at most one disbursement still
-- under way (released_at IS NULL); cancelling or failing the disbursement releases it.

-- name: LockBillsForPayment :many
-- The bills a new vendor disbursement would pay, locked until it is saved.
SELECT e.id, e.vendor_id, e.status::text AS status,
       COALESCE((e.total_amount->>'amount')::bigint, 0)::bigint AS amount,
       COALESCE(e.total_amount->>'currency', '')::text AS currency,
       (e.accrual_transaction_id IS NOT NULL)::boolean AS accrued,
       EXISTS (SELECT 1 FROM financial.disbursement_bills b
               WHERE b.expense_id = e.id AND b.released_at IS NULL)::boolean AS in_payment
FROM financial.expenses e
WHERE e.tenant_id = sqlc.arg(tenant_id) AND e.id = ANY(sqlc.arg(ids)::uuid[])
ORDER BY e.id
FOR UPDATE OF e;

-- name: InsertDisbursementBill :exec
INSERT INTO financial.disbursement_bills (tenant_id, disbursement_id, expense_id, amount, currency)
VALUES (sqlc.arg(tenant_id), sqlc.arg(disbursement_id), sqlc.arg(expense_id), sqlc.arg(amount), sqlc.arg(currency));

-- name: ListDisbursementBills :many
-- The bills of some disbursements, with what identifies each bill.
SELECT b.disbursement_id, b.expense_id, b.amount, b.currency, b.released_at,
       COALESCE(e.reference, '')::text AS reference, e.description, e.status::text AS expense_status
FROM financial.disbursement_bills b
JOIN financial.expenses e ON e.id = b.expense_id
WHERE b.tenant_id = sqlc.arg(tenant_id) AND b.disbursement_id = ANY(sqlc.arg(disbursement_ids)::uuid[])
ORDER BY b.disbursement_id, b.created_at, b.expense_id;

-- name: ListOpenBillPayments :many
-- For some bills, the disbursement under way that pays each one.
SELECT b.expense_id, b.disbursement_id, d.status::text AS disbursement_status
FROM financial.disbursement_bills b
JOIN financial.disbursement d ON d.id = b.disbursement_id
WHERE b.tenant_id = sqlc.arg(tenant_id) AND b.expense_id = ANY(sqlc.arg(expense_ids)::uuid[])
  AND b.released_at IS NULL;

-- name: ReleaseDisbursementBills :exec
UPDATE financial.disbursement_bills
SET released_at = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND disbursement_id = sqlc.arg(disbursement_id) AND released_at IS NULL;

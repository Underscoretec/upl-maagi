-- Tax payment sqlc queries (GORM-exit). tax.tax_payments is FORCE RLS; every query
-- runs tenant-scoped inside database.InTenantTx (the id/reference reads rely on RLS for
-- tenant isolation, matching the GORM path). Money is stored as split columns
-- (*_amount bigint + *_currency text); the repo (un)packs them to domain.Money inline
-- (replacing the GORM AfterFind/BeforeCreate/BeforeUpdate hooks). created_by carries the
-- processor id (ProcessedBy); the unused wide columns keep their DB defaults.

-- name: CreateTaxPayment :exec
INSERT INTO tax.tax_payments (
    id, tenant_id, tax_account_id, property_id, payment_number, payment_reference,
    receipt_number, tax_year, quarter, payment_amount_amount, payment_amount_currency,
    payment_date, payment_method, payment_type, paid_by, payer_name, payer_id, status,
    allocated_to_penalty_amount, allocated_to_penalty_currency,
    allocated_to_interest_amount, allocated_to_interest_currency,
    is_late, days_late, notes, metadata, created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18,
    $19, $20, $21, $22, $23, $24, $25, $26, $27, $28, $29, $30
);

-- name: UpdateTaxPayment :execrows
UPDATE tax.tax_payments SET
    tax_account_id = $2, property_id = $3, payment_number = $4, payment_reference = $5,
    receipt_number = $6, tax_year = $7, quarter = $8, payment_amount_amount = $9,
    payment_amount_currency = $10, payment_date = $11, payment_method = $12,
    payment_type = $13, paid_by = $14, payer_name = $15, payer_id = $16, status = $17,
    allocated_to_penalty_amount = $18, allocated_to_penalty_currency = $19,
    allocated_to_interest_amount = $20, allocated_to_interest_currency = $21,
    is_late = $22, days_late = $23, notes = $24, metadata = $25, updated_at = NOW()
WHERE id = $1;

-- name: GetTaxPaymentByID :one
SELECT * FROM tax.tax_payments WHERE id = $1;

-- name: DeleteTaxPayment :execrows
DELETE FROM tax.tax_payments WHERE id = $1;

-- name: GetTaxPaymentByReference :one
SELECT * FROM tax.tax_payments WHERE payment_reference = $1;

-- name: GetTaxPaymentByReceiptNumber :one
SELECT * FROM tax.tax_payments WHERE receipt_number = $1;

-- name: FindTaxPaymentsByTaxAccountID :many
SELECT * FROM tax.tax_payments WHERE tax_account_id = $1 ORDER BY payment_date DESC;

-- name: FindTaxPaymentsByTaxYear :many
SELECT * FROM tax.tax_payments
WHERE tenant_id = $1 AND tax_year = $2 ORDER BY payment_date DESC;

-- name: FindTaxPaymentsByDateRange :many
SELECT * FROM tax.tax_payments
WHERE tenant_id = $1 AND payment_date BETWEEN $2 AND $3 ORDER BY payment_date DESC;

-- name: FindTaxPaymentsByStatus :many
SELECT * FROM tax.tax_payments
WHERE tenant_id = $1 AND status = $2 ORDER BY payment_date DESC;

-- name: FindLateTaxPayments :many
SELECT * FROM tax.tax_payments
WHERE tenant_id = $1 AND is_late = true ORDER BY payment_date DESC;

-- name: GetTaxPaymentSummary :one
SELECT
    COUNT(*)::bigint AS total_payments,
    COALESCE(SUM(payment_amount_amount), 0)::bigint AS total_amount,
    COALESCE(SUM(allocated_to_penalty_amount), 0)::bigint AS penalty_amount,
    COUNT(CASE WHEN is_late = true THEN 1 END)::bigint AS late_payments,
    MAX(payment_amount_currency) AS currency
FROM tax.tax_payments
WHERE tenant_id = $1 AND tax_year = $2;

-- name: GetTaxRevenueByPeriod :one
SELECT
    COALESCE(SUM(payment_amount_amount), 0)::bigint AS total_revenue,
    COUNT(*)::bigint AS payment_count,
    COALESCE(SUM(allocated_to_penalty_amount), 0)::bigint AS penalty_revenue,
    MAX(payment_amount_currency) AS currency
FROM tax.tax_payments
WHERE tenant_id = $1 AND payment_date BETWEEN $2 AND $3;

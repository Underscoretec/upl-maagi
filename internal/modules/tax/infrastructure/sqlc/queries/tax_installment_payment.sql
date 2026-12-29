-- tax_installment_payment.sql — what an instalment has been paid (property tax redesign P0.4a). tax.tax_installments
-- and tax.tax_payments are FORCE RLS; every query also filters on tenant_id. The paid amount is recomputed from the
-- instalment's completed payments, never incremented, so replaying a payment cannot pay an instalment twice.

-- name: LockTaxInstallmentForPayment :one
SELECT id, tax_account_id, tax_year, installment_number, amount, created_by
FROM tax.tax_installments
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('installment_id')
FOR UPDATE;

-- name: LinkTaxPaymentToInstallment :execrows
UPDATE tax.tax_payments SET installment_id = sqlc.arg('installment_id'), updated_at = NOW()
WHERE tenant_id = sqlc.arg('tenant_id') AND id = sqlc.arg('payment_id');

-- name: RecomputeInstallmentPaidAmount :one
-- paid_amount is the sum of the instalment's completed payments: those linked to it, and legacy payments without a
-- link that match a file-less instalment's tax account, year and quarter (how the old path picked the instalment).
-- Sent tax payment allocations (P0.4b, payments to the tax authority from the Payment Center) count too.
-- The status follows (paid, partial, or back to pending when nothing is paid); cancelled and waived stay.
WITH inst AS (
    SELECT i.id, i.tenant_id, i.tax_account_id, i.tax_year, i.installment_number, i.dossier_id
    FROM tax.tax_installments i
    WHERE i.tenant_id = sqlc.arg('tenant_id') AND i.id = sqlc.arg('installment_id')
), legacy AS (
    SELECT COALESCE(SUM(p.payment_amount_amount), 0)::bigint AS amount, MAX(p.payment_date) AS last_date
    FROM tax.tax_payments p, inst
    WHERE p.tenant_id = inst.tenant_id
      AND p.status = 'completed'
      AND (p.installment_id = inst.id
           OR (p.installment_id IS NULL AND inst.dossier_id IS NULL
               AND p.tax_account_id = inst.tax_account_id AND p.tax_year = inst.tax_year
               AND p.quarter = inst.installment_number))
), allocated AS (
    SELECT COALESCE(SUM(a.amount), 0)::bigint AS amount, MAX(a.sent_at) AS last_date
    FROM tax.tax_payment_allocations a, inst
    WHERE a.tenant_id = inst.tenant_id AND a.installment_id = inst.id AND a.status = 'sent'
), paid AS (
    SELECT (legacy.amount + allocated.amount)::bigint AS amount,
           GREATEST(legacy.last_date::timestamptz, allocated.last_date) AS last_date
    FROM legacy, allocated
)
UPDATE tax.tax_installments t SET
    paid_amount = jsonb_build_object('amount', paid.amount,
                                     'currency', COALESCE(NULLIF(t.amount->>'currency', ''), t.amount_currency, 'XOF')),
    paid_amount_amount = paid.amount,
    payment_status = CASE
        WHEN t.payment_status IN ('cancelled', 'waived') THEN t.payment_status
        WHEN paid.amount > 0 AND paid.amount >= COALESCE((t.amount->>'amount')::bigint, 0) THEN 'paid'
        WHEN paid.amount > 0 THEN 'partial'
        WHEN t.payment_status IN ('paid', 'partial') THEN 'pending'
        ELSE t.payment_status END,
    payment_date = COALESCE(paid.last_date, t.payment_date),
    updated_at = NOW()
FROM paid
WHERE t.tenant_id = sqlc.arg('tenant_id') AND t.id = sqlc.arg('installment_id')
RETURNING paid.amount::bigint AS paid_amount, t.payment_status;

-- +goose Up
-- Migration: Wire FK from rental.rent_payments.payment_id → financial.payments.id
-- Purpose: Enforce referential integrity and backfill financial.payments rows for
--          paid rent_payments that were recorded before the financial module existed.
-- Date: 2026-04-18

-- FK constraint (column already exists on rental.rent_payments, just not constrained)
ALTER TABLE rental.rent_payments
ADD CONSTRAINT fk_rent_payments_financial_payment
    FOREIGN KEY (payment_id) REFERENCES financial.payments(id)
    ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_rent_payments_payment_id
    ON rental.rent_payments(payment_id) WHERE payment_id IS NOT NULL;

-- Backfill: create financial.payments rows for paid rent_payments that have no
-- linked financial.payments record yet.
INSERT INTO financial.payments (
    id, tenant_id, payment_number, payment_type, payment_method, amount, currency,
    amount_json, payment_date, status, reference_number, category,
    contract_id, created_at, created_by
)
SELECT
    gen_random_uuid(),
    rp.tenant_id,
    'PAY-' || rp.id::text,
    'rent',
    COALESCE(rp.payment_method, 'other'),
    COALESCE((rp.amount_paid->>'amount')::numeric, 0),
    COALESCE(rp.amount_paid->>'currency', 'XOF'),
    COALESCE(rp.amount_paid, '{}'::jsonb),
    COALESCE(rp.paid_date::date, rp.payment_date, rp.created_at::date),
    'completed',
    rp.reference_number,
    'rent_payment',
    rp.lease_id,
    rp.created_at,
    rp.created_by
FROM rental.rent_payments rp
WHERE rp.status = 'paid'
  AND rp.payment_id IS NULL;

-- Link back the newly created financial.payments rows to their source rent_payments
UPDATE rental.rent_payments rp
SET payment_id = fp.id
FROM financial.payments fp
WHERE fp.payment_number = 'PAY-' || rp.id::text
  AND fp.tenant_id = rp.tenant_id
  AND fp.category = 'rent_payment'
  AND rp.status = 'paid'
  AND rp.payment_id IS NULL;

-- +goose Down
UPDATE rental.rent_payments SET payment_id = NULL
WHERE payment_id IN (
    SELECT id FROM financial.payments
    WHERE category = 'rent_payment'
      AND payment_number LIKE 'PAY-%'
);

DELETE FROM financial.payments
WHERE category = 'rent_payment'
  AND payment_number LIKE 'PAY-%';

ALTER TABLE rental.rent_payments
DROP CONSTRAINT IF EXISTS fk_rent_payments_financial_payment;

DROP INDEX IF EXISTS rental.idx_rent_payments_payment_id;

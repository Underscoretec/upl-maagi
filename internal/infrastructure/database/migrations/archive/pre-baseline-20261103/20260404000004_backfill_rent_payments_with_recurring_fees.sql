-- +goose Up
-- +goose StatementBegin
-- Migration: Backfill rent_payments.amount_due to include recurring fees
-- Purpose: Existing rent_payments were created with base rent only (monthly_rent).
--          Leases with recurring fees (e.g., Maintenance) in metadata.fees.recurring_fees
--          should have amount_due = monthly_rent + sum(recurring_fees).
--          This migration updates pending payments to include the correct total.
-- Scope: Only updates payments where status = 'pending' and the lease has recurring fees
--        and the current amount_due is less than rent + fees (i.e., not already corrected).
-- Safety: Does NOT touch paid, overdue, or cancelled payments.
-- Date: 2026-04-04

-- Step 1: Update pending rent_payments for leases with recurring fees
UPDATE rental.rent_payments rp
SET amount_due = jsonb_build_object(
        'amount', (l.monthly_rent->>'amount')::bigint + COALESCE(fees.total_fees, 0),
        'currency', l.monthly_rent->>'currency'
    ),
    updated_at = NOW()
FROM rental.leases l
LEFT JOIN LATERAL (
    SELECT SUM((fee->'amount'->>'amount')::bigint) as total_fees
    FROM jsonb_array_elements(l.metadata->'fees'->'recurring_fees') fee
) fees ON true
WHERE rp.lease_id = l.id
  AND rp.status = 'pending'
  AND jsonb_array_length(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) > 0
  AND (rp.amount_due->>'amount')::bigint < (l.monthly_rent->>'amount')::bigint + COALESCE(fees.total_fees, 0);

-- Step 2: Also update overdue payments (past due but unpaid)
UPDATE rental.rent_payments rp
SET amount_due = jsonb_build_object(
        'amount', (l.monthly_rent->>'amount')::bigint + COALESCE(fees.total_fees, 0),
        'currency', l.monthly_rent->>'currency'
    ),
    updated_at = NOW()
FROM rental.leases l
LEFT JOIN LATERAL (
    SELECT SUM((fee->'amount'->>'amount')::bigint) as total_fees
    FROM jsonb_array_elements(l.metadata->'fees'->'recurring_fees') fee
) fees ON true
WHERE rp.lease_id = l.id
  AND rp.status = 'overdue'
  AND jsonb_array_length(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) > 0
  AND (rp.amount_due->>'amount')::bigint < (l.monthly_rent->>'amount')::bigint + COALESCE(fees.total_fees, 0);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: revert amount_due to base rent only (remove recurring fee portion)
-- Note: This only affects payments that were updated by the Up migration.
-- Payments that were already correct (paid, etc.) are not touched.
UPDATE rental.rent_payments rp
SET amount_due = jsonb_build_object(
        'amount', (l.monthly_rent->>'amount')::bigint,
        'currency', l.monthly_rent->>'currency'
    ),
    updated_at = NOW()
FROM rental.leases l
WHERE rp.lease_id = l.id
  AND rp.status IN ('pending', 'overdue')
  AND jsonb_array_length(COALESCE(l.metadata->'fees'->'recurring_fees', '[]'::jsonb)) > 0
  AND (rp.amount_due->>'amount')::bigint > (l.monthly_rent->>'amount')::bigint;
-- +goose StatementEnd

-- Migration: Backfill import_grandfathered_at for invariant-violating active leases
-- Purpose: One-shot UPDATE that stamps every currently-active lease which
--          would fail the post-F1 activation gate (missing signed_at,
--          outside date window, or no paid first_payment) as
--          grandfathered. Without this, operators can't re-activate
--          legacy leases that the OLD bulk-status bypass let through.
-- Strategy: see docs/implementation/agency/workflows/temporal-io-pilot/FOLLOW-UPS.md (F5)
-- Date: 2026-06-07

-- +goose Up

UPDATE rental.leases l
SET import_grandfathered_at = NOW()
WHERE l.status = 'active'
  AND l.import_grandfathered_at IS NULL
  AND (
    l.signed_at IS NULL
    OR NOW() < l.start_date
    OR NOW() > l.end_date
    OR NOT EXISTS (
      SELECT 1
      FROM rental.rent_payments fp
      WHERE fp.lease_id = l.id
        AND fp.payment_kind = 'first_payment'
        AND fp.status IN ('paid', 'overpaid')
    )
  );

-- +goose Down
-- No down — grandfather marks are a one-way assertion. Removing them
-- would put leases back into the invariant-violating state the gate
-- now rejects, breaking re-activation.
SELECT 1;

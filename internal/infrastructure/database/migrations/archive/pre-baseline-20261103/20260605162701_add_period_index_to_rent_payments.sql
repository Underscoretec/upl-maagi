-- +goose Up
-- Add lease-relative period_index to rent_payments for period-based matching.
--
-- 1-based ordinal of the rent period this row covers, computed from due_date
-- + lease.start_date + cadence via rental.period_index() (migration
-- 20260605162702). Lease-anchored, NOT calendar-aligned — a quarterly lease
-- starting Feb 15 has periods Feb 15-May 14, May 15-Aug 14, etc.
--
-- See proposal:
--   docs/proposals/agency/leases/lease-payment-grace-period-and-period-matching.md
-- Appendix D.1 + §4.2.

ALTER TABLE rental.rent_payments
    ADD COLUMN IF NOT EXISTS period_index INT;

CREATE INDEX IF NOT EXISTS idx_rent_payments_lease_period
    ON rental.rent_payments (lease_id, period_index)
    WHERE payment_kind = 'recurring';

COMMENT ON COLUMN rental.rent_payments.period_index IS
    '1-based, lease-relative ordinal of the rent period this row covers. '
    'Computed from due_date + lease.start_date + cadence via rental.period_index(). '
    'NULL on legacy rows pending backfill; tightened to NOT NULL in a follow-up.';

-- +goose Down
DROP INDEX IF EXISTS rental.idx_rent_payments_lease_period;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS period_index;

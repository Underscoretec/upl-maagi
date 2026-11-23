-- +goose Up
-- Design A: collapse the standalone rental.lease_first_payments aggregate
-- into a tagged row on rental.rent_payments. The first payment is just a
-- regular rent payment with extra line items (deposit + prepaid months +
-- fees), surfaced in the same payments stream with a different payment_kind
-- so the UI can render a chip and an expandable line-items breakdown.
--
-- Why: operator workflow treats the first payment as part of the lease's
-- payment story, not as a separate artefact. Receipt generation, payment
-- reconciliation, and reporting all already understand rent_payments rows.
-- See the project memory `feedback_first_payment_in_payments_tab.md` and the
-- domain rationale in the proposal addendum.

ALTER TABLE rental.rent_payments
    ADD COLUMN IF NOT EXISTS payment_kind VARCHAR(32) NOT NULL DEFAULT 'recurring';

ALTER TABLE rental.rent_payments
    ADD COLUMN IF NOT EXISTS line_items JSONB;

ALTER TABLE rental.rent_payments
    ADD CONSTRAINT rent_payments_payment_kind_chk
    CHECK (payment_kind IN ('recurring', 'first_payment'));

-- Partial index for the operator inbox query: "which leases still have an
-- uncollected first payment?" Replaces idx_lease_first_payments_tenant_status
-- from migration 20260531170902 with semantically equivalent coverage on the
-- consolidated row.
CREATE INDEX IF NOT EXISTS idx_rent_payments_pending_first
    ON rental.rent_payments (tenant_id, status)
    WHERE payment_kind = 'first_payment' AND status NOT IN ('paid', 'overpaid');

-- Drop the now-redundant standalone table. CASCADE clears its FK index, RLS
-- policies, and any orphaned rows (none expected — Wave 1A–1E never made it
-- to production, only to a dev DB).
DROP TABLE IF EXISTS rental.lease_first_payments CASCADE;

-- +goose Down
-- Rolling back drops the new columns + index but does NOT recreate the
-- standalone lease_first_payments table — any first-payment data captured
-- under Design A as rent_payment rows would orphan. Treat this as a one-
-- way migration; if you must roll back, restore from snapshot.
DROP INDEX IF EXISTS rental.idx_rent_payments_pending_first;
ALTER TABLE rental.rent_payments DROP CONSTRAINT IF EXISTS rent_payments_payment_kind_chk;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS line_items;
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS payment_kind;

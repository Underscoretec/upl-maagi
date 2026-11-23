-- +goose Up
-- Migration: Align financial.payments status CHECK constraint with the domain
-- Purpose:
--   financial.payments.payments_status_check allows only
--   {pending, processing, completed, failed, refunded, cancelled}, but the
--   financial domain PaymentStatus (internal/modules/financial/domain/payment.go)
--   also defines 'disputed', 'expired' and 'on_hold'. The mobile-money
--   reconciliation sweeper drives timed-out payments to 'expired'
--   (ReconcileStuckPayment), which the DB rejects with
--   "violates check constraint payments_status_check" (SQLSTATE 23514) — so the
--   payment can never leave pending and is re-swept every cycle, logging a WARN
--   each time.
--
--   This replaces the constraint with the full domain set so the DB and the
--   domain model agree. All existing rows satisfy the new (superset) constraint,
--   so the ALTER is non-breaking.
-- Date: 2026-10-05

ALTER TABLE financial.payments DROP CONSTRAINT IF EXISTS payments_status_check;

ALTER TABLE financial.payments
    ADD CONSTRAINT payments_status_check
    CHECK (status IN (
        'pending', 'processing', 'completed', 'failed',
        'cancelled', 'refunded', 'disputed', 'expired', 'on_hold'
    ));

-- +goose Down
ALTER TABLE financial.payments DROP CONSTRAINT IF EXISTS payments_status_check;

ALTER TABLE financial.payments
    ADD CONSTRAINT payments_status_check
    CHECK (status IN (
        'pending', 'processing', 'completed', 'failed', 'refunded', 'cancelled'
    ));

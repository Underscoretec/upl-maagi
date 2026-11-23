-- Migration: Extend tax_installments payment_status CHECK constraint to include 'due'
-- Purpose: The Phase 6 cron job transitions pending installments to 'due' status (30-day window)
--          before emitting TaxInstallmentDueEvent so the financial module can auto-create
--          a property_tax expense.  The existing constraint only allows 'pending', 'paid',
--          'partial', 'overdue', 'waived'.
-- Date: 2026-04-11

-- +goose Up

-- Drop the existing CHECK and re-add with 'due' and 'cancelled' included.
ALTER TABLE tax.tax_installments DROP CONSTRAINT IF EXISTS tax_installments_payment_status_check;

ALTER TABLE tax.tax_installments
    ADD CONSTRAINT chk_tax_installments_payment_status
    CHECK (payment_status IN ('pending', 'due', 'paid', 'partial', 'overdue', 'waived', 'cancelled'));

-- Add marked_due_at column (only set when transitioning to 'due')
ALTER TABLE tax.tax_installments ADD COLUMN IF NOT EXISTS marked_due_at TIMESTAMPTZ;

-- Partial index to speed up the daily cron query
CREATE INDEX IF NOT EXISTS idx_tax_installments_pending_due_date
    ON tax.tax_installments (due_date)
    WHERE payment_status = 'pending';

COMMENT ON COLUMN tax.tax_installments.marked_due_at IS
    'Timestamp when this installment was transitioned from pending to due by the daily cron job (Phase 6)';

-- +goose Down

-- Restore original CHECK constraint
ALTER TABLE tax.tax_installments DROP CONSTRAINT IF EXISTS chk_tax_installments_payment_status;

ALTER TABLE tax.tax_installments
    ADD CONSTRAINT tax_installments_payment_status_check
    CHECK (payment_status IN ('pending', 'paid', 'partial', 'overdue', 'waived'));

DROP INDEX IF EXISTS tax.idx_tax_installments_pending_due_date;

-- +goose Up
-- +goose StatementBegin
-- Migration: Make legacy NOT NULL columns nullable in rental.rent_payments
-- Purpose: The domain model uses JSONB columns (amount_due, amount_paid, late_fee_amount)
--          for all monetary values, but the original table has legacy NOT NULL columns
--          (period_start, period_end, rent_amount, total_amount) that GORM doesn't populate.
--          This causes INSERT failures when creating new payment records via the API.
-- Date: 2026-02-25

-- 1. Drop the generated 'balance' column — it depends on total_amount and paid_amount
--    which are no longer populated by new code (replaced by JSONB amount_due / amount_paid)
ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS balance;

-- 2. Make legacy columns nullable so new inserts don't fail
ALTER TABLE rental.rent_payments ALTER COLUMN period_start DROP NOT NULL;
ALTER TABLE rental.rent_payments ALTER COLUMN period_end DROP NOT NULL;
ALTER TABLE rental.rent_payments ALTER COLUMN rent_amount DROP NOT NULL;
ALTER TABLE rental.rent_payments ALTER COLUMN total_amount DROP NOT NULL;

-- 3. Set defaults for legacy numeric columns
ALTER TABLE rental.rent_payments ALTER COLUMN rent_amount SET DEFAULT 0;
ALTER TABLE rental.rent_payments ALTER COLUMN total_amount SET DEFAULT 0;

-- 4. Expand the status CHECK constraint to include cancelled, refunded, and failed
--    The domain model supports these statuses but the original constraint only allows:
--    pending, partial, paid, overdue, waived
ALTER TABLE rental.rent_payments DROP CONSTRAINT IF EXISTS rent_payments_status_check;
ALTER TABLE rental.rent_payments ADD CONSTRAINT rent_payments_status_check
    CHECK (status IN ('pending', 'partial', 'paid', 'overdue', 'waived', 'cancelled', 'refunded', 'failed'));

-- 5. Ensure the payment_notes column exists (domain model field maps to this)
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS payment_notes TEXT;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore NOT NULL constraints (only safe if all rows have values)
-- ALTER TABLE rental.rent_payments ALTER COLUMN period_start SET NOT NULL;
-- ALTER TABLE rental.rent_payments ALTER COLUMN period_end SET NOT NULL;
-- ALTER TABLE rental.rent_payments ALTER COLUMN rent_amount SET NOT NULL;
-- ALTER TABLE rental.rent_payments ALTER COLUMN total_amount SET NOT NULL;

-- Restore original CHECK constraint
ALTER TABLE rental.rent_payments DROP CONSTRAINT IF EXISTS rent_payments_status_check;
ALTER TABLE rental.rent_payments ADD CONSTRAINT rent_payments_status_check
    CHECK (status IN ('pending', 'partial', 'paid', 'overdue', 'waived'));

-- Recreate balance column
ALTER TABLE rental.rent_payments ADD COLUMN IF NOT EXISTS balance DECIMAL(15, 2) GENERATED ALWAYS AS (total_amount - paid_amount) STORED;

ALTER TABLE rental.rent_payments DROP COLUMN IF EXISTS payment_notes;

-- +goose StatementEnd

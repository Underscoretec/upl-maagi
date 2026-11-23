-- +goose Up
-- Ensure legacy payment_date has a sensible default and backfill NULLs
ALTER TABLE IF EXISTS financial.payments
    ALTER COLUMN payment_date SET DEFAULT NOW();

-- Backfill existing NULLs with NOW()
UPDATE financial.payments SET payment_date = NOW() WHERE payment_date IS NULL;

-- +goose Down
-- Revert default for payment_date (do not modify existing rows)
ALTER TABLE IF EXISTS financial.payments
    ALTER COLUMN payment_date DROP DEFAULT;
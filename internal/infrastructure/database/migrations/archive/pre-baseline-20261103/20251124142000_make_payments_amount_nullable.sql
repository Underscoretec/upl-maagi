-- +goose Up
-- Allow NULLs in the legacy numeric `amount` column so new JSON-based amount storage can be used
ALTER TABLE IF EXISTS financial.payments
    ALTER COLUMN amount DROP NOT NULL;

-- Optionally set zero for existing nulls (uncomment if desired)
-- UPDATE financial.payments SET amount = 0 WHERE amount IS NULL;

-- +goose Down
-- Revert to NOT NULL if you want to enforce again (use caution)
ALTER TABLE IF EXISTS financial.payments
    ALTER COLUMN amount SET NOT NULL;
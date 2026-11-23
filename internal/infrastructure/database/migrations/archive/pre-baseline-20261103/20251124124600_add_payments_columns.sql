-- +goose Up
-- Add columns expected by the new Payment domain model
ALTER TABLE IF EXISTS financial.payments
    ADD COLUMN IF NOT EXISTS payment_reference VARCHAR(100) UNIQUE,
    ADD COLUMN IF NOT EXISTS external_reference VARCHAR(255),
    ADD COLUMN IF NOT EXISTS payment_method VARCHAR(100),
    ADD COLUMN IF NOT EXISTS provider VARCHAR(100),
    ADD COLUMN IF NOT EXISTS provider_details JSONB DEFAULT '{}'::jsonb;

-- +goose Down
-- Remove the columns added above (use with caution)
ALTER TABLE IF EXISTS financial.payments
    DROP COLUMN IF EXISTS provider_details,
    DROP COLUMN IF EXISTS provider,
    DROP COLUMN IF EXISTS payment_method,
    DROP COLUMN IF EXISTS external_reference,
    DROP COLUMN IF EXISTS payment_reference;
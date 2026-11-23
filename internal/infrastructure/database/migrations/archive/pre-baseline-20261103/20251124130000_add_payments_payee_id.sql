-- +goose Up
-- Add payee_id column expected by Payment domain model
ALTER TABLE IF EXISTS financial.payments
    ADD COLUMN IF NOT EXISTS payee_id UUID;

-- +goose Down
ALTER TABLE IF EXISTS financial.payments
    DROP COLUMN IF EXISTS payee_id;
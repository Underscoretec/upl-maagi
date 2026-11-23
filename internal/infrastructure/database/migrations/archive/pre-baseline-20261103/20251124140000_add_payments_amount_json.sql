-- +goose Up
-- Add amount_json column to store domain Money as JSONB
ALTER TABLE IF EXISTS financial.payments
    ADD COLUMN IF NOT EXISTS amount_json JSONB DEFAULT '{}'::jsonb;

-- Optional: populate amount_json from existing amount + currency if amount numeric exists
-- This will create a JSON object {"amount": <amount_in_cents_or_units>, "currency": <currency>} depending on your stored units.
-- Uncomment and adapt if you want to migrate existing numeric amount values into amount_json.
-- UPDATE financial.payments SET amount_json = jsonb_build_object('amount', amount, 'currency', currency) WHERE amount_json IS NULL;

-- +goose Down
ALTER TABLE IF EXISTS financial.payments
    DROP COLUMN IF EXISTS amount_json;
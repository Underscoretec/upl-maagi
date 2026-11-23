-- +goose Up
-- +goose StatementBegin

-- The issue is that we have both numeric columns (subtotal, total_amount, etc.) that are NOT NULL
-- and JSON columns (subtotal_amount, total_amount_json, etc.) that our domain model uses.
-- We need to either:
-- 1. Make the numeric columns nullable, OR
-- 2. Use the numeric columns in our domain model

-- Option 1: Make the original numeric columns nullable since we're using JSON columns
-- This allows us to keep using the JSON Money objects in our domain model

ALTER TABLE financial.invoices ALTER COLUMN subtotal DROP NOT NULL;
ALTER TABLE financial.invoices ALTER COLUMN total_amount DROP NOT NULL;

-- Set default values for existing records if they're NULL
UPDATE financial.invoices 
SET subtotal = 0 
WHERE subtotal IS NULL;

UPDATE financial.invoices 
SET total_amount = 0 
WHERE total_amount IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore NOT NULL constraints
ALTER TABLE financial.invoices ALTER COLUMN subtotal SET NOT NULL;
ALTER TABLE financial.invoices ALTER COLUMN total_amount SET NOT NULL;

-- +goose StatementEnd
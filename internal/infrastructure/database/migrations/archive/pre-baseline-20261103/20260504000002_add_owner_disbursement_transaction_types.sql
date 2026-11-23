-- +goose Up
-- Migration: Support owner_disbursement and opening_balance in financial.transactions
-- Purpose: The GORM Transaction entity stores free-form transaction_type strings such as
--          'owner_disbursement' and 'opening_balance'. The original column used a restrictive
--          PostgreSQL ENUM (income, expense, transfer). This migration converts the column to
--          VARCHAR(100) so that import processors can persist any domain-defined type string
--          without schema violations.
-- Date: 2026-05-04

-- Step 1: add a temporary VARCHAR column alongside the old enum column
ALTER TABLE financial.transactions
    ADD COLUMN IF NOT EXISTS transaction_type_varchar VARCHAR(100);

-- Step 2: copy existing enum values to the new column
UPDATE financial.transactions
SET transaction_type_varchar = transaction_type::text
WHERE transaction_type_varchar IS NULL;

-- Step 3: drop the enum column
ALTER TABLE financial.transactions
    DROP COLUMN transaction_type;

-- Step 4: rename the new VARCHAR column to the canonical name and add NOT NULL + default
ALTER TABLE financial.transactions
    RENAME COLUMN transaction_type_varchar TO transaction_type;

ALTER TABLE financial.transactions
    ALTER COLUMN transaction_type SET NOT NULL,
    ALTER COLUMN transaction_type SET DEFAULT 'owner_disbursement';

-- Step 5: restore the index
CREATE INDEX IF NOT EXISTS idx_transactions_type ON financial.transactions(transaction_type);

COMMENT ON COLUMN financial.transactions.transaction_type IS 'Transaction classification: owner_disbursement (default), opening_balance (legacy import carry-forward), income, expense, transfer, other';

-- +goose Down
-- Reversing this migration is lossy if rows contain non-enum values.
-- We recreate the enum column accepting only the original three values and cast where possible.
ALTER TABLE financial.transactions
    ADD COLUMN transaction_type_enum financial.transaction_type;

UPDATE financial.transactions
SET transaction_type_enum = transaction_type::financial.transaction_type
WHERE transaction_type IN ('income', 'expense', 'transfer');

ALTER TABLE financial.transactions
    DROP COLUMN transaction_type;

ALTER TABLE financial.transactions
    RENAME COLUMN transaction_type_enum TO transaction_type;

ALTER TABLE financial.transactions
    ALTER COLUMN transaction_type SET NOT NULL;

DROP INDEX IF EXISTS financial.idx_transactions_type;

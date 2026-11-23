-- +goose Up
-- Migration: Fix tax_declarations foreign key to reference property_tax_accounts
-- Purpose: The tax_declarations table references tax_accounts but we use property_tax_accounts
-- Date: 2026-01-17

-- Drop the old foreign key constraint
ALTER TABLE tax.tax_declarations
DROP CONSTRAINT IF EXISTS tax_declarations_tax_account_id_fkey;

-- Add the correct foreign key to property_tax_accounts
ALTER TABLE tax.tax_declarations
ADD CONSTRAINT tax_declarations_tax_account_id_fkey
FOREIGN KEY (tax_account_id)
REFERENCES tax.property_tax_accounts(id)
ON DELETE CASCADE;

-- Add index for the foreign key if not exists
CREATE INDEX IF NOT EXISTS idx_tax_declarations_tax_account_id
ON tax.tax_declarations(tax_account_id);

-- +goose Down
-- Revert to original foreign key (pointing to tax_accounts)
ALTER TABLE tax.tax_declarations
DROP CONSTRAINT IF EXISTS tax_declarations_tax_account_id_fkey;

ALTER TABLE tax.tax_declarations
ADD CONSTRAINT tax_declarations_tax_account_id_fkey
FOREIGN KEY (tax_account_id)
REFERENCES tax.tax_accounts(id)
ON DELETE CASCADE;

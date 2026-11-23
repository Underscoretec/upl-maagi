-- +goose Up
-- +goose StatementBegin
-- Migration: Fix tax_installments and tax_payments foreign keys to reference property_tax_accounts
-- Purpose: Align FK constraints with tax_declarations which references property_tax_accounts (owner-level)
-- Date: 2026-01-18

-- Fix tax_installments FK
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'tax_installments_tax_account_id_fkey'
        AND table_schema = 'tax'
        AND table_name = 'tax_installments'
    ) THEN
        ALTER TABLE tax.tax_installments DROP CONSTRAINT tax_installments_tax_account_id_fkey;
    END IF;
END $$;

ALTER TABLE tax.tax_installments
ADD CONSTRAINT tax_installments_tax_account_id_fkey
FOREIGN KEY (tax_account_id)
REFERENCES tax.property_tax_accounts(id)
ON DELETE CASCADE;

-- Fix tax_payments FK
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'tax_payments_tax_account_id_fkey'
        AND table_schema = 'tax'
        AND table_name = 'tax_payments'
    ) THEN
        ALTER TABLE tax.tax_payments DROP CONSTRAINT tax_payments_tax_account_id_fkey;
    END IF;
END $$;

ALTER TABLE tax.tax_payments
ADD CONSTRAINT tax_payments_tax_account_id_fkey
FOREIGN KEY (tax_account_id)
REFERENCES tax.property_tax_accounts(id)
ON DELETE CASCADE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Restore original foreign keys to tax_accounts

-- Restore tax_installments FK
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'tax_installments_tax_account_id_fkey'
        AND table_schema = 'tax'
        AND table_name = 'tax_installments'
    ) THEN
        ALTER TABLE tax.tax_installments DROP CONSTRAINT tax_installments_tax_account_id_fkey;
    END IF;
END $$;

ALTER TABLE tax.tax_installments
ADD CONSTRAINT tax_installments_tax_account_id_fkey
FOREIGN KEY (tax_account_id)
REFERENCES tax.tax_accounts(id)
ON DELETE CASCADE;

-- Restore tax_payments FK
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'tax_payments_tax_account_id_fkey'
        AND table_schema = 'tax'
        AND table_name = 'tax_payments'
    ) THEN
        ALTER TABLE tax.tax_payments DROP CONSTRAINT tax_payments_tax_account_id_fkey;
    END IF;
END $$;

ALTER TABLE tax.tax_payments
ADD CONSTRAINT tax_payments_tax_account_id_fkey
FOREIGN KEY (tax_account_id)
REFERENCES tax.tax_accounts(id)
ON DELETE RESTRICT;
-- +goose StatementEnd

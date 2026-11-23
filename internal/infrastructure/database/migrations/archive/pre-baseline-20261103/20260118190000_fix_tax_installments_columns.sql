-- +goose Up
-- +goose StatementBegin
-- Migration: Fix tax_installments table columns
-- Purpose: Add missing columns required by the TaxInstallment entity
-- Date: 2026-01-18

-- Add missing columns to tax_installments if they don't exist
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_installments') THEN
        -- Add payment_reference column
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'payment_reference') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN payment_reference VARCHAR(100);
        END IF;

        -- Add payment_date column
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'payment_date') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN payment_date TIMESTAMP;
        END IF;

        -- Add created_by column
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'created_by') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN created_by UUID;
        END IF;

        -- Add updated_by column
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'updated_by') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN updated_by UUID;
        END IF;

        -- Add quarter column if not exists
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'quarter') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN quarter INTEGER CHECK (quarter >= 1 AND quarter <= 4);
        END IF;

        -- Ensure payment_status has proper default
        ALTER TABLE tax.tax_installments ALTER COLUMN payment_status SET DEFAULT 'pending';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_installments') THEN
        ALTER TABLE tax.tax_installments DROP COLUMN IF EXISTS payment_reference;
        ALTER TABLE tax.tax_installments DROP COLUMN IF EXISTS payment_date;
        ALTER TABLE tax.tax_installments DROP COLUMN IF EXISTS created_by;
        ALTER TABLE tax.tax_installments DROP COLUMN IF EXISTS updated_by;
    END IF;
END $$;
-- +goose StatementEnd

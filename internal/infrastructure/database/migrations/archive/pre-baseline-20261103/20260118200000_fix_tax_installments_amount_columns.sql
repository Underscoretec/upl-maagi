-- +goose Up
-- +goose StatementBegin
-- Migration: Fix tax_installments amount columns constraint
-- Purpose: Make the split amount columns nullable since we're using JSONB columns
-- Date: 2026-01-18

DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_installments') THEN
        -- Make amount_amount nullable (we use JSONB 'amount' column instead)
        IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'amount_amount') THEN
            ALTER TABLE tax.tax_installments ALTER COLUMN amount_amount DROP NOT NULL;
            ALTER TABLE tax.tax_installments ALTER COLUMN amount_amount SET DEFAULT 0;
        END IF;

        -- Make amount_currency have default
        IF EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'amount_currency') THEN
            ALTER TABLE tax.tax_installments ALTER COLUMN amount_currency SET DEFAULT 'XOF';
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_installments') THEN
        ALTER TABLE tax.tax_installments ALTER COLUMN amount_amount SET NOT NULL;
    END IF;
END $$;
-- +goose StatementEnd

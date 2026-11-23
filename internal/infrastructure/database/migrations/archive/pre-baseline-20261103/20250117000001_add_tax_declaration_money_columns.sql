-- +goose Up
-- +goose StatementBegin
-- Migration: Add JSONB Money columns to tax entities
-- Purpose: Support domain.Money as JSONB instead of separate amount/currency columns
-- Date: 2025-01-17

-- Add JSONB columns for TaxDeclaration if table and columns don't exist
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_declarations') THEN
        -- Add columns if they don't exist
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'declared_amount') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN declared_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'assessed_amount') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN assessed_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'filing_reference') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN filing_reference VARCHAR(255);
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'filing_deadline') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN filing_deadline TIMESTAMP;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'submitted_date') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN submitted_date TIMESTAMP;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'amendment_of') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN amendment_of UUID;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'document_url') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN document_url TEXT;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'validation_errors') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN validation_errors JSONB DEFAULT '{}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'submitted_by') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN submitted_by UUID;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'reviewed_by') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN reviewed_by UUID;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'reviewed_at') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN reviewed_at TIMESTAMP;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_declarations' AND column_name = 'notes') THEN
            ALTER TABLE tax.tax_declarations ADD COLUMN notes TEXT;
        END IF;

        -- Update filing_reference from declaration_number if filing_reference is null
        UPDATE tax.tax_declarations
        SET filing_reference = declaration_number
        WHERE filing_reference IS NULL AND declaration_number IS NOT NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Create unique index on filing_reference if not exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_declarations') THEN
        IF NOT EXISTS (SELECT 1 FROM pg_indexes WHERE indexname = 'idx_tax_declarations_filing_reference') THEN
            CREATE UNIQUE INDEX idx_tax_declarations_filing_reference ON tax.tax_declarations(filing_reference) WHERE filing_reference IS NOT NULL;
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add JSONB columns for TaxInstallment if table exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_installments') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'amount') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'paid_amount') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN paid_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'penalty_amount') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN penalty_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_installments' AND column_name = 'notes') THEN
            ALTER TABLE tax.tax_installments ADD COLUMN notes TEXT;
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add JSONB columns for TaxPayment if table exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_payments') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_payments' AND column_name = 'amount') THEN
            ALTER TABLE tax.tax_payments ADD COLUMN amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_payments' AND column_name = 'penalty_amount') THEN
            ALTER TABLE tax.tax_payments ADD COLUMN penalty_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_payments' AND column_name = 'interest_amount') THEN
            ALTER TABLE tax.tax_payments ADD COLUMN interest_amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_payments' AND column_name = 'notes') THEN
            ALTER TABLE tax.tax_payments ADD COLUMN notes TEXT;
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_payments' AND column_name = 'metadata') THEN
            ALTER TABLE tax.tax_payments ADD COLUMN metadata JSONB DEFAULT '{}';
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add JSONB columns for TaxNotice if table exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_notices') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_notices' AND column_name = 'amount') THEN
            ALTER TABLE tax.tax_notices ADD COLUMN amount JSONB;
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin
-- Add JSONB columns for TaxLegalProceeding if table exists
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_legal_proceedings') THEN
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_legal_proceedings' AND column_name = 'amount') THEN
            ALTER TABLE tax.tax_legal_proceedings ADD COLUMN amount JSONB DEFAULT '{"amount": 0, "currency": "XOF"}';
        END IF;
        IF NOT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'tax' AND table_name = 'tax_legal_proceedings' AND column_name = 'metadata') THEN
            ALTER TABLE tax.tax_legal_proceedings ADD COLUMN metadata JSONB DEFAULT '{}';
        END IF;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove added columns (reverse migration) - only if tables exist
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_declarations') THEN
        ALTER TABLE tax.tax_declarations
        DROP COLUMN IF EXISTS declared_amount,
        DROP COLUMN IF EXISTS assessed_amount,
        DROP COLUMN IF EXISTS filing_reference,
        DROP COLUMN IF EXISTS filing_deadline,
        DROP COLUMN IF EXISTS submitted_date,
        DROP COLUMN IF EXISTS amendment_of,
        DROP COLUMN IF EXISTS document_url,
        DROP COLUMN IF EXISTS validation_errors,
        DROP COLUMN IF EXISTS submitted_by,
        DROP COLUMN IF EXISTS reviewed_by,
        DROP COLUMN IF EXISTS reviewed_at,
        DROP COLUMN IF EXISTS notes;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_installments') THEN
        ALTER TABLE tax.tax_installments
        DROP COLUMN IF EXISTS amount,
        DROP COLUMN IF EXISTS paid_amount,
        DROP COLUMN IF EXISTS penalty_amount,
        DROP COLUMN IF EXISTS notes;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_payments') THEN
        ALTER TABLE tax.tax_payments
        DROP COLUMN IF EXISTS amount,
        DROP COLUMN IF EXISTS penalty_amount,
        DROP COLUMN IF EXISTS interest_amount,
        DROP COLUMN IF EXISTS notes,
        DROP COLUMN IF EXISTS metadata;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_notices') THEN
        ALTER TABLE tax.tax_notices DROP COLUMN IF EXISTS amount;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tax' AND table_name = 'tax_legal_proceedings') THEN
        ALTER TABLE tax.tax_legal_proceedings
        DROP COLUMN IF EXISTS amount,
        DROP COLUMN IF EXISTS metadata;
    END IF;

    DROP INDEX IF EXISTS tax.idx_tax_declarations_filing_reference;
END $$;
-- +goose StatementEnd

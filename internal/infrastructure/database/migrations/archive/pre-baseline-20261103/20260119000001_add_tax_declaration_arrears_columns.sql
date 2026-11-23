-- Migration: Add previous_arrears and penalties columns to tax_declarations
-- Purpose: Store arrears and penalties data from CSV imports for proper tracking
-- Date: 2026-01-19

-- +goose Up
-- Add previous_arrears column (JSONB for Money type)
ALTER TABLE tax.tax_declarations
ADD COLUMN IF NOT EXISTS previous_arrears JSONB DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb;

-- Add penalties column (JSONB for Money type)
ALTER TABLE tax.tax_declarations
ADD COLUMN IF NOT EXISTS penalties JSONB DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb;

-- Add comments for documentation
COMMENT ON COLUMN tax.tax_declarations.previous_arrears IS 'Outstanding arrears from previous tax years (Money type: {amount, currency})';
COMMENT ON COLUMN tax.tax_declarations.penalties IS 'Late payment penalties applied (Money type: {amount, currency})';

-- +goose Down
ALTER TABLE tax.tax_declarations DROP COLUMN IF EXISTS previous_arrears;
ALTER TABLE tax.tax_declarations DROP COLUMN IF EXISTS penalties;

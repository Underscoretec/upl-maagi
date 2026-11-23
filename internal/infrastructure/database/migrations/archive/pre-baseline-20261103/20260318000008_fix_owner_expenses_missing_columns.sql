-- +goose Up
-- Migration: Add missing columns to owner.owner_expenses
-- Purpose: The Go domain model (OwnerExpense embeds domain.Entity) references
--          columns updated_by, property_address, invoice_reference, and notes
--          that were never created by earlier migrations. GORM generates SELECT
--          queries that include these columns, causing "column does not exist"
--          errors that poison the RLS transaction and break PDF generation.
-- Date: 2026-03-18

ALTER TABLE owner.owner_expenses
ADD COLUMN IF NOT EXISTS updated_by UUID,
ADD COLUMN IF NOT EXISTS property_address TEXT DEFAULT '',
ADD COLUMN IF NOT EXISTS invoice_reference VARCHAR(255) DEFAULT '',
ADD COLUMN IF NOT EXISTS notes TEXT DEFAULT '';

COMMENT ON COLUMN owner.owner_expenses.updated_by IS 'UUID of user who last updated this expense';
COMMENT ON COLUMN owner.owner_expenses.property_address IS 'Denormalised property address for display';
COMMENT ON COLUMN owner.owner_expenses.invoice_reference IS 'External invoice reference number';
COMMENT ON COLUMN owner.owner_expenses.notes IS 'Free-text notes about this expense';

-- +goose Down

ALTER TABLE owner.owner_expenses
DROP COLUMN IF EXISTS notes,
DROP COLUMN IF EXISTS invoice_reference,
DROP COLUMN IF EXISTS property_address,
DROP COLUMN IF EXISTS updated_by;

-- Migration: Add property linking to tax_declarations table
-- Purpose: Link tax declarations directly to properties for better tracking and auto-linking during import
-- Date: 2026-01-18

-- +goose Up

-- Add property_code column if it doesn't exist (for storing the imported code before linking)
ALTER TABLE tax.tax_declarations
ADD COLUMN IF NOT EXISTS property_code VARCHAR(50);

-- Add index on property_id if not exists
CREATE INDEX IF NOT EXISTS idx_tax_declarations_property_id
ON tax.tax_declarations(property_id);

-- Add index on property_code for faster lookups during import
CREATE INDEX IF NOT EXISTS idx_tax_declarations_property_code
ON tax.tax_declarations(property_code);

-- Add foreign key constraint to property.properties table
-- Using DO block to handle case where constraint already exists
-- +goose StatementBegin
DO $$
BEGIN
    -- Check if the constraint doesn't already exist
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.table_constraints
        WHERE constraint_name = 'fk_tax_declarations_property'
        AND table_schema = 'tax'
        AND table_name = 'tax_declarations'
    ) THEN
        -- Add foreign key constraint (ON DELETE SET NULL to preserve declaration if property is deleted)
        ALTER TABLE tax.tax_declarations
        ADD CONSTRAINT fk_tax_declarations_property
        FOREIGN KEY (property_id)
        REFERENCES property.properties(id)
        ON DELETE SET NULL;
    END IF;
END $$;
-- +goose StatementEnd

-- Add comments
COMMENT ON COLUMN tax.tax_declarations.property_id IS 'Link to the property this tax declaration is for';
COMMENT ON COLUMN tax.tax_declarations.property_code IS 'Property code from import, used for auto-linking to properties';

-- +goose Down

-- Remove foreign key constraint
ALTER TABLE tax.tax_declarations
DROP CONSTRAINT IF EXISTS fk_tax_declarations_property;

-- Remove indexes
DROP INDEX IF EXISTS tax.idx_tax_declarations_property_id;
DROP INDEX IF EXISTS tax.idx_tax_declarations_property_code;

-- Remove property_code column
ALTER TABLE tax.tax_declarations
DROP COLUMN IF EXISTS property_code;

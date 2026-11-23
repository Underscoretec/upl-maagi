-- +goose Up
-- +goose StatementBegin
-- Migration: Add company renter support
-- Purpose: Allow renters to be companies/legal entities, not just individuals
-- Date: 2025-12-20

-- Add new columns for company renter support
ALTER TABLE rental.renters
ADD COLUMN IF NOT EXISTS renter_type VARCHAR(20) DEFAULT 'individual' NOT NULL,
ADD COLUMN IF NOT EXISTS company_name VARCHAR(255),
ADD COLUMN IF NOT EXISTS registration_number VARCHAR(100),
ADD COLUMN IF NOT EXISTS contact_person_name VARCHAR(255);

-- Update constraint: first_name/last_name nullable for companies
-- First drop the NOT NULL constraints
ALTER TABLE rental.renters
ALTER COLUMN first_name DROP NOT NULL,
ALTER COLUMN last_name DROP NOT NULL;

-- Ensure existing records have non-null first_name and last_name
-- Set empty string as fallback for any NULL values (should not happen but be safe)
UPDATE rental.renters
SET first_name = COALESCE(first_name, ''),
    last_name = COALESCE(last_name, '')
WHERE renter_type = 'individual' AND (first_name IS NULL OR last_name IS NULL);

-- NOTE: We are NOT adding a check constraint because:
-- 1. It causes issues with GORM's insert order (columns inserted before defaults applied)
-- 2. Validation is handled in the application layer (domain entity and import processor)
-- 3. The application enforces: individuals must have first_name+last_name, companies must have company_name

-- Add indexes for company lookups
CREATE INDEX IF NOT EXISTS idx_renters_company_name ON rental.renters(company_name) WHERE company_name IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_renters_renter_type ON rental.renters(renter_type);

-- Add comments for documentation
COMMENT ON COLUMN rental.renters.renter_type IS 'Type of renter: individual, company, association, or government';
COMMENT ON COLUMN rental.renters.company_name IS 'Legal or trading name (required for non-individual types)';
COMMENT ON COLUMN rental.renters.registration_number IS 'Company registration number (NINEA in Senegal)';
COMMENT ON COLUMN rental.renters.contact_person_name IS 'Name of person to ask for when calling the company';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the check constraint first
ALTER TABLE rental.renters
DROP CONSTRAINT IF EXISTS chk_renter_type_fields;

-- Restore NOT NULL constraints on first_name and last_name
-- Note: This will fail if there are company renters with NULL names
ALTER TABLE rental.renters
ALTER COLUMN first_name SET NOT NULL,
ALTER COLUMN last_name SET NOT NULL;

-- Drop indexes
DROP INDEX IF EXISTS rental.idx_renters_company_name;
DROP INDEX IF EXISTS rental.idx_renters_renter_type;

-- Remove the new columns
ALTER TABLE rental.renters
DROP COLUMN IF EXISTS renter_type,
DROP COLUMN IF EXISTS company_name,
DROP COLUMN IF EXISTS registration_number,
DROP COLUMN IF EXISTS contact_person_name;

-- +goose StatementEnd

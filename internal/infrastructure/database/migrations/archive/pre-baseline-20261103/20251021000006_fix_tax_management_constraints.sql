-- +goose Up
-- Migration: Fix tax management preference constraints
-- Purpose: Update constraints to use simplified values (owner, agency, exempt)
-- Date: 2025-10-21

-- Drop the old constraint on owners table
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_tax_management_preference_check;

-- Update existing owner records to use new values FIRST
UPDATE owner.owners SET tax_management_preference = 'owner' WHERE tax_management_preference IN ('owner_managed', 'self_managed');
UPDATE owner.owners SET tax_management_preference = 'agency' WHERE tax_management_preference = 'agency_managed';

-- Add new constraint with updated values AFTER data is fixed
ALTER TABLE owner.owners ADD CONSTRAINT owners_tax_management_preference_check
CHECK (tax_management_preference IN ('owner', 'agency', 'exempt'));

-- +goose Down
-- Rollback: Restore old constraint values
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_tax_management_preference_check;

ALTER TABLE owner.owners ADD CONSTRAINT owners_tax_management_preference_check
CHECK (tax_management_preference IN ('owner_managed', 'agency_managed', 'self_managed'));

-- Migration: Add joint_tenancy owner type
-- Purpose: Support joint tenancy (indivision) ownership structure for succession and co-ownership scenarios
-- Date: 2025-12-12

-- +goose Up
-- Drop and recreate the CHECK constraint to include joint_tenancy
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;

ALTER TABLE owner.owners ADD CONSTRAINT owners_owner_type_check
    CHECK (owner_type IN ('individual', 'company', 'trust', 'partnership', 'joint_tenancy'));

-- Add comment explaining the new type
COMMENT ON COLUMN owner.owners.owner_type IS 'Type of owner: individual, company, trust, partnership, or joint_tenancy (indivision for succession/co-ownership)';

-- +goose Down
-- Revert to original constraint (only if no joint_tenancy records exist)
-- Note: This will fail if there are any joint_tenancy records
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_owner_type_check;

ALTER TABLE owner.owners ADD CONSTRAINT owners_owner_type_check
    CHECK (owner_type IN ('individual', 'company', 'trust', 'partnership'));

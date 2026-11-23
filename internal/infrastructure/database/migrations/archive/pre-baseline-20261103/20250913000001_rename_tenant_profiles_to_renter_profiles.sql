-- +goose Up
-- +goose StatementBegin
-- Migration: Rename tenant_profiles to renter_profiles
-- Purpose: Clarify terminology between tenant (organization) and renter (end user)
-- Date: 2025-09-13

-- Step 1: Rename the main table
ALTER TABLE rental.tenant_profiles RENAME TO renter_profiles;

-- Step 2: Update foreign key references in related tables
ALTER TABLE rental.leases RENAME COLUMN tenant_profile_id TO renter_profile_id;

-- Step 3: Update index names to match new table name
ALTER INDEX IF EXISTS idx_tenant_profiles_tenant RENAME TO idx_renter_profiles_tenant;
ALTER INDEX IF EXISTS idx_tenant_profiles_email RENAME TO idx_renter_profiles_email;  
ALTER INDEX IF EXISTS idx_tenant_profiles_status RENAME TO idx_renter_profiles_status;

-- Step 4: Update lease table index to reflect new column name
DROP INDEX IF EXISTS idx_leases_tenant_profile;
CREATE INDEX idx_leases_renter_profile ON rental.leases(renter_profile_id);

-- Step 5: Add prospect_id column to support prospect-to-renter linking (will be constrained in later migration)
ALTER TABLE rental.renter_profiles 
ADD COLUMN prospect_id UUID;

-- Step 6: Add user_id column to link with user management module
ALTER TABLE rental.renter_profiles 
ADD COLUMN user_id UUID NOT NULL DEFAULT gen_random_uuid(); -- Temporary default, will be updated

-- Step 7: Add verification and rental-specific fields
ALTER TABLE rental.renter_profiles 
ADD COLUMN verification_status VARCHAR(50) DEFAULT 'pending' CHECK (verification_status IN ('pending', 'verified', 'rejected')),
ADD COLUMN move_in_date DATE,
ADD COLUMN lease_preferences JSONB DEFAULT '{}',
ADD COLUMN documents JSONB DEFAULT '[]';

-- Step 8: Add index for new columns
CREATE INDEX idx_renter_profiles_prospect ON rental.renter_profiles(prospect_id) WHERE prospect_id IS NOT NULL;
CREATE INDEX idx_renter_profiles_user ON rental.renter_profiles(user_id);
CREATE INDEX idx_renter_profiles_verification ON rental.renter_profiles(verification_status);

-- Step 9: Add comments for documentation
COMMENT ON TABLE rental.renter_profiles IS 'Renter profiles - end users who rent properties (renamed from tenant_profiles for clarity)';
COMMENT ON COLUMN rental.renter_profiles.prospect_id IS 'Link to prospect workflow if renter came through prospect system';
COMMENT ON COLUMN rental.renter_profiles.user_id IS 'Link to user management system for authentication and roles';
COMMENT ON COLUMN rental.renter_profiles.verification_status IS 'Status of renter verification process';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Restore original tenant_profiles structure

-- Remove new columns
ALTER TABLE rental.renter_profiles 
DROP COLUMN IF EXISTS prospect_id,
DROP COLUMN IF EXISTS user_id,
DROP COLUMN IF EXISTS verification_status,
DROP COLUMN IF EXISTS move_in_date,
DROP COLUMN IF EXISTS lease_preferences,
DROP COLUMN IF EXISTS documents;

-- Remove new indexes
DROP INDEX IF EXISTS idx_renter_profiles_prospect;
DROP INDEX IF EXISTS idx_renter_profiles_user;
DROP INDEX IF EXISTS idx_renter_profiles_verification;

-- Restore lease table column name
ALTER TABLE rental.leases RENAME COLUMN renter_profile_id TO tenant_profile_id;

-- Restore lease index
DROP INDEX IF EXISTS idx_leases_renter_profile;
CREATE INDEX idx_leases_tenant_profile ON rental.leases(tenant_profile_id);

-- Restore index names
ALTER INDEX IF EXISTS idx_renter_profiles_tenant RENAME TO idx_tenant_profiles_tenant;
ALTER INDEX IF EXISTS idx_renter_profiles_email RENAME TO idx_tenant_profiles_email;
ALTER INDEX IF EXISTS idx_renter_profiles_status RENAME TO idx_tenant_profiles_status;

-- Restore table name
ALTER TABLE rental.renter_profiles RENAME TO rental.tenant_profiles;

-- +goose StatementEnd
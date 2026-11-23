-- +goose Up
-- +goose StatementBegin
-- Migration: Rename renter_profiles to renters
-- Purpose: Simplify entity naming following REST conventions
-- Part of: Renter terminology & architecture refactor
-- Date: 2025-12-17

-- Step 1: Rename the main table
ALTER TABLE rental.renter_profiles RENAME TO renters;

-- Step 2: Drop duplicate tenant_user_id column (user_id serves same purpose)
ALTER TABLE rental.renters DROP COLUMN IF EXISTS tenant_user_id;

-- Step 3: Rename tenant_references column to references
-- Note: Using jsonb column rename
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = 'rental'
               AND table_name = 'renters'
               AND column_name = 'tenant_references') THEN
        ALTER TABLE rental.renters RENAME COLUMN tenant_references TO renter_references;
    END IF;
END $$;

-- Step 4: Update indexes to reflect new table name
-- Drop old indexes first
DROP INDEX IF EXISTS rental.idx_renter_profiles_tenant;
DROP INDEX IF EXISTS rental.idx_renter_profiles_email;
DROP INDEX IF EXISTS rental.idx_renter_profiles_status;
DROP INDEX IF EXISTS rental.idx_renter_profiles_prospect;
DROP INDEX IF EXISTS rental.idx_renter_profiles_user;
DROP INDEX IF EXISTS rental.idx_renter_profiles_verification;
DROP INDEX IF EXISTS rental.idx_renter_profiles_tenant_user;

-- Create new indexes with proper names
CREATE INDEX IF NOT EXISTS idx_renters_tenant ON rental.renters(tenant_id);
CREATE INDEX IF NOT EXISTS idx_renters_email ON rental.renters(email);
CREATE INDEX IF NOT EXISTS idx_renters_status ON rental.renters(status);
CREATE INDEX IF NOT EXISTS idx_renters_prospect ON rental.renters(prospect_id) WHERE prospect_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_renters_user ON rental.renters(user_id);
CREATE INDEX IF NOT EXISTS idx_renters_verification ON rental.renters(verification_status);

-- Step 5: Add unique constraint on (user_id, tenant_id) to prevent duplicate renters
ALTER TABLE rental.renters
    ADD CONSTRAINT uq_renters_user_tenant UNIQUE (user_id, tenant_id);

-- Step 6: Update table comments
COMMENT ON TABLE rental.renters IS 'Renters - end users who rent properties (simplified from renter_profiles)';
COMMENT ON COLUMN rental.renters.user_id IS 'Link to user management system for authentication and roles';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Restore renter_profiles structure

-- Drop new unique constraint
ALTER TABLE rental.renters DROP CONSTRAINT IF EXISTS uq_renters_user_tenant;

-- Drop new indexes
DROP INDEX IF EXISTS rental.idx_renters_tenant;
DROP INDEX IF EXISTS rental.idx_renters_email;
DROP INDEX IF EXISTS rental.idx_renters_status;
DROP INDEX IF EXISTS rental.idx_renters_prospect;
DROP INDEX IF EXISTS rental.idx_renters_user;
DROP INDEX IF EXISTS rental.idx_renters_verification;

-- Rename references column back
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM information_schema.columns
               WHERE table_schema = 'rental'
               AND table_name = 'renters'
               AND column_name = 'renter_references') THEN
        ALTER TABLE rental.renters RENAME COLUMN renter_references TO tenant_references;
    END IF;
END $$;

-- Add back tenant_user_id column
ALTER TABLE rental.renters ADD COLUMN IF NOT EXISTS tenant_user_id UUID;
UPDATE rental.renters SET tenant_user_id = user_id WHERE tenant_user_id IS NULL;
ALTER TABLE rental.renters ALTER COLUMN tenant_user_id SET NOT NULL;

-- Recreate old indexes
CREATE INDEX IF NOT EXISTS idx_renter_profiles_tenant ON rental.renters(tenant_id);
CREATE INDEX IF NOT EXISTS idx_renter_profiles_email ON rental.renters(email);
CREATE INDEX IF NOT EXISTS idx_renter_profiles_status ON rental.renters(status);
CREATE INDEX IF NOT EXISTS idx_renter_profiles_prospect ON rental.renters(prospect_id) WHERE prospect_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_renter_profiles_user ON rental.renters(user_id);
CREATE INDEX IF NOT EXISTS idx_renter_profiles_verification ON rental.renters(verification_status);
CREATE INDEX IF NOT EXISTS idx_renter_profiles_tenant_user ON rental.renters(tenant_user_id);

-- Rename table back
ALTER TABLE rental.renters RENAME TO renter_profiles;

-- +goose StatementEnd

-- Migration: Make magic_links tenant_id nullable for new agency signups
-- Purpose: Allow magic links without a tenant for new agency signup flow
-- Date: 2025-10-05

-- +goose Up
-- Make tenant_id nullable to support new agency signups where tenant doesn't exist yet
ALTER TABLE user_management.magic_links
    ALTER COLUMN tenant_id DROP NOT NULL;

-- Drop and recreate foreign key constraint to allow NULL values
ALTER TABLE user_management.magic_links
    DROP CONSTRAINT IF EXISTS fk_magic_links_tenant;

-- Recreate foreign key constraint (PostgreSQL FK allows NULL by default)
ALTER TABLE user_management.magic_links
    ADD CONSTRAINT fk_magic_links_tenant
    FOREIGN KEY (tenant_id)
    REFERENCES tenant.organizations(id)
    ON DELETE CASCADE;

-- Update comment to reflect new behavior
COMMENT ON COLUMN user_management.magic_links.tenant_id IS 'Tenant ID for multi-tenant isolation (nullable for new agency signups)';

-- +goose Down
-- Drop and recreate foreign key constraint
ALTER TABLE user_management.magic_links
    DROP CONSTRAINT IF EXISTS fk_magic_links_tenant;

-- Revert tenant_id to NOT NULL (this will fail if there are null values)
ALTER TABLE user_management.magic_links
    ALTER COLUMN tenant_id SET NOT NULL;

-- Recreate foreign key constraint with NOT NULL column
ALTER TABLE user_management.magic_links
    ADD CONSTRAINT fk_magic_links_tenant
    FOREIGN KEY (tenant_id)
    REFERENCES tenant.organizations(id)
    ON DELETE CASCADE;

-- Revert comment
COMMENT ON COLUMN user_management.magic_links.tenant_id IS 'Tenant ID for multi-tenant isolation';

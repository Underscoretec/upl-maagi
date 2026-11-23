-- +goose Up
-- +goose StatementBegin
-- Migration: Add missing columns to owner.property_owners table
-- Purpose: Fix schema mismatch causing statement generation failures
-- Date: 2025-10-21
--
-- The property_owners table was missing tenant_id and other Entity fields
-- that are required by the domain model and repository queries.

-- Add tenant_id column for multi-tenancy support
ALTER TABLE owner.property_owners
ADD COLUMN IF NOT EXISTS tenant_id UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

-- Add updated_by column for audit trail (part of Entity)
ALTER TABLE owner.property_owners
ADD COLUMN IF NOT EXISTS updated_by UUID;

-- Add is_active column to replace boolean Active field from domain model
-- Note: The migration initially had is_primary but domain model uses Active (is_active)
ALTER TABLE owner.property_owners
ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT TRUE;

-- Add version column for optimistic locking (part of Entity)
ALTER TABLE owner.property_owners
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0;

-- Create index on tenant_id for efficient multi-tenant queries
CREATE INDEX IF NOT EXISTS idx_property_owners_tenant_id ON owner.property_owners(tenant_id);

-- Create compound index for common query pattern (tenant + owner + active status)
CREATE INDEX IF NOT EXISTS idx_property_owners_tenant_owner_active
ON owner.property_owners(tenant_id, owner_id, is_active)
WHERE is_active = TRUE;

-- Add descriptive comment
COMMENT ON COLUMN owner.property_owners.tenant_id IS 'Tenant ID for multi-tenancy isolation (part of Entity)';
COMMENT ON COLUMN owner.property_owners.is_active IS 'Whether this ownership relationship is currently active';
COMMENT ON COLUMN owner.property_owners.version IS 'Version number for optimistic locking (part of Entity)';
COMMENT ON COLUMN owner.property_owners.updated_by IS 'User ID who last updated this record (part of Entity)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove added columns and indexes
DROP INDEX IF EXISTS owner.idx_property_owners_tenant_owner_active;
DROP INDEX IF EXISTS owner.idx_property_owners_tenant_id;

ALTER TABLE owner.property_owners DROP COLUMN IF EXISTS version;
ALTER TABLE owner.property_owners DROP COLUMN IF EXISTS is_active;
ALTER TABLE owner.property_owners DROP COLUMN IF EXISTS updated_by;
ALTER TABLE owner.property_owners DROP COLUMN IF EXISTS tenant_id;
-- +goose StatementEnd

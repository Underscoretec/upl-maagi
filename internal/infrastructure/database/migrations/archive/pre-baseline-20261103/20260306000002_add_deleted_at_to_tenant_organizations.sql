-- +goose Up
-- Migration: Add deleted_at column to tenant.organizations for GORM soft-delete support
-- Purpose: Enables proper soft-delete via GORM's DeletedAt type. When a tenant is
--          deactivated, deleted_at is set alongside status='inactive'. GORM automatically
--          filters out soft-deleted records from all queries.
-- Date: 2026-03-06

ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS idx_organizations_deleted_at
ON tenant.organizations(deleted_at);

-- Backfill: set deleted_at for existing inactive tenants
UPDATE tenant.organizations
SET deleted_at = updated_at
WHERE status = 'inactive' AND deleted_at IS NULL;

-- +goose Down
DROP INDEX IF EXISTS tenant.idx_organizations_deleted_at;
ALTER TABLE tenant.organizations DROP COLUMN IF EXISTS deleted_at;

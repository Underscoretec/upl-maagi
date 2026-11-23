-- +goose Up
-- +goose StatementBegin
-- Migration: Update organizations status check constraint to include onboarding and trial statuses
-- Purpose: Align database constraint with Go domain model TenantStatus enum
-- Date: 2025-09-28

-- Drop the existing constraint
ALTER TABLE tenant.organizations
DROP CONSTRAINT IF EXISTS organizations_status_check;

-- Add updated constraint with all domain model status values
ALTER TABLE tenant.organizations
ADD CONSTRAINT organizations_status_check
CHECK (status IN ('active', 'inactive', 'suspended', 'onboarding', 'trial'));

-- Add comment to explain the status values
COMMENT ON COLUMN tenant.organizations.status IS 'Tenant status: active, inactive, suspended, onboarding, trial';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop the updated constraint
ALTER TABLE tenant.organizations
DROP CONSTRAINT IF EXISTS organizations_status_check;

-- Restore original constraint (only active, inactive, suspended)
ALTER TABLE tenant.organizations
ADD CONSTRAINT organizations_status_check
CHECK (status IN ('active', 'inactive', 'suspended'));
-- +goose StatementEnd
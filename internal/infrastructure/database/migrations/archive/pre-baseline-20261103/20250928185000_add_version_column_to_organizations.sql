-- +goose Up
-- +goose StatementBegin
-- Migration: Add version column to organizations table
-- Purpose: Add optimistic locking version column for tenant organizations
-- Date: 2025-09-28

-- Add version column to organizations table
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS version INTEGER DEFAULT 0;

-- Add comment to explain the version field
COMMENT ON COLUMN tenant.organizations.version IS 'Optimistic locking version for concurrent updates';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop version column
ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS version;
-- +goose StatementEnd
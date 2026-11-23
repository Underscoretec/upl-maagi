-- +goose Up
-- +goose StatementBegin
-- Migration: Add domain column to organizations table
-- Purpose: Support custom domain functionality for tenants
-- Date: 2025-09-28

-- Add domain column as optional (nullable)
ALTER TABLE tenant.organizations
ADD COLUMN IF NOT EXISTS domain VARCHAR(255);

-- Add unique constraint on domain when it's not null
-- This allows multiple NULL values but ensures unique non-null domains
CREATE UNIQUE INDEX IF NOT EXISTS idx_organizations_domain_unique
ON tenant.organizations(domain)
WHERE domain IS NOT NULL;

-- Add index for domain lookups
CREATE INDEX IF NOT EXISTS idx_organizations_domain
ON tenant.organizations(domain);

-- Add comment to explain the domain field
COMMENT ON COLUMN tenant.organizations.domain IS 'Optional custom domain for tenant (e.g., subdomain.maagi.com or custom.com)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop indexes first
DROP INDEX IF EXISTS tenant.idx_organizations_domain;
DROP INDEX IF EXISTS tenant.idx_organizations_domain_unique;

-- Drop domain column
ALTER TABLE tenant.organizations
DROP COLUMN IF EXISTS domain;
-- +goose StatementEnd
-- +goose Up
-- Migration: Replace unique constraints on slug and domain with partial indexes
-- Purpose: The plain UNIQUE constraint on slug (and domain) includes soft-deleted rows,
--          preventing recreation of a tenant with the same name/domain after deletion.
--          Partial unique indexes with WHERE deleted_at IS NULL allow reuse of slugs
--          and domains from soft-deleted tenants.
-- Date: 2026-03-06

-- Drop the original unique constraint on slug (created by initial migration)
-- GORM also creates idx_organizations_slug from the uniqueIndex tag, drop that too
ALTER TABLE tenant.organizations DROP CONSTRAINT IF EXISTS organizations_slug_key;
DROP INDEX IF EXISTS tenant.idx_organizations_slug;

-- Create partial unique index on slug excluding soft-deleted rows
CREATE UNIQUE INDEX IF NOT EXISTS idx_organizations_slug_unique
ON tenant.organizations(slug)
WHERE deleted_at IS NULL;

-- Replace the domain unique index to also exclude soft-deleted rows
DROP INDEX IF EXISTS tenant.idx_organizations_domain_unique;

CREATE UNIQUE INDEX IF NOT EXISTS idx_organizations_domain_unique
ON tenant.organizations(domain)
WHERE domain IS NOT NULL AND deleted_at IS NULL;

-- +goose Down
-- Restore original constraints
DROP INDEX IF EXISTS tenant.idx_organizations_slug_unique;
DROP INDEX IF EXISTS tenant.idx_organizations_domain_unique;

-- Restore plain unique constraint on slug
ALTER TABLE tenant.organizations ADD CONSTRAINT organizations_slug_key UNIQUE (slug);

-- Restore domain partial index (original version without deleted_at filter)
CREATE UNIQUE INDEX IF NOT EXISTS idx_organizations_domain_unique
ON tenant.organizations(domain)
WHERE domain IS NOT NULL;

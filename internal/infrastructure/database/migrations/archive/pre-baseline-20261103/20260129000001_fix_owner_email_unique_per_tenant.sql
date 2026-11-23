-- +goose Up
-- Migration: Remove global unique constraint on owner email
-- Purpose: Allow different owners to share the same email (e.g., individual + their SCI company)
-- Date: 2026-01-29

-- Drop known global unique indexes/constraints on email
DROP INDEX IF EXISTS owner.idx_owners_email;
DROP INDEX IF EXISTS owner.uni_owners_email;
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS uni_owners_email;
ALTER TABLE owner.owners DROP CONSTRAINT IF EXISTS owners_email_key;

-- Add a non-unique index for email lookups (performance only)
CREATE INDEX IF NOT EXISTS idx_owners_email_tenant
ON owner.owners(email, tenant_id);

-- +goose Down
DROP INDEX IF EXISTS owner.idx_owners_email_tenant;

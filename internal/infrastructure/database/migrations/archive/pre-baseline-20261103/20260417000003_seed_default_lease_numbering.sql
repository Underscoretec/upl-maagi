-- +goose Up
-- Migration: Seed default lease numbering scheme for all existing tenants
-- Purpose: Makes the default scheme visible in the settings UI so tenants
--          can see and modify it. The system works without this row — the
--          Go code falls back to DefaultLeaseNumberingScheme() if no row exists.
-- Date: 2026-04-17

INSERT INTO tenant.lease_numbering_schemes (tenant_id, template, prefix, seq_reset_mode, seq_padding, created_by)
SELECT id, 'LSE-{YYYY}{MM}{DD}-{RAND}', 'LSE', 'yearly', 4, id
FROM tenant.organizations
WHERE id NOT IN (
    SELECT tenant_id FROM tenant.lease_numbering_schemes WHERE replaced_at IS NULL
);

-- +goose Down
DELETE FROM tenant.lease_numbering_schemes
WHERE template = 'LSE-{YYYY}{MM}{DD}-{RAND}'
  AND replaced_at IS NULL;

-- +goose Up
-- Migration: Re-seed the well-known non-login system user (domain.SystemUserID) in identity.users.
-- Purpose: background processes stamp SystemUserID as created_by (the owner-statement schedule
--   provisioner, system postings, the import drain loop). The original seed
--   (20261025191605_seed_system_user.sql) was archived with the pre-baseline migrations, and the
--   baseline carries schema only, so a database built from the baseline has no such user: every
--   FK-constrained insert fails 23503 (seen as messaging.tenant_schedules violating
--   fk_tenant_schedules_created_by, so no owner-statement schedule is ever provisioned).
-- Date: 2026-11-22
--
-- Non-login by construction: status 'inactive' and an unusable password_hash ('!' is never a valid
-- bcrypt hash). Belongs to the system tenant. Idempotent (guards the PK and the email/tenant unique
-- index); a no-op where the user already exists (e.g. production, which ran the original seed).
INSERT INTO identity.users (
    id, tenant_id, email, password_hash, first_name, last_name, status, preferred_language
)
SELECT
    '00000000-0000-0000-0000-0000000000f1',
    '00000000-0000-0000-0000-000000000001',
    'system@maagi.internal',
    '!',
    'System',
    'Account',
    'inactive',
    'en'
WHERE EXISTS (SELECT 1 FROM tenant.organizations WHERE id = '00000000-0000-0000-0000-000000000001')
  AND NOT EXISTS (
    SELECT 1 FROM identity.users
    WHERE id = '00000000-0000-0000-0000-0000000000f1'
       OR (email = 'system@maagi.internal' AND tenant_id = '00000000-0000-0000-0000-000000000001')
);

-- +goose Down
SELECT 1;

-- Migration: Correct the demo-company Agency Administrator's role assignment.
-- Purpose: admin@maagi-demo.com is the MAAGI Demo Company Agency Administrator, but
--   long-standing demo-seed drift left its primary_role_id pointing at a system_admin
--   role (ui_profile=admin_dashboard) and gave it a stray system_admin membership, so
--   it logs into the platform-admin UI instead of the agency dashboard. This repoints
--   the primary role to the demo tenant's agency_admin role and drops the system_admin
--   grant. Pre-existing on dev/staging/prod (migration-seeded); fresh envs never had it
--   (the demo tenant is not seeded post-baseline), so this is a no-op there.
-- Date: 2026-11-05
--
-- This is the FIRST post-baseline migration. It is pure DML (idempotent, no DDL),
-- migration_role-runnable (writes only within the identity schema; migration_role is
-- BYPASSRLS so the FORCE-RLS identity tables are writable without a tenant context),
-- and a no-op on any env where the row is already correct or absent.

-- +goose Up
-- +goose StatementBegin
-- 1. Repoint the primary role to the demo tenant's own agency_admin role.
UPDATE identity.users u
SET primary_role_id = ar.id,
    updated_at = now()
FROM identity.roles ar
WHERE u.email = 'admin@maagi-demo.com'
  AND ar.tenant_id = u.tenant_id
  AND ar.slug = 'agency_admin'
  AND u.primary_role_id IS DISTINCT FROM ar.id;
-- +goose StatementEnd

-- +goose StatementBegin
-- 2. Remove the stray system_admin membership from the demo agency admin.
DELETE FROM identity.user_roles ur
USING identity.users u, identity.roles r
WHERE ur.user_id = u.id
  AND ur.role_id = r.id
  AND u.email = 'admin@maagi-demo.com'
  AND r.slug = 'system_admin';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Irreversible data correction: re-introducing the system_admin primary role / grant
-- would restore the very bug this fixes, so Down is intentionally a no-op.
SELECT 1;
-- +goose StatementEnd

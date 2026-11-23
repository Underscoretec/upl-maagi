-- Migration: rename the `tenant` role slug to `renter` (plans/RBAC S4.7-A)
-- Purpose: The slug `tenant` is reserved for the tenant ORGANISATION; the renter portal role must be
--   `renter` (matrix §Renter vs Tenant). Renames the role in the DB-first catalog (new tenants), the
--   default-assignment reference, and existing tenant roles. ui_profile stays renter_portal, so portal
--   routing is unaffected; Casbin re-seeds from role_permissions (keyed by role_id), so grants/assignments
--   survive. YAML templates + the registration valid-roles list are updated in the same S4.7-A change.
-- Date: 2026-10-27
--
-- Existing-role rename is COLLISION-SAFE: UNIQUE(tenant_id, slug) means a tenant that already has a
-- `renter` role (e.g. a legacy custom one) cannot also be renamed into one — those are skipped (left on
-- `tenant`) and reconciled separately. migration_role-runnable (owns user_management + config).
-- NOTE: the frontend (separate maagi-ui repo) must accept the `renter` role slug — tracked as an S4.8
-- follow-up; renter_portal (ui_profile) is unchanged so portal routing keeps working.

-- +goose Up
UPDATE config.role_template_roles SET slug = 'renter', name = 'Renter'
WHERE slug = 'tenant';

UPDATE config.role_template_assignments SET role_slug = 'renter'
WHERE role_slug = 'tenant';

UPDATE user_management.roles r SET slug = 'renter'
WHERE r.slug = 'tenant'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.tenant_id IS NOT DISTINCT FROM r.tenant_id AND r2.slug = 'renter'
  );

-- +goose Down
UPDATE user_management.roles r SET slug = 'tenant'
WHERE r.slug = 'renter'
  AND NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.tenant_id IS NOT DISTINCT FROM r.tenant_id AND r2.slug = 'tenant'
  );

UPDATE config.role_template_assignments SET role_slug = 'tenant'
WHERE role_slug = 'renter';

UPDATE config.role_template_roles SET slug = 'tenant', name = 'Tenant'
WHERE slug = 'renter' AND name = 'Renter';

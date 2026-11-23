-- Migration: fold in the durable parts of fix/rbac-quick-wins (plans/RBAC S4.6)
-- Purpose: Bring the DURABLE RBAC quick-wins onto the plans/RBAC branch, superseding that branch's
--   interim per-tenant role_permissions backfill (replaced by the DB-first catalog) and its
--   enterprise-only YAML grant edits (the Prof/Starter gap-close is S4.7, matrix-driven). Two durable
--   pieces land here:
--     1. The owners/renters/leases CRUD permission SLUGS in the global catalog (first-class resources
--        that didn't exist before: owners had only owners:approve; renters/leases only *:own). No
--        leases:delete (termination is a lifecycle action, not a hard delete). category uses the S1
--        curated module codes directly (owners/renters/leases) since S1's curation already ran.
--     2. The compliance_officer ui_profile correction (admin_dashboard -> agency_dashboard): a
--        tenant-level CO belongs on the agency dashboard, not the platform admin UI. Applied to the
--        role-template catalog (new tenants) AND existing tenant roles.
-- Date: 2026-10-27
--
-- Idempotent (NOT EXISTS / guarded UPDATEs); migration_role-runnable (owns user_management + config).
-- Route guards (POST /owners, lease create/update, renter create/update/delete) ship in the same S4.6
-- change as code (owner_routes.go / rental_routes.go), not here.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
SELECT v.name, v.slug, v.description, v.category, 'tenant', NULL
FROM (VALUES
    ('View Owners',   'owners:read',    'View owner records',                       'owners'),
    ('Create Owners', 'owners:create',  'Add owner records (portfolio onboarding)', 'owners'),
    ('Edit Owners',   'owners:write',   'Edit owner records',                       'owners'),
    ('Delete Owners', 'owners:delete',  'Delete owner records',                     'owners'),
    ('View Renters',  'renters:read',   'View renter records',                      'renters'),
    ('Create Renters','renters:create', 'Add renter records',                       'renters'),
    ('Edit Renters',  'renters:write',  'Edit renter records',                      'renters'),
    ('Delete Renters','renters:delete', 'Delete renter records',                    'renters'),
    ('View Leases',   'leases:read',    'View lease records',                       'leases'),
    ('Create Leases', 'leases:create',  'Create lease records',                     'leases'),
    ('Edit Leases',   'leases:write',   'Edit lease records',                       'leases')
) AS v(name, slug, description, category)
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.permissions p WHERE p.slug = v.slug
);

-- compliance_officer belongs on the agency dashboard (template + existing tenants).
UPDATE config.role_template_roles SET ui_profile = 'agency_dashboard'
WHERE slug = 'compliance_officer' AND ui_profile = 'admin_dashboard';

UPDATE user_management.roles SET ui_profile = 'agency_dashboard'
WHERE slug = 'compliance_officer' AND ui_profile = 'admin_dashboard';

-- +goose Down
UPDATE user_management.roles SET ui_profile = 'admin_dashboard'
WHERE slug = 'compliance_officer' AND ui_profile = 'agency_dashboard';

UPDATE config.role_template_roles SET ui_profile = 'admin_dashboard'
WHERE slug = 'compliance_officer' AND ui_profile = 'agency_dashboard';

DELETE FROM user_management.permissions
WHERE tenant_id IS NULL AND slug IN (
    'owners:read','owners:create','owners:write','owners:delete',
    'renters:read','renters:create','renters:write','renters:delete',
    'leases:read','leases:create','leases:write'
);

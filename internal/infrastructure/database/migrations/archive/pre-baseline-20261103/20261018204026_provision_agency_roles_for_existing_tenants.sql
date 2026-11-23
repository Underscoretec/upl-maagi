-- Migration: Provision the new agency roles for existing tenants
-- Purpose: Completes the financial access-matrix rollout
--   (docs/proposals/agency/financial-access-matrix.md). Four agency roles were
--   added to the enterprise role template (configs/roles/real-estate-enterprise.yaml)
--   so NEW tenants get them via RoleTemplateService.ProvisionRoles, but existing
--   tenants never received the role ROWS:
--     - collections_agent  — 0 tenants had it
--     - agency_staff       — 0 tenants had it
--     - property_manager   — only the demo tenant had it
--     - legal_manager      — only the demo tenant had it
--   Because the role rows were missing, the earlier grant migrations
--   (20261018134219, 20261018150347) that target these slugs were silent no-ops
--   for ~86 of 87 tenants (the JOIN on roles.slug matched nothing). This migration
--   creates the rows for every existing tenant AND grants each role its full
--   template permission set, so an existing-tenant role is identical to what a new
--   tenant provisions from YAML.
-- Date: 2026-10-18
--
-- Idempotent: role creation guarded by NOT EXISTS on (tenant_id, slug); grants use
-- ON CONFLICT (role_id, permission_id) DO NOTHING, so re-granting the demo tenant's
-- pre-existing rows is a no-op. Cross-tenant writes require BYPASSRLS — satisfied by
-- migration_role (staging/prod) and the superuser (dev/CI). Purely additive: no user
-- is assigned to these roles here; a slug absent from the catalog is simply skipped.
-- Column shape mirrors 20251012000002_add_missing_agency_roles.sql.

-- +goose Up
-- +goose StatementBegin

-- 1. Create the four new agency role rows for every tenant that is missing them.
--    DISTINCT ON (tenant_id) collapses each tenant's existing roles to one driver row.

-- Property Manager (La Direction / Operations) — portfolio oversight, view-only financial.
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, category, ui_profile, organization_level, created_at, updated_at, created_by, updated_by)
SELECT DISTINCT ON (tenant_id)
    gen_random_uuid(), tenant_id,
    'Property Manager', 'property_manager',
    'Manages a property portfolio; view-only financial for own properties',
    false, 'agency', 'agency_dashboard', 5, NOW(), NOW(), tenant_id, tenant_id
FROM user_management.roles roles
WHERE tenant_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.slug = 'property_manager' AND r2.tenant_id = roles.tenant_id
  );

-- Legal Manager (Le service Juridique) — legal + arrears case management.
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, category, ui_profile, organization_level, created_at, updated_at, created_by, updated_by)
SELECT DISTINCT ON (tenant_id)
    gen_random_uuid(), tenant_id,
    'Legal Manager', 'legal_manager',
    'Legal and arrears case management (service juridique)',
    false, 'agency', 'agency_dashboard', 4, NOW(), NOW(), tenant_id, tenant_id
FROM user_management.roles roles
WHERE tenant_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.slug = 'legal_manager' AND r2.tenant_id = roles.tenant_id
  );

-- Collections Agent (Le service comptabilité) — renter collections + arrears cases.
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, category, ui_profile, organization_level, created_at, updated_at, created_by, updated_by)
SELECT DISTINCT ON (tenant_id)
    gen_random_uuid(), tenant_id,
    'Collections Agent', 'collections_agent',
    'Works renter collections and arrears cases',
    false, 'agency', 'financial_dashboard', 6, NOW(), NOW(), tenant_id, tenant_id
FROM user_management.roles roles
WHERE tenant_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.slug = 'collections_agent' AND r2.tenant_id = roles.tenant_id
  );

-- Agency Staff — baseline internal employee (no specialized function, no financial).
INSERT INTO user_management.roles (id, tenant_id, name, slug, description, is_system_role, category, ui_profile, organization_level, created_at, updated_at, created_by, updated_by)
SELECT DISTINCT ON (tenant_id)
    gen_random_uuid(), tenant_id,
    'Agency Staff', 'agency_staff',
    'Baseline internal staff access (no specialized function)',
    false, 'agency', 'agency_dashboard', 8, NOW(), NOW(), tenant_id, tenant_id
FROM user_management.roles roles
WHERE tenant_id IS NOT NULL
  AND NOT EXISTS (
    SELECT 1 FROM user_management.roles r2
    WHERE r2.slug = 'agency_staff' AND r2.tenant_id = roles.tenant_id
  );

-- 2. Grant each role its full template permission set (matches configs/roles/real-estate-enterprise.yaml).
--    The JOIN matches every tenant's copy of the role; ON CONFLICT no-ops the demo tenant's existing grants.

-- property_manager
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN (
    'properties:read', 'properties:write:assigned',
    'financial:view', 'collections:view', 'financial:read',
    'notifications:*', 'reports:read:own', 'tasks:read', 'tasks:write'
)
WHERE r.slug = 'property_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- legal_manager
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN (
    'agency_financials:view', 'financial_control:view', 'tax:view',
    'financial:read', 'financial:audit',
    'notifications:*', 'reports:read:own', 'tasks:read', 'tasks:write'
)
WHERE r.slug = 'legal_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- collections_agent
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN (
    'financial:view', 'collections:view', 'reconciliation:manage',
    'agency_financials:view', 'financial:read',
    'notifications:*', 'tasks:read', 'tasks:write'
)
WHERE r.slug = 'collections_agent'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- agency_staff (baseline only — no financial access)
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN (
    'properties:read', 'notifications:*', 'reports:read:own', 'tasks:read', 'tasks:write'
)
WHERE r.slug = 'agency_staff'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove the role_permissions first (FK), then the role rows. This drops the demo
-- tenant's rows too; they are re-provisioned from YAML for new tenants and can be
-- re-created by re-running Up. Scoped to the four slugs this migration provisions.
DELETE FROM user_management.role_permissions
WHERE role_id IN (
    SELECT id FROM user_management.roles
    WHERE slug IN ('property_manager', 'legal_manager', 'collections_agent', 'agency_staff')
);

DELETE FROM user_management.roles
WHERE slug IN ('property_manager', 'legal_manager', 'collections_agent', 'agency_staff');

-- +goose StatementEnd

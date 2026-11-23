-- Migration: reconcile existing tenants to the role-template catalog (plans/RBAC S4.8)
-- Purpose: Existing tenants were provisioned before the S4.6/S4.7 catalog changes, so their live
--   user_management.{roles,role_permissions} are missing (a) the roles newly added to their plan
--   (property_manager / agency_staff / collections_agent / accountant) and (b) the owners/renters/leases
--   CRUD grants. This projects the catalog onto existing tenants — functionally identical to re-running
--   ProvisionRoles for every tenant (same slug->permission_id resolution via the global permission
--   catalog), but as idempotent SQL. Casbin re-seeds from role_permissions on next startup, so
--   enforcement picks up the new grants. See docs/implementation/subscription-plans-rbac/S4-role-template-catalog-design.md (S4.8).
-- Date: 2026-10-27
--
-- Idempotent (NOT EXISTS guards) → safe to re-run; reconciles on every deploy and no-ops once applied.
-- migration_role-runnable (owns user_management; bypasses RLS so it writes across tenants with explicit
-- tenant_id). Created roles are template-provisioned (is_custom=false). Permission slugs absent from the
-- global catalog are skipped — exactly as ProvisionRoles skips an unresolved slug. Forward-only: a data
-- projection can't be cleanly reversed (reconciled rows are indistinguishable from originally-provisioned
-- ones), so Down is a no-op.

-- +goose Up
-- (1) Create missing role INSTANCES for existing tenants from their plan's catalog.
INSERT INTO user_management.roles
    (id, tenant_id, name, slug, description, is_system_role, category, ui_profile,
     organization_level, department, metadata, is_custom, created_at, updated_at)
SELECT uuid_generate_v4(), o.id, rtr.name, rtr.slug, rtr.description, rtr.is_system_role,
       rtr.category, rtr.ui_profile, rtr.organization_level, rtr.department, rtr.metadata, false, now(), now()
FROM tenant.organizations o
JOIN config.role_template_catalog c ON c.template_type = 'real-estate' AND c.plan_type = o.plan_code
JOIN config.role_template_roles rtr ON rtr.catalog_id = c.id
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.roles r2 WHERE r2.tenant_id = o.id AND r2.slug = rtr.slug
);

-- (2) Add missing role_permission GRANTS to existing tenant roles from the catalog.
INSERT INTO user_management.role_permissions (id, role_id, permission_id, granted_at)
SELECT uuid_generate_v4(), r.id, p.id, now()
FROM user_management.roles r
JOIN tenant.organizations o ON o.id = r.tenant_id
JOIN config.role_template_catalog c ON c.template_type = 'real-estate' AND c.plan_type = o.plan_code
JOIN config.role_template_roles rtr ON rtr.catalog_id = c.id AND rtr.slug = r.slug
JOIN config.role_template_role_permissions rtrp ON rtrp.role_template_role_id = rtr.id
JOIN user_management.permissions p ON p.slug = rtrp.permission_slug AND p.tenant_id IS NULL
WHERE NOT EXISTS (
    SELECT 1 FROM user_management.role_permissions rp2 WHERE rp2.role_id = r.id AND rp2.permission_id = p.id
);

-- +goose Down
-- No-op: a catalog->tenant data projection cannot be cleanly reversed (reconciled rows are
-- indistinguishable from originally-provisioned ones). Roll back the catalog content migrations instead.
SELECT 1;

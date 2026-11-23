-- Migration: Seed financial:view permission + backfill finance-capable agency roles
-- Purpose: Home Overview (Phase 1) introduces a dedicated financial:view permission to
--   gate the agency-wide financial-cycle block, instead of the broad financial:read.
--   Permissions are authoritative in the DB (Casbin reads role_permissions via
--   app.list_role_permissions), so seed the global catalog row and backfill existing
--   tenants' finance-capable AGENCY roles. New tenants receive it via the YAML role
--   templates (configs/roles/*.yaml) at provisioning.
-- Date: 2026-09-28
--
-- Idempotent: ON CONFLICT DO NOTHING on the global permission catalog (unique slug)
-- and role_permissions (unique role_id,permission_id). No SECURITY DEFINER objects.
-- NULL-tenant (global) permission insert requires BYPASSRLS — satisfied by
-- migration_role (staging/prod) and superuser (dev/CI).
--
-- Scope note: financial:view is granted ONLY to agency finance-capable roles. External
-- roles (property_owner, tenant, vendor) are intentionally excluded so they cannot see
-- agency-wide financials on the Overview. Roles that already hold financial:* / *:*
-- also satisfy financial:view via wildcard, but are backfilled here for an explicit,
-- catalog-accurate grant. See docs/proposals/agency/home-and-leasing/permission-matrix.md §4.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('View Financials', 'financial:view', 'View agency-wide financial KPIs / dashboards (rent collection, overdue, reconciliation)', 'financial_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

-- Backfill every tenant's finance-capable agency roles.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'financial:view'
WHERE r.slug IN (
  'agency_owner',
  'agency_admin',
  'agency_manager',
  'office_manager',
  'finance_manager',
  'accountant'
)
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (
  SELECT id FROM user_management.permissions WHERE slug = 'financial:view'
);
DELETE FROM user_management.permissions
WHERE slug = 'financial:view';

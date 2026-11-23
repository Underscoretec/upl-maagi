-- Migration: Seed tasks:read + tasks:write permissions + backfill agency work-managing roles
-- Purpose: Home Phase 4 introduces the net-new `tasks` module (editable work items
--   powering My Work). Gate its HTTP surface with dedicated tasks:read (GET) /
--   tasks:write (POST/PATCH) permissions, following the financial:view precedent
--   (migration 20260928201938_seed_financial_view_permission.sql). Permissions are
--   authoritative in the DB (Casbin reads role_permissions via
--   app.list_role_permissions), so seed the global catalog rows and backfill
--   existing tenants' agency roles that manage day-to-day work. New tenants
--   receive them via the YAML role templates (configs/roles/*.yaml) at
--   provisioning.
-- Date: 2026-09-29
--
-- Idempotent: ON CONFLICT DO NOTHING on the global permission catalog (unique slug)
-- and role_permissions (unique role_id,permission_id). No SECURITY DEFINER objects.
-- NULL-tenant (global) permission insert requires BYPASSRLS — satisfied by
-- migration_role (staging/prod) and superuser (dev/CI).
--
-- Scope note: granted ONLY to agency staff roles that manage work — agency_owner,
-- agency_admin, agency_manager, property_agent, leasing_agent, maintenance_coordinator.
-- External roles (property_owner, tenant, vendor) are intentionally excluded — tasks
-- are an internal agency work-tracking surface, not portal-facing. Roles that already
-- hold tasks:* / *:* also satisfy tasks:read/write via wildcard, but are backfilled
-- here for an explicit, catalog-accurate grant (same posture as financial:view).

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('View Tasks', 'tasks:read', 'View work items (tasks) in My Work / task lists', 'task_management', 'tenant', NULL),
  ('Manage Tasks', 'tasks:write', 'Create, assign, and transition work items (tasks)', 'task_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN ('tasks:read', 'tasks:write')
WHERE r.slug IN (
  'agency_owner',
  'agency_admin',
  'agency_manager',
  'property_agent',
  'leasing_agent',
  'maintenance_coordinator'
)
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (
  SELECT id FROM user_management.permissions WHERE slug IN ('tasks:read', 'tasks:write')
);
DELETE FROM user_management.permissions
WHERE slug IN ('tasks:read', 'tasks:write');

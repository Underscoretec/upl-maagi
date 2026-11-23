-- Migration: Add move:configure permission + grants
-- Purpose: Increment 2c of the Move-ins/Move-outs operations workspace — the
--   configurable inspection template editor (docs/architecture/move-in-move-out-architecture.md
--   §10.3). Configuring the AGENCY-WIDE inspection template (rooms/items checklist,
--   condition scale, meters) is an administration action, distinct from running an
--   individual handover (move:manage). This permission gates the editor endpoints
--   (GET/PUT/DELETE /move-events/inspection-template/override) so handover operators
--   (property_manager, leasing_agent, maintenance_coordinator) can run inspections
--   but NOT reconfigure the template. Granted to the admin tier only:
--   agency_manager, office_manager, agency_admin, agency_owner.
-- Date: 2026-10-22
--
-- Idempotent: ON CONFLICT DO NOTHING on the global permission catalog (unique slug)
-- and role_permissions. No DDL. NULL-tenant (global) permission insert + cross-tenant
-- grants require BYPASSRLS — satisfied by migration_role (staging/prod) and the
-- superuser (dev/CI). Purely additive; a grant no-ops where a role is absent.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('Configure Move-in/Move-out template', 'move:configure', 'Configure the agency-wide move-in/move-out inspection template (checklist, condition scale, meters)', 'property_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'move:configure'
WHERE r.slug IN ('agency_manager', 'office_manager', 'agency_admin', 'agency_owner')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (SELECT id FROM user_management.permissions WHERE slug = 'move:configure');

DELETE FROM user_management.permissions WHERE slug = 'move:configure';

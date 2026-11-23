-- Migration: Add move:view / move:manage permissions + grants
-- Purpose: Increment 2 of the Move-ins/Move-outs operations workspace
--   (docs/proposals/agency/move-ins-move-outs-operations-workspace.md). The handover
--   workspace (schedule/run move-ins & move-outs, condition reports, meters, keys)
--   needs read + write permissions. Granted to the roles that run handovers:
--   property_manager, leasing_agent, maintenance_coordinator, agency_manager,
--   office_manager (+ agency_admin/agency_owner, which already hold *:*, granted
--   explicitly for matrix clarity). Renter-portal checklists keep their own
--   /renters/me endpoints and are unaffected.
-- Date: 2026-10-19
--
-- Idempotent: ON CONFLICT DO NOTHING on the global permission catalog (unique slug)
-- and role_permissions. No DDL. NULL-tenant (global) permission insert + cross-tenant
-- grants require BYPASSRLS — satisfied by migration_role (staging/prod) and the
-- superuser (dev/CI). Purely additive; a grant no-ops where a role is absent.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('View Move-ins/Move-outs', 'move:view', 'View the move-in/move-out handover workspace', 'property_management', 'tenant', NULL),
  ('Manage Move-ins/Move-outs', 'move:manage', 'Schedule and run move-in/move-out handovers (inspections, meters, keys)', 'property_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN ('move:view', 'move:manage')
WHERE r.slug IN ('property_manager', 'leasing_agent', 'maintenance_coordinator', 'agency_manager', 'office_manager', 'agency_admin', 'agency_owner')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (SELECT id FROM user_management.permissions WHERE slug IN ('move:view', 'move:manage'));

DELETE FROM user_management.permissions WHERE slug IN ('move:view', 'move:manage');

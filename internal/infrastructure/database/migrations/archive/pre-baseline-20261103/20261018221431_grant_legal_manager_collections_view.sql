-- Migration: Grant collections:view to legal_manager
-- Purpose: Increment 5 of docs/proposals/agency/financial-access-matrix.md. The
--   legal_manager role (Le service Juridique) is defined as "legal and arrears case
--   management", but its grants omitted collections:view — the permission that gates
--   the Arrears (Impayés) queue (financial_routes.go SetupArrearsRoutes). So the role
--   named for arrears work could not open the Arrears screen. Grant collections:view so
--   legal_manager can access Collections/Arrears (view), matching its purpose and the
--   AGIRE org mapping (service juridique works arrears/litigation cases).
-- Date: 2026-10-18
--
-- Idempotent + collision-safe (ON CONFLICT DO NOTHING). No DDL. Cross-tenant grants
-- require BYPASSRLS — satisfied by migration_role (staging/prod) and the superuser
-- (dev/CI). Matches the YAML template grant (configs/roles/real-estate-enterprise.yaml).

-- +goose Up
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'collections:view'
WHERE r.slug = 'legal_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE role_id IN (SELECT id FROM user_management.roles WHERE slug = 'legal_manager')
  AND permission_id IN (SELECT id FROM user_management.permissions WHERE slug = 'collections:view');

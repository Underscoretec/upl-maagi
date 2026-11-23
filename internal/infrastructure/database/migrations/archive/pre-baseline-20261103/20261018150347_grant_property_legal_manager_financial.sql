-- Migration: Grant financial access-matrix permissions to property_manager & legal_manager
-- Purpose: Increment 3 of docs/proposals/agency/financial-access-matrix.md. These two
--   roles exist in the DB but were absent from the YAML templates, so they held no
--   financial grants. Grant per the approved matrix / AGIRE org mapping:
--     property_manager (La Direction/Operations) → view-only Control Center + Collections
--       + billing docs (financial:view, collections:view, financial:read).
--     legal_manager (Le service Juridique) → Statements/Ledger/Tax view + audit
--       (agency_financials:view, financial_control:view, tax:view, financial:read,
--        financial:audit).
--   The new roles collections_agent + agency_staff are defined in configs/roles/*.yaml
--   for new tenants; creating those role ROWS for existing tenants is a separate
--   per-tenant provisioning backfill (see BACKLOG).
-- Date: 2026-10-18
--
-- Idempotent + collision-safe (ON CONFLICT DO NOTHING). No DDL. Cross-tenant grants
-- require BYPASSRLS — satisfied by migration_role (staging/prod) and the superuser
-- (dev/CI). A slug absent from the catalog simply isn't granted (JOIN no-op).

-- +goose Up
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN ('financial:view', 'collections:view', 'financial:read')
WHERE r.slug = 'property_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN ('agency_financials:view', 'financial_control:view', 'tax:view', 'financial:read', 'financial:audit')
WHERE r.slug = 'legal_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE role_id IN (SELECT id FROM user_management.roles WHERE slug = 'property_manager')
  AND permission_id IN (SELECT id FROM user_management.permissions WHERE slug IN ('financial:view', 'collections:view', 'financial:read'));

DELETE FROM user_management.role_permissions
WHERE role_id IN (SELECT id FROM user_management.roles WHERE slug = 'legal_manager')
  AND permission_id IN (SELECT id FROM user_management.permissions WHERE slug IN ('agency_financials:view', 'financial_control:view', 'tax:view', 'financial:read', 'financial:audit'));

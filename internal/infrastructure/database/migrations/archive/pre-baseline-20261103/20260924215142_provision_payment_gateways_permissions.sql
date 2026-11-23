-- Migration: Provision payment_gateways permissions into existing tenants
-- Purpose: #969 added payment_gateways grants to the role TEMPLATES
--   (configs/roles/*.yaml), but role→permission rows are materialized into the DB
--   only by RoleTemplateService.ProvisionRoles at tenant creation — so existing
--   tenants never received them, and no agency admin can manage mobile-money
--   gateways. The DB is the authoritative source for authorization (Casbin reads
--   role_permissions via app.list_role_permissions), so seed the rows directly.
-- Date: 2026-09-24
--
-- Idempotent: ON CONFLICT DO NOTHING on both the global permission catalog
-- (unique slug) and role_permissions (unique role_id,permission_id). Adds no
-- SECURITY DEFINER objects. NULL-tenant (global) permission inserts require
-- BYPASSRLS — satisfied by migration_role (staging/prod) and the superuser
-- (dev/CI). Mirrors the YAML template grants: owner/admin get payment_gateways:*,
-- finance_manager gets payment_gateways:read.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('Manage Payment Gateways', 'payment_gateways:*', 'Configure and enable/disable tenant payment gateway credentials', 'financial_management', 'tenant', NULL),
  ('View Payment Gateways', 'payment_gateways:read', 'View tenant payment gateway configuration (secrets masked)', 'financial_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

-- Full management for every tenant's agency_owner + agency_admin roles.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'payment_gateways:*'
WHERE r.slug IN ('agency_owner', 'agency_admin')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Read-only for every tenant's finance_manager role.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'payment_gateways:read'
WHERE r.slug = 'finance_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (
  SELECT id FROM user_management.permissions WHERE slug IN ('payment_gateways:*', 'payment_gateways:read')
);
DELETE FROM user_management.permissions
WHERE slug IN ('payment_gateways:*', 'payment_gateways:read');

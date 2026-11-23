-- Migration: Extend the agency financial access matrix (grants for existing roles)
-- Purpose: Phase-1 of docs/proposals/agency/financial-access-matrix.md — grant the
--   financial-visibility slugs to the roles the approved matrix says should hold them,
--   on top of 20261016174858_provision_agency_financial_visibility_permissions.sql.
--   Decisions applied (matrix v0.3):
--     B. Statements (agency_financials:view) → accountant, agency_manager, office_manager (view).
--     A2. Payment Center → agency_manager gets disbursements:prepare + :approve now
--         (owner-escalation/amount-limit routing is a later capability).
--     Tax → new dedicated tax:view slug, granted to the finance/leadership roles
--         (the tax route gate itself lands in a follow-up increment).
--   The DB is authoritative for authorization (Casbin reads role_permissions via
--   app.list_role_permissions). Mirrors the YAML template grants (configs/roles/*.yaml).
-- Date: 2026-10-18
--
-- Idempotent: ON CONFLICT DO NOTHING on the global permission catalog (unique slug)
-- and role_permissions (unique role_id, permission_id). No DDL, no SECURITY DEFINER.
-- NULL-tenant (global) permission inserts require BYPASSRLS — satisfied by
-- migration_role (staging/prod) and the superuser (dev/CI). Purely additive; the
-- new roles (collections_agent, agent, property_manager, legal_manager) and the
-- route-gate alignment land in later increments.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('View Tax', 'tax:view', 'View the tax dashboard, declarations and tax documents', 'financial_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

-- Statements (agency_financials:view) — accountant, agency_manager, office_manager (view).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'agency_financials:view'
WHERE r.slug IN ('accountant', 'agency_manager', 'office_manager')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Payment Center (A2) — agency_manager prepares AND approves now (amount-limit +
-- owner escalation enforced by a later capability).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug IN ('disbursements:prepare', 'disbursements:approve')
WHERE r.slug = 'agency_manager'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Tax (tax:view) — leadership + finance roles. (compliance_officer/legal_manager
-- tax-legal access is granted when those role templates are defined.)
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'tax:view'
WHERE r.slug IN ('agency_owner', 'agency_admin', 'finance_manager', 'accountant', 'agency_manager', 'office_manager')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE role_id IN (SELECT id FROM user_management.roles WHERE slug IN ('accountant', 'agency_manager', 'office_manager'))
  AND permission_id IN (SELECT id FROM user_management.permissions WHERE slug = 'agency_financials:view');

DELETE FROM user_management.role_permissions
WHERE role_id IN (SELECT id FROM user_management.roles WHERE slug = 'agency_manager')
  AND permission_id IN (SELECT id FROM user_management.permissions WHERE slug IN ('disbursements:prepare', 'disbursements:approve'));

DELETE FROM user_management.role_permissions
WHERE permission_id IN (SELECT id FROM user_management.permissions WHERE slug = 'tax:view');

DELETE FROM user_management.permissions WHERE slug = 'tax:view';

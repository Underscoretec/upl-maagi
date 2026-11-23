-- Migration: Provision agency financial-visibility permissions into existing tenants
-- Purpose: Phase-1 dashboard-positioning groundwork — seed the Casbin grants that
--   gate the Insights (agency performance) surface and the finance
--   control/collections/reconciliation/close/disbursement operations, per the
--   dashboard-positioning review's visibility matrix
--   (docs/proposals/agency/dashboard-positioning-and-financial-operations-review.md).
--   Role→permission rows are materialized into the DB only by
--   RoleTemplateService.ProvisionRoles at tenant creation, so existing tenants need
--   a direct backfill. The DB is authoritative for authorization (Casbin reads
--   role_permissions via app.list_role_permissions). Mirrors the YAML template grants.
-- Date: 2026-10-16
--
-- Idempotent: ON CONFLICT DO NOTHING on both the global permission catalog (unique
-- slug) and role_permissions (unique role_id, permission_id). Adds no SECURITY
-- DEFINER objects and no DDL. NULL-tenant (global) permission inserts require
-- BYPASSRLS — satisfied by migration_role (staging/prod) and the superuser (dev/CI).
-- agency_owner/agency_admin already hold *:* (wildcard) but are granted explicitly
-- here for grep-ability and matcher independence.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('View Agency Financial Performance', 'agency_financials:view', 'View agency-wide financial performance / Insights (earned revenue, margin, trends)', 'financial_management', 'tenant', NULL),
  ('View Financial Control Center', 'financial_control:view', 'View the monthly financial control center (cycle progress, exceptions)', 'financial_management', 'tenant', NULL),
  ('View Collections', 'collections:view', 'View incoming collections (encaissements)', 'financial_management', 'tenant', NULL),
  ('Manage Reconciliation', 'reconciliation:manage', 'Match and reconcile incoming payments against external transactions', 'financial_management', 'tenant', NULL),
  ('Manage Financial Close', 'financial_close:manage', 'Run and validate month-end financial close', 'financial_management', 'tenant', NULL),
  ('Prepare Disbursements', 'disbursements:prepare', 'Prepare owner/vendor outgoing-payment batches', 'financial_management', 'tenant', NULL),
  ('Approve Disbursements', 'disbursements:approve', 'Approve owner/vendor outgoing-payment batches (maker-checker)', 'financial_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

-- Leadership — full financial visibility incl. Insights, close, and approvals.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p
  ON p.slug IN ('agency_financials:view', 'financial_control:view', 'collections:view',
                'reconciliation:manage', 'financial_close:manage',
                'disbursements:prepare', 'disbursements:approve')
WHERE r.slug IN ('agency_owner', 'agency_admin', 'finance_manager')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Accountant — operational finance (no Insights / close / approve).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p
  ON p.slug IN ('financial_control:view', 'collections:view', 'reconciliation:manage', 'disbursements:prepare')
WHERE r.slug = 'accountant'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Operational managers — view-only (control center + collections); NOT Insights/approve.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p
  ON p.slug IN ('financial_control:view', 'collections:view')
WHERE r.slug IN ('agency_manager', 'office_manager')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (
  SELECT id FROM user_management.permissions
  WHERE slug IN ('agency_financials:view', 'financial_control:view', 'collections:view',
                 'reconciliation:manage', 'financial_close:manage',
                 'disbursements:prepare', 'disbursements:approve')
);
DELETE FROM user_management.permissions
WHERE slug IN ('agency_financials:view', 'financial_control:view', 'collections:view',
               'reconciliation:manage', 'financial_close:manage',
               'disbursements:prepare', 'disbursements:approve');

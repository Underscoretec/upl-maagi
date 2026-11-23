-- Migration: Add collections:manage permission + grants
-- Purpose: Increment 2 of the payment-promises feature
--   (docs/proposals/agency/arrears-case-management-payment-promises.md, decision P2).
--   Recording/editing/resolving payment promises (and future collections case
--   writes) needs a dedicated write permission distinct from the read-only
--   collections:view. Create collections:manage and grant it to the roles that
--   work collections cases: collections_agent, legal_manager, finance_manager,
--   accountant, agency_manager (+ agency_admin/agency_owner, which already hold
--   *:* — granted explicitly for matrix clarity, mirroring the tax:view grant).
--   property_manager stays VIEW-ONLY (excluded) per the matrix.
--   Also backfills accountant's collections:view (the enterprise YAML template
--   grants it, but existing-tenant accountant rows were missing it) so manage is
--   coherent with view.
-- Date: 2026-10-19
--
-- Idempotent: ON CONFLICT DO NOTHING on the global permission catalog (unique
-- slug) and role_permissions (unique role_id, permission_id). No DDL. NULL-tenant
-- (global) permission insert + cross-tenant grants require BYPASSRLS — satisfied
-- by migration_role (staging/prod) and the superuser (dev/CI). Purely additive.

-- +goose Up
INSERT INTO user_management.permissions (name, slug, description, category, scope, tenant_id)
VALUES
  ('Manage Collections', 'collections:manage', 'Record and resolve collections cases (payment promises, follow-ups)', 'financial_management', 'tenant', NULL)
ON CONFLICT (slug) DO NOTHING;

-- collections:manage → collections case workers + finance/leadership.
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'collections:manage'
WHERE r.slug IN ('collections_agent', 'legal_manager', 'finance_manager', 'accountant', 'agency_manager', 'agency_admin', 'agency_owner')
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- Coherence backfill: accountant should read Collections too (YAML template grants
-- it; existing-tenant rows missed it).
INSERT INTO user_management.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM user_management.roles r
JOIN user_management.permissions p ON p.slug = 'collections:view'
WHERE r.slug = 'accountant'
ON CONFLICT (role_id, permission_id) DO NOTHING;

-- +goose Down
DELETE FROM user_management.role_permissions
WHERE permission_id IN (SELECT id FROM user_management.permissions WHERE slug = 'collections:manage');

DELETE FROM user_management.permissions WHERE slug = 'collections:manage';

-- Note: the accountant collections:view backfill is intentionally NOT reversed —
-- it aligns existing tenants with the YAML template and removing it would re-break
-- read access for accountants who should have had it.

-- Migration: Curate permissions.category into a clean module set (plans/RBAC S1)
-- Purpose: Step S1 of docs/implementation/subscription-plans-rbac/IMPLEMENTATION-PLAN-AND-TRACKER.md.
--   Proposal B (docs/proposals/user/subscription-plans-and-plan-scoped-roles.md) derives the per-plan
--   permission ceiling + role availability from permissions.category treated as the module key. Today
--   `category` is 39 overlapping/inconsistent values (financial vs financial_management, property vs
--   properties vs property_management, …). Re-curate it to ~16 clean `module_code`s derived from the
--   permission's RESOURCE (slug prefix) — the reliable grouping (~17 modules; the `*:*` full-access
--   wildcard stays outside the taxonomy). These module codes are the same ones
--   config.plan_modules will toggle per plan (S2/S4).
-- Date: 2026-10-26
--
-- Data-only + reversible: `permissions.category` is descriptive (NOT read by authz enforcement — the
-- authz `category` checks are on ROLE category, not permission category), so re-labelling it changes no
-- access. A backup table captures the pre-curation values for a clean `goose down`. Idempotent;
-- migration_role-runnable (DML on user_management + a backup table in the same schema).

-- +goose Up
-- Snapshot current categories for a clean rollback.
CREATE TABLE IF NOT EXISTS user_management.permissions_category_backup (
    permission_slug varchar PRIMARY KEY,
    old_category    varchar
);
INSERT INTO user_management.permissions_category_backup (permission_slug, old_category)
SELECT slug, category FROM user_management.permissions
ON CONFLICT (permission_slug) DO NOTHING;

-- Re-curate category = module (resource -> module). The `*` wildcard is intentionally not mapped
-- (keeps its current category; it is the full-access grant for agency_owner/admin).
WITH resource_module(resource, module_code) AS (VALUES
    ('properties','properties'), ('property','properties'),
    ('listings','listings'),
    ('prospects','leasing'), ('viewings','leasing'), ('applications','leasing'), ('market_data','leasing'),
    ('leases','leases'), ('lease','leases'),
    ('move','move'),
    ('renters','renters'), ('amenities','renters'),
    ('owners','owners'),
    ('maintenance','maintenance'), ('workorders','maintenance'),
    ('vendors','vendors'),
    ('financial','financial'), ('financial_close','financial'), ('financial_control','financial'),
    ('agency_financials','financial'), ('payments','financial'), ('invoices','financial'),
    ('revenues','financial'), ('expenses','financial'), ('budgets','financial'),
    ('reconciliation','financial'), ('payment_gateways','financial'),
    ('collections','financial'), ('disbursements','financial'), ('commissions','financial'),
    ('tax','tax'),
    ('reports','reporting'), ('reporting','reporting'), ('analytics','reporting'),
    ('dashboards','reporting'), ('forecasting','reporting'),
    ('documents','documents'),
    ('messages','messaging'), ('notifications','messaging'),
    ('tasks','tasks'),
    ('users','identity'), ('roles','identity'), ('role_management','identity'),
    ('user_management','identity'), ('cross_tenant_access','identity'), ('system_users','identity'),
    ('settings','settings'),
    ('system','platform'), ('platform','platform'), ('api','platform'), ('training','platform'),
    ('audit','platform'), ('compliance','platform'), ('tenant','platform'), ('tenants','platform')
)
UPDATE user_management.permissions p
SET category = rm.module_code
FROM resource_module rm
WHERE split_part(p.slug, ':', 1) = rm.resource
  AND p.category IS DISTINCT FROM rm.module_code;

-- +goose Down
UPDATE user_management.permissions p
SET category = b.old_category
FROM user_management.permissions_category_backup b
WHERE p.slug = b.permission_slug
  AND p.category IS DISTINCT FROM b.old_category;

DROP TABLE IF EXISTS user_management.permissions_category_backup;

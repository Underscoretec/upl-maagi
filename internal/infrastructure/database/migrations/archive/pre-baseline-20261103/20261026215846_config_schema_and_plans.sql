-- Migration: config schema + first-class subscription plans (plans/RBAC S2)
-- Purpose: Step S2 of docs/implementation/subscription-plans-rbac/IMPLEMENTATION-PLAN-AND-TRACKER.md.
--   Introduce the `config` schema and make plans first-class: config.plans + config.plan_quotas
--   (flexible caps) + config.plan_modules (per-plan module/capability toggles, keyed by the S1 module
--   codes). Bind the tenant to a plan via tenant.organizations.plan_code. Plan name/description are
--   NOT stored (FE i18n by code). See docs/proposals/user/subscription-plans-and-plan-scoped-roles.md
--   and docs/proposals/architecture/schema-restructuring-and-audit.md (the `config` schema).
-- Date: 2026-10-26
--
-- config.* are GLOBAL reference data (no tenant_id) -> NO per-tenant RLS; SELECT to app_user, writes to
-- migration_role/platform-admin. Idempotent; migration_role-runnable (owns the schemas, has CREATE on db).
--
-- NOTE: the quota numbers and per-plan module enablement below are SENSIBLE DEFAULTS and must be
-- confirmed with product (flagged in the tracker). storage_bytes: starter 5 GiB, professional 50 GiB,
-- enterprise unlimited (NULL). enterprise quotas are NULL = unlimited.

-- +goose Up
CREATE SCHEMA IF NOT EXISTS config;
GRANT USAGE ON SCHEMA config TO app_user;

CREATE TABLE IF NOT EXISTS config.plans (
    code        text PRIMARY KEY,                    -- starter | professional | enterprise
    tier        int  NOT NULL,                       -- ordinal for upgrade/downgrade comparison
    is_active   boolean NOT NULL DEFAULT true,
    features    jsonb NOT NULL DEFAULT '{}'::jsonb,  -- optional feature/pricing summary
    billing_ref text,                                -- optional external billing id
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
    -- no name/description: the UI localizes from `code` via FE i18n keys
);

CREATE TABLE IF NOT EXISTS config.plan_quotas (
    plan_code   text NOT NULL REFERENCES config.plans(code) ON DELETE CASCADE,
    quota_key   text NOT NULL,                       -- users|properties|owners|renters|vendors|custom_roles|storage_bytes|...
    limit_value bigint,                              -- NULL = unlimited
    PRIMARY KEY (plan_code, quota_key)
);

CREATE TABLE IF NOT EXISTS config.plan_modules (
    plan_code   text NOT NULL REFERENCES config.plans(code) ON DELETE CASCADE,
    module_code text NOT NULL,                       -- the S1 curated module codes
    enabled     boolean NOT NULL DEFAULT true,
    PRIMARY KEY (plan_code, module_code)
);

GRANT SELECT ON config.plans, config.plan_quotas, config.plan_modules TO app_user;

-- Seed the three plans (codes normalized: starter/professional/enterprise; basic/pro retired).
INSERT INTO config.plans (code, tier) VALUES
    ('starter', 1), ('professional', 2), ('enterprise', 3)
ON CONFLICT (code) DO NOTHING;

-- Quotas (placeholder defaults — confirm with product). enterprise = NULL (unlimited).
INSERT INTO config.plan_quotas (plan_code, quota_key, limit_value) VALUES
    ('starter','users',10),        ('starter','properties',50),    ('starter','owners',25),
    ('starter','renters',100),     ('starter','vendors',10),       ('starter','custom_roles',0),
    ('starter','storage_bytes',5368709120),
    ('professional','users',50),   ('professional','properties',500), ('professional','owners',200),
    ('professional','renters',1000),('professional','vendors',50),  ('professional','custom_roles',10),
    ('professional','storage_bytes',53687091200),
    ('enterprise','users',NULL),   ('enterprise','properties',NULL),('enterprise','owners',NULL),
    ('enterprise','renters',NULL), ('enterprise','vendors',NULL),   ('enterprise','custom_roles',NULL),
    ('enterprise','storage_bytes',NULL)
ON CONFLICT (plan_code, quota_key) DO NOTHING;

-- Per-plan module enablement (placeholder tiers — confirm with product).
-- enterprise: all; professional: all except insights; starter: core (no move/vendors/tax/insights).
INSERT INTO config.plan_modules (plan_code, module_code, enabled)
SELECT p.code, m.module_code,
    CASE
        WHEN p.code = 'enterprise'   THEN true
        WHEN p.code = 'professional' THEN (m.module_code <> 'insights')
        ELSE (m.module_code NOT IN ('move','vendors','tax','insights'))   -- starter
    END
FROM config.plans p
CROSS JOIN (VALUES
    ('properties'),('listings'),('leasing'),('leases'),('move'),('renters'),('owners'),
    ('maintenance'),('vendors'),('financial'),('tax'),('reporting'),('documents'),('messaging'),
    ('tasks'),('identity'),('settings'),('platform'),('insights')
) AS m(module_code)
ON CONFLICT (plan_code, module_code) DO NOTHING;

-- Bind tenants to a plan. Backfill from the legacy JSONB subscription.plan_id (basic -> starter),
-- default to professional when absent/unknown. The JSONB column stays for billing state (demoted;
-- the app stops reading quotas from it in S3).
ALTER TABLE tenant.organizations ADD COLUMN IF NOT EXISTS plan_code text;

UPDATE tenant.organizations
SET plan_code = CASE lower(coalesce(subscription->>'plan_id',''))
    WHEN 'basic'        THEN 'starter'
    WHEN 'starter'      THEN 'starter'
    WHEN 'pro'          THEN 'professional'
    WHEN 'professional' THEN 'professional'
    WHEN 'enterprise'   THEN 'enterprise'
    ELSE 'professional'
END
WHERE plan_code IS NULL;

ALTER TABLE tenant.organizations ALTER COLUMN plan_code SET DEFAULT 'professional';
ALTER TABLE tenant.organizations ALTER COLUMN plan_code SET NOT NULL;
ALTER TABLE tenant.organizations
    ADD CONSTRAINT fk_organizations_plan_code FOREIGN KEY (plan_code)
    REFERENCES config.plans(code) ON DELETE RESTRICT;

-- +goose Down
ALTER TABLE tenant.organizations DROP CONSTRAINT IF EXISTS fk_organizations_plan_code;
ALTER TABLE tenant.organizations DROP COLUMN IF EXISTS plan_code;
DROP TABLE IF EXISTS config.plan_modules;
DROP TABLE IF EXISTS config.plan_quotas;
DROP TABLE IF EXISTS config.plans;
-- leave the `config` schema in place (other config tables land here later); drop only if empty:
DROP SCHEMA IF EXISTS config;

-- Migration: owner-approved tax funding plans (increment P0.3 step 1)
-- Purpose: docs/proposals/owner/tax/property-tax-management-redesign.md section 4.
--   * tax.funding_plans: one plan per owner and tax mandate (engagement.engagements with
--     engagement_type = 'tax'). The plan itself carries no terms.
--   * tax.funding_plan_versions: every change is a new version, never edited once proposed.
--     Status flow draft -> proposed -> approved -> active -> superseded | terminated, plus
--     rejected and withdrawn. The owner's sign-off records the portal user, the time, the IP
--     address and the exact version. Money is minor units (plan currency), percentages are
--     basis points.
--   * tax:plan_propose permission (draft, propose and withdraw funding plans), granted with
--     tax:manage plus the agency manager, per tenant and in the role-template catalog.
-- Date: 2026-12-19
-- Additive and idempotent, migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.funding_plans (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL,
    owner_id    uuid NOT NULL,
    mandate_id  uuid NOT NULL,
    currency    varchar(3) NOT NULL,
    created_by  uuid NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT funding_plans_owner_mandate_unique UNIQUE (tenant_id, owner_id, mandate_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.funding_plan_versions (
    id                      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id               uuid NOT NULL,
    plan_id                 uuid NOT NULL REFERENCES tax.funding_plans (id) ON DELETE CASCADE,
    version_number          integer NOT NULL CHECK (version_number >= 1),
    status                  varchar(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'proposed', 'approved', 'active', 'superseded', 'terminated', 'rejected', 'withdrawn')),
    frequency               varchar(20) NOT NULL
        CHECK (frequency IN ('monthly', 'quarterly', 'per_installment', 'annual', 'none')),
    amount_method           varchar(30) NOT NULL
        CHECK (amount_method IN ('fixed', 'percent_of_rent', 'spread_estimate', 'spread_assessment')),
    fixed_amount            bigint CHECK (fixed_amount IS NULL OR fixed_amount > 0),
    percent_bps             integer CHECK (percent_bps IS NULL OR (percent_bps > 0 AND percent_bps <= 10000)),
    covers_all_properties   boolean NOT NULL DEFAULT true,
    property_ids            uuid[] NOT NULL DEFAULT '{}',
    effective_from          date NOT NULL,
    effective_to            date,
    cap_per_period          bigint CHECK (cap_per_period IS NULL OR cap_per_period > 0),
    cap_per_fiscal_year     bigint CHECK (cap_per_fiscal_year IS NULL OR cap_per_fiscal_year > 0),
    reserve_ceiling         bigint CHECK (reserve_ceiling IS NULL OR reserve_ceiling > 0),
    shortfall_rule          varchar(20) NOT NULL
        CHECK (shortfall_rule IN ('request_funds', 'carry_forward', 'advance', 'owner_pays')),
    termination_handling    varchar(30) NOT NULL DEFAULT 'release_to_owner'
        CHECK (termination_handling IN ('release_to_owner', 'apply_to_obligations')),
    notes                   text NOT NULL DEFAULT '',
    created_by              uuid NOT NULL,
    created_at              timestamptz NOT NULL DEFAULT now(),
    updated_at              timestamptz NOT NULL DEFAULT now(),
    proposed_by             uuid,
    proposed_at             timestamptz,
    withdrawn_by            uuid,
    withdrawn_at            timestamptz,
    decided_by              uuid,
    decided_at              timestamptz,
    decided_ip              text,
    decision_reason         text NOT NULL DEFAULT '',
    activated_at            timestamptz,
    superseded_at           timestamptz,
    terminated_by           uuid,
    terminated_at           timestamptz,
    termination_reason      text NOT NULL DEFAULT '',
    CONSTRAINT funding_plan_versions_number_unique UNIQUE (plan_id, version_number),
    CONSTRAINT funding_plan_versions_period_check CHECK (effective_to IS NULL OR effective_to >= effective_from),
    CONSTRAINT funding_plan_versions_fixed_check CHECK (amount_method <> 'fixed' OR frequency = 'none' OR fixed_amount IS NOT NULL),
    CONSTRAINT funding_plan_versions_percent_check CHECK (amount_method <> 'percent_of_rent' OR frequency = 'none' OR percent_bps IS NOT NULL),
    CONSTRAINT funding_plan_versions_properties_check CHECK (covers_all_properties OR cardinality(property_ids) > 0)
);
-- +goose StatementEnd

-- +goose StatementBegin
-- One version in negotiation (draft or proposed) and one active version per plan.
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_versions_one_in_negotiation
    ON tax.funding_plan_versions (plan_id) WHERE status IN ('draft', 'proposed');
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_versions_one_active
    ON tax.funding_plan_versions (plan_id) WHERE status = 'active';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS funding_plan_versions_tenant_status
    ON tax.funding_plan_versions (tenant_id, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS funding_plans_owner
    ON tax.funding_plans (tenant_id, owner_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plans ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plans FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.funding_plans;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.funding_plans
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_versions ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_versions FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.funding_plan_versions;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.funding_plan_versions
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.funding_plans, tax.funding_plan_versions TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.funding_plans, tax.funding_plan_versions TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.permissions (name, slug, description, category, scope)
VALUES ('Propose Tax Funding Plans', 'tax:plan_propose',
        'Draft, propose and withdraw owner tax funding plans',
        'tax', 'tenant')
ON CONFLICT (slug) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO identity.role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM identity.roles r
CROSS JOIN identity.permissions p
WHERE r.slug IN ('agency_owner', 'agency_admin', 'finance_manager', 'accountant', 'agency_manager')
  AND p.slug = 'tax:plan_propose'
ON CONFLICT (role_id, permission_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
INSERT INTO config.role_template_role_permissions (role_template_role_id, permission_slug, denied)
SELECT rr.id, 'tax:plan_propose', false
FROM config.role_template_roles rr
WHERE rr.slug IN ('agency_owner', 'agency_admin', 'finance_manager', 'accountant', 'agency_manager')
ON CONFLICT (role_template_role_id, permission_slug) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM config.role_template_role_permissions WHERE permission_slug = 'tax:plan_propose';
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM identity.role_permissions
WHERE permission_id IN (SELECT id FROM identity.permissions WHERE slug = 'tax:plan_propose');
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM identity.permissions WHERE slug = 'tax:plan_propose';
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.funding_plan_versions;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.funding_plans;
-- +goose StatementEnd

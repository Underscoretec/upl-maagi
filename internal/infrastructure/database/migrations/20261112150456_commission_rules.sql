-- Migration: Commission rules — the dedicated, scope + kind commission structure.
-- Purpose: the single source for agency commission resolution. A rule binds a
--   scope (tenant | engagement | property | unit | lease) to a kind
--   (management | renewal) and a computation (percentage | fixed; tiered reserved),
--   with an effective window for grandfathering, time-boxed deals, and legacy
--   snapshots. Resolution is per kind, most-specific scope wins. See
--   docs/proposals/agency/financial/commission-resolution.md.
-- Date: 2026-11-12
-- Additive, idempotent, migration_role-runnable. No consumer reads it yet (Phase 1).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.commission_rules (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id      uuid NOT NULL,
    scope          text NOT NULL CHECK (scope IN ('tenant','engagement','property','unit','lease')),
    scope_id       uuid,                              -- NULL only for scope='tenant'
    kind           text NOT NULL DEFAULT 'management' CHECK (kind IN ('management','renewal')),
    calc_type      text NOT NULL CHECK (calc_type IN ('percentage','fixed','tiered')),
    rate_bp        integer,                           -- basis points when percentage (1000 = 10%)
    amount_json    jsonb,                             -- money when fixed
    tiers_json     jsonb,                             -- brackets when tiered (reserved; unused in v1)
    basis          text NOT NULL DEFAULT 'monthly_rent'
                        CHECK (basis IN ('monthly_rent','annual_rent','per_period','flat')),
    trigger        text NOT NULL DEFAULT 'per_period' CHECK (trigger IN ('per_period','on_renewal')),
    effective_from timestamptz,                       -- NULL = open-ended start
    effective_to   timestamptz,                       -- NULL = open-ended end
    notes          text NOT NULL DEFAULT '',
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    created_by     uuid,
    updated_by     uuid,
    version        integer NOT NULL DEFAULT 0,
    CONSTRAINT commission_rules_tenant_scope_chk
        CHECK ((scope = 'tenant' AND scope_id IS NULL) OR (scope <> 'tenant' AND scope_id IS NOT NULL)),
    CONSTRAINT commission_rules_calc_value_chk
        CHECK ((calc_type = 'percentage' AND rate_bp IS NOT NULL)
            OR (calc_type = 'fixed' AND amount_json IS NOT NULL)
            OR (calc_type = 'tiered' AND tiers_json IS NOT NULL))
);
-- +goose StatementEnd

-- +goose StatementBegin
-- Resolution query shape: WHERE tenant_id = ? AND kind = ? AND <in-effect at asOf>
--   AND scope/scope_id ∈ the lease's scope chain. This index serves it.
CREATE INDEX IF NOT EXISTS idx_commission_rules_resolution
    ON financial.commission_rules (tenant_id, kind, scope, scope_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.commission_rules ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.commission_rules FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.commission_rules;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.commission_rules
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.commission_rules TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.commission_rules TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.commission_rules;
-- +goose StatementEnd

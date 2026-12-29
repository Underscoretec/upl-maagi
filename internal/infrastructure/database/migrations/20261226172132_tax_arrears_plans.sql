-- Migration: arrears payment plans agreed with the tax office (property tax redesign P0.4g).
-- Purpose: a taxpayer's past years' arrears paid on dates and amounts agreed with the tax office (reference, agreement
--   file). The arrears a plan covers leave the catch-up schedule and follow the plan's dates; a plan date is overdue
--   when what was paid towards the arrears since the agreement falls short of what was due by then.
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-26
-- migration_role-runnable (CREATE TABLE in the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_arrears_plans (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    taxpayer_profile_id  uuid NOT NULL REFERENCES tax.property_tax_accounts (id),
    owner_id             uuid NOT NULL,
    reference            text NOT NULL DEFAULT '',
    agreed_on            date NOT NULL,
    total                bigint NOT NULL CHECK (total > 0),
    currency             varchar(3) NOT NULL,
    file_id              uuid,
    notes                text NOT NULL DEFAULT '',
    status               text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
    created_by           uuid,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_arrears_plans_profile ON tax.tax_arrears_plans (tenant_id, taxpayer_profile_id, status)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_arrears_plan_dates (
    id         uuid PRIMARY KEY,
    tenant_id  uuid NOT NULL,
    plan_id    uuid NOT NULL REFERENCES tax.tax_arrears_plans (id) ON DELETE CASCADE,
    due_date   date NOT NULL,
    amount     bigint NOT NULL CHECK (amount > 0),
    CONSTRAINT tax_arrears_plan_dates_once UNIQUE (plan_id, due_date)
)
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_arrears_plans ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_arrears_plans FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_arrears_plans
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_arrears_plans
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_arrears_plans TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_arrears_plans TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_arrears_plan_dates ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_arrears_plan_dates FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_arrears_plan_dates
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_arrears_plan_dates
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_arrears_plan_dates TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_arrears_plan_dates TO app_readonly
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_arrears_plan_dates
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_arrears_plans
-- +goose StatementEnd

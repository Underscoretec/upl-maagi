-- Migration: tax set-asides under owner-approved funding plans (increment P0.3 part B)
--
-- One row per decision of the deduction run, so the run is idempotent per allocation and the dossier can show
-- what was planned, set aside and missed per period:
--   * kind set_aside: the outcome for one allocated rent payment (allocation_id is unique). amount may be 0
--     when the owner's share could not fund the plan; shortfall then carries the gap.
--   * kind missed_period: a month of a fixed-amount plan in which no rent was allocated, recorded when the
--     next allocation arrives (the whole period amount is the gap).
--   * kind release: money released from the plan's reserve back to the owner's available funds (year close
--     or termination); reason says which. ledger_transaction_id is unique, so a release replays safely.
-- Money is minor units of the plan currency. FORCE RLS on tenant_id; grants for app_user and app_readonly.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.funding_plan_set_asides (
    id                    uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id             uuid NOT NULL,
    plan_id               uuid NOT NULL REFERENCES tax.funding_plans (id) ON DELETE CASCADE,
    version_id            uuid NOT NULL REFERENCES tax.funding_plan_versions (id) ON DELETE CASCADE,
    owner_id              uuid NOT NULL,
    kind                  varchar(20) NOT NULL CHECK (kind IN ('set_aside', 'missed_period', 'release')),
    allocation_id         uuid,
    property_id           uuid,
    period_start          date NOT NULL,
    fiscal_year           integer NOT NULL,
    target_increment      bigint NOT NULL DEFAULT 0 CHECK (target_increment >= 0),
    carried_in            bigint NOT NULL DEFAULT 0 CHECK (carried_in >= 0),
    wanted                bigint NOT NULL DEFAULT 0 CHECK (wanted >= 0),
    amount                bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    shortfall             bigint NOT NULL DEFAULT 0 CHECK (shortfall >= 0),
    shortfall_rule        varchar(20) NOT NULL DEFAULT '',
    currency              varchar(3) NOT NULL,
    ledger_transaction_id uuid,
    reason                text NOT NULL DEFAULT '',
    created_at            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT funding_plan_set_asides_allocation_check CHECK (kind <> 'set_aside' OR allocation_id IS NOT NULL)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_set_asides_allocation
    ON tax.funding_plan_set_asides (tenant_id, allocation_id) WHERE allocation_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_set_asides_missed_period
    ON tax.funding_plan_set_asides (tenant_id, version_id, period_start) WHERE kind = 'missed_period';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS funding_plan_set_asides_ledger_transaction
    ON tax.funding_plan_set_asides (tenant_id, ledger_transaction_id) WHERE ledger_transaction_id IS NOT NULL AND kind = 'release';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS funding_plan_set_asides_plan_period
    ON tax.funding_plan_set_asides (tenant_id, plan_id, period_start, created_at);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_set_asides ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.funding_plan_set_asides FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.funding_plan_set_asides;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.funding_plan_set_asides
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.funding_plan_set_asides TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.funding_plan_set_asides TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.funding_plan_set_asides;
-- +goose StatementEnd

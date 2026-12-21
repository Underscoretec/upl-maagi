-- Migration: owner recovery plans
-- Purpose: an owner who owes the agency (expenses above collections) can repay over several
--   disbursements, on instalments set in an agreement. A plan is requested, then approved by the
--   agency owner (financial:advance_approve). Once approved, the instalments not yet due are left
--   out of what the owner owes now: Available = balance + instalments still to come − in progress.
--   A plan ends when its last instalment falls due; cancelling it makes the whole debt due again.
-- Date: 2026-12-09
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.owner_recovery_plans (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL,
    owner_id        uuid NOT NULL,
    currency        text NOT NULL,
    total_amount    bigint NOT NULL CHECK (total_amount > 0),
    -- What the owner owed when the plan was set up (minor units), for the record.
    debt_amount     bigint NOT NULL,
    agreement_ref   text NOT NULL DEFAULT '',
    notes           text NOT NULL DEFAULT '',
    status          text NOT NULL DEFAULT 'requested'
                    CHECK (status IN ('requested', 'approved', 'rejected', 'cancelled')),
    created_by      uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    decided_by      uuid,
    decided_at      timestamptz,
    decision_reason text NOT NULL DEFAULT '',
    cancelled_by    uuid,
    cancelled_at    timestamptz,
    updated_at      timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
-- One open plan per owner is enforced by the service under the owner's lock (an approved plan
-- ends by itself when its last instalment falls due, so a unique index cannot express it).
CREATE INDEX IF NOT EXISTS owner_recovery_plans_owner
    ON financial.owner_recovery_plans (tenant_id, owner_id, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.owner_recovery_plan_instalments (
    tenant_id uuid NOT NULL,
    plan_id   uuid NOT NULL REFERENCES financial.owner_recovery_plans (id) ON DELETE CASCADE,
    seq       int NOT NULL,
    due_on    date NOT NULL,
    amount    bigint NOT NULL CHECK (amount > 0),
    PRIMARY KEY (plan_id, seq)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS owner_recovery_plan_instalments_tenant
    ON financial.owner_recovery_plan_instalments (tenant_id, plan_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.owner_recovery_plans ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.owner_recovery_plans FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.owner_recovery_plans;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.owner_recovery_plans
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.owner_recovery_plan_instalments ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.owner_recovery_plan_instalments FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.owner_recovery_plan_instalments;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.owner_recovery_plan_instalments
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.owner_recovery_plans, financial.owner_recovery_plan_instalments TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.owner_recovery_plans, financial.owner_recovery_plan_instalments TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.owner_recovery_plan_instalments;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS financial.owner_recovery_plans;
-- +goose StatementEnd

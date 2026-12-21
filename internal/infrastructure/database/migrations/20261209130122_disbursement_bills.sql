-- Migration: vendor disbursements pay approved bills
-- Purpose: a vendor is paid through a disbursement that names the approved bills (expenses) it
--   settles; its amount is their total. While the disbursement is under way the bills show
--   "payment in progress" and can't be paid again; when it is sent each bill is marked paid and
--   its payment is posted. Cancelling or failing the disbursement releases the bills
--   (released_at), so they can be paid another way.
-- Date: 2026-12-09
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.disbursement_bills (
    tenant_id       uuid NOT NULL,
    disbursement_id uuid NOT NULL REFERENCES financial.disbursement (id) ON DELETE CASCADE,
    expense_id      uuid NOT NULL REFERENCES financial.expenses (id),
    -- The bill's total when it was added (minor units).
    amount          bigint NOT NULL CHECK (amount > 0),
    currency        text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    released_at     timestamptz,
    PRIMARY KEY (disbursement_id, expense_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
-- A bill is in at most one disbursement still under way.
CREATE UNIQUE INDEX IF NOT EXISTS disbursement_bills_open_expense
    ON financial.disbursement_bills (expense_id) WHERE released_at IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS disbursement_bills_tenant
    ON financial.disbursement_bills (tenant_id, expense_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.disbursement_bills ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.disbursement_bills FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.disbursement_bills;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.disbursement_bills
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.disbursement_bills TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.disbursement_bills TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.disbursement_bills;
-- +goose StatementEnd

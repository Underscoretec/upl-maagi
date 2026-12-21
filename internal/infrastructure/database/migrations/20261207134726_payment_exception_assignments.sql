-- Migration: payment exception assignments
-- Purpose: the Payment Center's "Approvals and exceptions" queue is worked out on read from
--   advances, disbursements and owner funds; only who is handling each item is stored. An item
--   is keyed by its kind and the record it is about (for example 'signature:<disbursement id>').
--   An assignment outlives its item harmlessly: the item simply stops being listed.
-- Date: 2026-12-07
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.payment_exception_assignments (
    tenant_id   uuid NOT NULL,
    item_key    text NOT NULL,
    assignee_id uuid NOT NULL,
    assigned_by uuid NOT NULL,
    assigned_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (tenant_id, item_key)
);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_exception_assignments ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_exception_assignments FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.payment_exception_assignments;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.payment_exception_assignments
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.payment_exception_assignments TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.payment_exception_assignments TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.payment_exception_assignments;
-- +goose StatementEnd

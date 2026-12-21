-- Migration: bank / mobile money account change history
-- Purpose: payouts are only recorded in MAAGI, so there is no approval step on payout accounts, but
--   every change must be traceable. financial.party_account_changes keeps one row per change to an
--   account (created, updated, verified, removed): who, when, and field by field what changed
--   ({"field": {"from": x, "to": y}}). Account numbers, IBAN, SWIFT, routing numbers and RIB keys are
--   stored masked (last 4 characters) by the application, never in clear. Append-only: the
--   application role can SELECT and INSERT, not UPDATE or DELETE. Rows go with their account (ON DELETE
--   CASCADE, which also lets a tenant reset remove them without a DELETE grant).
-- Date: 2026-12-13
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.party_account_changes (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id        uuid NOT NULL,
    party_account_id uuid NOT NULL REFERENCES financial.party_accounts (id) ON DELETE CASCADE,
    action           text NOT NULL CHECK (action IN ('created', 'updated', 'verified', 'removed')),
    changed_by       uuid,
    changed_at       timestamptz NOT NULL DEFAULT now(),
    changes          jsonb NOT NULL DEFAULT '{}'::jsonb
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_party_account_changes_account
    ON financial.party_account_changes (tenant_id, party_account_id, changed_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_account_changes ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.party_account_changes FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.party_account_changes;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.party_account_changes
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT ON financial.party_account_changes TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.party_account_changes TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE financial.party_account_changes IS 'Append-only history of changes to financial.party_accounts. changes holds {field: {from, to}}; sensitive values (account number, IBAN, SWIFT, routing number, RIB key) are masked to their last 4 characters.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.party_account_changes;
-- +goose StatementEnd

-- Migration: payout notices sent to owners
-- Purpose: when a payout is Paid, the owner gets the agency's payout notice by email, SMS and
--   WhatsApp. financial.payout_notices records each one: the payout, the channel, where it went,
--   the text (the subject for an email) and whether it was sent or failed. One row per payout
--   and channel, so a notice is never recorded twice. owner.owner_messages could not hold them:
--   it is the owner portal's conversation, between two app users, and most owners have no
--   portal account.
-- Date: 2026-12-12
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS financial.payout_notices (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id       uuid NOT NULL,
    disbursement_id uuid NOT NULL REFERENCES financial.disbursement (id) ON DELETE CASCADE,
    owner_id        uuid NOT NULL,
    channel         text NOT NULL CHECK (channel IN ('email', 'sms', 'whatsapp')),
    sent_to         text NOT NULL,
    text            text NOT NULL,
    status          text NOT NULL CHECK (status IN ('sent', 'failed')),
    error           text,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (disbursement_id, channel)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS payout_notices_tenant_owner
    ON financial.payout_notices (tenant_id, owner_id, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payout_notices ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payout_notices FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON financial.payout_notices;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON financial.payout_notices
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON financial.payout_notices TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON financial.payout_notices TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS financial.payout_notices;
-- +goose StatementEnd

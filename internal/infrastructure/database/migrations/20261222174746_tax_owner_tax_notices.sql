-- Migration: messages to the owner about their property tax (property tax redesign P0.4d, R7)
--
--   * tax.owner_tax_notices records each message sent to an owner when the agency pays their tax from the reserve
--     (kind tax_payment_notice, subject = the Payment Center disbursement) and when a DGI receipt is verified (kind
--     tax_receipt_notice, subject = the receipt): the owner, the channel (email, sms or whatsapp), where it went, the
--     text (the subject for an email) and whether it was sent or failed.
--   * One row per tenant, kind, owner, subject and channel. The row is inserted before the message is sent (status
--     sending), which is what makes the message go out once: a payment of several tax files raises one event per file,
--     and an event can be delivered twice, but only the first insert wins the right to send.
-- FORCE RLS on tenant_id with app.current_tenant(); grants for app_user and app_readonly; migration_role-runnable
-- and idempotent.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.owner_tax_notices (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL,
    kind        text NOT NULL CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice')),
    owner_id    uuid NOT NULL,
    subject_id  uuid NOT NULL,
    channel     text NOT NULL CHECK (channel IN ('email', 'sms', 'whatsapp')),
    sent_to     text NOT NULL DEFAULT '',
    text        text NOT NULL DEFAULT '',
    status      text NOT NULL DEFAULT 'sending' CHECK (status IN ('sending', 'sent', 'failed')),
    error       text,
    created_at  timestamptz NOT NULL DEFAULT now(),
    sent_at     timestamptz,
    UNIQUE (tenant_id, kind, owner_id, subject_id, channel)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS owner_tax_notices_subject ON tax.owner_tax_notices (tenant_id, subject_id, created_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS owner_tax_notices_owner ON tax.owner_tax_notices (tenant_id, owner_id, created_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.owner_tax_notices;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.owner_tax_notices
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.owner_tax_notices TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.owner_tax_notices TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.owner_tax_notices;
-- +goose StatementEnd

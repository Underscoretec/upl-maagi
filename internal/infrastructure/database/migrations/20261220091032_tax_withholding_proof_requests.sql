-- Migration: official requests for missing renter withholding proof (property tax redesign §6.2 part 6)
-- Purpose: when an owner instalment date passes without the renter's proof, the agency sends the renter
--   one official request (email, then WhatsApp or SMS), with no reminders; the agency can also send it by
--   hand. tax.withholding_proof_requests records each message: channel, address, text, sent or failed.
-- Date: 2026-12-20
-- migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.withholding_proof_requests (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid NOT NULL,
    proof_id    uuid NOT NULL REFERENCES tax.withholding_proofs (id) ON DELETE CASCADE,
    channel     text NOT NULL CHECK (channel IN ('email', 'sms', 'whatsapp')),
    sent_to     text NOT NULL DEFAULT '',
    text        text NOT NULL DEFAULT '',
    status      text NOT NULL CHECK (status IN ('sent', 'failed')),
    error       text NOT NULL DEFAULT '',
    manual      boolean NOT NULL DEFAULT false,
    sent_by     uuid,
    created_at  timestamptz NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS withholding_proof_requests_proof ON tax.withholding_proof_requests (tenant_id, proof_id, created_at);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.withholding_proof_requests ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
ALTER TABLE tax.withholding_proof_requests FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.withholding_proof_requests;
-- +goose StatementEnd
-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.withholding_proof_requests
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.withholding_proof_requests TO app_user;
-- +goose StatementEnd
-- +goose StatementBegin
GRANT SELECT ON tax.withholding_proof_requests TO app_readonly;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.withholding_proof_requests;
-- +goose StatementEnd

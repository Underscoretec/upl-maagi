-- Migration: the owner's tax authorization and requests to the owner (property tax redesign P0.5b2).
-- Purpose:
--   * tax_authorizations: the owner authorizes the agency to obtain tax documents from the tax authority on their behalf
--     (the document kinds ticked), by the signed engagement contract or by approving it in the owner portal. One live
--     (proposed or approved) authorization per taxpayer.
--   * tax_document_items: the owner's answer to a request (received with the owner's file, or not held with the
--     owner's note), and when it arrived.
--   * owner_tax_notices: the document request and its reminder are owner tax messages.
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-26
-- migration_role-runnable (CREATE TABLE and ALTER TABLE on tables of the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_authorizations (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    taxpayer_profile_id  uuid NOT NULL REFERENCES tax.property_tax_accounts (id),
    owner_id             uuid NOT NULL,
    kinds                text[] NOT NULL DEFAULT '{}'::text[],
    source               text NOT NULL CHECK (source IN ('contract', 'owner_portal')),
    status               text NOT NULL CHECK (status IN ('proposed', 'approved', 'revoked')),
    engagement_id        uuid,
    contract_signed_on   date,
    valid_from           date NOT NULL,
    valid_to             date,
    file_id              uuid,
    approved_at          timestamptz,
    approved_by          uuid,
    approved_from        text NOT NULL DEFAULT '',
    revoked_at           timestamptz,
    revoked_by           uuid,
    created_by           uuid NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_authorizations_profile ON tax.tax_authorizations (tenant_id, taxpayer_profile_id, status)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_authorizations_one_live ON tax.tax_authorizations (tenant_id, taxpayer_profile_id) WHERE status IN ('proposed', 'approved')
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_authorizations ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_authorizations FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_authorizations
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_authorizations
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_authorizations TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_authorizations TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items ADD COLUMN IF NOT EXISTS owner_note text NOT NULL DEFAULT ''
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items ADD COLUMN IF NOT EXISTS received_at timestamptz
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items DROP CONSTRAINT IF EXISTS tax_document_items_status_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items ADD CONSTRAINT tax_document_items_status_check CHECK (status IN ('requested', 'received', 'not_available', 'not_held'))
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices DROP CONSTRAINT IF EXISTS owner_tax_notices_kind_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ADD CONSTRAINT owner_tax_notices_kind_check CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice', 'tax_document_request', 'tax_document_reminder'))
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tax.owner_tax_notices WHERE kind IN ('tax_document_request', 'tax_document_reminder')
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices DROP CONSTRAINT IF EXISTS owner_tax_notices_kind_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ADD CONSTRAINT owner_tax_notices_kind_check CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice'))
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_document_items SET status = 'not_available' WHERE status = 'not_held'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items DROP CONSTRAINT IF EXISTS tax_document_items_status_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items ADD CONSTRAINT tax_document_items_status_check CHECK (status IN ('requested', 'received', 'not_available'))
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items DROP COLUMN IF EXISTS received_at
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items DROP COLUMN IF EXISTS owner_note
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_authorizations
-- +goose StatementEnd

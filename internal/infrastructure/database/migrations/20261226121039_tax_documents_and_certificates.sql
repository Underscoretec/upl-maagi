-- Migration: tax documents and tax certificates (property tax redesign P0.5b).
-- Purpose:
--   * tax_document_items: what the agency did about one expected document of a taxpayer (a notice, a year's account
--     statement, a receipt, a certificate), keyed by the document: requested (from the owner or the tax office),
--     received (the owner uploaded it, to check) or not available (with the reason). Whether a document is held is read
--     from the records (the notice, the statement, the receipt, the certificate), never stored here.
--   * tax_document_requests: one request to the owner or to the tax office, grouping the documents asked for.
--   * tax_certificates: a certificate the tax authority issued to a taxpayer (kind from the country pack, the year it
--     attests, issue date, office, valid until, file).
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-26
-- migration_role-runnable (CREATE TABLE in the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_document_requests (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    taxpayer_profile_id  uuid NOT NULL REFERENCES tax.property_tax_accounts (id),
    owner_id             uuid NOT NULL,
    requested_from       text NOT NULL CHECK (requested_from IN ('owner', 'tax_office')),
    status               text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    note                 text NOT NULL DEFAULT '',
    sent_at              timestamptz,
    reminded_at          timestamptz,
    created_by           uuid NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    closed_at            timestamptz
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_document_items (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    taxpayer_profile_id  uuid NOT NULL REFERENCES tax.property_tax_accounts (id),
    owner_id             uuid NOT NULL,
    document_key         text NOT NULL,
    kind                 text NOT NULL CHECK (kind IN ('notice', 'statement', 'receipt', 'certificate')),
    fiscal_year          integer NOT NULL CHECK (fiscal_year >= 2000 AND fiscal_year <= 2200),
    dossier_id           uuid,
    accounting_post      text NOT NULL DEFAULT '',
    status               text NOT NULL CHECK (status IN ('requested', 'received', 'not_available')),
    requested_from       text CHECK (requested_from IS NULL OR requested_from IN ('owner', 'tax_office')),
    request_id           uuid REFERENCES tax.tax_document_requests (id) ON DELETE SET NULL,
    reason               text NOT NULL DEFAULT '',
    file_id              uuid,
    created_by           uuid NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_by           uuid NOT NULL,
    updated_at           timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tax_document_items_key UNIQUE (tenant_id, taxpayer_profile_id, document_key)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_certificates (
    id                   uuid PRIMARY KEY,
    tenant_id            uuid NOT NULL,
    taxpayer_profile_id  uuid NOT NULL REFERENCES tax.property_tax_accounts (id),
    owner_id             uuid NOT NULL,
    kind                 text NOT NULL,
    fiscal_year          integer NOT NULL CHECK (fiscal_year >= 2000 AND fiscal_year <= 2200),
    issued_on            date,
    issuing_office       text NOT NULL DEFAULT '',
    valid_until          date,
    file_id              uuid,
    notes                text NOT NULL DEFAULT '',
    created_by           uuid NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_document_items_profile ON tax.tax_document_items (tenant_id, taxpayer_profile_id, fiscal_year)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_document_items_office ON tax.tax_document_items (tenant_id, accounting_post) WHERE status = 'requested' AND requested_from = 'tax_office'
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_document_requests_profile ON tax.tax_document_requests (tenant_id, taxpayer_profile_id, status)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_certificates_profile ON tax.tax_certificates (tenant_id, taxpayer_profile_id, fiscal_year)
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_requests ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_requests FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_document_requests
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_document_requests
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_document_requests TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_document_requests TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_document_items FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_document_items
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_document_items
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_document_items TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_document_items TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_certificates ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_certificates FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_certificates
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_certificates
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_certificates TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_certificates TO app_readonly
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_certificates;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_document_items;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_document_requests;
-- +goose StatementEnd

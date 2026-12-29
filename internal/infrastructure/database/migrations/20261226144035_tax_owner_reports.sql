-- Migration: the owner's tax report (property tax redesign P0.5c).
-- Purpose:
--   * owner_tax_reports: each report generated for an owner and fiscal year, on its schedule (period key 2026-Q1,
--     2026-H1) or on demand (period key on_demand:<id>), with its document and when it was sent. One per owner and
--     period, so a schedule run that repeats sends nothing twice.
--   * owner_tax_notices: the report's email is an owner tax message (kind tax_report_notice).
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-26
-- migration_role-runnable (CREATE TABLE and ALTER TABLE on tables of the tax schema migration_role owns).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.owner_tax_reports (
    id           uuid PRIMARY KEY,
    tenant_id    uuid NOT NULL,
    owner_id     uuid NOT NULL,
    fiscal_year  integer NOT NULL,
    period_key   text NOT NULL,
    trigger      text NOT NULL CHECK (trigger IN ('schedule', 'on_demand')),
    document_id  uuid,
    sent_at      timestamptz,
    sent_to      text NOT NULL DEFAULT '',
    created_by   uuid,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT owner_tax_reports_one_per_period UNIQUE (tenant_id, owner_id, period_key)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS owner_tax_reports_owner ON tax.owner_tax_reports (tenant_id, owner_id, created_at DESC)
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_reports ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_reports FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.owner_tax_reports
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.owner_tax_reports
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.owner_tax_reports TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.owner_tax_reports TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices DROP CONSTRAINT IF EXISTS owner_tax_notices_kind_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ADD CONSTRAINT owner_tax_notices_kind_check
    CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice', 'tax_document_request', 'tax_document_reminder',
                    'tax_authorization_request', 'tax_report_notice'))
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM tax.owner_tax_notices WHERE kind = 'tax_report_notice'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices DROP CONSTRAINT IF EXISTS owner_tax_notices_kind_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.owner_tax_notices ADD CONSTRAINT owner_tax_notices_kind_check
    CHECK (kind IN ('tax_payment_notice', 'tax_receipt_notice', 'tax_document_request', 'tax_document_reminder', 'tax_authorization_request'))
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.owner_tax_reports
-- +goose StatementEnd

-- Migration: the expanded DGI account statement (property tax redesign P0.5d).
-- Purpose:
--   * Part 2 of the statement, the payments per notice (payment reference, mode, order and settlement dates, receipt
--     number, amount, amount in progress), and what recording did with each line (matched to a payment MAAGI holds,
--     recorded as a dated payment, part of the opening payment, unmatched; differences).
--   * Parts 3 and 4, the tax withheld at source (IPR) the DGI applied to notices and the withheld tax not yet applied,
--     as printed: the payer's taxpayer number and name, receipt, amounts.
--   * On the statement: read_from_file (the content was read from the downloaded PDF) and the taxpayer's name as
--     printed.
-- Forced row-level security on app.current_tenant(); grants to app_user and app_readonly.
-- Date: 2026-12-25
-- migration_role-runnable (CREATE TABLE in the tax schema migration_role owns, ALTER TABLE on its tables).

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.dgi_account_statement_payments (
    id                  uuid PRIMARY KEY,
    tenant_id           uuid NOT NULL,
    statement_id        uuid NOT NULL REFERENCES tax.dgi_account_statements (id) ON DELETE CASCADE,
    position            integer NOT NULL CHECK (position > 0),
    article_number      text NOT NULL DEFAULT '',
    payment_reference   text NOT NULL DEFAULT '',
    payment_mode        text NOT NULL DEFAULT '',
    ordered_on          date,
    settled_on          date,
    receipt_number      text NOT NULL DEFAULT '',
    amount              bigint NOT NULL DEFAULT 0 CHECK (amount >= 0),
    in_progress         bigint NOT NULL DEFAULT 0 CHECK (in_progress >= 0),
    dossier_id          uuid,
    match               text CHECK (match IS NULL OR match IN ('existing', 'recorded', 'opening', 'unmatched')),
    payment_id          uuid,
    differences         jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dgi_account_statement_payments_position UNIQUE (statement_id, position)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.dgi_account_statement_withholdings (
    id                    uuid PRIMARY KEY,
    tenant_id             uuid NOT NULL,
    statement_id          uuid NOT NULL REFERENCES tax.dgi_account_statements (id) ON DELETE CASCADE,
    part                  smallint NOT NULL CHECK (part IN (3, 4)),
    position              integer NOT NULL CHECK (position > 0),
    article_number        text NOT NULL DEFAULT '',
    withholding_code      text NOT NULL DEFAULT '',
    accounting_post       text NOT NULL DEFAULT '',
    payer_account_number  text NOT NULL DEFAULT '',
    payer_name            text NOT NULL DEFAULT '',
    withholding_kind      text NOT NULL DEFAULT '',
    payment_reference     text NOT NULL DEFAULT '',
    receipt_number        text NOT NULL DEFAULT '',
    dated_on              date,
    initial_amount        bigint NOT NULL DEFAULT 0 CHECK (initial_amount >= 0),
    applied_amount        bigint NOT NULL DEFAULT 0 CHECK (applied_amount >= 0),
    remaining_amount      bigint NOT NULL DEFAULT 0 CHECK (remaining_amount >= 0),
    created_at            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dgi_account_statement_withholdings_position UNIQUE (statement_id, part, position)
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statement_payments_statement ON tax.dgi_account_statement_payments (tenant_id, statement_id, position)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statement_payments_receipt ON tax.dgi_account_statement_payments (tenant_id, receipt_number) WHERE receipt_number <> ''
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statement_withholdings_statement ON tax.dgi_account_statement_withholdings (tenant_id, statement_id, part, position)
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_payments ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_payments FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.dgi_account_statement_payments
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.dgi_account_statement_payments
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.dgi_account_statement_payments TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.dgi_account_statement_payments TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_withholdings ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_withholdings FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.dgi_account_statement_withholdings
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.dgi_account_statement_withholdings
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.dgi_account_statement_withholdings TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.dgi_account_statement_withholdings TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements ADD COLUMN IF NOT EXISTS read_from_file boolean NOT NULL DEFAULT false
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements ADD COLUMN IF NOT EXISTS taxpayer_name_printed text NOT NULL DEFAULT ''
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements DROP COLUMN IF EXISTS taxpayer_name_printed
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements DROP COLUMN IF EXISTS read_from_file
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.dgi_account_statement_withholdings
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.dgi_account_statement_payments
-- +goose StatementEnd

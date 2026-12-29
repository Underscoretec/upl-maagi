-- Migration: DGI account statements, payments outside the Payment Center, accounting post on the notice
-- (property tax redesign P0.4f)
--
--   * tax.dgi_account_statements and tax.dgi_account_statement_rows: the DGI account statement (fiche de
--     compte) of one taxpayer, typed by hand: a draft, then recorded once. Each row keeps what recording did
--     (the tax file, how it matched, the opening payment written, the differences found).
--   * tax.tax_payments gains the payment's source (owner_direct, dgi_statement, migration; legacy rows keep
--     NULL), the tax file it belongs to, the statement that wrote it, a group id (one owner payment writes one
--     row per instalment it pays) and the receipt state. Status in_progress is a mobile payment the operator
--     has not confirmed: it never counts as paid.
--   * tax.tax_installments.kind: an instalment of the notice, or a penalty the DGI statement added.
--   * tax.tax_credits.source gains dgi_relief; tax.annual_dossiers.origin and tax.tax_installments.source gain
--     dgi_statement.
--   * tax.tax_notices.accounting_post: the post belongs to the notice; each existing notice takes the post of
--     its taxpayer profile.
-- FORCE RLS on tenant_id with app.current_tenant() on the new tables; grants for app_user and app_readonly;
-- migration_role-runnable and idempotent. Money is minor units.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE tax.tax_notices ADD COLUMN IF NOT EXISTS accounting_post text NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE tax.tax_notices n
SET accounting_post = upper(trim(pta.accounting_post))
FROM tax.property_tax_accounts pta
WHERE pta.id = n.tax_account_id AND n.accounting_post = '' AND COALESCE(trim(pta.accounting_post), '') <> '';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers
    DROP CONSTRAINT IF EXISTS annual_dossiers_origin_check,
    ADD CONSTRAINT annual_dossiers_origin_check CHECK (origin IN ('fiscal_year_open', 'manual', 'import', 'dgi_statement'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments
    DROP CONSTRAINT IF EXISTS tax_installments_source_check,
    ADD CONSTRAINT tax_installments_source_check CHECK (source IS NULL OR source IN ('assessment', 'import', 'manual', 'dgi_statement'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT 'instalment';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments
    DROP CONSTRAINT IF EXISTS tax_installments_kind_check,
    ADD CONSTRAINT tax_installments_kind_check CHECK (kind IN ('instalment', 'penalty'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_credits
    DROP CONSTRAINT IF EXISTS tax_credits_source_check,
    ADD CONSTRAINT tax_credits_source_check CHECK (source IN ('renter_withholding', 'dgi_relief'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments
    ADD COLUMN IF NOT EXISTS source text,
    ADD COLUMN IF NOT EXISTS dossier_id uuid,
    ADD COLUMN IF NOT EXISTS statement_id uuid,
    ADD COLUMN IF NOT EXISTS payment_group_id uuid,
    ADD COLUMN IF NOT EXISTS receipt_status text;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments
    DROP CONSTRAINT IF EXISTS tax_payments_source_check,
    ADD CONSTRAINT tax_payments_source_check CHECK (source IS NULL OR source IN ('owner_direct', 'dgi_statement', 'migration'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments
    DROP CONSTRAINT IF EXISTS tax_payments_receipt_status_check,
    ADD CONSTRAINT tax_payments_receipt_status_check CHECK (receipt_status IS NULL OR receipt_status IN ('missing', 'received', 'verified', 'statement'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments
    DROP CONSTRAINT IF EXISTS tax_payments_status_check,
    ADD CONSTRAINT tax_payments_status_check CHECK (status::text IN ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded', 'in_progress'));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tax_payments_dossier ON tax.tax_payments (tenant_id, dossier_id) WHERE dossier_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tax_payments_group ON tax.tax_payments (tenant_id, payment_group_id) WHERE payment_group_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.dgi_account_statements (
    id                     uuid PRIMARY KEY,
    tenant_id              uuid NOT NULL,
    taxpayer_profile_id    uuid NOT NULL REFERENCES tax.property_tax_accounts (id),
    owner_id               uuid NOT NULL,
    taxpayer_account_number text NOT NULL DEFAULT '',
    statement_at           timestamptz NOT NULL,
    tax_label              text NOT NULL DEFAULT '',
    file_id                uuid,
    status                 text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'recorded')),
    currency               varchar(3) NOT NULL,
    total_issued           bigint NOT NULL DEFAULT 0,
    total_enforced         bigint NOT NULL DEFAULT 0,
    total_penalties        bigint NOT NULL DEFAULT 0,
    total_relief           bigint NOT NULL DEFAULT 0,
    total_allowances       bigint NOT NULL DEFAULT 0,
    total_transfers        bigint NOT NULL DEFAULT 0,
    total_paid             bigint NOT NULL DEFAULT 0,
    total_in_progress      bigint NOT NULL DEFAULT 0,
    total_remaining        bigint NOT NULL DEFAULT 0,
    created_by             uuid NOT NULL,
    created_at             timestamptz NOT NULL DEFAULT now(),
    updated_at             timestamptz NOT NULL DEFAULT now(),
    recorded_by            uuid,
    recorded_at            timestamptz
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.dgi_account_statement_rows (
    id                     uuid PRIMARY KEY,
    tenant_id              uuid NOT NULL,
    statement_id           uuid NOT NULL REFERENCES tax.dgi_account_statements (id) ON DELETE CASCADE,
    position               integer NOT NULL CHECK (position > 0),
    article_number         text NOT NULL DEFAULT '',
    cadastral_reference    text NOT NULL DEFAULT '',
    accounting_post        text NOT NULL DEFAULT '',
    accounting_post_name   text NOT NULL DEFAULT '',
    fiscal_year            integer NOT NULL CHECK (fiscal_year >= 2000 AND fiscal_year <= 2200),
    amount_issued          bigint NOT NULL DEFAULT 0 CHECK (amount_issued >= 0),
    amount_enforced        bigint NOT NULL DEFAULT 0 CHECK (amount_enforced >= 0),
    penalties              bigint NOT NULL DEFAULT 0 CHECK (penalties >= 0),
    relief                 bigint NOT NULL DEFAULT 0 CHECK (relief >= 0),
    allowances             bigint NOT NULL DEFAULT 0 CHECK (allowances >= 0),
    transfers              bigint NOT NULL DEFAULT 0 CHECK (transfers >= 0),
    paid                   bigint NOT NULL DEFAULT 0 CHECK (paid >= 0),
    payment_in_progress    bigint NOT NULL DEFAULT 0 CHECK (payment_in_progress >= 0),
    remaining              bigint NOT NULL DEFAULT 0 CHECK (remaining >= 0),
    dossier_id             uuid,
    match                  text CHECK (match IS NULL OR match IN ('article', 'year_and_asset', 'created', 'unmatched')),
    opening_payment        bigint NOT NULL DEFAULT 0,
    withholding_pending    bigint NOT NULL DEFAULT 0,
    penalty_recorded       bigint NOT NULL DEFAULT 0,
    relief_recorded        bigint NOT NULL DEFAULT 0,
    differences            jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at             timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT dgi_account_statement_rows_position UNIQUE (statement_id, position)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statements_owner ON tax.dgi_account_statements (tenant_id, owner_id, statement_at DESC);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statements_profile ON tax.dgi_account_statements (tenant_id, taxpayer_profile_id, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statement_rows_statement ON tax.dgi_account_statement_rows (tenant_id, statement_id, position);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS dgi_account_statement_rows_article ON tax.dgi_account_statement_rows (tenant_id, article_number) WHERE article_number <> '';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statements FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.dgi_account_statements;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.dgi_account_statements
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_rows ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_rows FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.dgi_account_statement_rows;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.dgi_account_statement_rows
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.dgi_account_statements TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.dgi_account_statement_rows TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.dgi_account_statements TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.dgi_account_statement_rows TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE tax.dgi_account_statements IS 'A DGI account statement (fiche de compte) of one taxpayer, typed by hand: draft, then recorded once (property tax redesign P0.4f).';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE tax.dgi_account_statement_rows IS 'One notice row of a DGI account statement, with what recording did: tax file, match, opening payment, differences.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.dgi_account_statement_rows;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.dgi_account_statements;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.idx_tax_payments_group;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS tax.idx_tax_payments_dossier;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments
    DROP CONSTRAINT IF EXISTS tax_payments_status_check,
    ADD CONSTRAINT tax_payments_status_check CHECK (status::text IN ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded')) NOT VALID;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments
    DROP CONSTRAINT IF EXISTS tax_payments_receipt_status_check,
    DROP CONSTRAINT IF EXISTS tax_payments_source_check,
    DROP COLUMN IF EXISTS receipt_status,
    DROP COLUMN IF EXISTS payment_group_id,
    DROP COLUMN IF EXISTS statement_id,
    DROP COLUMN IF EXISTS dossier_id,
    DROP COLUMN IF EXISTS source;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_credits
    DROP CONSTRAINT IF EXISTS tax_credits_source_check,
    ADD CONSTRAINT tax_credits_source_check CHECK (source = 'renter_withholding') NOT VALID;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_installments
    DROP CONSTRAINT IF EXISTS tax_installments_kind_check,
    DROP COLUMN IF EXISTS kind,
    DROP CONSTRAINT IF EXISTS tax_installments_source_check,
    ADD CONSTRAINT tax_installments_source_check CHECK (source IS NULL OR source IN ('assessment', 'import', 'manual')) NOT VALID;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers
    DROP CONSTRAINT IF EXISTS annual_dossiers_origin_check,
    ADD CONSTRAINT annual_dossiers_origin_check CHECK (origin IN ('fiscal_year_open', 'manual', 'import')) NOT VALID;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_notices DROP COLUMN IF EXISTS accounting_post;
-- +goose StatementEnd

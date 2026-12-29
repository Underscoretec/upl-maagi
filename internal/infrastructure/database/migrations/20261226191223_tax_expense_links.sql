-- +goose Up
-- Property tax redesign P0.4e: property tax the agency paid through an owner expense (imported from the owners'
-- statements, or entered by hand) is linked to the owner's tax file. The link is the expense's payment of the tax
-- file: tax.tax_payments rows of source 'expense' spread over its instalments in due date order, and what they do
-- not take (the notice is not recorded yet, or the expense is more than the instalments owe) waits on the link and
-- is applied when instalments are created. One active link per expense.

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_expense_links (
    id          uuid PRIMARY KEY,
    tenant_id   uuid NOT NULL,
    expense_id  uuid NOT NULL,
    dossier_id  uuid NOT NULL REFERENCES tax.annual_dossiers (id),
    owner_id    uuid NOT NULL,
    amount      bigint NOT NULL CHECK (amount > 0),
    currency    text NOT NULL,
    paid_on     date NOT NULL,
    origin      text NOT NULL CHECK (origin IN ('manual', 'suggested', 'import')),
    status      text NOT NULL DEFAULT 'linked' CHECK (status IN ('linked', 'unlinked')),
    created_by  uuid,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now(),
    unlinked_by uuid,
    unlinked_at timestamptz
)
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS tax_expense_links_active ON tax.tax_expense_links (tenant_id, expense_id) WHERE status = 'linked'
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_expense_links_dossier ON tax.tax_expense_links (tenant_id, dossier_id) WHERE status = 'linked'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links ENABLE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_expense_links FORCE ROW LEVEL SECURITY
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_expense_links
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_expense_links
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant())
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_expense_links TO app_user
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_expense_links TO app_readonly
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments DROP CONSTRAINT IF EXISTS tax_payments_source_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments ADD CONSTRAINT tax_payments_source_check
    CHECK (source IS NULL OR source IN ('owner_direct', 'dgi_statement', 'migration', 'expense'))
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tax.tax_payments SET source = NULL WHERE source = 'expense'
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments DROP CONSTRAINT IF EXISTS tax_payments_source_check
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payments ADD CONSTRAINT tax_payments_source_check
    CHECK (source IS NULL OR source IN ('owner_direct', 'dgi_statement', 'migration'))
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_expense_links
-- +goose StatementEnd

-- Migration: tax payment allocations (property tax redesign P0.4b)
--
-- A Payment Center payment to the tax authority (financial.disbursement, payee_type tax_authority) is made on
-- the owners' behalf: it names the instalments it pays, one allocation per instalment. Each allocation draws on
-- the tax reserve of the instalment's owner (from_reserve_amount) and, from P0.4c, on an agency advance for a
-- shortfall (advance_amount, 0 until then).
--   * status planned: the disbursement is a draft or awaits signature; the instalment and the owner's reserve
--     part are held (other drafts cannot allocate them again).
--   * status sent: the disbursement was sent; the owner's reserve leg is posted (ledger_transaction_id) and the
--     instalment's paid amount counts the allocation.
--   * status released: the disbursement was cancelled or failed before sending; nothing is held any more.
-- One allocation per disbursement and instalment. The receipt columns are filled by P0.4d (record_receipt,
-- verify_receipt). No foreign key to financial.disbursement: the financial module owns that table and reaches
-- this one through its TaxPaymentAllocator port. Money is minor units of currency.
-- FORCE RLS on tenant_id with app.current_tenant(); grants for app_user and app_readonly; migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tax.tax_payment_allocations (
    id                    uuid PRIMARY KEY,
    tenant_id             uuid NOT NULL,
    disbursement_id       uuid NOT NULL,
    dossier_id            uuid NOT NULL REFERENCES tax.annual_dossiers (id),
    installment_id        uuid NOT NULL REFERENCES tax.tax_installments (id),
    owner_id              uuid NOT NULL,
    taxable_asset_id      uuid NOT NULL,
    property_id           uuid,
    plan_id               uuid,
    plan_version_id       uuid,
    accounting_post       varchar(64) NOT NULL DEFAULT '',
    amount                bigint NOT NULL CHECK (amount > 0),
    from_reserve_amount   bigint NOT NULL DEFAULT 0 CHECK (from_reserve_amount >= 0),
    advance_amount        bigint NOT NULL DEFAULT 0 CHECK (advance_amount >= 0),
    advance_id            uuid,
    currency              varchar(3) NOT NULL,
    status                varchar(20) NOT NULL DEFAULT 'planned' CHECK (status IN ('planned', 'sent', 'released')),
    source                varchar(20) NOT NULL DEFAULT 'payment_center' CHECK (source IN ('payment_center', 'import', 'document')),
    ledger_transaction_id uuid,
    receipt_status        varchar(20) NOT NULL DEFAULT 'missing' CHECK (receipt_status IN ('missing', 'received', 'verified')),
    receipt_number        varchar(100),
    receipt_date          date,
    receipt_document_id   uuid,
    receipt_verified_by   uuid,
    receipt_verified_at   timestamptz,
    sent_at               timestamptz,
    released_at           timestamptz,
    created_by            uuid NOT NULL,
    created_at            timestamptz NOT NULL DEFAULT now(),
    updated_at            timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT tax_payment_allocations_split_check CHECK (amount = from_reserve_amount + advance_amount),
    CONSTRAINT tax_payment_allocations_disbursement_installment UNIQUE (tenant_id, disbursement_id, installment_id)
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_payment_allocations_installment
    ON tax.tax_payment_allocations (tenant_id, installment_id) WHERE status IN ('planned', 'sent');
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_payment_allocations_owner_planned
    ON tax.tax_payment_allocations (tenant_id, owner_id) WHERE status = 'planned';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_payment_allocations_dossier
    ON tax.tax_payment_allocations (tenant_id, dossier_id, created_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS tax_payment_allocations_disbursement
    ON tax.tax_payment_allocations (tenant_id, disbursement_id);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payment_allocations ENABLE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.tax_payment_allocations FORCE ROW LEVEL SECURITY;
-- +goose StatementEnd

-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON tax.tax_payment_allocations;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE POLICY tenant_isolation ON tax.tax_payment_allocations
    USING (tenant_id = app.current_tenant())
    WITH CHECK (tenant_id = app.current_tenant());
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT, INSERT, UPDATE, DELETE ON tax.tax_payment_allocations TO app_user;
-- +goose StatementEnd

-- +goose StatementBegin
GRANT SELECT ON tax.tax_payment_allocations TO app_readonly;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON TABLE tax.tax_payment_allocations IS 'One instalment paid by a payment to the tax authority, on the owner''s behalf: planned while the payment is a draft, sent once it leaves, released when it is cancelled or fails (property tax redesign P0.4b).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_payment_allocations;
-- +goose StatementEnd

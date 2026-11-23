-- +goose Up
-- Migration: Create financial.renter_statements
-- Purpose: Persist the renter's avis d'échéance / account statement as an
--          official numbered document (proposal 22 §6). Unlike the invoice
--          (a period charge), the statement composes current charge + carried
--          arrears into "total to pay now" and carries its OWN gap-free number
--          (document_type = renter_statement) distinct from any invoice number.
--          A durable number means the document is persisted, not re-rendered:
--          each row snapshots the figures and the enumerated open invoices at
--          issue time so the number is stable and the document reproducible.
-- Date: 2026-09-03

CREATE TABLE IF NOT EXISTS financial.renter_statements (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id         UUID NOT NULL,
    statement_number  VARCHAR(64) NOT NULL,
    lease_id          UUID NOT NULL,
    client_id         UUID NOT NULL,               -- the renter
    as_of_date        TIMESTAMP WITH TIME ZONE NOT NULL,
    period_start      TIMESTAMP WITH TIME ZONE,
    period_end        TIMESTAMP WITH TIME ZONE,
    current_charge    JSONB NOT NULL,              -- Money: the period's own charge
    arrears_total     JSONB NOT NULL,              -- Money: SUM(open_invoices.outstanding)
    total_due         JSONB NOT NULL,              -- Money: current_charge + arrears_total
    open_invoices     JSONB NOT NULL DEFAULT '[]'::jsonb, -- snapshot [{invoice_id, invoice_number, period_start, outstanding}]
    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by        UUID NOT NULL,
    updated_by        UUID NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_renter_statements_tenant ON financial.renter_statements(tenant_id);
CREATE INDEX IF NOT EXISTS idx_renter_statements_lease ON financial.renter_statements(lease_id);
CREATE INDEX IF NOT EXISTS idx_renter_statements_client ON financial.renter_statements(client_id);

-- Statement number is gap-free and unique per tenant (mirrors the invoice-number
-- uniqueness guarantee from 20260806050724_invoice_number_unique_per_tenant.sql).
CREATE UNIQUE INDEX IF NOT EXISTS uq_renter_statements_tenant_number
    ON financial.renter_statements(tenant_id, statement_number);

-- RLS: tenant isolation via app.current_tenant() + FORCE (repo convention).
ALTER TABLE financial.renter_statements ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.renter_statements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.renter_statements
    FOR ALL USING (tenant_id = app.current_tenant());

COMMENT ON TABLE financial.renter_statements IS
    'Official numbered renter account statement (avis d''échéance). One row per issued statement: own gap-free number (document_type=renter_statement), issue-time snapshot of current charge + carried arrears (open_invoices) + total due. Invoice number stays the money-correlation key; this number is official reference only.';

-- +goose Down
DROP TABLE IF EXISTS financial.renter_statements;

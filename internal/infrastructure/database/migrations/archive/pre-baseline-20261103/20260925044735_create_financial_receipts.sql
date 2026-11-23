-- +goose Up
-- Migration: Create financial.receipts
-- Purpose: Persist a numbered, downloadable payment receipt every time a
--          payment reaches `completed` (renter mobile-money self-service in
--          particular). Mirrors financial.renter_statements: its own gap-free
--          number (document_type = receipt) reserved atomically with the row,
--          and a snapshot of the settled payment's figures so the document is
--          reproducible even if the payment row later changes.
--          document_id links to the rendered PDF (documents_management.documents)
--          once one has been generated on demand; NULL until then.
-- Date: 2026-09-25

CREATE TABLE IF NOT EXISTS financial.receipts (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id         UUID NOT NULL,
    receipt_number    VARCHAR(64) NOT NULL,
    payment_id        UUID NOT NULL,
    client_id         UUID,               -- billing party (renter), when resolvable from the payment's invoice
    lease_id          UUID,               -- financial.payments.contract_id, when set
    invoice_id        UUID,               -- financial.payments.invoice_id, when set
    property_id       UUID,               -- financial.payments.property_id, when set
    amount            JSONB NOT NULL,     -- Money: the settled payment amount
    payment_method    VARCHAR(50) NOT NULL DEFAULT '',
    provider          VARCHAR(50) NOT NULL DEFAULT '',
    issued_at         TIMESTAMP WITH TIME ZONE NOT NULL,
    document_id       UUID,               -- documents_management.documents.id once the PDF is generated (lazy)
    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by        UUID NOT NULL,
    updated_by        UUID NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_receipts_tenant ON financial.receipts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_receipts_client ON financial.receipts(client_id);
CREATE INDEX IF NOT EXISTS idx_receipts_lease ON financial.receipts(lease_id);

-- One receipt per payment per tenant: the issuer's idempotency probe, and the
-- concurrency backstop for redelivery of payment.completed.
CREATE UNIQUE INDEX IF NOT EXISTS uq_receipts_tenant_payment
    ON financial.receipts(tenant_id, payment_id);

-- Receipt number is gap-free and unique per tenant (mirrors
-- uq_renter_statements_tenant_number / the invoice-number uniqueness guarantee).
CREATE UNIQUE INDEX IF NOT EXISTS uq_receipts_tenant_number
    ON financial.receipts(tenant_id, receipt_number);

-- RLS: tenant isolation via app.current_tenant() + FORCE (repo convention).
ALTER TABLE financial.receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.receipts FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.receipts
    FOR ALL USING (tenant_id = app.current_tenant());

COMMENT ON TABLE financial.receipts IS
    'Official numbered payment receipt (document_type=receipt). One row per completed payment: own gap-free number, a snapshot of the settled amount/method, and (lazily) the id of the rendered PDF document once generated.';

-- +goose Down
DROP TABLE IF EXISTS financial.receipts;

-- +goose Up
-- Migration: Create financial.payment_allocations
-- Purpose: Append-only payment<->invoice allocation records (many allocations
--          per invoice). invoice.paid_amount = SUM(amount for that invoice).
--          Enables partial / multi-installment / multi-invoice settlement that
--          a single financial.payments.invoice_id FK cannot express.
-- Date: 2026-08-03

CREATE TABLE IF NOT EXISTS financial.payment_allocations (
    id          UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id   UUID NOT NULL,
    payment_id  UUID NOT NULL,
    invoice_id  UUID NOT NULL REFERENCES financial.invoices(id) ON DELETE CASCADE,
    amount      JSONB NOT NULL,
    applied_at  TIMESTAMP WITH TIME ZONE NOT NULL,
    method      VARCHAR(50),
    receipt_ref VARCHAR(255),
    created_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at  TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by  UUID NOT NULL,
    updated_by  UUID NOT NULL,
    -- One allocation per (payment, invoice) pair: re-processing a payment is
    -- idempotent, while multi-installment across DIFFERENT payments is allowed.
    CONSTRAINT uq_payment_allocation UNIQUE (payment_id, invoice_id)
);

CREATE INDEX IF NOT EXISTS idx_payment_allocations_tenant  ON financial.payment_allocations(tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_allocations_invoice ON financial.payment_allocations(invoice_id);
CREATE INDEX IF NOT EXISTS idx_payment_allocations_payment ON financial.payment_allocations(payment_id);

-- RLS: tenant isolation via the app.current_tenant() helper + FORCE (repo convention).
ALTER TABLE financial.payment_allocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_allocations FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payment_allocations
    FOR ALL USING (tenant_id = app.current_tenant());

COMMENT ON TABLE financial.payment_allocations IS
    'Append-only payment->invoice allocations; invoice paid = SUM(amount). Supports partial / multi-installment / multi-invoice settlement.';

-- +goose Down
DROP TABLE IF EXISTS financial.payment_allocations;

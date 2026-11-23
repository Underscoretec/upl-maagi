-- +goose Up
-- Migration: Create financial.renter_credit_entries
-- Purpose: Append-only renter credit-balance movements in the financial module
--          (decision #4: credit lives in financial, not on the lease). Overpayment
--          settlement records a positive entry; applying credit to a later invoice
--          records a negative one. Balance = SUM(amount) per (tenant, client).
-- Date: 2026-08-05

CREATE TABLE IF NOT EXISTS financial.renter_credit_entries (
    id                UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id         UUID NOT NULL,
    client_id         UUID NOT NULL,
    amount            JSONB NOT NULL,
    reason            VARCHAR(255),
    source_payment_id UUID,
    created_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at        TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by        UUID NOT NULL,
    updated_by        UUID NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_renter_credit_entries_tenant ON financial.renter_credit_entries(tenant_id);
CREATE INDEX IF NOT EXISTS idx_renter_credit_entries_client ON financial.renter_credit_entries(client_id);

-- RLS: tenant isolation via app.current_tenant() + FORCE (repo convention).
ALTER TABLE financial.renter_credit_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.renter_credit_entries FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.renter_credit_entries
    FOR ALL USING (tenant_id = app.current_tenant());

COMMENT ON TABLE financial.renter_credit_entries IS
    'Append-only renter credit-balance movements; balance = SUM(amount) per (tenant, client). Overpayment -> positive; apply-to-next -> negative.';

-- +goose Down
DROP TABLE IF EXISTS financial.renter_credit_entries;

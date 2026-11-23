-- +goose Up
-- Migration: Create financial.payment_promises
-- Purpose: First slice of arrears case management
--          (docs/proposals/agency/arrears-case-management-payment-promises.md).
--          A payment promise is a renter's recorded commitment, taken by a
--          collections/legal agent, to pay an overdue amount by a date. Grain is
--          per renter (matching the Arrears case grain), optionally narrowed to a
--          lease/invoice. Status is resolved to kept/partially_kept/broken by a
--          daily River sweep against the renter's actual outstanding balance;
--          agents may also mark_kept/cancel manually.
-- Date: 2026-10-19
--
-- Conventions mirror financial.receipts: Money stored as JSONB, RLS tenant
-- isolation via app.current_tenant() + FORCE, app_user CRUD granted by the
-- financial-schema default privileges (no inline GRANT needed). Idempotent DDL.

CREATE TABLE IF NOT EXISTS financial.payment_promises (
    id                      UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id               UUID NOT NULL,
    renter_id               UUID NOT NULL,        -- rental.renters.id — the case grain
    lease_id                UUID,                 -- optional scope
    invoice_id              UUID,                 -- optional scope (a specific overdue invoice)
    promised_amount         JSONB NOT NULL,       -- Money {amount (minor units), currency}
    promised_date           DATE NOT NULL,        -- when the renter commits to pay
    status                  VARCHAR(20) NOT NULL DEFAULT 'pending',
    outstanding_at_creation JSONB,                -- Money snapshot of the overdue balance at creation
    channel                 VARCHAR(20) NOT NULL DEFAULT '', -- phone / email / in_person / sms / other
    notes                   TEXT NOT NULL DEFAULT '',
    resolved_at             TIMESTAMP WITH TIME ZONE,        -- set on kept/broken/cancelled
    created_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at              TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by              UUID NOT NULL,
    updated_by              UUID NOT NULL,
    CONSTRAINT payment_promises_status_check
        CHECK (status IN ('pending', 'partially_kept', 'kept', 'broken', 'cancelled'))
);

CREATE INDEX IF NOT EXISTS idx_payment_promises_tenant ON financial.payment_promises(tenant_id);
CREATE INDEX IF NOT EXISTS idx_payment_promises_tenant_renter ON financial.payment_promises(tenant_id, renter_id);
CREATE INDEX IF NOT EXISTS idx_payment_promises_tenant_status ON financial.payment_promises(tenant_id, status);
-- The daily sweep scans non-terminal promises by due date.
CREATE INDEX IF NOT EXISTS idx_payment_promises_tenant_promised_date ON financial.payment_promises(tenant_id, promised_date);

-- RLS: tenant isolation via app.current_tenant() + FORCE (repo convention).
ALTER TABLE financial.payment_promises ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.payment_promises FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON financial.payment_promises
    FOR ALL USING (tenant_id = app.current_tenant());

COMMENT ON TABLE financial.payment_promises IS
    'A renter''s recorded commitment to pay an overdue amount by a date (arrears case management). Grain per renter, optionally scoped to a lease/invoice; status resolved kept/partially_kept/broken by a daily sweep against the renter''s actual outstanding balance.';

-- +goose Down
DROP TABLE IF EXISTS financial.payment_promises;

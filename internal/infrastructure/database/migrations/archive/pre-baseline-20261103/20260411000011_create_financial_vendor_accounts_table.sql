-- Migration: Create financial.vendor_accounts table
-- Purpose: Track the running payable balance the agency holds against each vendor.
--          One account per vendor per tenant. Balance semantics mirror owner_accounts:
--          positive = agency owes vendor. Used for double-entry posting in Phase 2
--          (expense accrual credits the vendor account; payment debits it).
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

-- =====================================================
-- 1. Create financial.vendor_accounts
-- =====================================================

CREATE TABLE IF NOT EXISTS financial.vendor_accounts (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- Vendor reference (restrict delete to prevent orphaned accounts)
    vendor_id UUID NOT NULL REFERENCES financial.vendors(id) ON DELETE RESTRICT,

    -- Running balance — JSONB Money value object: {"amount": 0, "currency": "XOF"}
    -- amount is stored in minor currency units (int64).
    -- XOF has 0 decimal places so 1 XOF = amount 1.
    -- Positive = agency owes vendor.
    balance  JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}'::jsonb,

    -- Canonical currency for this account (must match balance.currency)
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Lifecycle
    status VARCHAR(20) NOT NULL DEFAULT 'active',

    -- Audit
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,

    -- Optimistic locking
    version INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_vendor_accounts_status CHECK (status IN ('active', 'suspended', 'closed'))
);

COMMENT ON TABLE financial.vendor_accounts IS 'Running payable balance the agency holds against each vendor. One account per vendor per tenant. Positive balance means agency owes vendor money.';
COMMENT ON COLUMN financial.vendor_accounts.balance IS 'JSONB Money: {"amount": <int64 minor units>, "currency": "<ISO 4217>"}. Positive = agency owes vendor.';
COMMENT ON COLUMN financial.vendor_accounts.version IS 'Optimistic-lock counter incremented on every UPDATE.';

-- =====================================================
-- 2. Indexes
-- =====================================================

CREATE INDEX IF NOT EXISTS idx_vendor_accounts_tenant
    ON financial.vendor_accounts(tenant_id);

-- One open account per vendor per tenant (enforced by unique index)
CREATE UNIQUE INDEX IF NOT EXISTS uq_vendor_accounts_tenant_vendor
    ON financial.vendor_accounts(tenant_id, vendor_id);

CREATE INDEX IF NOT EXISTS idx_vendor_accounts_tenant_status
    ON financial.vendor_accounts(tenant_id, status);

-- =====================================================
-- 3. Row-Level Security
-- =====================================================

ALTER TABLE financial.vendor_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.vendor_accounts FORCE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'financial'
          AND tablename  = 'vendor_accounts'
          AND policyname = 'tenant_isolation'
    ) THEN
        CREATE POLICY tenant_isolation ON financial.vendor_accounts
            FOR ALL USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON financial.vendor_accounts;
ALTER TABLE financial.vendor_accounts DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS financial.vendor_accounts;

-- +goose StatementEnd

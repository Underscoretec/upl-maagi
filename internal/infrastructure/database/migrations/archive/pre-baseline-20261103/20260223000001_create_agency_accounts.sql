-- Migration: Create agency_accounts table
-- Purpose: One agency account per tenant to track agency's own income/expenses (commissions, fees, etc.)
-- Date: 2026-02-23

-- +goose Up

CREATE TABLE IF NOT EXISTS financial.agency_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Account identity
    name VARCHAR(200) NOT NULL DEFAULT 'Agency Account',
    status VARCHAR(30) NOT NULL DEFAULT 'active',

    -- Running balance (positive = agency has income, negative = agency has expenses exceeding income)
    balance JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Fiscal year configuration
    fiscal_year_start INT NOT NULL DEFAULT 1,  -- Month (1-12)

    -- Lifecycle
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,

    notes TEXT,
    metadata JSONB DEFAULT '{}',

    -- Standard audit fields
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID,
    version INT NOT NULL DEFAULT 1,

    -- One agency account per tenant
    CONSTRAINT uq_agency_account_tenant UNIQUE (tenant_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_agency_accounts_tenant_id ON financial.agency_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_agency_accounts_status ON financial.agency_accounts(status);

-- Row-Level Security
ALTER TABLE financial.agency_accounts ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON financial.agency_accounts
    FOR ALL USING (tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID);

-- Comments
COMMENT ON TABLE financial.agency_accounts IS 'One agency account per tenant, tracks agency income (commissions) and expenses';
COMMENT ON COLUMN financial.agency_accounts.balance IS 'Running balance in JSONB Money format {amount, currency}';
COMMENT ON COLUMN financial.agency_accounts.fiscal_year_start IS 'Month (1-12) when fiscal year begins for this agency';

-- +goose Down
DROP POLICY IF EXISTS tenant_isolation ON financial.agency_accounts;
DROP TABLE IF EXISTS financial.agency_accounts;

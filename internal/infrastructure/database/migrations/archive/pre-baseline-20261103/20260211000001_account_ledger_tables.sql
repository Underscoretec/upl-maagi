-- +goose Up
-- +goose StatementBegin

-- Migration: Account-per-Role Ledger Tables
-- Purpose: Introduce RenterAccount, OwnerAccount aggregates and shared LedgerEntry
--          for tracking running balances, settlement flows, and double-entry accounting.
-- Date: 2026-02-11
-- Proposal: docs/proposals/agency/leases/terminated-lease-outstanding-balance.md (Alt 2)

-- =====================================================
-- 1. Renter Accounts
-- =====================================================

CREATE TABLE IF NOT EXISTS financial.renter_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,

    -- Renter identity
    renter_id UUID NOT NULL,
    renter_name VARCHAR(200),
    renter_email VARCHAR(200),
    renter_phone VARCHAR(50),

    -- Lease context
    lease_id UUID NOT NULL,
    property_id UUID NOT NULL,
    unit_id UUID,
    owner_id UUID NOT NULL,

    -- Status
    status VARCHAR(30) NOT NULL DEFAULT 'current',

    -- Running balance (JSONB: {"amount": 0, "currency": "XOF"})
    balance JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Security deposit held by agency
    security_deposit_held JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',

    -- Settlement context
    settlement_due_date TIMESTAMPTZ,
    settlement_invoice_id UUID,

    -- Lifecycle
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,

    notes TEXT,
    metadata JSONB DEFAULT '{}',

    -- Version for optimistic locking
    version INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_renter_account_status CHECK (status IN (
        'current', 'in_arrears', 'settling', 'awaiting_payment',
        'awaiting_refund', 'in_collections', 'settled', 'written_off'
    ))
);

COMMENT ON TABLE financial.renter_accounts IS 'Tracks running balance for a renter on a specific lease. One account per renter per lease.';
COMMENT ON COLUMN financial.renter_accounts.balance IS 'Running balance in minor currency units. Positive = renter owes agency.';
COMMENT ON COLUMN financial.renter_accounts.settlement_due_date IS '30 days from exit inventory — deadline for security deposit refund.';

CREATE INDEX IF NOT EXISTS idx_renter_accounts_tenant ON financial.renter_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_renter ON financial.renter_accounts(renter_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_lease ON financial.renter_accounts(lease_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_status ON financial.renter_accounts(status);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_property ON financial.renter_accounts(property_id);
CREATE INDEX IF NOT EXISTS idx_renter_accounts_owner ON financial.renter_accounts(owner_id);

-- One open account per renter per lease
CREATE UNIQUE INDEX IF NOT EXISTS uq_renter_accounts_lease_active
ON financial.renter_accounts(renter_id, lease_id)
WHERE closed_at IS NULL;

-- =====================================================
-- 2. Owner Accounts
-- =====================================================

CREATE TABLE IF NOT EXISTS financial.owner_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,

    -- Owner identity
    owner_id UUID NOT NULL,
    owner_name VARCHAR(200),
    owner_email VARCHAR(200),
    owner_phone VARCHAR(50),

    -- Status
    status VARCHAR(30) NOT NULL DEFAULT 'active',

    -- Running balance (JSONB: {"amount": 0, "currency": "XOF"})
    balance JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Commission configuration
    commission_type VARCHAR(20),
    commission_rate NUMERIC(5,2),

    -- Payment schedule
    payment_schedule_id UUID,
    primary_bank_account_id UUID,
    tax_management VARCHAR(20) DEFAULT 'owner',

    -- Last payout tracking
    last_statement_id UUID,
    last_payout_date TIMESTAMPTZ,

    -- Lifecycle
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at TIMESTAMPTZ,

    notes TEXT,
    metadata JSONB DEFAULT '{}',

    -- Version for optimistic locking
    version INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_owner_account_status CHECK (status IN (
        'active', 'pending_payout', 'payout_processing',
        'overpaid', 'suspended', 'closed'
    ))
);

COMMENT ON TABLE financial.owner_accounts IS 'Tracks running balance for an owner across all their properties. One account per owner.';
COMMENT ON COLUMN financial.owner_accounts.balance IS 'Running balance in minor currency units. Positive = agency owes owner.';

CREATE INDEX IF NOT EXISTS idx_owner_accounts_tenant ON financial.owner_accounts(tenant_id);
CREATE INDEX IF NOT EXISTS idx_owner_accounts_owner ON financial.owner_accounts(owner_id);
CREATE INDEX IF NOT EXISTS idx_owner_accounts_status ON financial.owner_accounts(status);

-- One open account per owner
CREATE UNIQUE INDEX IF NOT EXISTS uq_owner_accounts_owner_active
ON financial.owner_accounts(owner_id)
WHERE closed_at IS NULL;

-- =====================================================
-- 3. Shared Ledger Entries (double-entry support)
-- =====================================================

CREATE TABLE IF NOT EXISTS financial.ledger_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,

    -- Which account this entry belongs to
    account_id UUID NOT NULL,
    account_type VARCHAR(20) NOT NULL,

    -- Entry details
    entry_type VARCHAR(20) NOT NULL,
    category VARCHAR(50),
    description TEXT NOT NULL,
    amount JSONB NOT NULL,
    balance JSONB NOT NULL,

    -- Double-entry: links this entry to the other side of the transaction
    counterparty_account_id UUID,
    counterparty_account_type VARCHAR(20),

    -- Source reference
    source_type VARCHAR(50),
    source_id UUID,

    -- Transaction grouping (all entries from the same business event)
    transaction_id UUID NOT NULL,

    -- Property context
    property_id UUID,

    -- Timestamps
    occurred_at TIMESTAMPTZ NOT NULL,
    posted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    posted_by UUID,

    notes TEXT,

    -- Version for optimistic locking
    version INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_ledger_account_type CHECK (account_type IN ('renter', 'owner', 'agency')),
    CONSTRAINT chk_ledger_entry_type CHECK (entry_type IN ('charge', 'payment', 'credit', 'debit', 'refund', 'write_off'))
);

COMMENT ON TABLE financial.ledger_entries IS 'Unified ledger shared by all account types. Immutable after creation. Double-entry via transaction_id and counterparty.';
COMMENT ON COLUMN financial.ledger_entries.balance IS 'Running balance on the account after this entry.';
COMMENT ON COLUMN financial.ledger_entries.transaction_id IS 'Groups all entries created by the same business event. SUM(amount) for a transaction should net to zero.';
COMMENT ON COLUMN financial.ledger_entries.counterparty_account_id IS 'The other account involved in this double-entry transaction.';

CREATE INDEX IF NOT EXISTS idx_ledger_entries_account ON financial.ledger_entries(account_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_tenant ON financial.ledger_entries(tenant_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_posted ON financial.ledger_entries(posted_at);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_occurred ON financial.ledger_entries(occurred_at);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_source ON financial.ledger_entries(source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_transaction ON financial.ledger_entries(transaction_id);
CREATE INDEX IF NOT EXISTS idx_ledger_entries_category ON financial.ledger_entries(category);

CREATE INDEX IF NOT EXISTS idx_ledger_entries_property ON financial.ledger_entries(property_id)
    WHERE property_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_ledger_entries_counterparty ON financial.ledger_entries(counterparty_account_id)
    WHERE counterparty_account_id IS NOT NULL;

-- Composite index for account + date range queries (most common query pattern)
CREATE INDEX IF NOT EXISTS idx_ledger_entries_account_occurred ON financial.ledger_entries(account_id, occurred_at DESC);

-- =====================================================
-- 4. Reconciliation View
-- =====================================================

CREATE OR REPLACE VIEW financial.transaction_reconciliation AS
SELECT
    transaction_id,
    tenant_id,
    COUNT(*) AS entry_count,
    SUM((amount->>'amount')::NUMERIC) AS net_amount,
    CASE
        WHEN SUM((amount->>'amount')::NUMERIC) = 0 THEN 'balanced'
        ELSE 'unbalanced'
    END AS status,
    MIN(posted_at) AS first_posted_at
FROM financial.ledger_entries
GROUP BY transaction_id, tenant_id;

COMMENT ON VIEW financial.transaction_reconciliation IS 'Reconciliation check: verifies that all entries for a transaction net to zero (double-entry integrity).';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP VIEW IF EXISTS financial.transaction_reconciliation;
DROP TABLE IF EXISTS financial.ledger_entries;
DROP TABLE IF EXISTS financial.owner_accounts;
DROP TABLE IF EXISTS financial.renter_accounts;

-- +goose StatementEnd

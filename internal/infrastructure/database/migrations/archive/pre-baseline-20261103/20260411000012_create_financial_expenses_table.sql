-- Migration: Create financial.expenses table
-- Purpose: Core expense aggregate table for Phase 1 of the holistic expense module.
--          Replaces the thin owner.owner_expenses with a first-class financial resource
--          that supports any bearer (owner, renter, agency, passthrough), all expense
--          categories, a full approval workflow, and ledger-linkage columns populated
--          by Phase 2. All Money values use JSONB {"amount": int64, "currency": str}.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

-- =====================================================
-- 1. Create financial.expenses
-- =====================================================

CREATE TABLE IF NOT EXISTS financial.expenses (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,

    -- Classification
    category   VARCHAR(50)  NOT NULL,
    subcategory VARCHAR(100),
    description TEXT         NOT NULL,
    reference   VARCHAR(255),          -- external invoice / bill reference

    -- Financial (Money JSONB: {"amount": int64, "currency": "XOF"})
    amount       JSONB NOT NULL,
    tax_amount   JSONB,                 -- VAT/TVA portion; NULL when not applicable
    total_amount JSONB NOT NULL,        -- amount + tax_amount

    -- Attribution: who bears the cost
    bearer_type VARCHAR(20) NOT NULL,
    bearer_id   UUID,                   -- owner_id / renter_id / NULL for agency

    -- Property context (optional but required when bearer_type = 'owner')
    property_id UUID,
    unit_id     UUID,
    lease_id    UUID,

    -- Creation source
    source_type VARCHAR(20) NOT NULL DEFAULT 'manual',
    source_id   UUID,                   -- work_order_id / schedule_id / etc.

    -- Vendor / payee
    vendor_id   UUID REFERENCES financial.vendors(id) ON DELETE SET NULL,
    vendor_name VARCHAR(255),           -- denormalized snapshot at recording time

    -- Lifecycle status
    status VARCHAR(20) NOT NULL DEFAULT 'draft',

    -- Date tracking
    incurred_date DATE         NOT NULL,
    due_date      DATE,
    paid_date     DATE,

    -- Approval trail
    approved_by    UUID,
    approved_at    TIMESTAMPTZ,
    rejected_by    UUID,
    rejected_at    TIMESTAMPTZ,
    rejection_note TEXT,

    -- Ledger linkage — populated by Phase 2 posting logic
    accrual_transaction_id UUID,        -- set when status moves to approved
    payment_transaction_id UUID,        -- set when status moves to paid
    void_transaction_id    UUID,        -- set when voided after approval

    -- Attachments (array of document hub file UUIDs)
    receipts JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Recurring linkage
    recurring_schedule_id UUID,

    -- Extensible
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Audit
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,

    -- Optimistic locking
    version INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_expenses_category CHECK (category IN (
        -- Property operations (usually owner-bearer)
        'maintenance',
        'repair',
        'insurance',
        'utilities',
        'hoa_fees',
        'property_tax',
        'land_tax',
        'cleaning',
        'security',
        'gardening',
        -- Agency management (agency-bearer)
        'office_rent',
        'software_subscription',
        'marketing',
        'professional_legal',
        'professional_accounting',
        'bank_fees',
        'office_supplies',
        'travel',
        -- Renter-attributable
        'damage',
        'late_penalty',
        -- Catch-all
        'other'
    )),

    CONSTRAINT chk_expenses_bearer_type CHECK (bearer_type IN (
        'owner',
        'renter',
        'agency',
        'passthrough'
    )),

    CONSTRAINT chk_expenses_source_type CHECK (source_type IN (
        'manual',
        'work_order',
        'recurring',
        'tax',
        'import'
    )),

    CONSTRAINT chk_expenses_status CHECK (status IN (
        'draft',
        'pending_approval',
        'approved',
        'rejected',
        'paid',
        'voided'
    ))
);

COMMENT ON TABLE financial.expenses IS 'First-class expense aggregate. Covers any cost the agency incurs or processes regardless of source. Ledger entries are posted in Phase 2 when status transitions to approved or paid.';
COMMENT ON COLUMN financial.expenses.amount IS 'JSONB Money: {"amount": <int64 minor units>, "currency": "<ISO 4217>"}. XOF has 0 decimal places.';
COMMENT ON COLUMN financial.expenses.tax_amount IS 'VAT/TVA portion of the expense. NULL when not applicable. Same JSONB Money shape as amount.';
COMMENT ON COLUMN financial.expenses.total_amount IS 'amount + tax_amount. Stored denormalized for query efficiency.';
COMMENT ON COLUMN financial.expenses.bearer_type IS 'owner=debit OwnerAccount; renter=debit RenterAccount; agency=debit AgencyAccount; passthrough=two-step flow.';
COMMENT ON COLUMN financial.expenses.receipts IS 'JSONB array of document-hub file UUIDs attached as receipts.';
COMMENT ON COLUMN financial.expenses.accrual_transaction_id IS 'Set by Phase 2 ledger posting when status moves to approved. Groups all ledger_entries for this expense accrual.';
COMMENT ON COLUMN financial.expenses.payment_transaction_id IS 'Set by Phase 2 ledger posting when status moves to paid.';
COMMENT ON COLUMN financial.expenses.void_transaction_id IS 'Set by Phase 2 reversing ledger entry when expense is voided after approval.';
COMMENT ON COLUMN financial.expenses.version IS 'Optimistic-lock counter incremented on every UPDATE.';

-- =====================================================
-- 2. Indexes
-- =====================================================

-- Basic tenant scope (catch-all)
CREATE INDEX IF NOT EXISTS idx_expenses_tenant
    ON financial.expenses(tenant_id);

-- Filter by status (approval queue, paid history)
CREATE INDEX IF NOT EXISTS idx_expenses_tenant_status
    ON financial.expenses(tenant_id, status);

-- "All expenses for this owner / renter" — most common read pattern
CREATE INDEX IF NOT EXISTS idx_expenses_tenant_bearer
    ON financial.expenses(tenant_id, bearer_type, bearer_id);

-- Property-scoped queries (property manager view)
CREATE INDEX IF NOT EXISTS idx_expenses_tenant_property
    ON financial.expenses(tenant_id, property_id)
    WHERE property_id IS NOT NULL;

-- Vendor payable queries
CREATE INDEX IF NOT EXISTS idx_expenses_tenant_vendor
    ON financial.expenses(tenant_id, vendor_id)
    WHERE vendor_id IS NOT NULL;

-- Period queries (sorted by incurred date descending — most common sort order)
CREATE INDEX IF NOT EXISTS idx_expenses_tenant_incurred_date
    ON financial.expenses(tenant_id, incurred_date DESC);

-- Work-order and recurring source lookups (idempotency checks)
CREATE INDEX IF NOT EXISTS idx_expenses_tenant_source
    ON financial.expenses(tenant_id, source_type, source_id)
    WHERE source_id IS NOT NULL;

-- Phase 2 idempotent backfill: quickly check whether a ledger entry already exists
CREATE INDEX IF NOT EXISTS idx_expenses_accrual_transaction
    ON financial.expenses(tenant_id, accrual_transaction_id)
    WHERE accrual_transaction_id IS NOT NULL;

-- =====================================================
-- 3. Row-Level Security
-- =====================================================

ALTER TABLE financial.expenses ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.expenses FORCE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'financial'
          AND tablename  = 'expenses'
          AND policyname = 'tenant_isolation'
    ) THEN
        CREATE POLICY tenant_isolation ON financial.expenses
            FOR ALL USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;
END $$;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON financial.expenses;
ALTER TABLE financial.expenses DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS financial.expenses;

-- +goose StatementEnd

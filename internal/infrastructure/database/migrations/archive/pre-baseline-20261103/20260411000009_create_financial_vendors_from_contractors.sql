-- Migration: Create financial.vendors table and backfill from maintenance.contractors
-- Purpose: Introduce the unified vendor/supplier identity table that underpins the
--          expense module (Phase 1). Every existing contractor is migrated as a vendor
--          with vendor_kind='contractor', sharing the same UUID so WorkOrder.contractor_id
--          and Expense.vendor_id are interchangeable without any remapping.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

-- =====================================================
-- 1. Create financial.vendors
-- =====================================================

CREATE TABLE IF NOT EXISTS financial.vendors (
    id          UUID PRIMARY KEY,
    tenant_id   UUID NOT NULL,

    -- Classification
    vendor_kind VARCHAR(50) NOT NULL,

    -- Identity
    display_name VARCHAR(255) NOT NULL,
    legal_name   VARCHAR(255),
    business_type VARCHAR(50),

    -- Tax / compliance
    tax_id VARCHAR(100),

    -- Contact
    email   VARCHAR(255),
    phone   VARCHAR(50),
    address JSONB,

    -- Financial
    bank_details   JSONB,
    payment_terms  VARCHAR(255),

    -- Lifecycle
    status VARCHAR(20) NOT NULL DEFAULT 'active',

    -- Free-text
    notes TEXT,

    -- Extensible
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,

    -- Audit
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,

    -- Optimistic locking
    version INTEGER NOT NULL DEFAULT 1,

    CONSTRAINT chk_vendors_kind CHECK (vendor_kind IN (
        'contractor',
        'utility',
        'insurer',
        'tax_authority',
        'software',
        'professional_services',
        'landlord',
        'hoa',
        'other'
    )),
    CONSTRAINT chk_vendors_status CHECK (status IN ('active', 'suspended', 'closed'))
);

COMMENT ON TABLE financial.vendors IS 'Unified vendor/supplier identity and financial layer. Covers contractors (where a matching maintenance.contractors row exists), utilities, insurers, tax authorities, and other payees. One vendor row per supplier per tenant.';
COMMENT ON COLUMN financial.vendors.id IS 'For contractors this UUID is shared with maintenance.contractors.id — no remapping needed.';
COMMENT ON COLUMN financial.vendors.vendor_kind IS 'Supplier category. contractor kind requires a matching maintenance.contractors row.';
COMMENT ON COLUMN financial.vendors.bank_details IS 'JSONB: bank name, account number, IBAN, SWIFT, routing — stored encrypted at rest by the storage layer.';
COMMENT ON COLUMN financial.vendors.version IS 'Optimistic-lock counter incremented on every UPDATE.';

-- =====================================================
-- 2. Indexes
-- =====================================================

CREATE INDEX IF NOT EXISTS idx_vendors_tenant
    ON financial.vendors(tenant_id);

CREATE INDEX IF NOT EXISTS idx_vendors_tenant_kind
    ON financial.vendors(tenant_id, vendor_kind);

CREATE INDEX IF NOT EXISTS idx_vendors_tenant_status
    ON financial.vendors(tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_vendors_tenant_email
    ON financial.vendors(tenant_id, email)
    WHERE email IS NOT NULL;

-- =====================================================
-- 3. Row-Level Security
-- =====================================================

ALTER TABLE financial.vendors ENABLE ROW LEVEL SECURITY;
ALTER TABLE financial.vendors FORCE ROW LEVEL SECURITY;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_policies
        WHERE schemaname = 'financial'
          AND tablename  = 'vendors'
          AND policyname = 'tenant_isolation'
    ) THEN
        CREATE POLICY tenant_isolation ON financial.vendors
            FOR ALL USING (
                tenant_id = NULLIF(current_setting('app.current_tenant_id', true), '')::UUID
            );
    END IF;
END $$;

-- =====================================================
-- 4. Backfill from maintenance.contractors (idempotent)
-- =====================================================
-- Each contractor row is inserted as a vendor with vendor_kind='contractor'.
-- The contractor's UUID is preserved as the vendor primary key.
-- Status mapping: blacklisted → closed, inactive/pending → suspended, active → active.
-- Fields not present on contractors (bank_details, metadata) default to NULL / '{}'.

INSERT INTO financial.vendors (
    id,
    tenant_id,
    vendor_kind,
    display_name,
    legal_name,
    business_type,
    tax_id,
    email,
    phone,
    address,
    payment_terms,
    status,
    notes,
    created_at,
    updated_at,
    created_by,
    updated_by,
    version
)
SELECT
    c.id,
    c.tenant_id,
    'contractor',
    c.company_name,
    c.company_name,   -- legal_name = company_name for backfill; real legal name unknown
    'individual',     -- contractors table has no business_type column; default to individual
    c.tax_id,
    c.email,
    c.phone,
    c.address,        -- already JSONB in maintenance.contractors
    c.payment_terms,
    CASE c.status
        WHEN 'blacklisted' THEN 'closed'
        WHEN 'inactive'    THEN 'suspended'
        WHEN 'pending'     THEN 'suspended'
        ELSE 'active'
    END,
    COALESCE(c.notes, ''),
    c.created_at,
    c.updated_at,
    c.created_by,
    c.updated_by,
    1
FROM maintenance.contractors c
WHERE NOT EXISTS (
    SELECT 1 FROM financial.vendors v WHERE v.id = c.id
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP POLICY IF EXISTS tenant_isolation ON financial.vendors;
ALTER TABLE financial.vendors DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS financial.vendors;

-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Migration: Add property tax accounts for multi-jurisdiction support
-- Purpose: Store property-tax-specific identifiers (NCC/Tax ID) per owner per jurisdiction
-- Note: This is separate from tax.tax_accounts which is per-property
-- Date: 2026-01-16

-- Create property_tax_accounts table for owner-level property tax registration
-- One owner can have multiple accounts (different jurisdictions like CI, SN, etc.)
CREATE TABLE IF NOT EXISTS tax.property_tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    owner_code VARCHAR(20),  -- Denormalized for display (P-XXXXX)

    -- Tax account number with encryption
    -- NCC (Numéro de Compte Contribuable) or equivalent in other jurisdictions
    account_number_encrypted BYTEA,

    -- Tax authority details
    tax_center VARCHAR(100),        -- Centre d'imposition
    accounting_post VARCHAR(100),   -- Poste Comptable
    jurisdiction_code VARCHAR(10) DEFAULT 'CI',  -- ISO country code

    -- Status
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed')),
    registration_date DATE,

    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID,
    updated_by UUID,
    version INTEGER DEFAULT 1,

    -- One account per owner per jurisdiction per tenant
    CONSTRAINT uq_property_tax_accounts_owner_jurisdiction UNIQUE(tenant_id, owner_id, jurisdiction_code)
);

-- Indexes for performance
CREATE INDEX idx_property_tax_accounts_tenant ON tax.property_tax_accounts(tenant_id);
CREATE INDEX idx_property_tax_accounts_owner ON tax.property_tax_accounts(owner_id);
CREATE INDEX idx_property_tax_accounts_owner_code ON tax.property_tax_accounts(owner_code) WHERE owner_code IS NOT NULL;
CREATE INDEX idx_property_tax_accounts_jurisdiction ON tax.property_tax_accounts(jurisdiction_code);
CREATE INDEX idx_property_tax_accounts_status ON tax.property_tax_accounts(status);

-- Update property_assessments table to optionally link to property_tax_accounts
-- and add denormalized codes for display/import
ALTER TABLE tax.property_assessments
ADD COLUMN IF NOT EXISTS property_tax_account_id UUID REFERENCES tax.property_tax_accounts(id),
ADD COLUMN IF NOT EXISTS owner_code VARCHAR(20),
ADD COLUMN IF NOT EXISTS property_code VARCHAR(20);

-- Indexes for the new columns
CREATE INDEX IF NOT EXISTS idx_property_assessments_pta ON tax.property_assessments(property_tax_account_id) WHERE property_tax_account_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_property_assessments_owner_code ON tax.property_assessments(owner_code) WHERE owner_code IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_property_assessments_property_code ON tax.property_assessments(property_code) WHERE property_code IS NOT NULL;

-- Add comments
COMMENT ON TABLE tax.property_tax_accounts IS 'Property tax accounts per owner per jurisdiction with encrypted tax ID (NCC)';
COMMENT ON COLUMN tax.property_tax_accounts.owner_code IS 'Denormalized owner code (P-XXXXX) for display and import linking';
COMMENT ON COLUMN tax.property_tax_accounts.account_number_encrypted IS 'Encrypted property tax account number (NCC, TIN, etc.)';
COMMENT ON COLUMN tax.property_tax_accounts.jurisdiction_code IS 'Country/jurisdiction code (CI=Côte d''Ivoire, SN=Senegal, etc.)';
COMMENT ON COLUMN tax.property_tax_accounts.tax_center IS 'Tax center / Centre d''imposition';
COMMENT ON COLUMN tax.property_tax_accounts.accounting_post IS 'Accounting post / Poste Comptable';

COMMENT ON COLUMN tax.property_assessments.property_tax_account_id IS 'Optional link to property tax account for NCC/Tax ID';
COMMENT ON COLUMN tax.property_assessments.owner_code IS 'Denormalized owner code (P-XXXXX) for display';
COMMENT ON COLUMN tax.property_assessments.property_code IS 'Denormalized property code (PROP-XXXXX) for display';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove indexes first
DROP INDEX IF EXISTS tax.idx_property_assessments_property_code;
DROP INDEX IF EXISTS tax.idx_property_assessments_owner_code;
DROP INDEX IF EXISTS tax.idx_property_assessments_pta;

-- Remove columns from property_assessments
ALTER TABLE tax.property_assessments
DROP COLUMN IF EXISTS property_code,
DROP COLUMN IF EXISTS owner_code,
DROP COLUMN IF EXISTS property_tax_account_id;

-- Remove property_tax_accounts indexes
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_status;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_jurisdiction;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_owner_code;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_owner;
DROP INDEX IF EXISTS tax.idx_property_tax_accounts_tenant;

-- Drop the table
DROP TABLE IF EXISTS tax.property_tax_accounts;

-- +goose StatementEnd

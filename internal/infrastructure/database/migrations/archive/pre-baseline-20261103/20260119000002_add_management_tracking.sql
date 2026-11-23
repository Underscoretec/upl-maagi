-- Migration: Add management tracking to tax accounts and move tax_center to declarations
-- Purpose: Track agency management of tax accounts with full history
-- Date: 2026-01-19

-- +goose Up

-- Add current_management_type to property_tax_accounts
ALTER TABLE tax.property_tax_accounts
ADD COLUMN IF NOT EXISTS current_management_type VARCHAR(20) DEFAULT 'self';

COMMENT ON COLUMN tax.property_tax_accounts.current_management_type IS 'Current management type: agency, self, or other';

-- Create tax_account_management_periods table for tracking management history
CREATE TABLE IF NOT EXISTS tax.tax_account_management_periods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.property_tax_accounts(id) ON DELETE CASCADE,
    management_type VARCHAR(20) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    reason VARCHAR(255),
    notes TEXT,
    created_by UUID,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1
);

-- Indexes for management periods
CREATE INDEX IF NOT EXISTS idx_tax_management_periods_account
ON tax.tax_account_management_periods(tax_account_id);

CREATE INDEX IF NOT EXISTS idx_tax_management_periods_tenant
ON tax.tax_account_management_periods(tenant_id);

CREATE INDEX IF NOT EXISTS idx_tax_management_periods_active
ON tax.tax_account_management_periods(tax_account_id) WHERE end_date IS NULL;

CREATE INDEX IF NOT EXISTS idx_tax_management_periods_dates
ON tax.tax_account_management_periods(tax_account_id, start_date, end_date);

-- Comments
COMMENT ON TABLE tax.tax_account_management_periods IS 'Tracks the history of management changes for tax accounts';
COMMENT ON COLUMN tax.tax_account_management_periods.management_type IS 'Type of management: agency, self, or other';
COMMENT ON COLUMN tax.tax_account_management_periods.start_date IS 'Start date of this management period';
COMMENT ON COLUMN tax.tax_account_management_periods.end_date IS 'End date of this management period (null = current/ongoing)';
COMMENT ON COLUMN tax.tax_account_management_periods.reason IS 'Reason for management change';

-- Add tax_center and accounting_post to tax_declarations (property-specific)
ALTER TABLE tax.tax_declarations
ADD COLUMN IF NOT EXISTS tax_center VARCHAR(255);

ALTER TABLE tax.tax_declarations
ADD COLUMN IF NOT EXISTS accounting_post VARCHAR(100);

COMMENT ON COLUMN tax.tax_declarations.tax_center IS 'Centre d''imposition - property-specific tax office';
COMMENT ON COLUMN tax.tax_declarations.accounting_post IS 'Poste Comptable - property-specific accounting post';

-- +goose Down

-- Remove columns from tax_declarations
ALTER TABLE tax.tax_declarations DROP COLUMN IF EXISTS tax_center;
ALTER TABLE tax.tax_declarations DROP COLUMN IF EXISTS accounting_post;

-- Drop management periods table
DROP TABLE IF EXISTS tax.tax_account_management_periods;

-- Remove column from property_tax_accounts
ALTER TABLE tax.property_tax_accounts DROP COLUMN IF EXISTS current_management_type;

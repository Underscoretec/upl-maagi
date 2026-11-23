-- Migration: Create owner financial tables
-- Purpose: Add database schema for owner statements, rental incomes, adjustments, and payment schedules
-- Date: 2025-10-21

-- +goose Up
-- +goose StatementBegin

-- ========================================
-- 1. Owner Statements Table
-- ========================================
CREATE TABLE IF NOT EXISTS owner.owner_statements (
    -- Primary key and identification
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    statement_number VARCHAR(100) NOT NULL UNIQUE,
    statement_type VARCHAR(50) NOT NULL CHECK (statement_type IN ('monthly', 'quarterly', 'annual', 'on_demand')),

    -- Owner information
    owner_id UUID NOT NULL,
    owner_name VARCHAR(255) NOT NULL,
    owner_email VARCHAR(255),

    -- Period information (embedded struct)
    period_start_date TIMESTAMP WITH TIME ZONE NOT NULL,
    period_end_date TIMESTAMP WITH TIME ZONE NOT NULL,
    period_month INTEGER NOT NULL,
    period_year INTEGER NOT NULL,
    period_quarter INTEGER,

    -- Financial summary (stored as integers in cents/minor units)
    gross_rental_income BIGINT NOT NULL DEFAULT 0,
    gross_rental_income_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    total_expenses BIGINT NOT NULL DEFAULT 0,
    total_expenses_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    agency_commission BIGINT NOT NULL DEFAULT 0,
    agency_commission_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    net_amount BIGINT NOT NULL DEFAULT 0,
    net_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    tax_withheld BIGINT NOT NULL DEFAULT 0,
    tax_withheld_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    amount_due BIGINT NOT NULL DEFAULT 0,
    amount_due_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Statement status
    status VARCHAR(50) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'issued', 'sent', 'viewed', 'paid', 'disputed', 'cancelled')),
    status_history JSONB DEFAULT '[]'::jsonb,

    -- Dates
    issued_date TIMESTAMP WITH TIME ZONE NOT NULL,
    due_date TIMESTAMP WITH TIME ZONE NOT NULL,
    sent_date TIMESTAMP WITH TIME ZONE,
    paid_date TIMESTAMP WITH TIME ZONE,

    -- Payment information
    payment_id UUID,
    payment_method VARCHAR(100),
    payment_reference VARCHAR(255),

    -- Document references
    document_path TEXT,
    document_hash VARCHAR(255),

    -- Tax management
    tax_management VARCHAR(50) NOT NULL DEFAULT 'owner' CHECK (tax_management IN ('owner', 'agency', 'exempt')),
    tax_rate NUMERIC(5,2) DEFAULT 0,
    tax_amount BIGINT NOT NULL DEFAULT 0,
    tax_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Communication
    notifications_sent INTEGER DEFAULT 0,
    last_notification_at TIMESTAMP WITH TIME ZONE,

    -- Metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}'::jsonb,

    -- Standard fields
    tenant_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,
    version INTEGER DEFAULT 1,

    -- Foreign keys
    CONSTRAINT fk_owner_statements_owner FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE,
    CONSTRAINT fk_owner_statements_payment FOREIGN KEY (payment_id) REFERENCES owner.owner_payments(id) ON DELETE SET NULL
);

-- Create indexes for owner_statements
CREATE INDEX IF NOT EXISTS idx_owner_statements_owner ON owner.owner_statements(owner_id);
CREATE INDEX IF NOT EXISTS idx_owner_statements_status ON owner.owner_statements(status);
CREATE INDEX IF NOT EXISTS idx_owner_statements_period ON owner.owner_statements(period_year, period_month);
CREATE INDEX IF NOT EXISTS idx_owner_statements_tenant ON owner.owner_statements(tenant_id);
CREATE INDEX IF NOT EXISTS idx_owner_statements_issued_date ON owner.owner_statements(issued_date);

COMMENT ON TABLE owner.owner_statements IS 'Monthly financial statements for property owners';
COMMENT ON COLUMN owner.owner_statements.statement_number IS 'Unique statement identifier';
COMMENT ON COLUMN owner.owner_statements.tax_management IS 'Who manages tax withholding: owner, agency, or exempt';

-- ========================================
-- 2. Owner Rental Incomes Table
-- ========================================
CREATE TABLE IF NOT EXISTS owner.owner_rental_incomes (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    statement_id UUID NOT NULL,

    -- Property information
    property_id UUID NOT NULL,
    property_address VARCHAR(500) NOT NULL,
    property_reference VARCHAR(100),

    -- Rent details
    monthly_rent BIGINT NOT NULL,
    monthly_rent_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    rent_period VARCHAR(50) NOT NULL,
    days_in_period INTEGER NOT NULL,

    -- Payments received
    rent_received BIGINT NOT NULL,
    rent_received_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    paid_date TIMESTAMP WITH TIME ZONE,
    payment_reference VARCHAR(255),

    -- Outstanding amounts
    outstanding_amount BIGINT NOT NULL DEFAULT 0,
    outstanding_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Tenant information
    tenant_id UUID,
    tenant_name VARCHAR(255),

    -- Commission details
    commission_type VARCHAR(50) NOT NULL CHECK (commission_type IN ('percentage', 'fixed', 'tiered', 'none')),
    commission_rate NUMERIC(5,2),
    commission_amount BIGINT NOT NULL DEFAULT 0,
    commission_amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',

    -- Metadata
    notes TEXT,

    -- Standard fields
    tenant_id_system UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Foreign keys
    CONSTRAINT fk_rental_incomes_statement FOREIGN KEY (statement_id) REFERENCES owner.owner_statements(id) ON DELETE CASCADE
);

-- Create indexes for owner_rental_incomes
CREATE INDEX IF NOT EXISTS idx_rental_incomes_statement ON owner.owner_rental_incomes(statement_id);
CREATE INDEX IF NOT EXISTS idx_rental_incomes_property ON owner.owner_rental_incomes(property_id);
CREATE INDEX IF NOT EXISTS idx_rental_incomes_tenant ON owner.owner_rental_incomes(tenant_id);

COMMENT ON TABLE owner.owner_rental_incomes IS 'Rental income line items for owner statements';

-- ========================================
-- 3. Owner Adjustments Table
-- ========================================
CREATE TABLE IF NOT EXISTS owner.owner_adjustments (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    statement_id UUID NOT NULL,

    -- Adjustment details
    adjustment_type VARCHAR(50) NOT NULL CHECK (adjustment_type IN ('credit', 'debit', 'refund', 'correction', 'penalty', 'bonus')),
    description TEXT NOT NULL,
    amount BIGINT NOT NULL,
    amount_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    is_credit BOOLEAN NOT NULL,

    -- Reference
    reference_id UUID,
    reference_type VARCHAR(100),

    -- Approval
    is_approved BOOLEAN DEFAULT FALSE,
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,

    -- Justification
    reason TEXT NOT NULL,
    notes TEXT,

    -- Standard fields
    tenant_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Foreign keys
    CONSTRAINT fk_adjustments_statement FOREIGN KEY (statement_id) REFERENCES owner.owner_statements(id) ON DELETE CASCADE
);

-- Create indexes for owner_adjustments
CREATE INDEX IF NOT EXISTS idx_adjustments_statement ON owner.owner_adjustments(statement_id);
CREATE INDEX IF NOT EXISTS idx_adjustments_type ON owner.owner_adjustments(adjustment_type);
CREATE INDEX IF NOT EXISTS idx_adjustments_approved ON owner.owner_adjustments(is_approved);

COMMENT ON TABLE owner.owner_adjustments IS 'Adjustments (credits/debits) applied to owner statements';

-- ========================================
-- 4. Payment Schedules Table
-- ========================================
CREATE TABLE IF NOT EXISTS owner.payment_schedules (
    -- Primary key
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL,

    -- Schedule configuration
    schedule_type VARCHAR(50) NOT NULL DEFAULT 'bi_monthly' CHECK (schedule_type IN ('bi_monthly', 'monthly', 'weekly', 'custom')),

    -- Bi-monthly schedule (11th and 20th of each month)
    payment_day1 INTEGER NOT NULL DEFAULT 11 CHECK (payment_day1 >= 1 AND payment_day1 <= 31),
    payment_day2 INTEGER NOT NULL DEFAULT 20 CHECK (payment_day2 >= 1 AND payment_day2 <= 31),

    -- Status and preferences
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    auto_generate BOOLEAN NOT NULL DEFAULT TRUE,

    -- Payment method preferences
    preferred_payment_method VARCHAR(100),
    bank_account_id UUID,

    -- Thresholds (stored as integers in cents/minor units)
    minimum_amount BIGINT DEFAULT 1000,
    minimum_amount_currency VARCHAR(3) DEFAULT 'XOF',
    hold_threshold BIGINT DEFAULT 0,
    hold_threshold_currency VARCHAR(3) DEFAULT 'XOF',

    -- Execution tracking
    last_executed TIMESTAMP WITH TIME ZONE,
    next_execution TIMESTAMP WITH TIME ZONE NOT NULL,

    -- Configuration
    configuration JSONB DEFAULT '{}'::jsonb,
    notes TEXT,

    -- Standard fields
    tenant_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Foreign keys
    CONSTRAINT fk_payment_schedules_owner FOREIGN KEY (owner_id) REFERENCES owner.owners(id) ON DELETE CASCADE,
    CONSTRAINT fk_payment_schedules_bank_account FOREIGN KEY (bank_account_id) REFERENCES owner.owner_financial_accounts(id) ON DELETE SET NULL
);

-- Create indexes for payment_schedules
CREATE INDEX IF NOT EXISTS idx_payment_schedules_owner ON owner.payment_schedules(owner_id);
CREATE INDEX IF NOT EXISTS idx_payment_schedules_active ON owner.payment_schedules(is_active) WHERE is_active = TRUE;
CREATE INDEX IF NOT EXISTS idx_payment_schedules_next_execution ON owner.payment_schedules(next_execution) WHERE is_active = TRUE;

COMMENT ON TABLE owner.payment_schedules IS 'Automated payment schedule preferences for owners';
COMMENT ON COLUMN owner.payment_schedules.payment_day1 IS 'First payment day of the month (default: 11th)';
COMMENT ON COLUMN owner.payment_schedules.payment_day2 IS 'Second payment day of the month (default: 20th)';

-- ========================================
-- 5. Add statement_id to owner_expenses
-- ========================================
ALTER TABLE owner.owner_expenses
ADD COLUMN IF NOT EXISTS statement_id UUID,
ADD COLUMN IF NOT EXISTS category VARCHAR(100),
ADD COLUMN IF NOT EXISTS invoice_date TIMESTAMP WITH TIME ZONE,
ADD COLUMN IF NOT EXISTS vendor_id UUID,
ADD COLUMN IF NOT EXISTS is_approved BOOLEAN DEFAULT FALSE;

-- Add foreign key constraint for statement_id
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_expenses_statement'
    ) THEN
        ALTER TABLE owner.owner_expenses
        ADD CONSTRAINT fk_expenses_statement
        FOREIGN KEY (statement_id) REFERENCES owner.owner_statements(id) ON DELETE SET NULL;
    END IF;
END $$;

-- Create index for statement_id
CREATE INDEX IF NOT EXISTS idx_expenses_statement ON owner.owner_expenses(statement_id) WHERE statement_id IS NOT NULL;

COMMENT ON COLUMN owner.owner_expenses.statement_id IS 'Links expense to a specific owner statement';
COMMENT ON COLUMN owner.owner_expenses.is_approved IS 'Whether the expense has been approved for inclusion in statement';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop foreign key and columns from owner_expenses
ALTER TABLE owner.owner_expenses DROP CONSTRAINT IF EXISTS fk_expenses_statement;
ALTER TABLE owner.owner_expenses DROP COLUMN IF EXISTS statement_id;
ALTER TABLE owner.owner_expenses DROP COLUMN IF EXISTS category;
ALTER TABLE owner.owner_expenses DROP COLUMN IF EXISTS invoice_date;
ALTER TABLE owner.owner_expenses DROP COLUMN IF EXISTS vendor_id;
ALTER TABLE owner.owner_expenses DROP COLUMN IF EXISTS is_approved;

-- Drop tables in reverse order
DROP TABLE IF EXISTS owner.payment_schedules CASCADE;
DROP TABLE IF EXISTS owner.owner_adjustments CASCADE;
DROP TABLE IF EXISTS owner.owner_rental_incomes CASCADE;
DROP TABLE IF EXISTS owner.owner_statements CASCADE;

-- +goose StatementEnd

-- Migration: Create Owner Financial Management Tables
-- Description: Creates tables for owner statements, rental incomes, expenses, adjustments, and payment schedules
-- Version: 003
-- Created: 2024-08-25

-- Create owner_statements table
CREATE TABLE IF NOT EXISTS owner.owner_statements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    version INTEGER NOT NULL DEFAULT 1,
    
    -- Statement identification
    statement_number VARCHAR(255) UNIQUE NOT NULL,
    statement_type VARCHAR(50) NOT NULL CHECK (statement_type IN ('monthly', 'quarterly', 'annual', 'on_demand')),
    
    -- Period information
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    month INTEGER NOT NULL CHECK (month BETWEEN 1 AND 12),
    year INTEGER NOT NULL CHECK (year >= 2000),
    quarter INTEGER CHECK (quarter BETWEEN 1 AND 4),
    
    -- Owner information
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    owner_name VARCHAR(255) NOT NULL,
    owner_email VARCHAR(255),
    
    -- Financial summary (stored as JSON for Money type)
    gross_rental_income JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    total_expenses JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    agency_commission JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    net_amount JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    tax_withheld JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    amount_due JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    tax_amount JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    
    -- Statement status
    status VARCHAR(50) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'issued', 'sent', 'viewed', 'paid', 'disputed', 'cancelled')),
    status_history JSONB NOT NULL DEFAULT '[]',
    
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
    tax_management VARCHAR(50) NOT NULL DEFAULT 'agency_managed' CHECK (tax_management IN ('agency_managed', 'self_managed')),
    tax_rate DECIMAL(5,2) NOT NULL DEFAULT 0 CHECK (tax_rate >= 0 AND tax_rate <= 100),
    
    -- Communication
    notifications_sent INTEGER NOT NULL DEFAULT 0,
    last_notification_at TIMESTAMP WITH TIME ZONE,
    
    -- Metadata
    notes TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'
);

-- Create indexes for owner_statements
CREATE INDEX IF NOT EXISTS idx_owner_statements_tenant_id ON owner.owner_statements(tenant_id);
CREATE INDEX IF NOT EXISTS idx_owner_statements_owner_id ON owner.owner_statements(owner_id);
CREATE INDEX IF NOT EXISTS idx_owner_statements_period ON owner.owner_statements(year, month);
CREATE INDEX IF NOT EXISTS idx_owner_statements_status ON owner.owner_statements(status);
CREATE INDEX IF NOT EXISTS idx_owner_statements_statement_type ON owner.owner_statements(statement_type);
CREATE INDEX IF NOT EXISTS idx_owner_statements_due_date ON owner.owner_statements(due_date);

-- Create owner_rental_incomes table
CREATE TABLE IF NOT EXISTS owner.owner_rental_incomes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    statement_id UUID NOT NULL REFERENCES owner.owner_statements(id) ON DELETE CASCADE,
    
    property_id UUID NOT NULL,
    property_address TEXT NOT NULL,
    property_reference VARCHAR(255),
    
    -- Rent details
    monthly_rent JSONB NOT NULL,
    rent_period VARCHAR(50) NOT NULL,
    days_in_period INTEGER NOT NULL CHECK (days_in_period > 0),
    
    -- Payments received
    rent_received JSONB NOT NULL,
    paid_date TIMESTAMP WITH TIME ZONE,
    payment_reference VARCHAR(255),
    
    -- Outstanding amounts
    outstanding_amount JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    
    -- Tenant information
    tenant_id_ref UUID,
    tenant_name VARCHAR(255),
    
    -- Commission details
    commission_type VARCHAR(50) NOT NULL CHECK (commission_type IN ('percentage', 'fixed')),
    commission_rate DECIMAL(5,2) NOT NULL DEFAULT 0,
    commission_amount JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    
    notes TEXT
);

-- Create indexes for owner_rental_incomes
CREATE INDEX IF NOT EXISTS idx_owner_rental_incomes_statement_id ON owner.owner_rental_incomes(statement_id);
CREATE INDEX IF NOT EXISTS idx_owner_rental_incomes_property_id ON owner.owner_rental_incomes(property_id);
CREATE INDEX IF NOT EXISTS idx_owner_rental_incomes_tenant_id ON owner.owner_rental_incomes(tenant_id);

-- Create owner_expenses table
CREATE TABLE IF NOT EXISTS owner.owner_expenses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    statement_id UUID NOT NULL REFERENCES owner.owner_statements(id) ON DELETE CASCADE,
    
    property_id UUID,
    property_address TEXT,
    
    -- Expense details
    expense_type VARCHAR(50) NOT NULL CHECK (expense_type IN ('maintenance', 'repair', 'insurance', 'utility', 'tax', 'fee', 'commission', 'other')),
    category VARCHAR(100) NOT NULL,
    description TEXT NOT NULL,
    amount JSONB NOT NULL,
    
    -- Documentation
    invoice_reference VARCHAR(255),
    invoice_date DATE,
    vendor_name VARCHAR(255),
    vendor_id UUID,
    
    -- Approval
    is_approved BOOLEAN NOT NULL DEFAULT FALSE,
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    
    notes TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'
);

-- Create indexes for owner_expenses
CREATE INDEX IF NOT EXISTS idx_owner_expenses_statement_id ON owner.owner_expenses(statement_id);
CREATE INDEX IF NOT EXISTS idx_owner_expenses_property_id ON owner.owner_expenses(property_id);
CREATE INDEX IF NOT EXISTS idx_owner_expenses_expense_type ON owner.owner_expenses(expense_type);
CREATE INDEX IF NOT EXISTS idx_owner_expenses_is_approved ON owner.owner_expenses(is_approved);

-- Create owner_adjustments table
CREATE TABLE IF NOT EXISTS owner.owner_adjustments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    statement_id UUID NOT NULL REFERENCES owner.owner_statements(id) ON DELETE CASCADE,
    
    -- Adjustment details
    adjustment_type VARCHAR(50) NOT NULL CHECK (adjustment_type IN ('credit', 'debit', 'refund', 'correction', 'penalty', 'bonus')),
    description TEXT NOT NULL,
    amount JSONB NOT NULL,
    is_credit BOOLEAN NOT NULL,
    
    -- Reference
    reference_id UUID,
    reference_type VARCHAR(100),
    
    -- Approval
    is_approved BOOLEAN NOT NULL DEFAULT FALSE,
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    
    reason TEXT NOT NULL,
    notes TEXT
);

-- Create indexes for owner_adjustments
CREATE INDEX IF NOT EXISTS idx_owner_adjustments_statement_id ON owner.owner_adjustments(statement_id);
CREATE INDEX IF NOT EXISTS idx_owner_adjustments_adjustment_type ON owner.owner_adjustments(adjustment_type);
CREATE INDEX IF NOT EXISTS idx_owner_adjustments_is_approved ON owner.owner_adjustments(is_approved);

-- Create payment_schedules table
CREATE TABLE IF NOT EXISTS owner.payment_schedules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_by UUID NOT NULL,
    updated_by UUID,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    owner_id UUID NOT NULL REFERENCES owner.owners(id),
    schedule_type VARCHAR(50) NOT NULL CHECK (schedule_type IN ('bi_monthly', 'monthly', 'weekly', 'custom')),
    
    -- Bi-monthly schedule configuration
    payment_day1 INTEGER NOT NULL DEFAULT 11 CHECK (payment_day1 BETWEEN 1 AND 31),
    payment_day2 INTEGER NOT NULL DEFAULT 20 CHECK (payment_day2 BETWEEN 1 AND 31),
    
    -- Status and preferences
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    auto_generate BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Payment method preferences
    preferred_payment_method VARCHAR(100),
    bank_account_id UUID,
    
    -- Thresholds
    minimum_amount JSONB NOT NULL DEFAULT '{"amount": 1000, "currency": "XOF"}',
    hold_threshold JSONB NOT NULL DEFAULT '{"amount": 0, "currency": "XOF"}',
    
    -- Execution tracking
    last_executed TIMESTAMP WITH TIME ZONE,
    next_execution TIMESTAMP WITH TIME ZONE NOT NULL,
    
    -- Configuration
    configuration JSONB NOT NULL DEFAULT '{}',
    notes TEXT
);

-- Create indexes for payment_schedules
CREATE INDEX IF NOT EXISTS idx_payment_schedules_owner_id ON owner.payment_schedules(owner_id);
CREATE INDEX IF NOT EXISTS idx_payment_schedules_is_active ON owner.payment_schedules(is_active);
CREATE INDEX IF NOT EXISTS idx_payment_schedules_next_execution ON owner.payment_schedules(next_execution);
CREATE INDEX IF NOT EXISTS idx_payment_schedules_schedule_type ON owner.payment_schedules(schedule_type);

-- Add row-level security (RLS) for all tables
ALTER TABLE owner.owner_statements ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_rental_incomes ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_expenses ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_adjustments ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.payment_schedules ENABLE ROW LEVEL SECURITY;

-- Create RLS policies for tenant isolation

-- Policies for owner_statements
CREATE POLICY owner_statements_tenant_isolation ON owner.owner_statements
    FOR ALL USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- Policies for owner_rental_incomes
CREATE POLICY owner_rental_incomes_tenant_isolation ON owner.owner_rental_incomes
    FOR ALL USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- Policies for owner_expenses
CREATE POLICY owner_expenses_tenant_isolation ON owner.owner_expenses
    FOR ALL USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- Policies for owner_adjustments
CREATE POLICY owner_adjustments_tenant_isolation ON owner.owner_adjustments
    FOR ALL USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- Policies for payment_schedules
CREATE POLICY payment_schedules_tenant_isolation ON owner.payment_schedules
    FOR ALL USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

-- Create composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_owner_statements_owner_period ON owner.owner_statements(owner_id, year, month);
CREATE INDEX IF NOT EXISTS idx_owner_statements_tenant_status ON owner.owner_statements(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_payment_schedules_owner_active ON owner.payment_schedules(owner_id, is_active, next_execution);

-- Add constraints for data integrity
ALTER TABLE owner.owner_statements ADD CONSTRAINT chk_statement_period CHECK (start_date <= end_date);
ALTER TABLE owner.owner_statements ADD CONSTRAINT chk_statement_dates CHECK (issued_date <= due_date);
ALTER TABLE owner.payment_schedules ADD CONSTRAINT chk_payment_days CHECK (payment_day1 <> payment_day2);

-- Add comments for documentation
COMMENT ON TABLE owner.owner_statements IS 'Financial statements generated for property owners showing income, expenses, and amounts due';
COMMENT ON TABLE owner.owner_rental_incomes IS 'Rental income details for each property in an owner statement';
COMMENT ON TABLE owner.owner_expenses IS 'Expenses charged to owners (maintenance, repairs, fees, etc.)';
COMMENT ON TABLE owner.owner_adjustments IS 'Financial adjustments to owner statements (credits, debits, corrections)';
COMMENT ON TABLE owner.payment_schedules IS 'Automated payment schedules for owners (bi-monthly on 11th and 20th)';

-- Create updated_at triggers for all tables
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_owner_statements_updated_at BEFORE UPDATE ON owner.owner_statements FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_owner_rental_incomes_updated_at BEFORE UPDATE ON owner.owner_rental_incomes FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_owner_expenses_updated_at BEFORE UPDATE ON owner.owner_expenses FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_owner_adjustments_updated_at BEFORE UPDATE ON owner.owner_adjustments FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_payment_schedules_updated_at BEFORE UPDATE ON owner.payment_schedules FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Grant necessary permissions to the application user
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.owner_statements TO maggi_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.owner_rental_incomes TO maggi_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.owner_expenses TO maggi_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.owner_adjustments TO maggi_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON owner.payment_schedules TO maggi_user;
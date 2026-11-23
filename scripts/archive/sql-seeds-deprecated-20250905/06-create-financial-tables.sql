-- MAAGI Financial Tables Creation
-- This script creates financial enums and types, but lets GORM handle table creation
-- to ensure compatibility with Go models

-- Create financial schema types (if they don't exist)
DO $$ 
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'invoice_status') THEN
        CREATE TYPE invoice_status AS ENUM ('draft', 'sent', 'paid', 'cancelled', 'overdue');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'payment_status') THEN
        CREATE TYPE payment_status AS ENUM ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded', 'expired');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'payment_method') THEN
        CREATE TYPE payment_method AS ENUM ('bank_transfer', 'mobile_money', 'card', 'cash', 'crypto', 'other');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'transaction_type') THEN
        CREATE TYPE transaction_type AS ENUM ('sale', 'rental', 'commission', 'fee', 'refund', 'transfer');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'commission_status') THEN
        CREATE TYPE commission_status AS ENUM ('pending', 'calculated', 'approved', 'paid', 'disputed', 'cancelled');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'revenue_category') THEN
        CREATE TYPE revenue_category AS ENUM ('sales', 'rentals', 'commissions', 'fees', 'other');
    END IF;
    
    IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'workflow_state') THEN
        CREATE TYPE workflow_state AS ENUM ('initiated', 'processing', 'completed', 'failed', 'cancelled');
    END IF;
END $$;

-- Invoices table
CREATE TABLE IF NOT EXISTS financial.invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Invoice identification
    invoice_number VARCHAR(100) NOT NULL UNIQUE,
    external_id VARCHAR(255),
    
    -- Invoice details
    title VARCHAR(500) NOT NULL,
    description TEXT,
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Amounts (stored as cents/centimes)
    subtotal_amount BIGINT NOT NULL DEFAULT 0,
    subtotal_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    tax_amount BIGINT DEFAULT 0,
    tax_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    discount_amount BIGINT DEFAULT 0,
    discount_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    total_amount BIGINT NOT NULL DEFAULT 0,
    total_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    paid_amount BIGINT DEFAULT 0,
    paid_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    outstanding_amount BIGINT DEFAULT 0,
    outstanding_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Invoice parties
    client_id UUID NOT NULL,
    client_name VARCHAR(255) NOT NULL,
    client_email VARCHAR(255),
    client_phone VARCHAR(50),
    client_street TEXT,
    client_city VARCHAR(100),
    client_state VARCHAR(100),
    client_country VARCHAR(100),
    client_postal_code VARCHAR(20),
    
    -- Billing details
    billing_street TEXT,
    billing_city VARCHAR(100),
    billing_state VARCHAR(100),
    billing_country VARCHAR(100),
    billing_postal_code VARCHAR(20),
    
    -- Status and timing
    status invoice_status NOT NULL DEFAULT 'draft',
    status_history JSONB,
    
    -- Dates
    issue_date TIMESTAMPTZ NOT NULL,
    due_date TIMESTAMPTZ NOT NULL,
    sent_date TIMESTAMPTZ,
    paid_date TIMESTAMPTZ,
    cancelled_date TIMESTAMPTZ,
    
    -- Tax and business info
    tax_rate DECIMAL(5,4) DEFAULT 0.0000,
    notes TEXT,
    terms_conditions TEXT,
    
    -- Property and service references
    property_id UUID,
    service_type VARCHAR(100),
    billing_period_start TIMESTAMPTZ,
    billing_period_end TIMESTAMPTZ,
    
    -- Metadata
    metadata JSONB
);

-- Invoice items table
CREATE TABLE IF NOT EXISTS financial.invoice_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    tenant_id UUID NOT NULL,
    
    invoice_id UUID NOT NULL REFERENCES financial.invoices(id) ON DELETE CASCADE,
    
    -- Item details
    name VARCHAR(255) NOT NULL,
    description TEXT,
    quantity DECIMAL(10,4) NOT NULL DEFAULT 1.0000,
    unit_price BIGINT NOT NULL,
    unit_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Calculations
    line_total BIGINT NOT NULL,
    line_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    tax_rate DECIMAL(5,4) DEFAULT 0.0000,
    tax_amount BIGINT DEFAULT 0,
    
    -- Item category and metadata
    item_category VARCHAR(100),
    item_code VARCHAR(100),
    metadata JSONB
);

-- Payments table  
CREATE TABLE IF NOT EXISTS financial.payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Payment identification
    payment_reference VARCHAR(100) NOT NULL UNIQUE,
    external_reference VARCHAR(255),
    
    -- Payment details
    amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    description TEXT,
    payment_method payment_method NOT NULL,
    
    -- Payment parties
    payer_id UUID,
    payer_name VARCHAR(255),
    payer_email VARCHAR(255),
    payer_phone VARCHAR(50),
    payee_id UUID NOT NULL,
    payee_name VARCHAR(255),
    
    -- Status and tracking
    status payment_status NOT NULL DEFAULT 'pending',
    status_history JSONB,
    
    -- Related entities
    invoice_id UUID REFERENCES financial.invoices(id),
    property_id UUID,
    contract_id UUID,
    
    -- Dates and timing
    initiated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    expires_at TIMESTAMPTZ,
    
    -- Provider details
    provider_id VARCHAR(100),
    provider_reference VARCHAR(255),
    provider_fee_amount BIGINT DEFAULT 0,
    provider_fee_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    processing_time INTERVAL,
    provider_data JSONB,
    
    -- Compliance and security
    compliance_checks JSONB,
    fraud_score DECIMAL(3,2),
    
    -- Retry and failure handling
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    last_error TEXT,
    failure_reason TEXT,
    
    -- Metadata
    metadata JSONB,
    notes TEXT
);

-- Transactions table
CREATE TABLE IF NOT EXISTS financial.transactions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Transaction identification
    transaction_number VARCHAR(100) NOT NULL UNIQUE,
    external_id VARCHAR(255),
    
    -- Transaction details
    transaction_type transaction_type NOT NULL,
    amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    description TEXT NOT NULL,
    
    -- Transaction parties
    from_party_id UUID,
    from_party_name VARCHAR(255),
    to_party_id UUID,
    to_party_name VARCHAR(255),
    
    -- Related entities
    property_id UUID,
    agent_id UUID,
    client_id UUID,
    invoice_id UUID REFERENCES financial.invoices(id),
    payment_id UUID REFERENCES financial.payments(id),
    
    -- Transaction timing
    transaction_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    value_date TIMESTAMPTZ,
    
    -- Commission details
    commission_rate DECIMAL(5,4),
    commission_amount BIGINT DEFAULT 0,
    commission_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    is_commission_paid BOOLEAN DEFAULT FALSE,
    
    -- Status tracking
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    status_history JSONB,
    
    -- Approval workflow
    requires_approval BOOLEAN DEFAULT FALSE,
    approved_by UUID,
    approved_at TIMESTAMPTZ,
    
    -- Metadata
    metadata JSONB,
    notes TEXT
);

-- Commissions table
CREATE TABLE IF NOT EXISTS financial.commissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Commission identification
    commission_number VARCHAR(100) NOT NULL UNIQUE,
    
    -- Commission details
    agent_id UUID NOT NULL,
    agent_name VARCHAR(255) NOT NULL,
    transaction_id UUID NOT NULL REFERENCES financial.transactions(id),
    
    -- Commission calculation
    base_amount BIGINT NOT NULL,
    base_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    commission_rate DECIMAL(5,4) NOT NULL,
    commission_amount BIGINT NOT NULL,
    commission_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Status and timing
    status commission_status NOT NULL DEFAULT 'pending',
    status_history JSONB,
    
    -- Dates
    calculated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    due_date TIMESTAMPTZ NOT NULL,
    paid_date TIMESTAMPTZ,
    
    -- Payment details
    payment_id UUID REFERENCES financial.payments(id),
    payment_reference VARCHAR(100),
    
    -- Metadata
    metadata JSONB,
    notes TEXT
);

-- Revenue table
CREATE TABLE IF NOT EXISTS financial.revenues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Revenue identification
    revenue_number VARCHAR(100) NOT NULL UNIQUE,
    
    -- Revenue details
    amount BIGINT NOT NULL,
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    category revenue_category NOT NULL,
    source VARCHAR(100) NOT NULL,
    description TEXT,
    
    -- Related entities
    transaction_id UUID REFERENCES financial.transactions(id),
    property_id UUID,
    agent_id UUID,
    
    -- Timing
    revenue_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    recognition_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Revenue recognition
    is_recurring BOOLEAN DEFAULT FALSE,
    recurring_frequency VARCHAR(50),
    next_expected_date TIMESTAMPTZ,
    
    -- Forecasting and projections
    is_projected BOOLEAN DEFAULT FALSE,
    confidence_score DECIMAL(3,2),
    
    -- Metadata
    metadata JSONB,
    notes TEXT
);

-- Payment workflows table (simplified version)
CREATE TABLE IF NOT EXISTS financial.payment_workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT DEFAULT 0,
    
    -- Workflow identification
    workflow_id VARCHAR(100) NOT NULL UNIQUE,
    payment_id UUID NOT NULL REFERENCES financial.payments(id),
    
    -- Workflow state
    current_state workflow_state NOT NULL DEFAULT 'created',
    previous_state workflow_state,
    state_history JSONB,
    
    -- Workflow configuration
    workflow_type VARCHAR(100) NOT NULL,
    steps_completed INTEGER DEFAULT 0,
    total_steps INTEGER NOT NULL DEFAULT 1,
    
    -- Timing and expiry
    initiated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    
    -- Error handling
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    last_error TEXT,
    
    -- Metadata
    metadata JSONB,
    context JSONB
);

-- Create indexes for performance
CREATE INDEX idx_invoices_tenant_status ON financial.invoices(tenant_id, status);
CREATE INDEX idx_invoices_client ON financial.invoices(client_id, tenant_id);
CREATE INDEX idx_invoices_due_date ON financial.invoices(due_date) WHERE status IN ('sent', 'overdue');
CREATE INDEX idx_invoices_property ON financial.invoices(property_id, tenant_id);

CREATE INDEX idx_invoice_items_invoice ON financial.invoice_items(invoice_id);

CREATE INDEX idx_payments_tenant_status ON financial.payments(tenant_id, status);
CREATE INDEX idx_payments_reference ON financial.payments(payment_reference);
CREATE INDEX idx_payments_external_ref ON financial.payments(external_reference);
CREATE INDEX idx_payments_payer ON financial.payments(payer_id, tenant_id);
CREATE INDEX idx_payments_payee ON financial.payments(payee_id, tenant_id);
CREATE INDEX idx_payments_invoice ON financial.payments(invoice_id);
CREATE INDEX idx_payments_property ON financial.payments(property_id, tenant_id);

CREATE INDEX idx_transactions_tenant_type ON financial.transactions(tenant_id, transaction_type);
CREATE INDEX idx_transactions_property ON financial.transactions(property_id, tenant_id);
CREATE INDEX idx_transactions_agent ON financial.transactions(agent_id, tenant_id);
CREATE INDEX idx_transactions_client ON financial.transactions(client_id, tenant_id);
CREATE INDEX idx_transactions_date ON financial.transactions(transaction_date);

CREATE INDEX idx_commissions_tenant_status ON financial.commissions(tenant_id, status);
CREATE INDEX idx_commissions_agent ON financial.commissions(agent_id, tenant_id);
CREATE INDEX idx_commissions_transaction ON financial.commissions(transaction_id);
CREATE INDEX idx_commissions_due_date ON financial.commissions(due_date) WHERE status IN ('approved', 'pending');

CREATE INDEX idx_revenues_tenant_category ON financial.revenues(tenant_id, category);
CREATE INDEX idx_revenues_property ON financial.revenues(property_id, tenant_id);
CREATE INDEX idx_revenues_agent ON financial.revenues(agent_id, tenant_id);
CREATE INDEX idx_revenues_date ON financial.revenues(revenue_date);
CREATE INDEX idx_revenues_recognition ON financial.revenues(recognition_date);

CREATE INDEX idx_workflows_payment ON financial.payment_workflows(payment_id);
CREATE INDEX idx_workflows_tenant_state ON financial.payment_workflows(tenant_id, current_state);

-- Add foreign key constraints
ALTER TABLE financial.invoices ADD CONSTRAINT fk_invoices_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);
ALTER TABLE financial.invoice_items ADD CONSTRAINT fk_invoice_items_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);
ALTER TABLE financial.payments ADD CONSTRAINT fk_payments_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);
ALTER TABLE financial.transactions ADD CONSTRAINT fk_transactions_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);
ALTER TABLE financial.commissions ADD CONSTRAINT fk_commissions_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);
ALTER TABLE financial.revenues ADD CONSTRAINT fk_revenues_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);
ALTER TABLE financial.payment_workflows ADD CONSTRAINT fk_workflows_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id);

-- Add comments for clarity
COMMENT ON TABLE invoices IS 'Invoice management for billing and accounting';
COMMENT ON TABLE invoice_items IS 'Line items for invoices';
COMMENT ON TABLE payments IS 'Payment processing and tracking';
COMMENT ON TABLE transactions IS 'Financial transactions including sales, commissions, and transfers';
COMMENT ON TABLE commissions IS 'Commission calculations and payments for agents';
COMMENT ON TABLE revenues IS 'Revenue recognition and tracking';
COMMENT ON TABLE payment_workflows IS 'Payment processing workflow state management';

-- Add column comments for amounts
COMMENT ON COLUMN invoices.subtotal_amount IS 'Subtotal amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN invoices.total_amount IS 'Total amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN payments.amount IS 'Payment amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN transactions.amount IS 'Transaction amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN commissions.commission_amount IS 'Commission amount in smallest currency unit (cents/centimes)';
COMMENT ON COLUMN revenues.amount IS 'Revenue amount in smallest currency unit (cents/centimes)';
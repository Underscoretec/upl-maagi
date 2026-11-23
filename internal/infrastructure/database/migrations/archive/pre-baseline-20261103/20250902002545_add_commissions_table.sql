-- +goose Up
-- +goose StatementBegin
-- Create the commissions table that's missing from the financial schema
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
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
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
    notes TEXT,
    
    -- Foreign key constraints
    CONSTRAINT fk_commissions_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id)
);

-- Create indexes for performance
CREATE INDEX idx_commissions_tenant_status ON financial.commissions(tenant_id, status);
CREATE INDEX idx_commissions_agent ON financial.commissions(agent_id, tenant_id);
CREATE INDEX idx_commissions_transaction ON financial.commissions(transaction_id);
CREATE INDEX idx_commissions_due_date ON financial.commissions(due_date) WHERE status IN ('approved', 'pending');

-- Also create the revenues table that's missing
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
    category VARCHAR(50) NOT NULL,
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
    notes TEXT,
    
    -- Foreign key constraints
    CONSTRAINT fk_revenues_tenant FOREIGN KEY (tenant_id) REFERENCES tenant.organizations(id)
);

-- Create indexes for revenues table
CREATE INDEX idx_revenues_tenant_category ON financial.revenues(tenant_id, category);
CREATE INDEX idx_revenues_property ON financial.revenues(property_id, tenant_id);
CREATE INDEX idx_revenues_agent ON financial.revenues(agent_id, tenant_id);
CREATE INDEX idx_revenues_date ON financial.revenues(revenue_date);
CREATE INDEX idx_revenues_recognition ON financial.revenues(recognition_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove the revenues and commissions tables
DROP TABLE IF EXISTS financial.revenues;
DROP TABLE IF EXISTS financial.commissions;
-- +goose StatementEnd

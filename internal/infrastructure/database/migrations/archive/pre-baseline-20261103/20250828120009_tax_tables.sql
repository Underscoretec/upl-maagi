-- +goose Up
-- +goose StatementBegin
-- Create tax schema tables

-- Tax accounts table
CREATE TABLE tax.tax_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Account details
    account_number VARCHAR(100) UNIQUE NOT NULL,
    tax_id VARCHAR(100) NOT NULL,
    account_type VARCHAR(50) NOT NULL CHECK (account_type IN ('individual', 'company', 'trust')),
    
    -- Owner information
    owner_id UUID,
    owner_name VARCHAR(255) NOT NULL,
    owner_type VARCHAR(50) NOT NULL,
    
    -- Jurisdiction
    country_code VARCHAR(2) NOT NULL,
    region VARCHAR(255),
    district VARCHAR(255),
    
    -- Status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended', 'closed')),
    registration_date DATE NOT NULL,
    last_filing_date DATE,
    
    -- Contact
    contact_email VARCHAR(255),
    contact_phone VARCHAR(50),
    mailing_address JSONB,
    
    -- Settings
    filing_frequency VARCHAR(50) DEFAULT 'annual' CHECK (filing_frequency IN ('monthly', 'quarterly', 'semi_annual', 'annual')),
    payment_method VARCHAR(50) DEFAULT 'bank_transfer',
    auto_calculate BOOLEAN DEFAULT TRUE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Tax declarations table
CREATE TABLE tax.tax_declarations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    
    -- Declaration details
    declaration_number VARCHAR(100) UNIQUE NOT NULL,
    tax_year INTEGER NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    declaration_type VARCHAR(50) NOT NULL,
    
    -- Property information
    property_id UUID,
    property_value DECIMAL(15, 2),
    
    -- Income and expenses
    gross_income DECIMAL(15, 2) DEFAULT 0,
    deductible_expenses DECIMAL(15, 2) DEFAULT 0,
    taxable_income DECIMAL(15, 2) DEFAULT 0,
    
    -- Tax calculation
    tax_rate DECIMAL(5, 2),
    calculated_tax DECIMAL(15, 2) DEFAULT 0,
    tax_credits DECIMAL(15, 2) DEFAULT 0,
    tax_due DECIMAL(15, 2) DEFAULT 0,
    
    -- Status
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'accepted', 'rejected', 'amended', 'paid')),
    submission_date DATE,
    acceptance_date DATE,
    due_date DATE,
    
    -- Filing information
    filing_method VARCHAR(50),
    confirmation_number VARCHAR(255),
    
    -- Attachments
    supporting_documents JSONB DEFAULT '[]',
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Tax payments table
CREATE TABLE tax.tax_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    declaration_id UUID REFERENCES tax.tax_declarations(id) ON DELETE SET NULL,
    
    -- Payment details
    payment_number VARCHAR(100) UNIQUE NOT NULL,
    payment_type VARCHAR(50) NOT NULL CHECK (payment_type IN ('declaration', 'installment', 'penalty', 'advance', 'adjustment')),
    
    -- Amounts
    amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Payment information
    payment_date DATE NOT NULL,
    payment_method VARCHAR(50) NOT NULL,
    reference_number VARCHAR(255),
    
    -- Period
    tax_year INTEGER NOT NULL,
    period_start DATE,
    period_end DATE,
    
    -- Status
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'refunded')),
    processed_at TIMESTAMP WITH TIME ZONE,
    
    -- Receipt
    receipt_number VARCHAR(255),
    receipt_url TEXT,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Country tax configurations
CREATE TABLE tax.country_configs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    country_code VARCHAR(2) UNIQUE NOT NULL,
    country_name VARCHAR(255) NOT NULL,
    
    -- Tax types and rates
    tax_types JSONB NOT NULL DEFAULT '[]',
    standard_rates JSONB DEFAULT '{}',
    
    -- Property tax configuration
    property_tax_rate DECIMAL(5, 2),
    property_tax_calculation_method VARCHAR(50),
    property_tax_exemptions JSONB DEFAULT '[]',
    
    -- Rental income tax
    rental_income_tax_rate DECIMAL(5, 2),
    rental_deductible_expenses JSONB DEFAULT '[]',
    
    -- Capital gains tax
    capital_gains_tax_rate DECIMAL(5, 2),
    capital_gains_exemptions JSONB DEFAULT '[]',
    
    -- Filing requirements
    filing_deadlines JSONB DEFAULT '{}',
    required_documents JSONB DEFAULT '[]',
    
    -- Payment methods
    accepted_payment_methods JSONB DEFAULT '[]',
    
    -- Penalties
    late_filing_penalty_rate DECIMAL(5, 2),
    late_payment_penalty_rate DECIMAL(5, 2),
    interest_rate DECIMAL(5, 2),
    
    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    effective_from DATE NOT NULL,
    effective_to DATE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Tax legal proceedings
CREATE TABLE tax.tax_legal_proceedings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    
    -- Case details
    case_number VARCHAR(100) UNIQUE NOT NULL,
    case_type VARCHAR(50) NOT NULL CHECK (case_type IN ('audit', 'appeal', 'dispute', 'collection', 'criminal')),
    
    -- Parties
    initiated_by VARCHAR(255) NOT NULL,
    tax_authority VARCHAR(255) NOT NULL,
    legal_representative VARCHAR(255),
    
    -- Amounts
    disputed_amount DECIMAL(15, 2),
    penalty_amount DECIMAL(15, 2),
    interest_amount DECIMAL(15, 2),
    
    -- Status
    status VARCHAR(50) DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'settled', 'closed', 'appealed')),
    
    -- Dates
    filing_date DATE NOT NULL,
    hearing_date DATE,
    decision_date DATE,
    appeal_deadline DATE,
    
    -- Outcome
    outcome VARCHAR(50),
    settlement_amount DECIMAL(15, 2),
    payment_plan JSONB,
    
    -- Documents
    case_documents JSONB DEFAULT '[]',
    
    -- Notes
    notes TEXT,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Tax exemptions and credits
CREATE TABLE tax.tax_exemptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    
    -- Exemption details
    exemption_type VARCHAR(100) NOT NULL,
    exemption_code VARCHAR(50),
    description TEXT NOT NULL,
    
    -- Validity
    valid_from DATE NOT NULL,
    valid_to DATE,
    
    -- Amount or percentage
    exemption_amount DECIMAL(15, 2),
    exemption_percentage DECIMAL(5, 2),
    
    -- Approval
    approval_status VARCHAR(50) DEFAULT 'pending' CHECK (approval_status IN ('pending', 'approved', 'rejected', 'expired')),
    approved_by VARCHAR(255),
    approval_date DATE,
    approval_reference VARCHAR(255),
    
    -- Conditions
    conditions JSONB DEFAULT '[]',
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Create indexes
CREATE INDEX idx_tax_accounts_tenant ON tax.tax_accounts(tenant_id);
CREATE INDEX idx_tax_accounts_tax_id ON tax.tax_accounts(tax_id);
CREATE INDEX idx_tax_accounts_country ON tax.tax_accounts(country_code);
CREATE INDEX idx_tax_accounts_status ON tax.tax_accounts(status);

CREATE INDEX idx_tax_declarations_account ON tax.tax_declarations(tax_account_id);
CREATE INDEX idx_tax_declarations_year ON tax.tax_declarations(tax_year);
CREATE INDEX idx_tax_declarations_status ON tax.tax_declarations(status);
CREATE INDEX idx_tax_declarations_property ON tax.tax_declarations(property_id) WHERE property_id IS NOT NULL;

CREATE INDEX idx_tax_payments_account ON tax.tax_payments(tax_account_id);
CREATE INDEX idx_tax_payments_declaration ON tax.tax_payments(declaration_id) WHERE declaration_id IS NOT NULL;
CREATE INDEX idx_tax_payments_year ON tax.tax_payments(tax_year);
CREATE INDEX idx_tax_payments_date ON tax.tax_payments(payment_date);
CREATE INDEX idx_tax_payments_status ON tax.tax_payments(status);

CREATE INDEX idx_country_configs_active ON tax.country_configs(country_code, is_active) WHERE is_active = TRUE;

CREATE INDEX idx_tax_legal_account ON tax.tax_legal_proceedings(tax_account_id);
CREATE INDEX idx_tax_legal_status ON tax.tax_legal_proceedings(status);
CREATE INDEX idx_tax_legal_type ON tax.tax_legal_proceedings(case_type);

CREATE INDEX idx_tax_exemptions_account ON tax.tax_exemptions(tax_account_id);
CREATE INDEX idx_tax_exemptions_status ON tax.tax_exemptions(approval_status);
CREATE INDEX idx_tax_exemptions_validity ON tax.tax_exemptions(valid_from, valid_to);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tax.tax_exemptions;
DROP TABLE IF EXISTS tax.tax_legal_proceedings;
DROP TABLE IF EXISTS tax.tax_payments;
DROP TABLE IF EXISTS tax.tax_declarations;
DROP TABLE IF EXISTS tax.tax_accounts;
DROP TABLE IF EXISTS tax.country_configs;
-- +goose StatementEnd
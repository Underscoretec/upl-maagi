-- +goose Up
-- +goose StatementBegin
-- Create owner schema tables

-- Owners main table
CREATE TABLE owner.owners (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Personal/Company Information
    owner_type VARCHAR(50) NOT NULL CHECK (owner_type IN ('individual', 'company', 'trust', 'partnership')),
    first_name VARCHAR(255),
    last_name VARCHAR(255),
    company_name VARCHAR(255),
    
    -- Contact Information
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    secondary_phone VARCHAR(50),
    
    -- Address
    address JSONB,
    mailing_address JSONB,
    
    -- Financial Information
    bank_account_info JSONB,
    tax_id VARCHAR(100),
    payment_preference VARCHAR(50) DEFAULT 'bank_transfer',
    
    -- Status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMP WITH TIME ZONE,
    
    -- Documents
    identity_document JSONB,
    proof_of_ownership JSONB,
    
    -- Management
    notes TEXT,
    tags JSONB DEFAULT '[]',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    CONSTRAINT chk_owner_name CHECK (
        (owner_type = 'individual' AND first_name IS NOT NULL AND last_name IS NOT NULL) OR
        (owner_type != 'individual' AND company_name IS NOT NULL)
    )
);

-- Property owners junction table (many-to-many)
CREATE TABLE owner.property_owners (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    ownership_percentage DECIMAL(5,2) DEFAULT 100.00 CHECK (ownership_percentage > 0 AND ownership_percentage <= 100),
    ownership_type VARCHAR(50) DEFAULT 'full' CHECK (ownership_type IN ('full', 'partial', 'joint', 'tenant_in_common')),
    start_date DATE NOT NULL,
    end_date DATE,
    is_primary BOOLEAN DEFAULT FALSE,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    UNIQUE(owner_id, property_id, start_date)
);

-- Owner documents table
CREATE TABLE owner.owner_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    document_type VARCHAR(100) NOT NULL,
    title VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    is_verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMP WITH TIME ZONE,
    verified_by UUID,
    expiry_date DATE,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    uploaded_by UUID NOT NULL
);

-- Owner financial accounts
CREATE TABLE owner.owner_financial_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    account_name VARCHAR(255) NOT NULL,
    account_type VARCHAR(50) NOT NULL CHECK (account_type IN ('bank', 'mobile_money', 'cash', 'other')),
    bank_name VARCHAR(255),
    account_number VARCHAR(255),
    iban VARCHAR(50),
    swift_code VARCHAR(20),
    routing_number VARCHAR(20),
    is_primary BOOLEAN DEFAULT FALSE,
    is_active BOOLEAN DEFAULT TRUE,
    currency VARCHAR(3) DEFAULT 'XOF',
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Owner payment history
CREATE TABLE owner.owner_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    property_id UUID,
    payment_type VARCHAR(50) NOT NULL CHECK (payment_type IN ('rental_income', 'sale_proceeds', 'commission', 'expense_reimbursement', 'other')),
    amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    payment_date DATE NOT NULL,
    payment_method VARCHAR(50) DEFAULT 'bank_transfer',
    reference_number VARCHAR(255),
    description TEXT,
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled')),
    processed_at TIMESTAMP WITH TIME ZONE,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Owner expenses
CREATE TABLE owner.owner_expenses (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    property_id UUID,
    expense_type VARCHAR(100) NOT NULL,
    amount DECIMAL(15, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    expense_date DATE NOT NULL,
    description TEXT,
    vendor_name VARCHAR(255),
    invoice_number VARCHAR(255),
    is_recurring BOOLEAN DEFAULT FALSE,
    recurrence_pattern VARCHAR(50),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'paid', 'rejected')),
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    paid_at TIMESTAMP WITH TIME ZONE,
    receipt_url TEXT,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Owner revenue sharing rules
CREATE TABLE owner.revenue_sharing_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    revenue_type VARCHAR(50) NOT NULL CHECK (revenue_type IN ('rental', 'sale', 'all')),
    share_percentage DECIMAL(5,2) NOT NULL CHECK (share_percentage > 0 AND share_percentage <= 100),
    management_fee_percentage DECIMAL(5,2) DEFAULT 0,
    effective_from DATE NOT NULL,
    effective_to DATE,
    is_active BOOLEAN DEFAULT TRUE,
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    UNIQUE(property_id, owner_id, revenue_type, effective_from)
);

-- Owner communication log
CREATE TABLE owner.owner_communications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    communication_type VARCHAR(50) NOT NULL CHECK (communication_type IN ('email', 'phone', 'sms', 'meeting', 'letter', 'other')),
    subject VARCHAR(255),
    content TEXT,
    direction VARCHAR(10) NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    status VARCHAR(50) DEFAULT 'sent',
    related_property_id UUID,
    attachments JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Create indexes
CREATE INDEX idx_owners_tenant_id ON owner.owners(tenant_id);
CREATE INDEX idx_owners_email ON owner.owners(email);
CREATE INDEX idx_owners_status ON owner.owners(status);
CREATE INDEX idx_owners_owner_type ON owner.owners(owner_type);
CREATE INDEX idx_owners_created_at ON owner.owners(created_at);

CREATE INDEX idx_property_owners_owner ON owner.property_owners(owner_id);
CREATE INDEX idx_property_owners_property ON owner.property_owners(property_id);
CREATE INDEX idx_property_owners_primary ON owner.property_owners(property_id, is_primary) WHERE is_primary = TRUE;

CREATE INDEX idx_owner_documents_owner ON owner.owner_documents(owner_id);
CREATE INDEX idx_owner_documents_type ON owner.owner_documents(document_type);
CREATE INDEX idx_owner_documents_expiry ON owner.owner_documents(expiry_date) WHERE expiry_date IS NOT NULL;

CREATE INDEX idx_owner_financial_accounts_owner ON owner.owner_financial_accounts(owner_id);
CREATE INDEX idx_owner_financial_accounts_primary ON owner.owner_financial_accounts(owner_id, is_primary) WHERE is_primary = TRUE;
CREATE UNIQUE INDEX idx_owner_financial_accounts_unique ON owner.owner_financial_accounts(owner_id, account_number) WHERE account_number IS NOT NULL;

CREATE INDEX idx_owner_payments_owner ON owner.owner_payments(owner_id);
CREATE INDEX idx_owner_payments_property ON owner.owner_payments(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_owner_payments_date ON owner.owner_payments(payment_date);
CREATE INDEX idx_owner_payments_status ON owner.owner_payments(status);

CREATE INDEX idx_owner_expenses_owner ON owner.owner_expenses(owner_id);
CREATE INDEX idx_owner_expenses_property ON owner.owner_expenses(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_owner_expenses_date ON owner.owner_expenses(expense_date);
CREATE INDEX idx_owner_expenses_status ON owner.owner_expenses(status);

CREATE INDEX idx_revenue_sharing_owner ON owner.revenue_sharing_rules(owner_id);
CREATE INDEX idx_revenue_sharing_property ON owner.revenue_sharing_rules(property_id);
CREATE INDEX idx_revenue_sharing_active ON owner.revenue_sharing_rules(property_id, is_active) WHERE is_active = TRUE;

CREATE INDEX idx_owner_communications_owner ON owner.owner_communications(owner_id);
CREATE INDEX idx_owner_communications_date ON owner.owner_communications(created_at);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS owner.owner_communications;
DROP TABLE IF EXISTS owner.revenue_sharing_rules;
DROP TABLE IF EXISTS owner.owner_expenses;
DROP TABLE IF EXISTS owner.owner_payments;
DROP TABLE IF EXISTS owner.owner_financial_accounts;
DROP TABLE IF EXISTS owner.owner_documents;
DROP TABLE IF EXISTS owner.property_owners;
DROP TABLE IF EXISTS owner.owners;
-- +goose StatementEnd
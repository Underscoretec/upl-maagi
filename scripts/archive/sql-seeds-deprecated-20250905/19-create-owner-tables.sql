-- Migration: Create comprehensive owner tables
-- Version: 001
-- Description: Create owner management tables with complete specification requirements

-- Enable UUID extension if not exists
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enhanced Owner table with complete specification requirements
CREATE TABLE IF NOT EXISTS owner.owners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    
    -- Identity Information
    owner_type VARCHAR(20) NOT NULL CHECK (owner_type IN ('individual', 'corporate')),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    company_name VARCHAR(200),
    manager_name VARCHAR(200),
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50),
    profession VARCHAR(100),
    nationality VARCHAR(100),
    date_of_birth DATE,
    place_of_birth VARCHAR(200),
    
    -- Address Information
    address_street VARCHAR(255),
    address_city VARCHAR(100),
    address_postal_code VARCHAR(20),
    address_country VARCHAR(100),
    
    -- Business Information
    tax_management_preference VARCHAR(20) DEFAULT 'agency_managed' CHECK (tax_management_preference IN ('self_managed', 'agency_managed')),
    default_commission_type VARCHAR(20) DEFAULT 'percentage' CHECK (default_commission_type IN ('percentage', 'fixed')),
    default_commission_value DECIMAL(10,2),
    
    -- Metadata
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    verification_status VARCHAR(20) DEFAULT 'pending' CHECK (verification_status IN ('pending', 'verified', 'rejected')),
    metadata JSONB DEFAULT '{}',
    
    -- Audit Fields
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_by UUID,
    version INTEGER DEFAULT 0,
    
    -- Constraints
    CONSTRAINT unique_owner_email_per_tenant UNIQUE (tenant_id, email),
    CONSTRAINT check_natural_person_fields CHECK (
        owner_type != 'natural_person' OR (first_name IS NOT NULL AND last_name IS NOT NULL)
    ),
    CONSTRAINT check_legal_entity_fields CHECK (
        owner_type != 'legal_entity' OR (company_name IS NOT NULL AND manager_name IS NOT NULL)
    )
);

-- Indexes for owners table
CREATE INDEX idx_owners_tenant ON owner.owners(tenant_id);
CREATE INDEX idx_owners_email ON owner.owners(email);
CREATE INDEX idx_owners_status ON owner.owners(status);
CREATE INDEX idx_owners_type ON owner.owners(owner_type);
CREATE INDEX idx_owners_verification ON owner.owners(verification_status);

-- Bank Accounts table
CREATE TABLE IF NOT EXISTS owner.owner_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    account_name VARCHAR(200) NOT NULL,
    bank_name VARCHAR(200) NOT NULL,
    account_number VARCHAR(50) NOT NULL,
    iban VARCHAR(50),
    swift_code VARCHAR(20),
    branch_code VARCHAR(20),
    account_type VARCHAR(20) DEFAULT 'checking',
    currency VARCHAR(3) DEFAULT 'XOF',
    is_primary BOOLEAN DEFAULT false,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended')),
    rib_document_id UUID,
    verification_status VARCHAR(20) DEFAULT 'pending',
    verified_at TIMESTAMP,
    verified_by UUID,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT unique_bank_account_per_owner UNIQUE(owner_id, account_number)
);

CREATE INDEX idx_bank_accounts_owner ON owner.owner_bank_accounts(owner_id);
CREATE INDEX idx_bank_accounts_primary ON owner.owner_bank_accounts(owner_id, is_primary) WHERE is_primary = true;

-- Property-Owner Relationships with Commission Settings
CREATE TABLE IF NOT EXISTS owner.property_owners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    ownership_percentage DECIMAL(5,2) DEFAULT 100.00 CHECK (ownership_percentage > 0 AND ownership_percentage <= 100),
    commission_type VARCHAR(20) CHECK (commission_type IN ('percentage', 'fixed')),
    commission_value DECIMAL(10,2),
    management_start_date DATE NOT NULL,
    management_end_date DATE,
    management_agreement_id UUID,
    mandate_document_id UUID,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'terminated')),
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT unique_property_owner UNIQUE(property_id, owner_id),
    CONSTRAINT check_management_dates CHECK (management_end_date IS NULL OR management_end_date > management_start_date)
);

CREATE INDEX idx_property_owners_property ON owner.property_owners(property_id);
CREATE INDEX idx_property_owners_owner ON owner.property_owners(owner_id);
CREATE INDEX idx_property_owners_status ON owner.property_owners(status);
CREATE INDEX idx_property_owners_dates ON owner.property_owners(management_start_date, management_end_date);

-- Insurance Tracking table
CREATE TABLE IF NOT EXISTS owner.owner_insurances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    insurance_type VARCHAR(50) NOT NULL,
    insurance_company VARCHAR(200) NOT NULL,
    policy_number VARCHAR(100) NOT NULL,
    coverage_amount DECIMAL(15,2),
    premium_amount DECIMAL(10,2),
    premium_currency VARCHAR(3) DEFAULT 'XOF',
    payment_frequency VARCHAR(20) CHECK (payment_frequency IN ('monthly', 'quarterly', 'semi-annual', 'annual')),
    effective_date DATE NOT NULL,
    expiry_date DATE NOT NULL,
    renewal_date DATE,
    auto_renew BOOLEAN DEFAULT false,
    status VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active', 'expired', 'cancelled', 'pending_renewal')),
    policy_document_id UUID,
    last_claim_date DATE,
    total_claims_amount DECIMAL(15,2) DEFAULT 0,
    notes TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT unique_insurance_policy UNIQUE(policy_number),
    CONSTRAINT check_insurance_dates CHECK (expiry_date > effective_date)
);

CREATE INDEX idx_insurance_owner ON owner.owner_insurances(owner_id);
CREATE INDEX idx_insurance_property ON owner.owner_insurances(property_id);
CREATE INDEX idx_insurance_expiry ON owner.owner_insurances(expiry_date);
CREATE INDEX idx_insurance_status ON owner.owner_insurances(status);

-- Owner Documents table
CREATE TABLE IF NOT EXISTS owner.owner_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    document_type VARCHAR(50) NOT NULL,
    document_category VARCHAR(50),
    document_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    file_hash VARCHAR(64), -- SHA-256 hash for integrity
    is_verified BOOLEAN DEFAULT false,
    verified_by UUID,
    verified_at TIMESTAMP,
    expiry_date DATE,
    reminder_date DATE,
    is_mandatory BOOLEAN DEFAULT false,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_file_size CHECK (file_size > 0)
);

CREATE INDEX idx_owner_documents_owner ON owner.owner_documents(owner_id);
CREATE INDEX idx_owner_documents_type ON owner.owner_documents(document_type);
CREATE INDEX idx_owner_documents_category ON owner.owner_documents(document_category);
CREATE INDEX idx_owner_documents_expiry ON owner.owner_documents(expiry_date);

-- Financial Statements table
CREATE TABLE IF NOT EXISTS owner.owner_statements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    statement_number VARCHAR(50) UNIQUE NOT NULL,
    statement_type VARCHAR(20) DEFAULT 'monthly' CHECK (statement_type IN ('monthly', 'quarterly', 'annual', 'custom')),
    statement_period_start DATE NOT NULL,
    statement_period_end DATE NOT NULL,
    
    -- Financial Summary
    total_rent_collected DECIMAL(15,2) DEFAULT 0,
    total_expenses DECIMAL(15,2) DEFAULT 0,
    total_maintenance DECIMAL(15,2) DEFAULT 0,
    total_taxes DECIMAL(15,2) DEFAULT 0,
    commission_amount DECIMAL(15,2) DEFAULT 0,
    previous_balance DECIMAL(15,2) DEFAULT 0,
    adjustments DECIMAL(15,2) DEFAULT 0,
    net_amount DECIMAL(15,2) DEFAULT 0,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Payment Information
    payment_status VARCHAR(20) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'scheduled', 'processing', 'completed', 'failed', 'cancelled')),
    payment_date DATE,
    payment_method VARCHAR(50),
    transfer_reference VARCHAR(100),
    bank_account_id UUID REFERENCES owner.owner_bank_accounts(id),
    
    -- Properties Included
    property_ids UUID[] DEFAULT '{}',
    
    -- Document References
    statement_document_id UUID,
    transfer_order_id UUID,
    
    -- Approval Workflow
    prepared_by UUID,
    prepared_at TIMESTAMP,
    reviewed_by UUID,
    reviewed_at TIMESTAMP,
    approved_by UUID,
    approved_at TIMESTAMP,
    
    -- Metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT check_statement_period CHECK (statement_period_end >= statement_period_start)
);

CREATE INDEX idx_statements_owner ON owner.owner_statements(owner_id);
CREATE INDEX idx_statements_period ON owner.owner_statements(statement_period_start, statement_period_end);
CREATE INDEX idx_statements_status ON owner.owner_statements(payment_status);
CREATE INDEX idx_statements_payment_date ON owner.owner_statements(payment_date);
CREATE INDEX idx_statements_number ON owner.owner_statements(statement_number);

-- Statement Line Items table
CREATE TABLE IF NOT EXISTS owner.owner_statement_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    statement_id UUID NOT NULL REFERENCES owner.owner_statements(id) ON DELETE CASCADE,
    item_type VARCHAR(20) NOT NULL CHECK (item_type IN ('income', 'expense')),
    category VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    property_id UUID,
    amount DECIMAL(15,2) NOT NULL,
    quantity INTEGER DEFAULT 1,
    unit_price DECIMAL(15,2),
    tax_amount DECIMAL(15,2) DEFAULT 0,
    reference_number VARCHAR(100),
    transaction_date DATE NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_statement_items_statement ON owner.owner_statement_items(statement_id);
CREATE INDEX idx_statement_items_type ON owner.owner_statement_items(item_type);
CREATE INDEX idx_statement_items_property ON owner.owner_statement_items(property_id);

-- Communication Log table
CREATE TABLE IF NOT EXISTS owner.owner_communications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    communication_type VARCHAR(20) NOT NULL CHECK (communication_type IN ('email', 'sms', 'whatsapp', 'phone', 'letter', 'meeting')),
    direction VARCHAR(10) NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    subject VARCHAR(255),
    content TEXT,
    status VARCHAR(20) DEFAULT 'sent' CHECK (status IN ('draft', 'sent', 'delivered', 'failed', 'read')),
    related_entity_type VARCHAR(50),
    related_entity_id UUID,
    attachments JSONB DEFAULT '[]',
    sent_at TIMESTAMP,
    delivered_at TIMESTAMP,
    read_at TIMESTAMP,
    created_by UUID,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_communications_owner ON owner.owner_communications(owner_id);
CREATE INDEX idx_communications_type ON owner.owner_communications(communication_type);
CREATE INDEX idx_communications_created ON owner.owner_communications(created_at DESC);

-- Audit Log for Owner Actions
CREATE TABLE IF NOT EXISTS owner.owner_audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE CASCADE,
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id UUID,
    old_values JSONB,
    new_values JSONB,
    ip_address INET,
    user_agent TEXT,
    session_id VARCHAR(100),
    performed_by UUID,
    performed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    tenant_id UUID NOT NULL
);

CREATE INDEX idx_audit_owner ON owner.owner_audit_logs(owner_id);
CREATE INDEX idx_audit_action ON owner.owner_audit_logs(action);
CREATE INDEX idx_audit_performed_at ON owner.owner_audit_logs(performed_at DESC);
CREATE INDEX idx_audit_tenant ON owner.owner_audit_logs(tenant_id);

-- Create update timestamp trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Apply update timestamp triggers
CREATE TRIGGER update_owners_updated_at BEFORE UPDATE ON owner.owners
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_bank_accounts_updated_at BEFORE UPDATE ON owner.owner_bank_accounts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_property_owners_updated_at BEFORE UPDATE ON owner.property_owners
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_insurances_updated_at BEFORE UPDATE ON owner.owner_insurances
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_documents_updated_at BEFORE UPDATE ON owner.owner_documents
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_statements_updated_at BEFORE UPDATE ON owner.owner_statements
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Row Level Security Policies
ALTER TABLE owner.owners ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_bank_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.property_owners ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_statements ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_communications ENABLE ROW LEVEL SECURITY;
ALTER TABLE owner.owner_audit_logs ENABLE ROW LEVEL SECURITY;

-- Comments for documentation
COMMENT ON TABLE owners IS 'Main table for property owner management with complete identity and business information';
COMMENT ON TABLE owner_bank_accounts IS 'Bank account information for owner payment processing';
COMMENT ON TABLE property_owners IS 'Many-to-many relationship between properties and owners with commission settings';
COMMENT ON TABLE owner_insurances IS 'Insurance policy tracking for owner properties';
COMMENT ON TABLE owner_documents IS 'Document storage and management for owners';
COMMENT ON TABLE owner_statements IS 'Financial statements and payment records for owners';
COMMENT ON TABLE owner_statement_items IS 'Line items for detailed statement breakdown';
COMMENT ON TABLE owner_communications IS 'Communication history and tracking with owners';
COMMENT ON TABLE owner_audit_logs IS 'Comprehensive audit trail for all owner-related actions';
-- +goose Up
-- +goose StatementBegin
-- Consolidate tax schemas: Merge existing tax module with property tax management
-- Following DDD/EDA principles with proper tenant separation

-- First, ensure we have the tax schema
CREATE SCHEMA IF NOT EXISTS tax;

-- Drop existing tables to recreate with consolidated structure
DROP TABLE IF EXISTS tax.tax_exemptions CASCADE;
DROP TABLE IF EXISTS tax.tax_legal_proceedings CASCADE; 
DROP TABLE IF EXISTS tax.tax_payments CASCADE;
DROP TABLE IF EXISTS tax.tax_declarations CASCADE;
DROP TABLE IF EXISTS tax.tax_accounts CASCADE;
DROP TABLE IF EXISTS tax.country_configs CASCADE;

-- Drop property tax tables (will be consolidated)
DROP TABLE IF EXISTS property.tax_exemptions CASCADE;
DROP TABLE IF EXISTS property.tax_reminders CASCADE;
DROP TABLE IF EXISTS property.tax_documents CASCADE;
DROP TABLE IF EXISTS property.tax_installments CASCADE;
DROP TABLE IF EXISTS property.tax_payment_schedules CASCADE;
DROP TABLE IF EXISTS property.tax_payments CASCADE;
DROP TABLE IF EXISTS property.tax_assessments CASCADE;

-- Consolidated Tax Accounts table (following DDD aggregate root pattern)
CREATE TABLE tax.tax_accounts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Core identification (with tenant separation)
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    tax_identifier VARCHAR(100) NOT NULL,
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'closed', 'disputed')),
    
    -- Regional configuration
    country VARCHAR(2) NOT NULL, -- ISO country code
    tax_jurisdiction VARCHAR(255),
    local_tax_code VARCHAR(255),
    payment_schedule VARCHAR(50) DEFAULT 'quarterly' CHECK (payment_schedule IN ('quarterly', 'biannual', 'annual', 'monthly')),
    currency VARCHAR(3) DEFAULT 'XOF',
    language VARCHAR(3) DEFAULT 'fr',
    legal_system VARCHAR(50) DEFAULT 'civil_law' CHECK (legal_system IN ('common_law', 'civil_law', 'mixed')),
    
    -- Current assessment and tax information
    current_assessment_amount BIGINT NOT NULL DEFAULT 0,
    current_assessment_currency VARCHAR(3) DEFAULT 'XOF',
    yearly_tax_amount_amount BIGINT NOT NULL DEFAULT 0,
    yearly_tax_amount_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Tax periods
    current_tax_year INTEGER NOT NULL,
    tax_period_start DATE NOT NULL,
    tax_period_end DATE NOT NULL,
    last_assessment_date DATE,
    next_payment_due DATE,
    
    -- Compliance tracking
    is_compliant BOOLEAN DEFAULT TRUE,
    compliance_score DECIMAL(5,2) DEFAULT 100.0,
    last_audit_date DATE,
    
    -- Property Manager access control
    property_manager_id UUID,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints with tenant separation
    CONSTRAINT unique_tax_identifier_per_tenant UNIQUE(tenant_id, tax_identifier),
    CONSTRAINT unique_property_per_tenant UNIQUE(tenant_id, property_id),
    CONSTRAINT chk_compliance_score CHECK (compliance_score >= 0 AND compliance_score <= 100),
    CONSTRAINT chk_current_tax_year CHECK (current_tax_year >= 2020 AND current_tax_year <= 2050)
);

-- Consolidated Property Tax Assessments table
CREATE TABLE tax.property_assessments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE RESTRICT,
    property_id UUID NOT NULL,
    
    -- Assessment identification
    assessment_number VARCHAR(100) NOT NULL,
    tax_year INTEGER NOT NULL,
    tax_period VARCHAR(50) NOT NULL DEFAULT 'annual' CHECK (tax_period IN ('annual', 'semi_annual', 'quarterly', 'monthly')),
    
    -- Assessment details
    assessed_value_amount BIGINT NOT NULL,
    assessed_value_currency VARCHAR(3) NOT NULL,
    tax_rate DECIMAL(8,6) NOT NULL,
    tax_amount_amount BIGINT NOT NULL,
    tax_amount_currency VARCHAR(3) NOT NULL,
    
    -- Tax authority information
    tax_authority VARCHAR(255) NOT NULL,
    tax_authority_reference VARCHAR(100),
    tax_jurisdiction VARCHAR(255),
    property_tax_id VARCHAR(100),
    
    -- Assessment dates
    assessment_date DATE NOT NULL,
    issued_date DATE NOT NULL,
    due_date DATE NOT NULL,
    delinquent_date DATE,
    
    -- Exemptions and adjustments
    exemptions JSONB DEFAULT '{}',
    exemption_amount_amount BIGINT DEFAULT 0,
    exemption_amount_currency VARCHAR(3) DEFAULT 'XOF',
    adjustments JSONB DEFAULT '{}',
    adjustment_amount_amount BIGINT DEFAULT 0,
    adjustment_amount_currency VARCHAR(3) DEFAULT 'XOF',
    final_tax_amount_amount BIGINT NOT NULL,
    final_tax_amount_currency VARCHAR(3) NOT NULL,
    
    -- Property details snapshot
    property_type VARCHAR(50),
    property_use VARCHAR(50),
    land_area DECIMAL(10,2),
    building_area DECIMAL(10,2),
    
    -- Payment status
    payment_status VARCHAR(50) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'partial', 'paid', 'overdue', 'delinquent', 'waived')),
    total_paid_amount BIGINT DEFAULT 0,
    total_paid_currency VARCHAR(3) DEFAULT 'XOF',
    balance_due_amount BIGINT DEFAULT 0,
    balance_due_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Owner responsibility
    owner_id UUID,
    owner_share_percentage DECIMAL(5,2) DEFAULT 100,
    
    -- Appeal information
    appeal_status VARCHAR(50) CHECK (appeal_status IN ('none', 'pending', 'approved', 'denied', 'in_review')),
    appeal_date DATE,
    appeal_reference VARCHAR(100),
    appeal_outcome TEXT,
    
    -- Documents
    assessment_document_url TEXT,
    receipt_document_urls TEXT[],
    appeal_document_urls TEXT[],
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT unique_assessment_per_tenant UNIQUE(tenant_id, property_id, tax_year, tax_period),
    CONSTRAINT chk_tax_rate_valid CHECK (tax_rate >= 0 AND tax_rate <= 1),
    CONSTRAINT chk_tax_amounts_positive CHECK (
        assessed_value_amount >= 0 AND
        tax_amount_amount >= 0 AND
        final_tax_amount_amount >= 0
    )
);

-- Enhanced Tax Payments table (consolidating both payment models)
CREATE TABLE tax.tax_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE RESTRICT,
    assessment_id UUID REFERENCES tax.property_assessments(id) ON DELETE RESTRICT,
    declaration_id UUID, -- For compatibility with existing tax declarations
    property_id UUID NOT NULL,
    
    -- Payment identification
    payment_number VARCHAR(100) NOT NULL,
    payment_reference VARCHAR(255), -- For existing system compatibility
    payment_type VARCHAR(50) NOT NULL DEFAULT 'regular' CHECK (payment_type IN ('regular', 'installment', 'penalty', 'interest', 'adjustment', 'refund', 'declaration', 'advance')),
    
    -- Payment details
    payment_amount_amount BIGINT NOT NULL,
    payment_amount_currency VARCHAR(3) DEFAULT 'XOF',
    payment_date DATE NOT NULL,
    payment_method VARCHAR(50) DEFAULT 'bank_transfer' CHECK (payment_method IN ('bank_transfer', 'check', 'cash', 'online', 'credit_card', 'mobile_money', 'other')),
    
    -- Payment processing
    transaction_reference VARCHAR(255),
    bank_reference VARCHAR(255),
    check_number VARCHAR(50),
    
    -- Receipt information
    receipt_number VARCHAR(100),
    receipt_date DATE,
    receipt_url TEXT,
    
    -- Payer information
    paid_by VARCHAR(50) NOT NULL CHECK (paid_by IN ('owner', 'agency', 'tenant', 'property_manager', 'other')),
    payer_name VARCHAR(255),
    payer_id UUID,
    
    -- Payment allocation
    allocated_to_principal_amount BIGINT DEFAULT 0,
    allocated_to_principal_currency VARCHAR(3) DEFAULT 'XOF',
    allocated_to_penalty_amount BIGINT DEFAULT 0,
    allocated_to_penalty_currency VARCHAR(3) DEFAULT 'XOF',
    allocated_to_interest_amount BIGINT DEFAULT 0,
    allocated_to_interest_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Status tracking
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded')),
    processed_date TIMESTAMP WITH TIME ZONE,
    confirmation_number VARCHAR(100),
    
    -- Refund information
    is_refund BOOLEAN DEFAULT FALSE,
    refund_reason TEXT,
    original_payment_id UUID REFERENCES tax.tax_payments(id),
    
    -- Reconciliation (from existing system)
    is_reconciled BOOLEAN DEFAULT FALSE,
    
    -- Late payment tracking
    is_late BOOLEAN DEFAULT FALSE,
    days_late INTEGER DEFAULT 0,
    penalty_applied_amount BIGINT DEFAULT 0,
    penalty_applied_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Period coverage (for installments)
    tax_year INTEGER NOT NULL,
    quarter INTEGER CHECK (quarter >= 1 AND quarter <= 4),
    period_start DATE,
    period_end DATE,
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1,
    
    -- Constraints
    CONSTRAINT unique_payment_number_per_tenant UNIQUE(tenant_id, payment_number),
    CONSTRAINT chk_payment_amount CHECK (
        (payment_type != 'refund' AND payment_amount_amount > 0) OR
        (payment_type = 'refund' AND payment_amount_amount < 0)
    )
);

-- Tax Payment Schedules table (enhanced installment system)
CREATE TABLE tax.tax_payment_schedules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    assessment_id UUID REFERENCES tax.property_assessments(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    
    -- Schedule details
    schedule_type VARCHAR(50) NOT NULL DEFAULT 'installment' CHECK (schedule_type IN ('installment', 'custom')),
    total_installments INTEGER NOT NULL,
    installment_amount_amount BIGINT NOT NULL,
    installment_amount_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Schedule status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('draft', 'active', 'completed', 'defaulted', 'cancelled')),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    
    -- Payment tracking
    installments_paid INTEGER DEFAULT 0,
    total_paid_amount BIGINT DEFAULT 0,
    total_paid_currency VARCHAR(3) DEFAULT 'XOF',
    balance_remaining_amount BIGINT DEFAULT 0,
    balance_remaining_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Late payment terms
    late_fee_percentage DECIMAL(5,2),
    late_fee_fixed_amount BIGINT DEFAULT 0,
    late_fee_fixed_currency VARCHAR(3) DEFAULT 'XOF',
    grace_period_days INTEGER DEFAULT 0,
    
    -- Agreement reference
    agreement_reference VARCHAR(100),
    approved_by UUID,
    approved_date DATE,
    
    -- Notes
    notes TEXT,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1
);

-- Tax Installments table
CREATE TABLE tax.tax_installments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    schedule_id UUID REFERENCES tax.tax_payment_schedules(id) ON DELETE CASCADE,
    
    -- Installment details
    installment_number INTEGER NOT NULL,
    due_date DATE NOT NULL,
    amount_amount BIGINT NOT NULL,
    amount_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Tax period information
    tax_year INTEGER NOT NULL,
    quarter INTEGER CHECK (quarter >= 1 AND quarter <= 4),
    
    -- Payment tracking
    payment_status VARCHAR(50) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'paid', 'partial', 'overdue', 'waived')),
    paid_amount_amount BIGINT DEFAULT 0,
    paid_amount_currency VARCHAR(3) DEFAULT 'XOF',
    payment_date DATE,
    payment_id UUID REFERENCES tax.tax_payments(id),
    
    -- Late fees
    is_overdue BOOLEAN DEFAULT FALSE,
    days_overdue INTEGER DEFAULT 0,
    penalty_rate DECIMAL(5,2),
    penalty_amount_amount BIGINT DEFAULT 0,
    penalty_amount_currency VARCHAR(3) DEFAULT 'XOF',
    late_fee_applied_amount BIGINT DEFAULT 0,
    late_fee_applied_currency VARCHAR(3) DEFAULT 'XOF',
    late_fee_paid_amount BIGINT DEFAULT 0,
    late_fee_paid_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Reminders
    reminder_sent_count INTEGER DEFAULT 0,
    last_reminder_date DATE,
    
    -- Notes
    notes TEXT,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    
    CONSTRAINT unique_installment_per_schedule UNIQUE(tenant_id, schedule_id, installment_number)
);

-- Tax Declarations table (enhanced from existing system)
CREATE TABLE tax.tax_declarations (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    
    -- Declaration details
    declaration_number VARCHAR(100) NOT NULL,
    declaration_type VARCHAR(50) NOT NULL CHECK (declaration_type IN ('property', 'rental_income', 'capital_gains', 'annual', 'quarterly')),
    tax_year INTEGER NOT NULL,
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    
    -- Property information
    property_id UUID,
    property_value_amount BIGINT,
    property_value_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Income and expenses
    gross_income_amount BIGINT DEFAULT 0,
    gross_income_currency VARCHAR(3) DEFAULT 'XOF',
    rental_income_amount BIGINT DEFAULT 0,
    rental_income_currency VARCHAR(3) DEFAULT 'XOF',
    deductible_expenses_amount BIGINT DEFAULT 0,
    deductible_expenses_currency VARCHAR(3) DEFAULT 'XOF',
    taxable_income_amount BIGINT DEFAULT 0,
    taxable_income_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Tax calculation
    tax_rate DECIMAL(5,2),
    calculated_tax_amount BIGINT DEFAULT 0,
    calculated_tax_currency VARCHAR(3) DEFAULT 'XOF',
    tax_credits_amount BIGINT DEFAULT 0,
    tax_credits_currency VARCHAR(3) DEFAULT 'XOF',
    tax_due_amount BIGINT DEFAULT 0,
    tax_due_currency VARCHAR(3) DEFAULT 'XOF',
    declared_tax_amount BIGINT DEFAULT 0,
    declared_tax_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Filing information
    filing_date DATE NOT NULL,
    filing_deadline DATE NOT NULL,
    filing_method VARCHAR(50),
    filing_reference VARCHAR(255),
    confirmation_number VARCHAR(255),
    
    -- Status
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'submitted', 'accepted', 'rejected', 'amended', 'paid')),
    submission_date DATE,
    acceptance_date DATE,
    
    -- Amendment information
    is_amendment BOOLEAN DEFAULT FALSE,
    amendment_reason TEXT,
    original_declaration_id UUID REFERENCES tax.tax_declarations(id),
    
    -- Validation
    is_validated BOOLEAN DEFAULT FALSE,
    validation_date DATE,
    validation_notes TEXT,
    validated_by UUID,
    
    -- Supporting documents
    supporting_documents JSONB DEFAULT '[]',
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    CONSTRAINT unique_declaration_number_per_tenant UNIQUE(tenant_id, declaration_number)
);

-- Tax Exemptions table (consolidated)
CREATE TABLE tax.tax_exemptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    
    -- Exemption details
    exemption_type VARCHAR(100) NOT NULL,
    exemption_name VARCHAR(255) NOT NULL,
    exemption_code VARCHAR(50),
    exemption_category VARCHAR(50) CHECK (exemption_category IN ('senior', 'veteran', 'disability', 'homestead', 'agricultural', 'historical', 'religious', 'other')),
    description TEXT,
    
    -- Validity period
    start_date DATE NOT NULL,
    end_date DATE,
    valid_from DATE NOT NULL,
    valid_to DATE,
    tax_years INTEGER[],
    
    -- Exemption value
    exemption_percentage DECIMAL(5,2),
    exemption_amount_amount BIGINT,
    exemption_amount_currency VARCHAR(3) DEFAULT 'XOF',
    max_exemption_amount_amount BIGINT,
    max_exemption_amount_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Eligibility and renewal
    eligibility_criteria TEXT,
    requires_renewal BOOLEAN DEFAULT FALSE,
    renewal_frequency VARCHAR(50),
    next_renewal_date DATE,
    
    -- Approval and status
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'active', 'expired', 'suspended', 'revoked', 'rejected')),
    approval_status VARCHAR(50) DEFAULT 'pending' CHECK (approval_status IN ('pending', 'approved', 'rejected', 'expired')),
    approval_date DATE,
    approved_by VARCHAR(255),
    approval_reference VARCHAR(255),
    
    -- Documentation
    certificate_number VARCHAR(100),
    certificate_url TEXT,
    supporting_documents TEXT[],
    conditions JSONB DEFAULT '[]',
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1
);

-- Tax Documents table
CREATE TABLE tax.tax_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    assessment_id UUID REFERENCES tax.property_assessments(id) ON DELETE CASCADE,
    payment_id UUID REFERENCES tax.tax_payments(id) ON DELETE CASCADE,
    declaration_id UUID REFERENCES tax.tax_declarations(id) ON DELETE CASCADE,
    
    -- Document details
    document_type VARCHAR(100) NOT NULL CHECK (document_type IN (
        'assessment_notice', 'payment_receipt', 'tax_bill', 
        'exemption_certificate', 'appeal_form', 'appeal_decision',
        'payment_reminder', 'delinquency_notice', 'lien_notice',
        'declaration_form', 'correspondence', 'other'
    )),
    document_name VARCHAR(255) NOT NULL,
    document_number VARCHAR(100),
    
    -- File information
    file_url TEXT NOT NULL,
    file_size BIGINT,
    mime_type VARCHAR(100),
    
    -- Document metadata
    issue_date DATE,
    expiry_date DATE,
    tax_year INTEGER,
    
    -- Status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('draft', 'active', 'archived', 'superseded')),
    is_official BOOLEAN DEFAULT FALSE,
    requires_action BOOLEAN DEFAULT FALSE,
    action_due_date DATE,
    
    -- Notes
    description TEXT,
    notes TEXT,
    
    -- Audit
    uploaded_by UUID NOT NULL,
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    verified_by UUID,
    verified_at TIMESTAMP WITH TIME ZONE,
    
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1
);

-- Tax Reminders table
CREATE TABLE tax.tax_reminders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    assessment_id UUID REFERENCES tax.property_assessments(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    
    -- Reminder details
    reminder_type VARCHAR(50) NOT NULL CHECK (reminder_type IN (
        'payment_due', 'payment_overdue', 'delinquency_warning',
        'installment_due', 'assessment_received', 'appeal_deadline',
        'exemption_renewal', 'declaration_due', 'custom'
    )),
    
    -- Scheduling
    scheduled_date TIMESTAMP WITH TIME ZONE NOT NULL,
    days_before_due INTEGER,
    
    -- Recipients
    send_to_owner BOOLEAN DEFAULT TRUE,
    send_to_agency BOOLEAN DEFAULT TRUE,
    send_to_property_manager BOOLEAN DEFAULT FALSE,
    send_to_tenant BOOLEAN DEFAULT FALSE,
    recipient_emails TEXT[],
    
    -- Message content
    subject VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    
    -- Delivery status
    status VARCHAR(50) DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'sent', 'failed', 'cancelled')),
    sent_at TIMESTAMP WITH TIME ZONE,
    delivery_attempts INTEGER DEFAULT 0,
    last_error TEXT,
    
    -- Response tracking
    acknowledged BOOLEAN DEFAULT FALSE,
    acknowledged_by UUID,
    acknowledged_at TIMESTAMP WITH TIME ZONE,
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    version INTEGER DEFAULT 1
);

-- Tax Legal Proceedings table (enhanced)
CREATE TABLE tax.tax_legal_proceedings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    tax_account_id UUID NOT NULL REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    
    -- Case details
    case_number VARCHAR(100) NOT NULL,
    case_type VARCHAR(50) NOT NULL CHECK (case_type IN ('audit', 'appeal', 'dispute', 'collection', 'criminal', 'lien', 'foreclosure')),
    
    -- Parties
    initiated_by VARCHAR(255) NOT NULL,
    tax_authority VARCHAR(255) NOT NULL,
    legal_representative VARCHAR(255),
    
    -- Amounts
    disputed_amount_amount BIGINT,
    disputed_amount_currency VARCHAR(3) DEFAULT 'XOF',
    penalty_amount_amount BIGINT,
    penalty_amount_currency VARCHAR(3) DEFAULT 'XOF',
    interest_amount_amount BIGINT,
    interest_amount_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Status
    status VARCHAR(50) DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'settled', 'closed', 'appealed')),
    
    -- Dates
    filing_date DATE NOT NULL,
    hearing_date DATE,
    decision_date DATE,
    appeal_deadline DATE,
    
    -- Outcome
    outcome VARCHAR(50),
    settlement_amount_amount BIGINT,
    settlement_amount_currency VARCHAR(3) DEFAULT 'XOF',
    payment_plan JSONB,
    
    -- Documents
    case_documents JSONB DEFAULT '[]',
    
    -- Notes
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    version INTEGER DEFAULT 1,
    
    CONSTRAINT unique_case_number_per_tenant UNIQUE(tenant_id, case_number)
);

-- Enhanced Country Tax Configurations table
CREATE TABLE tax.country_configs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    country_code VARCHAR(2) NOT NULL,
    country_name VARCHAR(255) NOT NULL,
    
    -- Tax types and rates
    tax_types JSONB NOT NULL DEFAULT '[]',
    standard_rates JSONB DEFAULT '{}',
    
    -- Property tax configuration
    property_tax_rate DECIMAL(5,2),
    property_tax_calculation_method VARCHAR(50),
    property_tax_exemptions JSONB DEFAULT '[]',
    
    -- Rental income tax
    rental_income_tax_rate DECIMAL(5,2),
    rental_deductible_expenses JSONB DEFAULT '[]',
    
    -- Capital gains tax
    capital_gains_tax_rate DECIMAL(5,2),
    capital_gains_exemptions JSONB DEFAULT '[]',
    
    -- Filing requirements
    filing_deadlines JSONB DEFAULT '{}',
    required_documents JSONB DEFAULT '[]',
    
    -- Payment methods and schedules
    accepted_payment_methods JSONB DEFAULT '[]',
    supported_payment_schedules JSONB DEFAULT '["quarterly", "annual"]',
    
    -- Penalties and interest
    late_filing_penalty_rate DECIMAL(5,2),
    late_payment_penalty_rate DECIMAL(5,2),
    interest_rate DECIMAL(5,2),
    grace_period_days INTEGER DEFAULT 0,
    
    -- Regional settings
    currency VARCHAR(3) NOT NULL,
    language VARCHAR(3) DEFAULT 'en',
    legal_system VARCHAR(50) DEFAULT 'common_law',
    
    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    effective_from DATE NOT NULL,
    effective_to DATE,
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1,
    
    CONSTRAINT unique_active_country UNIQUE(country_code, is_active) DEFERRABLE INITIALLY DEFERRED
);

-- Create comprehensive indexes for optimal performance and tenant separation

-- Tax Accounts indexes
CREATE INDEX idx_tax_accounts_tenant ON tax.tax_accounts(tenant_id);
CREATE INDEX idx_tax_accounts_tenant_property ON tax.tax_accounts(tenant_id, property_id);
CREATE INDEX idx_tax_accounts_tenant_owner ON tax.tax_accounts(tenant_id, owner_id);
CREATE INDEX idx_tax_accounts_tax_identifier ON tax.tax_accounts(tenant_id, tax_identifier);
CREATE INDEX idx_tax_accounts_status ON tax.tax_accounts(tenant_id, status);
CREATE INDEX idx_tax_accounts_country ON tax.tax_accounts(country);
CREATE INDEX idx_tax_accounts_compliance ON tax.tax_accounts(tenant_id, is_compliant);
CREATE INDEX idx_tax_accounts_property_manager ON tax.tax_accounts(property_manager_id) WHERE property_manager_id IS NOT NULL;
CREATE INDEX idx_tax_accounts_next_payment ON tax.tax_accounts(tenant_id, next_payment_due) WHERE next_payment_due IS NOT NULL;

-- Property Assessments indexes
CREATE INDEX idx_property_assessments_tenant ON tax.property_assessments(tenant_id);
CREATE INDEX idx_property_assessments_tax_account ON tax.property_assessments(tenant_id, tax_account_id);
CREATE INDEX idx_property_assessments_property ON tax.property_assessments(tenant_id, property_id);
CREATE INDEX idx_property_assessments_year ON tax.property_assessments(tenant_id, tax_year);
CREATE INDEX idx_property_assessments_status ON tax.property_assessments(tenant_id, payment_status);
CREATE INDEX idx_property_assessments_due_date ON tax.property_assessments(tenant_id, due_date);
CREATE INDEX idx_property_assessments_owner ON tax.property_assessments(tenant_id, owner_id) WHERE owner_id IS NOT NULL;
CREATE INDEX idx_property_assessments_overdue ON tax.property_assessments(tenant_id, due_date, payment_status) WHERE payment_status IN ('overdue', 'delinquent');

-- Tax Payments indexes
CREATE INDEX idx_tax_payments_tenant ON tax.tax_payments(tenant_id);
CREATE INDEX idx_tax_payments_tax_account ON tax.tax_payments(tenant_id, tax_account_id);
CREATE INDEX idx_tax_payments_assessment ON tax.tax_payments(tenant_id, assessment_id) WHERE assessment_id IS NOT NULL;
CREATE INDEX idx_tax_payments_property ON tax.tax_payments(tenant_id, property_id);
CREATE INDEX idx_tax_payments_date ON tax.tax_payments(tenant_id, payment_date);
CREATE INDEX idx_tax_payments_status ON tax.tax_payments(tenant_id, status);
CREATE INDEX idx_tax_payments_payer ON tax.tax_payments(tenant_id, payer_id) WHERE payer_id IS NOT NULL;
CREATE INDEX idx_tax_payments_year ON tax.tax_payments(tenant_id, tax_year);
CREATE INDEX idx_tax_payments_reconciled ON tax.tax_payments(tenant_id, is_reconciled);

-- Tax Payment Schedules indexes
CREATE INDEX idx_tax_payment_schedules_tenant ON tax.tax_payment_schedules(tenant_id);
CREATE INDEX idx_tax_payment_schedules_tax_account ON tax.tax_payment_schedules(tenant_id, tax_account_id);
CREATE INDEX idx_tax_payment_schedules_assessment ON tax.tax_payment_schedules(tenant_id, assessment_id) WHERE assessment_id IS NOT NULL;
CREATE INDEX idx_tax_payment_schedules_property ON tax.tax_payment_schedules(tenant_id, property_id);
CREATE INDEX idx_tax_payment_schedules_status ON tax.tax_payment_schedules(tenant_id, status);

-- Tax Installments indexes
CREATE INDEX idx_tax_installments_tenant ON tax.tax_installments(tenant_id);
CREATE INDEX idx_tax_installments_tax_account ON tax.tax_installments(tenant_id, tax_account_id);
CREATE INDEX idx_tax_installments_schedule ON tax.tax_installments(tenant_id, schedule_id) WHERE schedule_id IS NOT NULL;
CREATE INDEX idx_tax_installments_due ON tax.tax_installments(tenant_id, due_date);
CREATE INDEX idx_tax_installments_status ON tax.tax_installments(tenant_id, payment_status);
CREATE INDEX idx_tax_installments_overdue ON tax.tax_installments(tenant_id, due_date, is_overdue) WHERE is_overdue = TRUE;

-- Tax Declarations indexes
CREATE INDEX idx_tax_declarations_tenant ON tax.tax_declarations(tenant_id);
CREATE INDEX idx_tax_declarations_tax_account ON tax.tax_declarations(tenant_id, tax_account_id);
CREATE INDEX idx_tax_declarations_year ON tax.tax_declarations(tenant_id, tax_year);
CREATE INDEX idx_tax_declarations_status ON tax.tax_declarations(tenant_id, status);
CREATE INDEX idx_tax_declarations_property ON tax.tax_declarations(tenant_id, property_id) WHERE property_id IS NOT NULL;
CREATE INDEX idx_tax_declarations_filing_deadline ON tax.tax_declarations(tenant_id, filing_deadline);

-- Tax Exemptions indexes
CREATE INDEX idx_tax_exemptions_tenant ON tax.tax_exemptions(tenant_id);
CREATE INDEX idx_tax_exemptions_tax_account ON tax.tax_exemptions(tenant_id, tax_account_id);
CREATE INDEX idx_tax_exemptions_property ON tax.tax_exemptions(tenant_id, property_id);
CREATE INDEX idx_tax_exemptions_status ON tax.tax_exemptions(tenant_id, status);
CREATE INDEX idx_tax_exemptions_renewal ON tax.tax_exemptions(tenant_id, next_renewal_date) WHERE requires_renewal = TRUE;
CREATE INDEX idx_tax_exemptions_validity ON tax.tax_exemptions(tenant_id, valid_from, valid_to);

-- Tax Documents indexes
CREATE INDEX idx_tax_documents_tenant ON tax.tax_documents(tenant_id);
CREATE INDEX idx_tax_documents_tax_account ON tax.tax_documents(tenant_id, tax_account_id);
CREATE INDEX idx_tax_documents_property ON tax.tax_documents(tenant_id, property_id);
CREATE INDEX idx_tax_documents_assessment ON tax.tax_documents(tenant_id, assessment_id) WHERE assessment_id IS NOT NULL;
CREATE INDEX idx_tax_documents_type ON tax.tax_documents(tenant_id, document_type);
CREATE INDEX idx_tax_documents_year ON tax.tax_documents(tenant_id, tax_year) WHERE tax_year IS NOT NULL;

-- Tax Reminders indexes
CREATE INDEX idx_tax_reminders_tenant ON tax.tax_reminders(tenant_id);
CREATE INDEX idx_tax_reminders_tax_account ON tax.tax_reminders(tenant_id, tax_account_id);
CREATE INDEX idx_tax_reminders_assessment ON tax.tax_reminders(tenant_id, assessment_id) WHERE assessment_id IS NOT NULL;
CREATE INDEX idx_tax_reminders_scheduled ON tax.tax_reminders(tenant_id, scheduled_date, status) WHERE status = 'scheduled';

-- Tax Legal Proceedings indexes
CREATE INDEX idx_tax_legal_proceedings_tenant ON tax.tax_legal_proceedings(tenant_id);
CREATE INDEX idx_tax_legal_proceedings_tax_account ON tax.tax_legal_proceedings(tenant_id, tax_account_id);
CREATE INDEX idx_tax_legal_proceedings_status ON tax.tax_legal_proceedings(tenant_id, status);
CREATE INDEX idx_tax_legal_proceedings_type ON tax.tax_legal_proceedings(tenant_id, case_type);

-- Country Configs indexes
CREATE INDEX idx_country_configs_active ON tax.country_configs(country_code, is_active) WHERE is_active = TRUE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop all tables in reverse dependency order
DROP TABLE IF EXISTS tax.tax_reminders CASCADE;
DROP TABLE IF EXISTS tax.tax_documents CASCADE;
DROP TABLE IF EXISTS tax.tax_legal_proceedings CASCADE;
DROP TABLE IF EXISTS tax.tax_exemptions CASCADE;
DROP TABLE IF EXISTS tax.tax_installments CASCADE;
DROP TABLE IF EXISTS tax.tax_payment_schedules CASCADE;
DROP TABLE IF EXISTS tax.tax_declarations CASCADE;
DROP TABLE IF EXISTS tax.tax_payments CASCADE;
DROP TABLE IF EXISTS tax.property_assessments CASCADE;
DROP TABLE IF EXISTS tax.tax_accounts CASCADE;
DROP TABLE IF EXISTS tax.country_configs CASCADE;

-- +goose StatementEnd
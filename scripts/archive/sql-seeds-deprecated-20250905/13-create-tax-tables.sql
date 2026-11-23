-- MAAGI Tax Module - Database Tables Creation
-- This script creates all tax-related tables with proper relationships, indexes, and security

\echo 'Creating tax module tables and constraints...';

-- Create tax_accounts table
CREATE TABLE tax.tax_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Core relationships
    property_id UUID NOT NULL,
    owner_id UUID NOT NULL,
    
    -- Tax identification
    tax_identifier VARCHAR(100) NOT NULL,
    country CHAR(2) NOT NULL, -- ISO country code (SN, GH, NG, SL, LR)
    
    -- Assessment details
    current_assessment_amount BIGINT NOT NULL DEFAULT 0, -- Amount in smallest currency unit
    current_assessment_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Payment configuration
    payment_schedule tax.payment_schedule NOT NULL DEFAULT 'quarterly',
    
    -- Status and compliance
    status tax.tax_account_status NOT NULL DEFAULT 'active',
    is_compliant BOOLEAN DEFAULT TRUE,
    compliance_score DECIMAL(5,2) DEFAULT 100.00, -- 0-100 score
    last_compliance_check TIMESTAMPTZ,
    
    -- Tax year
    tax_year INTEGER NOT NULL,
    
    -- Geographic and jurisdictional information
    tax_jurisdiction VARCHAR(100),
    local_tax_code VARCHAR(50),
    
    -- Suspension/closure information
    suspension_reason TEXT,
    suspended_at TIMESTAMPTZ,
    suspended_by UUID,
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tax_accounts_country CHECK (country IN ('SN', 'GH', 'NG', 'SL', 'LR')),
    CONSTRAINT chk_tax_accounts_currency CHECK (current_assessment_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')),
    CONSTRAINT chk_tax_accounts_tax_year CHECK (tax_year >= 2000 AND tax_year <= 2100),
    CONSTRAINT chk_tax_accounts_compliance_score CHECK (compliance_score >= 0 AND compliance_score <= 100),
    CONSTRAINT chk_tax_accounts_assessment_positive CHECK (current_assessment_amount >= 0),
    
    -- Unique constraint for tax identifier per tenant
    CONSTRAINT uk_tax_accounts_identifier UNIQUE (tenant_id, tax_identifier)
);

-- Create tax_installments table
CREATE TABLE tax.tax_installments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Relationships
    tax_account_id UUID NOT NULL,
    
    -- Installment details
    installment_number INTEGER NOT NULL, -- 1, 2, 3, 4 for quarterly
    tax_year INTEGER NOT NULL,
    
    -- Amount details
    amount BIGINT NOT NULL, -- Amount in smallest currency unit
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Dates
    due_date TIMESTAMPTZ NOT NULL,
    
    -- Status
    status tax.installment_status NOT NULL DEFAULT 'pending',
    
    -- Payment tracking
    paid_amount BIGINT DEFAULT 0,
    paid_date TIMESTAMPTZ,
    
    -- Late payment information
    is_overdue BOOLEAN DEFAULT FALSE,
    days_overdue INTEGER DEFAULT 0,
    penalty_amount BIGINT DEFAULT 0,
    penalty_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tax_installments_currency CHECK (currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')),
    CONSTRAINT chk_tax_installments_penalty_currency CHECK (penalty_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')),
    CONSTRAINT chk_tax_installments_tax_year CHECK (tax_year >= 2000 AND tax_year <= 2100),
    CONSTRAINT chk_tax_installments_number CHECK (installment_number >= 1 AND installment_number <= 12),
    CONSTRAINT chk_tax_installments_amounts CHECK (amount > 0 AND paid_amount >= 0 AND penalty_amount >= 0),
    CONSTRAINT chk_tax_installments_days_overdue CHECK (days_overdue >= 0),
    
    -- Foreign key constraints
    CONSTRAINT fk_tax_installments_account FOREIGN KEY (tax_account_id) REFERENCES tax.tax_accounts(id) ON DELETE CASCADE,
    
    -- Unique constraint for installment per account per year
    CONSTRAINT uk_tax_installments_account_year_number UNIQUE (tax_account_id, tax_year, installment_number)
);

-- Create tax_payments table
CREATE TABLE tax.tax_payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Relationships
    tax_account_id UUID NOT NULL,
    installment_id UUID, -- Optional: can be general payment
    
    -- Payment identification
    payment_reference VARCHAR(100) NOT NULL UNIQUE,
    external_reference VARCHAR(255),
    receipt_number VARCHAR(100),
    
    -- Payment details
    amount BIGINT NOT NULL, -- Amount in smallest currency unit
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    payment_method tax.tax_payment_method NOT NULL,
    
    -- Status and processing
    status tax.tax_payment_status NOT NULL DEFAULT 'pending',
    
    -- Tax period information
    tax_year INTEGER NOT NULL,
    quarter INTEGER, -- 1-4 for quarterly payments
    
    -- Payment processing
    processed_at TIMESTAMPTZ,
    bank_reference VARCHAR(255),
    
    -- Late payment handling
    is_late BOOLEAN DEFAULT FALSE,
    days_late INTEGER DEFAULT 0,
    penalty_applied BIGINT DEFAULT 0, -- Penalty amount in smallest currency unit
    penalty_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Reconciliation
    is_reconciled BOOLEAN DEFAULT FALSE,
    reconciled_at TIMESTAMPTZ,
    reconciled_by UUID,
    
    -- Integration with financial module
    financial_transaction_id UUID,
    
    -- Notes and metadata
    payment_notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tax_payments_currency CHECK (currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')),
    CONSTRAINT chk_tax_payments_penalty_currency CHECK (penalty_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')),
    CONSTRAINT chk_tax_payments_tax_year CHECK (tax_year >= 2000 AND tax_year <= 2100),
    CONSTRAINT chk_tax_payments_quarter CHECK (quarter IS NULL OR (quarter >= 1 AND quarter <= 4)),
    CONSTRAINT chk_tax_payments_amounts CHECK (amount > 0 AND penalty_applied >= 0),
    CONSTRAINT chk_tax_payments_days_late CHECK (days_late >= 0),
    
    -- Foreign key constraints
    CONSTRAINT fk_tax_payments_account FOREIGN KEY (tax_account_id) REFERENCES tax.tax_accounts(id) ON DELETE RESTRICT,
    CONSTRAINT fk_tax_payments_installment FOREIGN KEY (installment_id) REFERENCES tax.tax_installments(id) ON DELETE SET NULL
);

-- Create tax_declarations table
CREATE TABLE tax.tax_declarations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Relationships
    tax_account_id UUID NOT NULL,
    
    -- Declaration identification
    filing_reference VARCHAR(100) NOT NULL UNIQUE,
    
    -- Declaration details
    declaration_type tax.declaration_type NOT NULL DEFAULT 'annual',
    tax_year INTEGER NOT NULL,
    
    -- Property and income information
    property_value_amount BIGINT NOT NULL, -- Property value in smallest currency unit
    property_value_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    rental_income_amount BIGINT DEFAULT 0, -- Rental income in smallest currency unit  
    rental_income_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    deductions_amount BIGINT DEFAULT 0, -- Deductions in smallest currency unit
    deductions_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Calculated taxable income
    taxable_income_amount BIGINT NOT NULL, -- Calculated taxable amount
    taxable_income_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Status and workflow
    status tax.declaration_status NOT NULL DEFAULT 'draft',
    
    -- Amendment information
    is_amendment BOOLEAN DEFAULT FALSE,
    original_declaration_id UUID, -- Reference to original declaration if this is an amendment
    amendment_reason TEXT,
    
    -- Submission details
    submitted_by UUID,
    submission_date TIMESTAMPTZ,
    
    -- Validation and approval
    is_validated BOOLEAN DEFAULT FALSE,
    validated_by UUID,
    validation_date TIMESTAMPTZ,
    validation_notes TEXT,
    
    -- Supporting documents
    supporting_documents JSONB DEFAULT '[]', -- Array of document references
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tax_declarations_currencies CHECK (
        property_value_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD') AND
        rental_income_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD') AND
        deductions_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD') AND
        taxable_income_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')
    ),
    CONSTRAINT chk_tax_declarations_tax_year CHECK (tax_year >= 2000 AND tax_year <= 2100),
    CONSTRAINT chk_tax_declarations_amounts CHECK (
        property_value_amount >= 0 AND 
        rental_income_amount >= 0 AND 
        deductions_amount >= 0 AND 
        taxable_income_amount >= 0
    ),
    
    -- Foreign key constraints
    CONSTRAINT fk_tax_declarations_account FOREIGN KEY (tax_account_id) REFERENCES tax.tax_accounts(id) ON DELETE RESTRICT,
    CONSTRAINT fk_tax_declarations_original FOREIGN KEY (original_declaration_id) REFERENCES tax.tax_declarations(id) ON DELETE SET NULL
);

-- Create tax_notices table
CREATE TABLE tax.tax_notices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Relationships
    tax_account_id UUID NOT NULL,
    
    -- Notice identification
    notice_number VARCHAR(100) NOT NULL UNIQUE,
    
    -- Notice details
    notice_type tax.notice_type NOT NULL,
    title VARCHAR(500) NOT NULL,
    description TEXT NOT NULL,
    
    -- Status and workflow
    status tax.notice_status NOT NULL DEFAULT 'draft',
    
    -- Priority and urgency
    priority_level INTEGER DEFAULT 1, -- 1-5 scale
    is_urgent BOOLEAN DEFAULT FALSE,
    
    -- Dates
    issued_date TIMESTAMPTZ,
    due_date TIMESTAMPTZ,
    acknowledged_date TIMESTAMPTZ,
    response_date TIMESTAMPTZ,
    
    -- Amount information (if applicable)
    amount BIGINT DEFAULT 0, -- Amount in smallest currency unit
    currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Documents and attachments
    attachments JSONB DEFAULT '[]', -- Array of document references
    
    -- Response handling
    requires_response BOOLEAN DEFAULT FALSE,
    response_instructions TEXT,
    taxpayer_response TEXT,
    
    -- Legal implications
    has_legal_implications BOOLEAN DEFAULT FALSE,
    legal_deadline TIMESTAMPTZ,
    
    -- Delivery information
    delivery_method VARCHAR(50), -- 'email', 'postal', 'hand_delivery', 'electronic'
    delivery_address TEXT,
    delivery_status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'sent', 'delivered', 'failed'
    delivery_attempts INTEGER DEFAULT 0,
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tax_notices_currency CHECK (currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')),
    CONSTRAINT chk_tax_notices_priority CHECK (priority_level >= 1 AND priority_level <= 5),
    CONSTRAINT chk_tax_notices_amount CHECK (amount >= 0),
    CONSTRAINT chk_tax_notices_delivery_attempts CHECK (delivery_attempts >= 0),
    
    -- Foreign key constraints
    CONSTRAINT fk_tax_notices_account FOREIGN KEY (tax_account_id) REFERENCES tax.tax_accounts(id) ON DELETE RESTRICT
);

-- Create tax_legal_proceedings table
CREATE TABLE tax.tax_legal_proceedings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    version BIGINT DEFAULT 0,
    
    -- Tenant isolation (CRITICAL)
    tenant_id UUID NOT NULL,
    
    -- Relationships
    tax_account_id UUID NOT NULL,
    
    -- Proceeding identification
    case_number VARCHAR(100) NOT NULL UNIQUE,
    court_reference VARCHAR(100),
    
    -- Proceeding details
    proceeding_type tax.legal_proceeding_type NOT NULL,
    status tax.legal_proceeding_status NOT NULL DEFAULT 'initiated',
    
    -- Case information
    title VARCHAR(500) NOT NULL,
    description TEXT NOT NULL,
    legal_basis TEXT,
    
    -- Amount in dispute
    disputed_amount BIGINT DEFAULT 0, -- Amount in smallest currency unit
    disputed_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Timeline
    initiated_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    hearing_date TIMESTAMPTZ,
    judgment_date TIMESTAMPTZ,
    appeal_deadline TIMESTAMPTZ,
    
    -- Legal representation
    taxpayer_lawyer VARCHAR(255),
    government_lawyer VARCHAR(255),
    court_name VARCHAR(255),
    judge_name VARCHAR(255),
    
    -- Outcome and resolution
    judgment_summary TEXT,
    awarded_amount BIGINT DEFAULT 0, -- Final awarded amount
    awarded_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    
    -- Appeal information
    is_appealed BOOLEAN DEFAULT FALSE,
    appeal_date TIMESTAMPTZ,
    appeal_outcome TEXT,
    
    -- Documents and evidence
    legal_documents JSONB DEFAULT '[]', -- Array of document references
    evidence_submitted JSONB DEFAULT '[]',
    
    -- Settlement information
    is_settled BOOLEAN DEFAULT FALSE,
    settlement_amount BIGINT DEFAULT 0,
    settlement_currency CHAR(3) NOT NULL DEFAULT 'XOF',
    settlement_date TIMESTAMPTZ,
    settlement_terms TEXT,
    
    -- Compliance impact
    affects_compliance BOOLEAN DEFAULT TRUE,
    compliance_notes TEXT,
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    CONSTRAINT chk_tax_legal_proceedings_currencies CHECK (
        disputed_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD') AND
        awarded_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD') AND
        settlement_currency IN ('XOF', 'GHS', 'NGN', 'SLE', 'LRD')
    ),
    CONSTRAINT chk_tax_legal_proceedings_amounts CHECK (
        disputed_amount >= 0 AND 
        awarded_amount >= 0 AND 
        settlement_amount >= 0
    ),
    
    -- Foreign key constraints
    CONSTRAINT fk_tax_legal_proceedings_account FOREIGN KEY (tax_account_id) REFERENCES tax.tax_accounts(id) ON DELETE RESTRICT
);

\echo 'Creating indexes for optimal performance...';

-- Tax Accounts Indexes (CRITICAL for performance)
CREATE INDEX idx_tax_accounts_tenant_id ON tax.tax_accounts(tenant_id);
CREATE INDEX idx_tax_accounts_property ON tax.tax_accounts(tenant_id, property_id);
CREATE INDEX idx_tax_accounts_owner ON tax.tax_accounts(tenant_id, owner_id);
CREATE INDEX idx_tax_accounts_identifier ON tax.tax_accounts(tenant_id, tax_identifier);
CREATE INDEX idx_tax_accounts_country ON tax.tax_accounts(tenant_id, country);
CREATE INDEX idx_tax_accounts_status ON tax.tax_accounts(tenant_id, status);
CREATE INDEX idx_tax_accounts_compliance ON tax.tax_accounts(tenant_id, is_compliant, compliance_score);
CREATE INDEX idx_tax_accounts_tax_year ON tax.tax_accounts(tenant_id, tax_year);
CREATE INDEX idx_tax_accounts_jurisdiction ON tax.tax_accounts(tenant_id, tax_jurisdiction);
CREATE INDEX idx_tax_accounts_created_at ON tax.tax_accounts(tenant_id, created_at DESC);

-- Tax Installments Indexes
CREATE INDEX idx_tax_installments_tenant_id ON tax.tax_installments(tenant_id);
CREATE INDEX idx_tax_installments_account ON tax.tax_installments(tenant_id, tax_account_id);
CREATE INDEX idx_tax_installments_due_date ON tax.tax_installments(tenant_id, due_date);
CREATE INDEX idx_tax_installments_status ON tax.tax_installments(tenant_id, status);
CREATE INDEX idx_tax_installments_tax_year ON tax.tax_installments(tenant_id, tax_year);
CREATE INDEX idx_tax_installments_overdue ON tax.tax_installments(tenant_id, is_overdue) WHERE is_overdue = TRUE;
CREATE INDEX idx_tax_installments_pending ON tax.tax_installments(tenant_id, due_date) WHERE status = 'pending';
CREATE INDEX idx_tax_installments_account_year ON tax.tax_installments(tax_account_id, tax_year, installment_number);

-- Tax Payments Indexes
CREATE INDEX idx_tax_payments_tenant_id ON tax.tax_payments(tenant_id);
CREATE INDEX idx_tax_payments_account ON tax.tax_payments(tenant_id, tax_account_id);
CREATE INDEX idx_tax_payments_installment ON tax.tax_payments(tenant_id, installment_id) WHERE installment_id IS NOT NULL;
CREATE INDEX idx_tax_payments_reference ON tax.tax_payments(payment_reference);
CREATE INDEX idx_tax_payments_external_ref ON tax.tax_payments(external_reference) WHERE external_reference IS NOT NULL;
CREATE INDEX idx_tax_payments_status ON tax.tax_payments(tenant_id, status);
CREATE INDEX idx_tax_payments_tax_year ON tax.tax_payments(tenant_id, tax_year);
CREATE INDEX idx_tax_payments_method ON tax.tax_payments(tenant_id, payment_method);
CREATE INDEX idx_tax_payments_processed ON tax.tax_payments(tenant_id, processed_at DESC) WHERE processed_at IS NOT NULL;
CREATE INDEX idx_tax_payments_reconciled ON tax.tax_payments(tenant_id, is_reconciled);
CREATE INDEX idx_tax_payments_late ON tax.tax_payments(tenant_id, is_late) WHERE is_late = TRUE;
CREATE INDEX idx_tax_payments_financial ON tax.tax_payments(financial_transaction_id) WHERE financial_transaction_id IS NOT NULL;

-- Tax Declarations Indexes
CREATE INDEX idx_tax_declarations_tenant_id ON tax.tax_declarations(tenant_id);
CREATE INDEX idx_tax_declarations_account ON tax.tax_declarations(tenant_id, tax_account_id);
CREATE INDEX idx_tax_declarations_filing_ref ON tax.tax_declarations(filing_reference);
CREATE INDEX idx_tax_declarations_type ON tax.tax_declarations(tenant_id, declaration_type);
CREATE INDEX idx_tax_declarations_tax_year ON tax.tax_declarations(tenant_id, tax_year);
CREATE INDEX idx_tax_declarations_status ON tax.tax_declarations(tenant_id, status);
CREATE INDEX idx_tax_declarations_submission ON tax.tax_declarations(tenant_id, submission_date DESC) WHERE submission_date IS NOT NULL;
CREATE INDEX idx_tax_declarations_validation ON tax.tax_declarations(tenant_id, is_validated);
CREATE INDEX idx_tax_declarations_amendment ON tax.tax_declarations(tenant_id, is_amendment) WHERE is_amendment = TRUE;
CREATE INDEX idx_tax_declarations_original ON tax.tax_declarations(original_declaration_id) WHERE original_declaration_id IS NOT NULL;

-- Tax Notices Indexes
CREATE INDEX idx_tax_notices_tenant_id ON tax.tax_notices(tenant_id);
CREATE INDEX idx_tax_notices_account ON tax.tax_notices(tenant_id, tax_account_id);
CREATE INDEX idx_tax_notices_number ON tax.tax_notices(notice_number);
CREATE INDEX idx_tax_notices_type ON tax.tax_notices(tenant_id, notice_type);
CREATE INDEX idx_tax_notices_status ON tax.tax_notices(tenant_id, status);
CREATE INDEX idx_tax_notices_priority ON tax.tax_notices(tenant_id, priority_level, is_urgent);
CREATE INDEX idx_tax_notices_issued ON tax.tax_notices(tenant_id, issued_date DESC) WHERE issued_date IS NOT NULL;
CREATE INDEX idx_tax_notices_due ON tax.tax_notices(tenant_id, due_date) WHERE due_date IS NOT NULL;
CREATE INDEX idx_tax_notices_urgent ON tax.tax_notices(tenant_id, due_date) WHERE is_urgent = TRUE;
CREATE INDEX idx_tax_notices_response_required ON tax.tax_notices(tenant_id, requires_response) WHERE requires_response = TRUE;
CREATE INDEX idx_tax_notices_legal ON tax.tax_notices(tenant_id, has_legal_implications) WHERE has_legal_implications = TRUE;

-- Tax Legal Proceedings Indexes
CREATE INDEX idx_tax_legal_proceedings_tenant_id ON tax.tax_legal_proceedings(tenant_id);
CREATE INDEX idx_tax_legal_proceedings_account ON tax.tax_legal_proceedings(tenant_id, tax_account_id);
CREATE INDEX idx_tax_legal_proceedings_case ON tax.tax_legal_proceedings(case_number);
CREATE INDEX idx_tax_legal_proceedings_type ON tax.tax_legal_proceedings(tenant_id, proceeding_type);
CREATE INDEX idx_tax_legal_proceedings_status ON tax.tax_legal_proceedings(tenant_id, status);
CREATE INDEX idx_tax_legal_proceedings_initiated ON tax.tax_legal_proceedings(tenant_id, initiated_date DESC);
CREATE INDEX idx_tax_legal_proceedings_hearing ON tax.tax_legal_proceedings(tenant_id, hearing_date) WHERE hearing_date IS NOT NULL;
CREATE INDEX idx_tax_legal_proceedings_settlement ON tax.tax_legal_proceedings(tenant_id, is_settled);
CREATE INDEX idx_tax_legal_proceedings_appeal ON tax.tax_legal_proceedings(tenant_id, is_appealed) WHERE is_appealed = TRUE;

\echo 'Setting up Row Level Security (RLS) for tenant isolation...';

-- Enable RLS on all tax tables
ALTER TABLE tax.tax_accounts ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_installments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_declarations ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_notices ENABLE ROW LEVEL SECURITY;
ALTER TABLE tax.tax_legal_proceedings ENABLE ROW LEVEL SECURITY;

-- Create RLS policies for tenant isolation
-- Tax Accounts
CREATE POLICY tenant_isolation_tax_accounts ON tax.tax_accounts
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Tax Installments
CREATE POLICY tenant_isolation_tax_installments ON tax.tax_installments
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Tax Payments
CREATE POLICY tenant_isolation_tax_payments ON tax.tax_payments
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Tax Declarations
CREATE POLICY tenant_isolation_tax_declarations ON tax.tax_declarations
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Tax Notices
CREATE POLICY tenant_isolation_tax_notices ON tax.tax_notices
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

-- Tax Legal Proceedings
CREATE POLICY tenant_isolation_tax_legal_proceedings ON tax.tax_legal_proceedings
    FOR ALL
    TO public
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid);

\echo 'Tax module database tables created successfully!';
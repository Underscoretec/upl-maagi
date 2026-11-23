-- +goose Up
-- +goose StatementBegin
-- Create property tax management tables

-- Property tax assessments table
CREATE TABLE property.tax_assessments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    
    -- Assessment identification
    assessment_number VARCHAR(100) NOT NULL,
    tax_year INTEGER NOT NULL,
    tax_period VARCHAR(50) NOT NULL DEFAULT 'annual' CHECK (tax_period IN ('annual', 'semi_annual', 'quarterly', 'monthly')),
    
    -- Assessment details
    assessed_value DECIMAL(15,2) NOT NULL,
    tax_rate DECIMAL(8,6) NOT NULL, -- e.g., 0.012500 for 1.25%
    tax_amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Tax authority information
    tax_authority VARCHAR(255) NOT NULL,
    tax_authority_reference VARCHAR(100),
    tax_jurisdiction VARCHAR(255),
    property_tax_id VARCHAR(100), -- Property's tax identification number
    
    -- Assessment dates
    assessment_date DATE NOT NULL,
    issued_date DATE NOT NULL,
    due_date DATE NOT NULL,
    delinquent_date DATE, -- When penalties start
    
    -- Exemptions and adjustments
    exemptions JSONB DEFAULT '{}', -- {"senior": 5000, "homestead": 10000}
    exemption_amount DECIMAL(15,2) DEFAULT 0,
    adjustments JSONB DEFAULT '{}', -- {"reason": "appeal", "amount": -1000}
    adjustment_amount DECIMAL(15,2) DEFAULT 0,
    final_tax_amount DECIMAL(15,2) NOT NULL, -- After exemptions and adjustments
    
    -- Property details snapshot
    property_type VARCHAR(50),
    property_use VARCHAR(50), -- residential, commercial, industrial
    land_area DECIMAL(10,2), -- in square meters
    building_area DECIMAL(10,2), -- in square meters
    
    -- Payment status
    payment_status VARCHAR(50) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'partial', 'paid', 'overdue', 'delinquent', 'waived')),
    total_paid DECIMAL(15,2) DEFAULT 0,
    balance_due DECIMAL(15,2),
    
    -- Owner responsibility
    owner_id UUID, -- Owner responsible for this tax period
    owner_share_percentage DECIMAL(5,2) DEFAULT 100, -- If split between owners
    
    -- Appeal information
    appeal_status VARCHAR(50) CHECK (appeal_status IN ('none', 'pending', 'approved', 'denied', 'in_review')),
    appeal_date DATE,
    appeal_reference VARCHAR(100),
    appeal_outcome TEXT,
    
    -- Documents
    assessment_document_url TEXT,
    receipt_document_urls TEXT[], -- Array of receipt URLs
    appeal_document_urls TEXT[], -- Array of appeal document URLs
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE,
    
    -- Constraints
    CONSTRAINT chk_tax_amount_positive CHECK (tax_amount >= 0),
    CONSTRAINT chk_tax_rate_valid CHECK (tax_rate >= 0 AND tax_rate <= 1),
    UNIQUE(tenant_id, property_id, tax_year, tax_period)
);

-- Property tax payments table
CREATE TABLE property.tax_payments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    assessment_id UUID NOT NULL REFERENCES property.tax_assessments(id) ON DELETE RESTRICT,
    property_id UUID NOT NULL,
    
    -- Payment identification
    payment_number VARCHAR(100) NOT NULL,
    payment_type VARCHAR(50) NOT NULL DEFAULT 'regular' CHECK (payment_type IN ('regular', 'installment', 'penalty', 'interest', 'adjustment', 'refund')),
    
    -- Payment details
    payment_amount DECIMAL(15,2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'XOF',
    payment_date DATE NOT NULL,
    payment_method VARCHAR(50) DEFAULT 'bank_transfer' CHECK (payment_method IN ('bank_transfer', 'check', 'cash', 'online', 'credit_card', 'other')),
    
    -- Payment processing
    transaction_reference VARCHAR(255),
    bank_reference VARCHAR(255),
    check_number VARCHAR(50),
    
    -- Receipt information
    receipt_number VARCHAR(100),
    receipt_date DATE,
    receipt_url TEXT,
    
    -- Payer information
    paid_by VARCHAR(50) NOT NULL CHECK (paid_by IN ('owner', 'agency', 'tenant', 'other')),
    payer_name VARCHAR(255),
    payer_id UUID, -- Reference to owner/tenant/user
    
    -- Payment allocation
    allocated_to_principal DECIMAL(15,2),
    allocated_to_penalty DECIMAL(15,2) DEFAULT 0,
    allocated_to_interest DECIMAL(15,2) DEFAULT 0,
    
    -- Status tracking
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'completed', 'failed', 'cancelled', 'refunded')),
    processed_date TIMESTAMP WITH TIME ZONE,
    confirmation_number VARCHAR(100),
    
    -- Refund information (if applicable)
    is_refund BOOLEAN DEFAULT FALSE,
    refund_reason TEXT,
    original_payment_id UUID REFERENCES property.tax_payments(id),
    
    -- Notes and metadata
    notes TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    
    -- Constraints
    CONSTRAINT chk_payment_amount CHECK (
        (payment_type != 'refund' AND payment_amount > 0) OR
        (payment_type = 'refund' AND payment_amount < 0)
    )
);

-- Tax payment schedules table
CREATE TABLE property.tax_payment_schedules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    assessment_id UUID NOT NULL REFERENCES property.tax_assessments(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    
    -- Schedule details
    schedule_type VARCHAR(50) NOT NULL DEFAULT 'installment' CHECK (schedule_type IN ('installment', 'custom')),
    total_installments INTEGER NOT NULL,
    installment_amount DECIMAL(15,2) NOT NULL,
    
    -- Schedule status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('draft', 'active', 'completed', 'defaulted', 'cancelled')),
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    
    -- Payment tracking
    installments_paid INTEGER DEFAULT 0,
    total_paid DECIMAL(15,2) DEFAULT 0,
    balance_remaining DECIMAL(15,2),
    
    -- Late payment terms
    late_fee_percentage DECIMAL(5,2),
    late_fee_fixed DECIMAL(15,2),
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
    updated_by UUID
);

-- Individual installments in a payment schedule
CREATE TABLE property.tax_installments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    schedule_id UUID NOT NULL REFERENCES property.tax_payment_schedules(id) ON DELETE CASCADE,
    
    -- Installment details
    installment_number INTEGER NOT NULL,
    due_date DATE NOT NULL,
    amount DECIMAL(15,2) NOT NULL,
    
    -- Payment tracking
    payment_status VARCHAR(50) DEFAULT 'pending' CHECK (payment_status IN ('pending', 'paid', 'partial', 'overdue', 'waived')),
    paid_amount DECIMAL(15,2) DEFAULT 0,
    payment_date DATE,
    payment_id UUID REFERENCES property.tax_payments(id),
    
    -- Late fees
    late_fee_applied DECIMAL(15,2) DEFAULT 0,
    late_fee_paid DECIMAL(15,2) DEFAULT 0,
    
    -- Reminders
    reminder_sent_count INTEGER DEFAULT 0,
    last_reminder_date DATE,
    
    -- Notes
    notes TEXT,
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    UNIQUE(schedule_id, installment_number)
);

-- Tax documents and correspondence
CREATE TABLE property.tax_documents (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    assessment_id UUID REFERENCES property.tax_assessments(id),
    payment_id UUID REFERENCES property.tax_payments(id),
    
    -- Document details
    document_type VARCHAR(100) NOT NULL CHECK (document_type IN (
        'assessment_notice', 'payment_receipt', 'tax_bill', 
        'exemption_certificate', 'appeal_form', 'appeal_decision',
        'payment_reminder', 'delinquency_notice', 'lien_notice',
        'correspondence', 'other'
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
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Tax reminders and notifications
CREATE TABLE property.tax_reminders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    assessment_id UUID NOT NULL REFERENCES property.tax_assessments(id) ON DELETE CASCADE,
    property_id UUID NOT NULL,
    
    -- Reminder details
    reminder_type VARCHAR(50) NOT NULL CHECK (reminder_type IN (
        'payment_due', 'payment_overdue', 'delinquency_warning',
        'installment_due', 'assessment_received', 'appeal_deadline',
        'exemption_renewal', 'custom'
    )),
    
    -- Scheduling
    scheduled_date TIMESTAMP WITH TIME ZONE NOT NULL,
    days_before_due INTEGER, -- How many days before due date
    
    -- Recipients
    send_to_owner BOOLEAN DEFAULT TRUE,
    send_to_agency BOOLEAN DEFAULT TRUE,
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
    created_by UUID NOT NULL
);

-- Tax exemptions and benefits
CREATE TABLE property.tax_exemptions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    
    -- Exemption details
    exemption_type VARCHAR(100) NOT NULL,
    exemption_name VARCHAR(255) NOT NULL,
    exemption_category VARCHAR(50) CHECK (exemption_category IN ('senior', 'veteran', 'disability', 'homestead', 'agricultural', 'historical', 'religious', 'other')),
    
    -- Validity period
    start_date DATE NOT NULL,
    end_date DATE,
    tax_years INTEGER[], -- Array of applicable tax years
    
    -- Exemption value
    exemption_percentage DECIMAL(5,2), -- Percentage of tax exempted
    exemption_amount DECIMAL(15,2), -- Fixed amount exempted
    max_exemption_amount DECIMAL(15,2), -- Cap on exemption
    
    -- Eligibility and renewal
    eligibility_criteria TEXT,
    requires_renewal BOOLEAN DEFAULT FALSE,
    renewal_frequency VARCHAR(50), -- 'annual', 'biennial', etc.
    next_renewal_date DATE,
    
    -- Documentation
    certificate_number VARCHAR(100),
    certificate_url TEXT,
    supporting_documents TEXT[],
    
    -- Status
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'active', 'expired', 'suspended', 'revoked')),
    approval_date DATE,
    approved_by VARCHAR(255),
    
    -- Notes
    notes TEXT,
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Create indexes for optimal performance
CREATE INDEX idx_tax_assessments_tenant ON property.tax_assessments(tenant_id);
CREATE INDEX idx_tax_assessments_property ON property.tax_assessments(property_id);
CREATE INDEX idx_tax_assessments_year ON property.tax_assessments(tax_year);
CREATE INDEX idx_tax_assessments_status ON property.tax_assessments(payment_status);
CREATE INDEX idx_tax_assessments_due_date ON property.tax_assessments(due_date);
CREATE INDEX idx_tax_assessments_owner ON property.tax_assessments(owner_id);

CREATE INDEX idx_tax_payments_tenant ON property.tax_payments(tenant_id);
CREATE INDEX idx_tax_payments_assessment ON property.tax_payments(assessment_id);
CREATE INDEX idx_tax_payments_property ON property.tax_payments(property_id);
CREATE INDEX idx_tax_payments_date ON property.tax_payments(payment_date);
CREATE INDEX idx_tax_payments_status ON property.tax_payments(status);
CREATE INDEX idx_tax_payments_payer ON property.tax_payments(payer_id);

CREATE INDEX idx_tax_schedules_assessment ON property.tax_payment_schedules(assessment_id);
CREATE INDEX idx_tax_schedules_property ON property.tax_payment_schedules(property_id);
CREATE INDEX idx_tax_schedules_status ON property.tax_payment_schedules(status);

CREATE INDEX idx_tax_installments_schedule ON property.tax_installments(schedule_id);
CREATE INDEX idx_tax_installments_due ON property.tax_installments(due_date);
CREATE INDEX idx_tax_installments_status ON property.tax_installments(payment_status);

CREATE INDEX idx_tax_documents_property ON property.tax_documents(property_id);
CREATE INDEX idx_tax_documents_assessment ON property.tax_documents(assessment_id);
CREATE INDEX idx_tax_documents_type ON property.tax_documents(document_type);
CREATE INDEX idx_tax_documents_year ON property.tax_documents(tax_year);

CREATE INDEX idx_tax_reminders_assessment ON property.tax_reminders(assessment_id);
CREATE INDEX idx_tax_reminders_scheduled ON property.tax_reminders(scheduled_date, status) WHERE status = 'scheduled';

CREATE INDEX idx_tax_exemptions_property ON property.tax_exemptions(property_id);
CREATE INDEX idx_tax_exemptions_status ON property.tax_exemptions(status);
CREATE INDEX idx_tax_exemptions_renewal ON property.tax_exemptions(next_renewal_date) WHERE requires_renewal = TRUE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS property.tax_exemptions;
DROP TABLE IF EXISTS property.tax_reminders;
DROP TABLE IF EXISTS property.tax_documents;
DROP TABLE IF EXISTS property.tax_installments;
DROP TABLE IF EXISTS property.tax_payment_schedules;
DROP TABLE IF EXISTS property.tax_payments;
DROP TABLE IF EXISTS property.tax_assessments;
-- +goose StatementEnd
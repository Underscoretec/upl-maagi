-- +goose Up
-- +goose StatementBegin
-- Create management agreements tables

-- Management agreements main table
CREATE TABLE owner.management_agreements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Agreement parties
    owner_id UUID NOT NULL REFERENCES owner.owners(id) ON DELETE RESTRICT,
    agency_id UUID NOT NULL, -- References tenant system
    
    -- Agreement identification
    agreement_number VARCHAR(100) NOT NULL,
    agreement_type VARCHAR(50) NOT NULL DEFAULT 'standard' CHECK (agreement_type IN ('standard', 'exclusive', 'non_exclusive', 'custom')),
    
    -- Property scope
    property_ids UUID[] DEFAULT '{}', -- Array of property IDs covered by agreement
    property_scope VARCHAR(50) NOT NULL DEFAULT 'specific' CHECK (property_scope IN ('all_current', 'all_future', 'specific', 'portfolio')),
    
    -- Agreement terms
    start_date DATE NOT NULL,
    end_date DATE,
    duration_months INTEGER,
    auto_renewal BOOLEAN DEFAULT FALSE,
    renewal_notice_days INTEGER DEFAULT 30,
    
    -- Financial terms
    management_fee_type VARCHAR(50) NOT NULL DEFAULT 'percentage' CHECK (management_fee_type IN ('percentage', 'fixed', 'hybrid')),
    management_fee_percentage DECIMAL(5,2), -- e.g., 8.50 for 8.5%
    management_fee_fixed_amount DECIMAL(15,2),
    management_fee_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Commission structure
    letting_commission_percentage DECIMAL(5,2), -- First letting fee
    renewal_commission_percentage DECIMAL(5,2), -- Renewal fee
    sale_commission_percentage DECIMAL(5,2), -- Sale commission if applicable
    
    -- Service inclusions
    services_included JSONB DEFAULT '{}', -- {"property_management": true, "tenant_management": true, "maintenance": true, "marketing": true}
    service_exclusions JSONB DEFAULT '{}', -- Specific exclusions
    
    -- Payment terms
    payment_frequency VARCHAR(50) DEFAULT 'monthly' CHECK (payment_frequency IN ('monthly', 'quarterly', 'annually', 'per_transaction')),
    payment_due_days INTEGER DEFAULT 30,
    late_payment_fee DECIMAL(15,2),
    
    -- Termination terms
    termination_notice_days INTEGER DEFAULT 90,
    early_termination_fee DECIMAL(15,2),
    termination_conditions TEXT,
    
    -- Legal and compliance
    governing_law VARCHAR(100) DEFAULT 'Senegal',
    dispute_resolution VARCHAR(100) DEFAULT 'arbitration',
    regulatory_compliance JSONB DEFAULT '{}',
    
    -- Agreement status
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'pending_signature', 'active', 'expired', 'terminated', 'cancelled')),
    signed_by_owner_at TIMESTAMP WITH TIME ZONE,
    signed_by_agency_at TIMESTAMP WITH TIME ZONE,
    effective_date DATE, -- When agreement becomes active (may differ from signed date)
    
    -- Documents and signatures
    template_id UUID, -- Reference to agreement template used
    document_url TEXT, -- Link to signed agreement document
    owner_signature_url TEXT,
    agency_signature_url TEXT,
    witness_signatures JSONB DEFAULT '[]',
    
    -- Tracking and audit
    version INTEGER DEFAULT 1,
    parent_agreement_id UUID REFERENCES owner.management_agreements(id), -- For amendments/renewals
    supersedes_agreement_id UUID REFERENCES owner.management_agreements(id), -- Previous agreement
    
    -- Notes and metadata
    notes TEXT,
    special_terms TEXT,
    metadata JSONB DEFAULT '{}',
    
    -- Standard audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID,
    deleted_at TIMESTAMP WITH TIME ZONE, -- Soft delete
    
    -- Constraints
    CONSTRAINT chk_agreement_dates CHECK (end_date IS NULL OR end_date > start_date),
    CONSTRAINT chk_fee_type_values CHECK (
        (management_fee_type = 'percentage' AND management_fee_percentage IS NOT NULL) OR
        (management_fee_type = 'fixed' AND management_fee_fixed_amount IS NOT NULL) OR
        (management_fee_type = 'hybrid' AND management_fee_percentage IS NOT NULL AND management_fee_fixed_amount IS NOT NULL)
    ),
    CONSTRAINT chk_commission_values CHECK (
        letting_commission_percentage IS NULL OR (letting_commission_percentage >= 0 AND letting_commission_percentage <= 100)
    )
);

-- Agreement amendments/modifications table
CREATE TABLE owner.agreement_amendments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agreement_id UUID NOT NULL REFERENCES owner.management_agreements(id) ON DELETE CASCADE,
    
    -- Amendment details
    amendment_number INTEGER NOT NULL,
    amendment_type VARCHAR(50) NOT NULL CHECK (amendment_type IN ('fee_change', 'term_extension', 'service_change', 'property_addition', 'property_removal', 'other')),
    
    -- Change description
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    changes_json JSONB NOT NULL, -- Structured changes data
    
    -- Effective dates
    effective_date DATE NOT NULL,
    notice_given_date DATE,
    
    -- Approval and signatures
    status VARCHAR(50) DEFAULT 'draft' CHECK (status IN ('draft', 'pending_approval', 'approved', 'rejected', 'active')),
    approved_by_owner BOOLEAN DEFAULT FALSE,
    approved_by_agency BOOLEAN DEFAULT FALSE,
    owner_signature_url TEXT,
    agency_signature_url TEXT,
    
    -- Reference to amendment document
    document_url TEXT,
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    UNIQUE(agreement_id, amendment_number)
);

-- Agreement templates for standardization
CREATE TABLE owner.agreement_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Template identification
    name VARCHAR(255) NOT NULL,
    description TEXT,
    template_type VARCHAR(50) NOT NULL CHECK (template_type IN ('standard', 'exclusive', 'non_exclusive', 'custom')),
    version VARCHAR(50) DEFAULT '1.0',
    
    -- Template content
    template_content TEXT NOT NULL, -- HTML/Rich text template
    variables JSONB DEFAULT '{}', -- Available template variables
    default_terms JSONB DEFAULT '{}', -- Default values for agreement terms
    
    -- Template settings
    is_active BOOLEAN DEFAULT TRUE,
    is_default BOOLEAN DEFAULT FALSE,
    required_fields JSONB DEFAULT '[]', -- Fields that must be completed
    
    -- Legal compliance
    last_legal_review DATE,
    reviewed_by VARCHAR(255),
    compliance_notes TEXT,
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Agreement notifications/reminders
CREATE TABLE owner.agreement_notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agreement_id UUID NOT NULL REFERENCES owner.management_agreements(id) ON DELETE CASCADE,
    
    -- Notification details
    notification_type VARCHAR(50) NOT NULL CHECK (notification_type IN ('expiry_reminder', 'renewal_due', 'payment_due', 'signature_required', 'amendment_notice', 'termination_notice')),
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    
    -- Recipients
    recipient_type VARCHAR(50) NOT NULL CHECK (recipient_type IN ('owner', 'agency', 'both')),
    owner_notified BOOLEAN DEFAULT FALSE,
    agency_notified BOOLEAN DEFAULT FALSE,
    
    -- Timing
    scheduled_for TIMESTAMP WITH TIME ZONE NOT NULL,
    sent_at TIMESTAMP WITH TIME ZONE,
    days_before_event INTEGER, -- How many days before the event this notification is for
    
    -- Status
    status VARCHAR(50) DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'sent', 'failed', 'cancelled')),
    delivery_attempts INTEGER DEFAULT 0,
    
    -- Related event
    related_date DATE, -- The date this notification is about (e.g., expiry date)
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Agreement performance metrics
CREATE TABLE owner.agreement_metrics (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    agreement_id UUID NOT NULL REFERENCES owner.management_agreements(id) ON DELETE CASCADE,
    
    -- Metric period
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    metric_type VARCHAR(50) NOT NULL CHECK (metric_type IN ('monthly', 'quarterly', 'annual', 'custom')),
    
    -- Financial metrics
    total_revenue DECIMAL(15,2) DEFAULT 0,
    management_fees_earned DECIMAL(15,2) DEFAULT 0,
    commission_earned DECIMAL(15,2) DEFAULT 0,
    expenses_incurred DECIMAL(15,2) DEFAULT 0,
    net_income DECIMAL(15,2) DEFAULT 0,
    
    -- Operational metrics
    properties_managed INTEGER DEFAULT 0,
    tenants_managed INTEGER DEFAULT 0,
    maintenance_requests INTEGER DEFAULT 0,
    vacancy_days INTEGER DEFAULT 0,
    occupancy_rate DECIMAL(5,2) DEFAULT 0,
    
    -- Performance indicators
    owner_satisfaction_score INTEGER CHECK (owner_satisfaction_score BETWEEN 1 AND 10),
    response_time_hours DECIMAL(8,2),
    issue_resolution_time_hours DECIMAL(8,2),
    
    -- Additional metrics
    metrics_data JSONB DEFAULT '{}', -- Flexible additional metrics
    
    -- Audit
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    calculated_by UUID,
    
    UNIQUE(agreement_id, period_start, metric_type)
);

-- Create indexes for optimal performance
CREATE INDEX idx_management_agreements_tenant ON owner.management_agreements(tenant_id);
CREATE INDEX idx_management_agreements_owner ON owner.management_agreements(owner_id);
CREATE INDEX idx_management_agreements_status ON owner.management_agreements(status);
CREATE INDEX idx_management_agreements_dates ON owner.management_agreements(start_date, end_date);
CREATE INDEX idx_management_agreements_expiry ON owner.management_agreements(end_date) WHERE end_date IS NOT NULL AND status = 'active';
CREATE INDEX idx_management_agreements_number ON owner.management_agreements(agreement_number);
CREATE INDEX idx_management_agreements_active ON owner.management_agreements(owner_id, status) WHERE status = 'active';

CREATE INDEX idx_agreement_amendments_agreement ON owner.agreement_amendments(agreement_id);
CREATE INDEX idx_agreement_amendments_status ON owner.agreement_amendments(status);
CREATE INDEX idx_agreement_amendments_effective ON owner.agreement_amendments(effective_date);

CREATE INDEX idx_agreement_templates_tenant ON owner.agreement_templates(tenant_id);
CREATE INDEX idx_agreement_templates_active ON owner.agreement_templates(tenant_id, is_active) WHERE is_active = TRUE;
CREATE INDEX idx_agreement_templates_default ON owner.agreement_templates(tenant_id, is_default) WHERE is_default = TRUE;

CREATE INDEX idx_agreement_notifications_agreement ON owner.agreement_notifications(agreement_id);
CREATE INDEX idx_agreement_notifications_scheduled ON owner.agreement_notifications(scheduled_for, status) WHERE status = 'scheduled';
CREATE INDEX idx_agreement_notifications_type ON owner.agreement_notifications(notification_type);

CREATE INDEX idx_agreement_metrics_agreement ON owner.agreement_metrics(agreement_id);
CREATE INDEX idx_agreement_metrics_period ON owner.agreement_metrics(period_start, period_end);
CREATE INDEX idx_agreement_metrics_type ON owner.agreement_metrics(metric_type);

-- Create unique constraint for agreement numbers per tenant
CREATE UNIQUE INDEX idx_management_agreements_number_tenant ON owner.management_agreements(tenant_id, agreement_number) WHERE deleted_at IS NULL;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS owner.agreement_metrics;
DROP TABLE IF EXISTS owner.agreement_notifications;
DROP TABLE IF EXISTS owner.agreement_templates;
DROP TABLE IF EXISTS owner.agreement_amendments;
DROP TABLE IF EXISTS owner.management_agreements;
-- +goose StatementEnd
-- +goose Up
-- +goose StatementBegin
-- Migration: Create prospect workflow tables (Fixed)
-- Purpose: Support prospect-to-renter lifecycle management
-- Date: 2025-09-13

-- Create prospect status enum (only create if it doesn't exist)
DO $$ BEGIN
    CREATE TYPE rental.prospect_status AS ENUM (
    'prospect',      -- Initial interest expression
    'applicant',     -- Formal application submitted  
    'approved',      -- Passed all vetting checks
    'renter',        -- Active lease holder
        'former_renter', -- Lease ended
        'rejected'       -- Failed vetting process
    );
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;
-- +goose StatementEnd

-- +goose StatementBegin

-- Create prospects table (without foreign key to avoid circular dependency)
CREATE TABLE IF NOT EXISTS rental.prospects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    
    -- Basic information
    email VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100), 
    phone_number VARCHAR(50),
    
    -- Prospect details
    status rental.prospect_status DEFAULT 'prospect',
    interested_properties UUID[],
    desired_move_date DATE,
    budget_min DECIMAL(15, 2),
    budget_max DECIMAL(15, 2),
    currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Source tracking
    source VARCHAR(100) DEFAULT 'unknown',
    source_details JSONB DEFAULT '{}',
    referrer_id UUID,
    
    -- Application data
    personal_info JSONB DEFAULT '{}',
    employment_info JSONB DEFAULT '{}', 
    contact_references JSONB DEFAULT '[]',
    documents JSONB DEFAULT '[]',
    consent_credit_check BOOLEAN DEFAULT FALSE,
    
    -- Lifecycle tracking
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    application_submitted_at TIMESTAMP WITH TIME ZONE,
    approved_at TIMESTAMP WITH TIME ZONE,
    converted_to_renter_at TIMESTAMP WITH TIME ZONE,
    rejected_at TIMESTAMP WITH TIME ZONE,
    
    -- Relations (constraint added separately)
    renter_profile_id UUID,
    
    -- Metadata  
    notes TEXT,
    tags JSONB DEFAULT '[]',
    metadata JSONB DEFAULT '{}',
    
    -- Audit fields
    created_by UUID NOT NULL,
    updated_by UUID,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Constraints
    UNIQUE(tenant_id, email),
    CHECK (budget_min IS NULL OR budget_max IS NULL OR budget_min <= budget_max)
);

-- Create vetting workflows table
CREATE TABLE IF NOT EXISTS rental.vetting_workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prospect_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    
    -- Vetting steps status
    background_check_status VARCHAR(50) DEFAULT 'pending' CHECK (background_check_status IN ('pending', 'in_progress', 'passed', 'failed', 'skipped')),
    employment_verification_status VARCHAR(50) DEFAULT 'pending' CHECK (employment_verification_status IN ('pending', 'in_progress', 'verified', 'failed', 'skipped')),
    reference_check_status VARCHAR(50) DEFAULT 'pending' CHECK (reference_check_status IN ('pending', 'in_progress', 'completed', 'failed', 'skipped')),
    credit_check_status VARCHAR(50) DEFAULT 'pending' CHECK (credit_check_status IN ('pending', 'in_progress', 'completed', 'failed', 'skipped')),
    
    -- Results
    credit_score INTEGER,
    income_verified BOOLEAN DEFAULT FALSE,
    income_amount DECIMAL(15, 2),
    background_check_results JSONB DEFAULT '{}',
    employment_verification_results JSONB DEFAULT '{}',
    reference_check_results JSONB DEFAULT '{}',
    credit_check_results JSONB DEFAULT '{}',
    
    -- Decision
    overall_decision VARCHAR(50) CHECK (overall_decision IN ('approved', 'rejected', 'pending', 'requires_review')),
    decision_reasons JSONB DEFAULT '[]',
    decision_made_by UUID,
    decision_made_at TIMESTAMP WITH TIME ZONE,
    
    -- Processing
    started_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    estimated_completion TIMESTAMP WITH TIME ZONE,
    
    -- Configuration
    vetting_rules JSONB DEFAULT '{}',
    
    -- Audit
    created_by UUID NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create prospect lifecycle events table  
CREATE TABLE IF NOT EXISTS rental.prospect_lifecycle_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    prospect_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    
    -- Event details
    event_type VARCHAR(100) NOT NULL,
    from_status rental.prospect_status,
    to_status rental.prospect_status,
    
    -- Event data
    event_data JSONB DEFAULT '{}',
    reason TEXT,
    
    -- Audit
    triggered_by UUID,
    triggered_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Event source tracking
    source_system VARCHAR(50) DEFAULT 'api',
    correlation_id UUID
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_prospects_tenant_status ON rental.prospects(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_prospects_email ON rental.prospects(email);
CREATE INDEX IF NOT EXISTS idx_prospects_created_at ON rental.prospects(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_prospects_move_date ON rental.prospects(desired_move_date) WHERE desired_move_date IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_prospects_source ON rental.prospects(source);
CREATE INDEX IF NOT EXISTS idx_prospects_renter_profile ON rental.prospects(renter_profile_id) WHERE renter_profile_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_vetting_prospect ON rental.vetting_workflows(prospect_id);
CREATE INDEX IF NOT EXISTS idx_vetting_tenant ON rental.vetting_workflows(tenant_id);
CREATE INDEX IF NOT EXISTS idx_vetting_status ON rental.vetting_workflows(overall_decision);
CREATE INDEX IF NOT EXISTS idx_vetting_created ON rental.vetting_workflows(started_at DESC);
CREATE INDEX IF NOT EXISTS idx_vetting_completion ON rental.vetting_workflows(estimated_completion) WHERE estimated_completion IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_lifecycle_events_prospect ON rental.prospect_lifecycle_events(prospect_id);
CREATE INDEX IF NOT EXISTS idx_lifecycle_events_tenant ON rental.prospect_lifecycle_events(tenant_id);
CREATE INDEX IF NOT EXISTS idx_lifecycle_events_type ON rental.prospect_lifecycle_events(event_type);
CREATE INDEX IF NOT EXISTS idx_lifecycle_events_time ON rental.prospect_lifecycle_events(triggered_at DESC);
CREATE INDEX IF NOT EXISTS idx_lifecycle_events_correlation ON rental.prospect_lifecycle_events(correlation_id) WHERE correlation_id IS NOT NULL;

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_prospects_tenant_email_status ON rental.prospects(tenant_id, email, status);
CREATE INDEX IF NOT EXISTS idx_vetting_prospect_status ON rental.vetting_workflows(prospect_id, overall_decision);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback: Remove prospect workflow tables

-- Drop tables in reverse order due to dependencies
DROP TABLE IF EXISTS rental.prospect_lifecycle_events;
DROP TABLE IF EXISTS rental.vetting_workflows;  
DROP TABLE IF EXISTS rental.prospects;
DROP TYPE IF EXISTS rental.prospect_status;
-- +goose StatementEnd
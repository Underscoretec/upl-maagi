-- Create maintenance module tables
-- This script creates comprehensive maintenance management tables for work orders, contractors, and requests

-- ========================================
-- 1. MAINTENANCE REQUESTS TABLE
-- ========================================
CREATE TABLE IF NOT EXISTS maintenance_requests (
    -- Entity fields (from domain.AggregateRoot)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    
    -- Basic Information
    property_id UUID NOT NULL,
    requestor_id UUID NOT NULL,
    requestor_type VARCHAR(20) NOT NULL CHECK (requestor_type IN ('tenant', 'owner', 'agent', 'staff')),
    
    -- Request Details
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('plumbing', 'electrical', 'hvac', 'appliance', 'structural', 'painting', 'flooring', 'roofing', 'landscaping', 'security', 'cleaning', 'pest_control', 'other')),
    priority VARCHAR(20) NOT NULL CHECK (priority IN ('low', 'medium', 'high', 'emergency')),
    status VARCHAR(30) NOT NULL DEFAULT 'submitted' CHECK (status IN ('submitted', 'under_review', 'approved', 'rejected', 'assigned', 'in_progress', 'completed', 'cancelled')),
    
    -- Location and Access
    location VARCHAR(255),
    access_instructions TEXT,
    
    -- Contact Information (embedded)
    contact_name VARCHAR(255),
    contact_email VARCHAR(255),
    contact_phone VARCHAR(50),
    contact_alternate_phone VARCHAR(50),
    contact_preferred_contact VARCHAR(20) DEFAULT 'email' CHECK (contact_preferred_contact IN ('email', 'phone', 'sms')),
    
    -- Scheduling
    requested_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    preferred_date TIMESTAMP WITH TIME ZONE,
    preferred_start_time VARCHAR(10), -- HH:MM format
    preferred_end_time VARCHAR(10),   -- HH:MM format
    urgent_by TIMESTAMP WITH TIME ZONE,
    
    -- Assessment (embedded)
    assessed_by UUID,
    assessed_at TIMESTAMP WITH TIME ZONE,
    severity VARCHAR(20) CHECK (severity IN ('minor', 'moderate', 'major', 'critical')),
    urgency_level VARCHAR(20) CHECK (urgency_level IN ('low', 'medium', 'high', 'immediate')),
    estimated_duration DECIMAL(8,2), -- hours
    
    -- Cost and Approval
    estimated_cost JSONB, -- domain.Money object
    approval_required BOOLEAN DEFAULT false,
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    rejection_reason TEXT,
    
    -- Assignment
    assigned_to UUID, -- staff member or contractor
    assigned_at TIMESTAMP WITH TIME ZONE,
    assigned_by UUID,
    
    -- Work Order Generation
    work_order_id UUID,
    work_order_created_at TIMESTAMP WITH TIME ZONE,
    
    -- Completion
    completed_at TIMESTAMP WITH TIME ZONE,
    completion_notes TEXT,
    actual_cost JSONB, -- domain.Money object
    
    -- Customer Satisfaction
    satisfaction_rating INTEGER CHECK (satisfaction_rating >= 1 AND satisfaction_rating <= 5),
    customer_feedback TEXT,
    feedback_date TIMESTAMP WITH TIME ZONE,
    
    -- Images and Documents
    before_images JSONB DEFAULT '[]'::jsonb,
    after_images JSONB DEFAULT '[]'::jsonb,
    document_urls JSONB DEFAULT '[]'::jsonb,
    
    -- Communication Log
    communication_log JSONB DEFAULT '[]'::jsonb,
    
    -- Recurring Requests
    is_recurring BOOLEAN DEFAULT false,
    recurrence_pattern JSONB, -- embedded RecurrencePattern
    parent_request_id UUID,
    
    -- Warranty Claims
    is_warranty_claim BOOLEAN DEFAULT false,
    original_work_order_id UUID,
    warranty_original_work_date TIMESTAMP WITH TIME ZONE,
    warranty_period INTEGER, -- days
    warranty_expiry TIMESTAMP WITH TIME ZONE,
    warranty_contractor_id UUID,
    warranty_type VARCHAR(20) -- 'parts', 'labor', 'full'
);

-- ========================================
-- 2. WORK ORDERS TABLE
-- ========================================
CREATE TABLE IF NOT EXISTS work_orders (
    -- Entity fields (from domain.AggregateRoot)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    
    -- Basic Information
    work_order_number VARCHAR(100) UNIQUE NOT NULL,
    maintenance_request_id UUID NOT NULL,
    property_id UUID NOT NULL,
    
    -- Work Details
    title VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL CHECK (category IN ('plumbing', 'electrical', 'hvac', 'appliance', 'structural', 'painting', 'flooring', 'roofing', 'landscaping', 'security', 'cleaning', 'pest_control', 'other')),
    priority VARCHAR(20) NOT NULL CHECK (priority IN ('low', 'medium', 'high', 'emergency')),
    status VARCHAR(30) DEFAULT 'pending' CHECK (status IN ('pending', 'scheduled', 'assigned', 'in_progress', 'on_hold', 'completed', 'cancelled', 'rejected')),
    type VARCHAR(20) NOT NULL CHECK (type IN ('reactive', 'preventive', 'emergency')),
    
    -- Assignment
    contractor_id UUID,
    assigned_at TIMESTAMP WITH TIME ZONE,
    assigned_by UUID,
    
    -- Scheduling
    scheduled_start_date TIMESTAMP WITH TIME ZONE,
    scheduled_end_date TIMESTAMP WITH TIME ZONE,
    actual_start_date TIMESTAMP WITH TIME ZONE,
    actual_end_date TIMESTAMP WITH TIME ZONE,
    
    -- Cost Management
    estimated_cost JSONB NOT NULL, -- domain.Money object
    actual_cost JSONB,              -- domain.Money object
    budget_approved BOOLEAN DEFAULT false,
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    
    -- Location and Access
    location VARCHAR(255),
    access_instructions TEXT,
    contact_person VARCHAR(255),
    contact_phone VARCHAR(50),
    
    -- Work Progress
    progress_percentage DECIMAL(5,2) DEFAULT 0.00 CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    completion_notes TEXT,
    
    -- Quality Management
    quality_rating INTEGER CHECK (quality_rating >= 1 AND quality_rating <= 5),
    quality_notes TEXT,
    
    -- Materials and Labor
    materials_cost JSONB, -- domain.Money object
    labor_cost JSONB,     -- domain.Money object
    materials_used JSONB DEFAULT '[]'::jsonb,
    labor_hours DECIMAL(8,2),
    
    -- Safety and Compliance
    safety_notes TEXT,
    permits_required JSONB DEFAULT '[]'::jsonb,
    compliance_checks JSONB DEFAULT '[]'::jsonb,
    
    -- Communication
    customer_notification_sent BOOLEAN DEFAULT false,
    contractor_notes TEXT,
    
    -- Images and Documents
    before_images JSONB DEFAULT '[]'::jsonb,
    progress_images JSONB DEFAULT '[]'::jsonb,
    after_images JSONB DEFAULT '[]'::jsonb,
    documentation JSONB DEFAULT '[]'::jsonb,
    
    -- Warranty
    warranty_period INTEGER DEFAULT 0, -- days
    warranty_start_date TIMESTAMP WITH TIME ZONE,
    warranty_notes TEXT
);

-- ========================================
-- 3. CONTRACTORS TABLE
-- ========================================
CREATE TABLE IF NOT EXISTS contractors (
    -- Entity fields (from domain.AggregateRoot)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    
    -- Basic Information
    company_name VARCHAR(255) NOT NULL,
    contact_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    alternate_phone VARCHAR(50),
    
    -- Address Information (embedded)
    address_street VARCHAR(255),
    address_city VARCHAR(255),
    address_state VARCHAR(255),
    address_zip_code VARCHAR(20),
    address_country VARCHAR(255) DEFAULT 'Senegal',
    
    -- Business Information
    license_number VARCHAR(100),
    tax_id VARCHAR(100),
    business_type VARCHAR(50) NOT NULL CHECK (business_type IN ('individual', 'partnership', 'corporation', 'llc')),
    
    -- Insurance Information (embedded)
    has_insurance BOOLEAN DEFAULT false,
    insurance_provider VARCHAR(255),
    insurance_policy_number VARCHAR(100),
    insurance_coverage_amount JSONB, -- domain.Money object
    insurance_expiry_date TIMESTAMP WITH TIME ZONE,
    
    -- Service Information
    specialties JSONB NOT NULL DEFAULT '[]'::jsonb, -- array of MaintenanceCategory
    service_areas JSONB DEFAULT '[]'::jsonb,        -- array of strings
    
    -- Availability (embedded)
    is_active BOOLEAN DEFAULT true,
    emergency_available BOOLEAN DEFAULT false,
    max_concurrent_jobs INTEGER DEFAULT 5,
    current_workload INTEGER DEFAULT 0,
    
    -- Working Hours (embedded)
    mon_is_working_day BOOLEAN DEFAULT true,
    mon_start_time VARCHAR(10) DEFAULT '08:00',
    mon_end_time VARCHAR(10) DEFAULT '17:00',
    tue_is_working_day BOOLEAN DEFAULT true,
    tue_start_time VARCHAR(10) DEFAULT '08:00',
    tue_end_time VARCHAR(10) DEFAULT '17:00',
    wed_is_working_day BOOLEAN DEFAULT true,
    wed_start_time VARCHAR(10) DEFAULT '08:00',
    wed_end_time VARCHAR(10) DEFAULT '17:00',
    thu_is_working_day BOOLEAN DEFAULT true,
    thu_start_time VARCHAR(10) DEFAULT '08:00',
    thu_end_time VARCHAR(10) DEFAULT '17:00',
    fri_is_working_day BOOLEAN DEFAULT true,
    fri_start_time VARCHAR(10) DEFAULT '08:00',
    fri_end_time VARCHAR(10) DEFAULT '17:00',
    sat_is_working_day BOOLEAN DEFAULT false,
    sat_start_time VARCHAR(10) DEFAULT '09:00',
    sat_end_time VARCHAR(10) DEFAULT '12:00',
    sun_is_working_day BOOLEAN DEFAULT false,
    sun_start_time VARCHAR(10) DEFAULT '00:00',
    sun_end_time VARCHAR(10) DEFAULT '00:00',
    
    -- Rating and Performance (embedded)
    overall_rating DECIMAL(3,2) DEFAULT 0.00 CHECK (overall_rating >= 0 AND overall_rating <= 5.00),
    total_ratings INTEGER DEFAULT 0,
    total_work_orders INTEGER DEFAULT 0,
    completed_work_orders INTEGER DEFAULT 0,
    cancelled_work_orders INTEGER DEFAULT 0,
    average_response_time DECIMAL(8,2) DEFAULT 0.00, -- hours
    on_time_completion_rate DECIMAL(5,2) DEFAULT 0.00, -- percentage
    
    status VARCHAR(30) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended', 'blacklisted', 'pending_verification')),
    
    -- Financial Information
    hourly_rate JSONB,     -- domain.Money object
    emergency_rate JSONB,  -- domain.Money object
    minimum_charge JSONB,  -- domain.Money object
    
    -- Payment Terms (embedded)
    payment_terms_days INTEGER DEFAULT 30,
    payment_method VARCHAR(50) DEFAULT 'bank_transfer',
    requires_deposit BOOLEAN DEFAULT false,
    deposit_percentage DECIMAL(5,2) DEFAULT 0.00,
    
    -- Contract Information
    contract_start_date TIMESTAMP WITH TIME ZONE,
    contract_end_date TIMESTAMP WITH TIME ZONE,
    preferred_vendor BOOLEAN DEFAULT false,
    
    -- Communication Preferences
    preferred_contact_method VARCHAR(20) DEFAULT 'email' CHECK (preferred_contact_method IN ('email', 'phone', 'sms')),
    notification_email_enabled BOOLEAN DEFAULT true,
    notification_sms_enabled BOOLEAN DEFAULT false,
    notification_work_orders BOOLEAN DEFAULT true,
    notification_payments BOOLEAN DEFAULT true,
    notification_ratings BOOLEAN DEFAULT true,
    
    -- Emergency Contact (embedded)
    emergency_contact_name VARCHAR(255),
    emergency_contact_phone VARCHAR(50),
    emergency_contact_relationship VARCHAR(100),
    
    -- Documents and Certifications
    documents JSONB DEFAULT '[]'::jsonb,      -- array of ContractorDocument
    certifications JSONB DEFAULT '[]'::jsonb, -- array of Certification
    
    -- Background Check
    background_check_status VARCHAR(30) DEFAULT 'pending' CHECK (background_check_status IN ('pending', 'in_progress', 'passed', 'failed', 'expired')),
    background_check_date TIMESTAMP WITH TIME ZONE,
    background_check_expiry TIMESTAMP WITH TIME ZONE,
    
    -- Notes and Comments
    notes TEXT,
    internal_notes TEXT
);

-- ========================================
-- INDEXES FOR PERFORMANCE
-- ========================================

-- Maintenance Requests Indexes
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_tenant_id ON maintenance_requests(tenant_id);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_property_id ON maintenance_requests(property_id);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requestor_id ON maintenance_requests(requestor_id);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_status ON maintenance_requests(status);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_category ON maintenance_requests(category);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_priority ON maintenance_requests(priority);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_assigned_to ON maintenance_requests(assigned_to);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requested_at ON maintenance_requests(requested_at);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_completed_at ON maintenance_requests(completed_at);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_work_order_id ON maintenance_requests(work_order_id);

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_tenant_status ON maintenance_requests(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_property_status ON maintenance_requests(property_id, status);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_tenant_requested_at ON maintenance_requests(tenant_id, requested_at DESC);

-- Work Orders Indexes
CREATE INDEX IF NOT EXISTS idx_work_orders_tenant_id ON work_orders(tenant_id);
CREATE INDEX IF NOT EXISTS idx_work_orders_work_order_number ON work_orders(work_order_number);
CREATE INDEX IF NOT EXISTS idx_work_orders_maintenance_request_id ON work_orders(maintenance_request_id);
CREATE INDEX IF NOT EXISTS idx_work_orders_property_id ON work_orders(property_id);
CREATE INDEX IF NOT EXISTS idx_work_orders_contractor_id ON work_orders(contractor_id);
CREATE INDEX IF NOT EXISTS idx_work_orders_status ON work_orders(status);
CREATE INDEX IF NOT EXISTS idx_work_orders_category ON work_orders(category);
CREATE INDEX IF NOT EXISTS idx_work_orders_priority ON work_orders(priority);
CREATE INDEX IF NOT EXISTS idx_work_orders_type ON work_orders(type);
CREATE INDEX IF NOT EXISTS idx_work_orders_scheduled_start_date ON work_orders(scheduled_start_date);
CREATE INDEX IF NOT EXISTS idx_work_orders_actual_start_date ON work_orders(actual_start_date);

-- Composite indexes for work orders
CREATE INDEX IF NOT EXISTS idx_work_orders_tenant_status ON work_orders(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_work_orders_contractor_status ON work_orders(contractor_id, status) WHERE contractor_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_work_orders_property_status ON work_orders(property_id, status);

-- Contractors Indexes
CREATE INDEX IF NOT EXISTS idx_contractors_tenant_id ON contractors(tenant_id);
CREATE INDEX IF NOT EXISTS idx_contractors_email ON contractors(email);
CREATE INDEX IF NOT EXISTS idx_contractors_status ON contractors(status);
CREATE INDEX IF NOT EXISTS idx_contractors_business_type ON contractors(business_type);
CREATE INDEX IF NOT EXISTS idx_contractors_is_active ON contractors(is_active);
CREATE INDEX IF NOT EXISTS idx_contractors_emergency_available ON contractors(emergency_available);
CREATE INDEX IF NOT EXISTS idx_contractors_preferred_vendor ON contractors(preferred_vendor);
CREATE INDEX IF NOT EXISTS idx_contractors_overall_rating ON contractors(overall_rating DESC);

-- Composite indexes for contractors
CREATE INDEX IF NOT EXISTS idx_contractors_tenant_status ON contractors(tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_contractors_tenant_active ON contractors(tenant_id, is_active);

-- GIN indexes for JSONB fields
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_communication_log_gin ON maintenance_requests USING GIN (communication_log);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_before_images_gin ON maintenance_requests USING GIN (before_images);
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_after_images_gin ON maintenance_requests USING GIN (after_images);

CREATE INDEX IF NOT EXISTS idx_work_orders_materials_used_gin ON work_orders USING GIN (materials_used);
CREATE INDEX IF NOT EXISTS idx_work_orders_permits_required_gin ON work_orders USING GIN (permits_required);
CREATE INDEX IF NOT EXISTS idx_work_orders_before_images_gin ON work_orders USING GIN (before_images);
CREATE INDEX IF NOT EXISTS idx_work_orders_after_images_gin ON work_orders USING GIN (after_images);

CREATE INDEX IF NOT EXISTS idx_contractors_specialties_gin ON contractors USING GIN (specialties);
CREATE INDEX IF NOT EXISTS idx_contractors_service_areas_gin ON contractors USING GIN (service_areas);
CREATE INDEX IF NOT EXISTS idx_contractors_documents_gin ON contractors USING GIN (documents);
CREATE INDEX IF NOT EXISTS idx_contractors_certifications_gin ON contractors USING GIN (certifications);

-- ========================================
-- FOREIGN KEY CONSTRAINTS
-- ========================================
DO $$
BEGIN
    -- Foreign keys for maintenance_requests
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tenant' AND table_name = 'tenants') THEN
        ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_tenant_id 
        FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
    END IF;
    
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'properties') THEN
        ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_property_id 
        FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE CASCADE;
    END IF;

    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'users') THEN
        ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_requestor_id 
        FOREIGN KEY (requestor_id) REFERENCES users(id) ON DELETE CASCADE;
        
        ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_assigned_to 
        FOREIGN KEY (assigned_to) REFERENCES users(id) ON DELETE SET NULL;
        
        ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_approved_by 
        FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE SET NULL;
        
        ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_assigned_by 
        FOREIGN KEY (assigned_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;

    -- Self-referencing foreign key for parent_request_id
    ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_parent_request_id 
    FOREIGN KEY (parent_request_id) REFERENCES maintenance_requests(id) ON DELETE SET NULL;
    
    -- Foreign keys for work_orders
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tenant' AND table_name = 'tenants') THEN
        ALTER TABLE work_orders ADD CONSTRAINT fk_work_orders_tenant_id 
        FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
    END IF;
    
    ALTER TABLE work_orders ADD CONSTRAINT fk_work_orders_maintenance_request_id 
    FOREIGN KEY (maintenance_request_id) REFERENCES maintenance_requests(id) ON DELETE CASCADE;
    
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'properties') THEN
        ALTER TABLE work_orders ADD CONSTRAINT fk_work_orders_property_id 
        FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE CASCADE;
    END IF;
    
    ALTER TABLE work_orders ADD CONSTRAINT fk_work_orders_contractor_id 
    FOREIGN KEY (contractor_id) REFERENCES contractors(id) ON DELETE SET NULL;
    
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'users') THEN
        ALTER TABLE work_orders ADD CONSTRAINT fk_work_orders_assigned_by 
        FOREIGN KEY (assigned_by) REFERENCES users(id) ON DELETE SET NULL;
        
        ALTER TABLE work_orders ADD CONSTRAINT fk_work_orders_approved_by 
        FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE SET NULL;
    END IF;
    
    -- Foreign keys for contractors
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tenant' AND table_name = 'tenants') THEN
        ALTER TABLE contractors ADD CONSTRAINT fk_contractors_tenant_id 
        FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
    END IF;
    
    -- Update maintenance_requests to reference work_orders
    ALTER TABLE maintenance_requests ADD CONSTRAINT fk_maintenance_requests_work_order_id 
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id) ON DELETE SET NULL;

EXCEPTION
    WHEN duplicate_object THEN
        -- Foreign key already exists, ignore
        NULL;
END $$;

-- ========================================
-- UNIQUE CONSTRAINTS
-- ========================================
CREATE UNIQUE INDEX IF NOT EXISTS idx_contractors_email_tenant ON contractors (email, tenant_id);

-- ========================================
-- TABLE COMMENTS
-- ========================================
COMMENT ON TABLE maintenance_requests IS 'Enhanced maintenance requests with full lifecycle management';
COMMENT ON TABLE work_orders IS 'Work orders for maintenance tasks with contractor assignment and progress tracking';
COMMENT ON TABLE contractors IS 'Contractor management with ratings, availability, and performance tracking';

-- Column comments for maintenance_requests
COMMENT ON COLUMN maintenance_requests.category IS 'Type of maintenance: plumbing, electrical, hvac, etc.';
COMMENT ON COLUMN maintenance_requests.priority IS 'Priority level: low, medium, high, emergency';
COMMENT ON COLUMN maintenance_requests.status IS 'Current status of the maintenance request';
COMMENT ON COLUMN maintenance_requests.requestor_type IS 'Who submitted the request: tenant, owner, agent, staff';
COMMENT ON COLUMN maintenance_requests.satisfaction_rating IS 'Customer satisfaction rating from 1-5';
COMMENT ON COLUMN maintenance_requests.is_recurring IS 'Whether this is part of a recurring maintenance schedule';
COMMENT ON COLUMN maintenance_requests.is_warranty_claim IS 'Whether this request is covered under warranty';

-- Column comments for work_orders
COMMENT ON COLUMN work_orders.work_order_number IS 'Unique identifier for the work order';
COMMENT ON COLUMN work_orders.type IS 'Type of work order: reactive, preventive, emergency';
COMMENT ON COLUMN work_orders.progress_percentage IS 'Completion percentage from 0-100';
COMMENT ON COLUMN work_orders.quality_rating IS 'Quality rating from contractor work from 1-5';
COMMENT ON COLUMN work_orders.warranty_period IS 'Warranty period in days for completed work';

-- Column comments for contractors
COMMENT ON COLUMN contractors.business_type IS 'Legal business structure: individual, partnership, corporation, llc';
COMMENT ON COLUMN contractors.specialties IS 'JSON array of maintenance categories the contractor specializes in';
COMMENT ON COLUMN contractors.overall_rating IS 'Average rating from 0.00 to 5.00 based on all completed work';
COMMENT ON COLUMN contractors.on_time_completion_rate IS 'Percentage of work orders completed on time';
COMMENT ON COLUMN contractors.background_check_status IS 'Status of contractor background verification';
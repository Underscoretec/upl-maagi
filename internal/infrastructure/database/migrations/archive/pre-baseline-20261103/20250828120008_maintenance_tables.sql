-- +goose Up
-- +goose StatementBegin
-- Create maintenance schema tables

-- Work orders table
CREATE TABLE maintenance.work_orders (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    work_order_number VARCHAR(100) UNIQUE NOT NULL,
    
    -- Related entities
    property_id UUID NOT NULL,
    request_id UUID,
    assigned_to UUID,
    contractor_id UUID,
    
    -- Work order details
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(100) NOT NULL,
    priority VARCHAR(20) DEFAULT 'medium' CHECK (priority IN ('low', 'medium', 'high', 'urgent', 'emergency')),
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'assigned', 'in_progress', 'on_hold', 'completed', 'cancelled')),
    
    -- Scheduling
    scheduled_date DATE,
    scheduled_time TIME,
    estimated_duration INTEGER, -- in hours
    actual_start_time TIMESTAMP WITH TIME ZONE,
    actual_end_time TIMESTAMP WITH TIME ZONE,
    
    -- Cost estimation
    estimated_cost DECIMAL(15, 2),
    actual_cost DECIMAL(15, 2),
    currency VARCHAR(3) DEFAULT 'XOF',
    cost_breakdown JSONB DEFAULT '{}',
    
    -- Completion details
    completion_notes TEXT,
    completion_date DATE,
    verified_by UUID,
    verified_at TIMESTAMP WITH TIME ZONE,
    
    -- Attachments
    before_images JSONB DEFAULT '[]',
    after_images JSONB DEFAULT '[]',
    documents JSONB DEFAULT '[]',
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Maintenance requests table
CREATE TABLE maintenance.maintenance_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Related entities
    property_id UUID NOT NULL,
    reported_by UUID NOT NULL,
    lease_id UUID,
    
    -- Request details
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(100) NOT NULL,
    urgency VARCHAR(20) DEFAULT 'normal' CHECK (urgency IN ('low', 'normal', 'high', 'emergency')),
    status VARCHAR(50) DEFAULT 'submitted' CHECK (status IN ('submitted', 'reviewing', 'approved', 'assigned', 'in_progress', 'completed', 'rejected')),
    
    -- Location details
    location_details TEXT,
    access_instructions TEXT,
    
    -- Contact preferences
    preferred_contact_method VARCHAR(50),
    preferred_contact_time VARCHAR(100),
    allow_entry_without_presence BOOLEAN DEFAULT FALSE,
    
    -- Resolution
    resolution_notes TEXT,
    resolved_at TIMESTAMP WITH TIME ZONE,
    resolved_by UUID,
    
    -- Satisfaction
    satisfaction_rating INTEGER CHECK (satisfaction_rating >= 1 AND satisfaction_rating <= 5),
    satisfaction_feedback TEXT,
    
    -- Attachments
    images JSONB DEFAULT '[]',
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Contractors table
CREATE TABLE maintenance.contractors (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Company information
    company_name VARCHAR(255) NOT NULL,
    contact_name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    secondary_phone VARCHAR(50),
    website VARCHAR(255),
    
    -- Address
    address JSONB,
    service_areas JSONB DEFAULT '[]',
    
    -- Services
    specialties JSONB DEFAULT '[]',
    certifications JSONB DEFAULT '[]',
    insurance_info JSONB,
    license_number VARCHAR(100),
    license_expiry DATE,
    
    -- Rating and performance
    rating DECIMAL(3, 2) DEFAULT 0 CHECK (rating >= 0 AND rating <= 5),
    completed_jobs INTEGER DEFAULT 0,
    
    -- Financial
    hourly_rate DECIMAL(15, 2),
    minimum_charge DECIMAL(15, 2),
    payment_terms VARCHAR(255),
    tax_id VARCHAR(100),
    
    -- Status
    status VARCHAR(50) DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'suspended', 'blacklisted')),
    verified BOOLEAN DEFAULT FALSE,
    verified_at TIMESTAMP WITH TIME ZONE,
    
    -- Availability
    availability_schedule JSONB DEFAULT '{}',
    emergency_available BOOLEAN DEFAULT FALSE,
    
    -- Notes
    notes TEXT,
    tags JSONB DEFAULT '[]',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID
);

-- Preventive maintenance schedules
CREATE TABLE maintenance.preventive_schedules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    property_id UUID NOT NULL,
    
    -- Schedule details
    task_name VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(100) NOT NULL,
    
    -- Recurrence
    frequency VARCHAR(50) NOT NULL CHECK (frequency IN ('daily', 'weekly', 'monthly', 'quarterly', 'semi_annual', 'annual', 'custom')),
    custom_frequency_days INTEGER,
    
    -- Next occurrence
    last_performed_date DATE,
    next_due_date DATE NOT NULL,
    
    -- Assignment
    assigned_contractor_id UUID REFERENCES maintenance.contractors(id),
    estimated_duration INTEGER, -- in hours
    estimated_cost DECIMAL(15, 2),
    
    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    
    -- Checklist
    checklist JSONB DEFAULT '[]',
    
    -- Notifications
    notify_days_before INTEGER DEFAULT 7,
    notification_recipients JSONB DEFAULT '[]',
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL
);

-- Create indexes
CREATE INDEX idx_work_orders_tenant ON maintenance.work_orders(tenant_id);
CREATE INDEX idx_work_orders_property ON maintenance.work_orders(property_id);
CREATE INDEX idx_work_orders_status ON maintenance.work_orders(status);
CREATE INDEX idx_work_orders_priority ON maintenance.work_orders(priority);
CREATE INDEX idx_work_orders_scheduled ON maintenance.work_orders(scheduled_date);
CREATE INDEX idx_work_orders_contractor ON maintenance.work_orders(contractor_id) WHERE contractor_id IS NOT NULL;

CREATE INDEX idx_maintenance_requests_tenant ON maintenance.maintenance_requests(tenant_id);
CREATE INDEX idx_maintenance_requests_property ON maintenance.maintenance_requests(property_id);
CREATE INDEX idx_maintenance_requests_status ON maintenance.maintenance_requests(status);
CREATE INDEX idx_maintenance_requests_urgency ON maintenance.maintenance_requests(urgency);
CREATE INDEX idx_maintenance_requests_reported_by ON maintenance.maintenance_requests(reported_by);

CREATE INDEX idx_contractors_tenant ON maintenance.contractors(tenant_id);
CREATE INDEX idx_contractors_status ON maintenance.contractors(status);
CREATE INDEX idx_contractors_specialties ON maintenance.contractors USING gin(specialties);
CREATE INDEX idx_contractors_rating ON maintenance.contractors(rating);

CREATE INDEX idx_preventive_schedules_tenant ON maintenance.preventive_schedules(tenant_id);
CREATE INDEX idx_preventive_schedules_property ON maintenance.preventive_schedules(property_id);
CREATE INDEX idx_preventive_schedules_next_due ON maintenance.preventive_schedules(next_due_date);
CREATE INDEX idx_preventive_schedules_active ON maintenance.preventive_schedules(is_active);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS maintenance.preventive_schedules;
DROP TABLE IF EXISTS maintenance.work_orders;
DROP TABLE IF EXISTS maintenance.maintenance_requests;
DROP TABLE IF EXISTS maintenance.contractors;
-- +goose StatementEnd
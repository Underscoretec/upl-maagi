# Maintenance Module Database Schema

## Overview

The Maintenance Module uses PostgreSQL as its primary database, following a multi-tenant architecture with row-level security (RLS) to ensure data isolation between tenants.

## Schema Structure

### Database Setup

```sql
-- Create maintenance schema
CREATE SCHEMA IF NOT EXISTS maintenance;

-- Set search path
SET search_path TO maintenance, public;

-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Enable pg_trgm for text search
CREATE EXTENSION IF NOT EXISTS pg_trgm;
```

## Core Tables

### maintenance_requests

The central table for all maintenance requests.

```sql
CREATE TABLE maintenance_requests (
    -- Identity
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Core Fields
    title VARCHAR(255) NOT NULL,
    description TEXT,
    category VARCHAR(50) NOT NULL,
    priority VARCHAR(20) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    
    -- Property Information
    property_id UUID NOT NULL,
    property_type VARCHAR(50),
    location VARCHAR(255),
    
    -- Request Details
    requested_by UUID NOT NULL,
    requested_date TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    preferred_start_date TIMESTAMP WITH TIME ZONE,
    preferred_end_date TIMESTAMP WITH TIME ZONE,
    
    -- Contact Information
    contact_email VARCHAR(255),
    contact_phone VARCHAR(50),
    alternate_contact VARCHAR(255),
    access_instructions TEXT,
    
    -- Assignment and Approval
    assigned_to UUID,
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    rejected_by UUID,
    rejected_at TIMESTAMP WITH TIME ZONE,
    rejection_reason TEXT,
    
    -- Work Order Reference
    work_order_id UUID,
    
    -- Completion Information
    completed_at TIMESTAMP WITH TIME ZONE,
    completion_notes TEXT,
    resolution_time INTEGER, -- in minutes
    
    -- Feedback
    satisfaction_rating INTEGER CHECK (satisfaction_rating >= 1 AND satisfaction_rating <= 5),
    feedback_comments TEXT,
    feedback_date TIMESTAMP WITH TIME ZONE,
    
    -- Media
    image_urls TEXT[],
    document_urls TEXT[],
    
    -- Emergency Handling
    is_emergency BOOLEAN DEFAULT FALSE,
    emergency_level INTEGER CHECK (emergency_level >= 1 AND emergency_level <= 5),
    emergency_contacted_at TIMESTAMP WITH TIME ZONE,
    
    -- Recurring Request
    is_recurring BOOLEAN DEFAULT FALSE,
    recurrence_pattern VARCHAR(50),
    recurrence_end_date TIMESTAMP WITH TIME ZONE,
    parent_request_id UUID,
    
    -- Warranty
    is_warranty_claim BOOLEAN DEFAULT FALSE,
    warranty_provider VARCHAR(255),
    warranty_claim_number VARCHAR(100),
    original_work_order_id UUID,
    
    -- Budget Information
    budget_limit_amount BIGINT,
    budget_limit_currency VARCHAR(3),
    
    -- Metadata
    tags TEXT[],
    custom_fields JSONB,
    notes TEXT,
    
    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    
    -- Constraints
    FOREIGN KEY (parent_request_id) REFERENCES maintenance_requests(id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id)
);

-- Indexes
CREATE INDEX idx_maintenance_requests_tenant_id ON maintenance_requests(tenant_id);
CREATE INDEX idx_maintenance_requests_property_id ON maintenance_requests(property_id);
CREATE INDEX idx_maintenance_requests_status ON maintenance_requests(status);
CREATE INDEX idx_maintenance_requests_category ON maintenance_requests(category);
CREATE INDEX idx_maintenance_requests_priority ON maintenance_requests(priority);
CREATE INDEX idx_maintenance_requests_assigned_to ON maintenance_requests(assigned_to);
CREATE INDEX idx_maintenance_requests_requested_by ON maintenance_requests(requested_by);
CREATE INDEX idx_maintenance_requests_created_at ON maintenance_requests(created_at);
CREATE INDEX idx_maintenance_requests_emergency ON maintenance_requests(is_emergency) WHERE is_emergency = TRUE;
CREATE INDEX idx_maintenance_requests_recurring ON maintenance_requests(is_recurring) WHERE is_recurring = TRUE;

-- Text search index
CREATE INDEX idx_maintenance_requests_search ON maintenance_requests 
USING GIN (to_tsvector('english', title || ' ' || COALESCE(description, '')));

-- Composite indexes for common queries
CREATE INDEX idx_maintenance_requests_status_priority ON maintenance_requests(status, priority);
CREATE INDEX idx_maintenance_requests_property_status ON maintenance_requests(property_id, status);
```

### work_orders

Table for work orders representing actual maintenance work to be performed.

```sql
CREATE TABLE work_orders (
    -- Identity
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    work_order_number VARCHAR(50) UNIQUE NOT NULL,
    
    -- Reference to Maintenance Request
    maintenance_request_id UUID NOT NULL,
    
    -- Core Fields
    title VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(30) NOT NULL,
    category VARCHAR(50) NOT NULL,
    priority VARCHAR(20) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',
    
    -- Property Information
    property_id UUID NOT NULL,
    location VARCHAR(255),
    
    -- Assignment
    assigned_contractor_id UUID,
    assigned_technician_id UUID,
    assigned_by UUID,
    assigned_at TIMESTAMP WITH TIME ZONE,
    
    -- Scheduling
    scheduled_start_date TIMESTAMP WITH TIME ZONE,
    scheduled_end_date TIMESTAMP WITH TIME ZONE,
    estimated_duration INTEGER, -- in minutes
    
    -- Actual Timeline
    actual_start_date TIMESTAMP WITH TIME ZONE,
    actual_end_date TIMESTAMP WITH TIME ZONE,
    actual_duration INTEGER, -- in minutes
    
    -- Cost Information
    estimated_cost_amount BIGINT NOT NULL DEFAULT 0,
    estimated_cost_currency VARCHAR(3) NOT NULL DEFAULT 'XOF',
    actual_cost_amount BIGINT,
    actual_cost_currency VARCHAR(3),
    materials_cost_amount BIGINT,
    materials_cost_currency VARCHAR(3),
    labor_cost_amount BIGINT,
    labor_cost_currency VARCHAR(3),
    
    -- Budget Approval
    budget_approved BOOLEAN DEFAULT FALSE,
    budget_approved_by UUID,
    budget_approved_at TIMESTAMP WITH TIME ZONE,
    
    -- Materials and Parts
    required_parts JSONB,
    used_parts JSONB,
    
    -- Work Details
    work_performed TEXT,
    issues_found TEXT,
    recommended_actions TEXT,
    required_skills TEXT[],
    required_tools TEXT[],
    safety_requirements TEXT[],
    
    -- Completion Information
    completed_by UUID,
    completion_notes TEXT,
    completion_photos TEXT[],
    requires_follow_up BOOLEAN DEFAULT FALSE,
    follow_up_date TIMESTAMP WITH TIME ZONE,
    follow_up_notes TEXT,
    
    -- Quality Control
    quality_checked_by UUID,
    quality_checked_at TIMESTAMP WITH TIME ZONE,
    quality_check_passed BOOLEAN,
    quality_check_notes TEXT,
    quality_rating INTEGER CHECK (quality_rating >= 1 AND quality_rating <= 5),
    requires_rework BOOLEAN DEFAULT FALSE,
    rework_notes TEXT,
    
    -- Recurring Work Order
    is_recurring BOOLEAN DEFAULT FALSE,
    recurrence_pattern VARCHAR(50),
    recurrence_interval INTEGER,
    recurrence_end_date TIMESTAMP WITH TIME ZONE,
    parent_work_order_id UUID,
    next_scheduled_date TIMESTAMP WITH TIME ZONE,
    
    -- Preventive Maintenance
    is_preventive BOOLEAN DEFAULT FALSE,
    preventive_schedule_id UUID,
    checklist_items JSONB,
    checklist_completion_status JSONB,
    
    -- Warranty Information
    warranty_work BOOLEAN DEFAULT FALSE,
    warranty_provider VARCHAR(255),
    warranty_claim_id VARCHAR(100),
    warranty_start_date TIMESTAMP WITH TIME ZONE,
    warranty_end_date TIMESTAMP WITH TIME ZONE,
    warranty_period INTEGER, -- in days
    
    -- External References
    external_ref_number VARCHAR(100),
    invoice_number VARCHAR(100),
    purchase_order_number VARCHAR(100),
    
    -- Progress Tracking
    progress_percentage INTEGER DEFAULT 0 CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    progress_notes TEXT,
    progress_photos TEXT[],
    
    -- Metadata
    tags TEXT[],
    custom_fields JSONB,
    notes TEXT,
    
    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    
    -- Constraints
    FOREIGN KEY (maintenance_request_id) REFERENCES maintenance_requests(id),
    FOREIGN KEY (parent_work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (assigned_contractor_id) REFERENCES contractors(id)
);

-- Indexes
CREATE INDEX idx_work_orders_tenant_id ON work_orders(tenant_id);
CREATE INDEX idx_work_orders_maintenance_request_id ON work_orders(maintenance_request_id);
CREATE INDEX idx_work_orders_property_id ON work_orders(property_id);
CREATE INDEX idx_work_orders_status ON work_orders(status);
CREATE INDEX idx_work_orders_category ON work_orders(category);
CREATE INDEX idx_work_orders_priority ON work_orders(priority);
CREATE INDEX idx_work_orders_assigned_contractor ON work_orders(assigned_contractor_id);
CREATE INDEX idx_work_orders_scheduled_start ON work_orders(scheduled_start_date);
CREATE INDEX idx_work_orders_scheduled_end ON work_orders(scheduled_end_date);
CREATE INDEX idx_work_orders_created_at ON work_orders(created_at);
CREATE INDEX idx_work_orders_preventive ON work_orders(is_preventive) WHERE is_preventive = TRUE;
CREATE INDEX idx_work_orders_recurring ON work_orders(is_recurring) WHERE is_recurring = TRUE;

-- Composite indexes
CREATE INDEX idx_work_orders_contractor_status ON work_orders(assigned_contractor_id, status);
CREATE INDEX idx_work_orders_property_status ON work_orders(property_id, status);
CREATE INDEX idx_work_orders_scheduled_range ON work_orders(scheduled_start_date, scheduled_end_date);
```

### contractors

Table for contractor/service provider information.

```sql
CREATE TABLE contractors (
    -- Identity
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Basic Information
    company_name VARCHAR(255) NOT NULL,
    trade_name VARCHAR(255),
    registration_number VARCHAR(100) UNIQUE,
    tax_id VARCHAR(100) UNIQUE,
    
    -- Contact Information
    contact_person VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    phone VARCHAR(50) NOT NULL,
    alternate_phone VARCHAR(50),
    website VARCHAR(255),
    
    -- Address
    address_street VARCHAR(255),
    address_city VARCHAR(100),
    address_region VARCHAR(100),
    address_country VARCHAR(100),
    address_postal_code VARCHAR(20),
    address_latitude DECIMAL(10, 8),
    address_longitude DECIMAL(11, 8),
    
    -- Service Information
    specialties TEXT[],
    service_areas TEXT[],
    emergency_available BOOLEAN DEFAULT FALSE,
    available_24x7 BOOLEAN DEFAULT FALSE,
    response_time INTEGER, -- average response time in hours
    
    -- Certifications and Licenses
    certifications JSONB,
    licenses JSONB,
    
    -- Insurance Information
    insurance JSONB,
    
    -- Financial Information
    hourly_rate_amount BIGINT,
    hourly_rate_currency VARCHAR(3) DEFAULT 'XOF',
    minimum_charge_amount BIGINT,
    minimum_charge_currency VARCHAR(3) DEFAULT 'XOF',
    payment_terms TEXT,
    bank_account JSONB,
    
    -- Performance Metrics
    rating DECIMAL(3,2) DEFAULT 0.00 CHECK (rating >= 0 AND rating <= 5),
    total_jobs INTEGER DEFAULT 0,
    completed_jobs INTEGER DEFAULT 0,
    on_time_completion DECIMAL(5,2) DEFAULT 0.00,
    average_response_time INTEGER, -- in hours
    customer_satisfaction DECIMAL(5,2) DEFAULT 0.00,
    
    -- Status and Availability
    status VARCHAR(20) NOT NULL DEFAULT 'onboarding',
    available_from TIMESTAMP WITH TIME ZONE,
    available_until TIMESTAMP WITH TIME ZONE,
    working_hours JSONB,
    blackout_dates JSONB,
    max_concurrent_jobs INTEGER DEFAULT 5,
    current_job_count INTEGER DEFAULT 0,
    
    -- Compliance and Documentation
    background_check_date TIMESTAMP WITH TIME ZONE,
    background_check_passed BOOLEAN,
    drug_test_date TIMESTAMP WITH TIME ZONE,
    drug_test_passed BOOLEAN,
    safety_training_date TIMESTAMP WITH TIME ZONE,
    safety_score DECIMAL(5,2) DEFAULT 0.00,
    compliance_documents JSONB,
    
    -- Suspension Information
    is_suspended BOOLEAN DEFAULT FALSE,
    suspension_reason TEXT,
    suspended_at TIMESTAMP WITH TIME ZONE,
    suspended_by UUID,
    suspension_end_date TIMESTAMP WITH TIME ZONE,
    
    -- Blacklist Information
    is_blacklisted BOOLEAN DEFAULT FALSE,
    blacklist_reason TEXT,
    blacklisted_at TIMESTAMP WITH TIME ZONE,
    blacklisted_by UUID,
    
    -- Preferences and Settings
    preferred_categories TEXT[],
    max_travel_distance INTEGER, -- in kilometers
    min_job_value_amount BIGINT,
    min_job_value_currency VARCHAR(3) DEFAULT 'XOF',
    auto_assign_enabled BOOLEAN DEFAULT TRUE,
    notification_preferences JSONB,
    
    -- Integration
    external_id VARCHAR(100),
    integration_source VARCHAR(50),
    
    -- Metadata
    tags TEXT[],
    custom_fields JSONB,
    notes TEXT,
    
    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    onboarded_at TIMESTAMP WITH TIME ZONE,
    onboarded_by UUID,
    last_active_at TIMESTAMP WITH TIME ZONE
);

-- Indexes
CREATE INDEX idx_contractors_tenant_id ON contractors(tenant_id);
CREATE INDEX idx_contractors_email ON contractors(email);
CREATE INDEX idx_contractors_status ON contractors(status);
CREATE INDEX idx_contractors_rating ON contractors(rating);
CREATE INDEX idx_contractors_specialties ON contractors USING GIN (specialties);
CREATE INDEX idx_contractors_service_areas ON contractors USING GIN (service_areas);
CREATE INDEX idx_contractors_location ON contractors(address_latitude, address_longitude);
CREATE INDEX idx_contractors_available ON contractors(available_from, available_until);
CREATE INDEX idx_contractors_emergency ON contractors(emergency_available) WHERE emergency_available = TRUE;

-- Unique constraints
CREATE UNIQUE INDEX idx_contractors_email_tenant ON contractors(email, tenant_id);
CREATE UNIQUE INDEX idx_contractors_registration_tenant ON contractors(registration_number, tenant_id) 
WHERE registration_number IS NOT NULL;
```

### preventive_maintenance_schedules

Table for preventive maintenance scheduling.

```sql
CREATE TABLE preventive_maintenance_schedules (
    -- Identity
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- Basic Information
    name VARCHAR(255) NOT NULL,
    description TEXT,
    property_id UUID NOT NULL,
    category VARCHAR(50) NOT NULL,
    
    -- Scheduling Information
    recurrence_pattern VARCHAR(50) NOT NULL, -- daily, weekly, monthly, quarterly, annually
    recurrence_interval INTEGER DEFAULT 1, -- every N periods
    day_of_week INTEGER, -- 0-6 for weekly
    day_of_month INTEGER, -- 1-31 for monthly
    month_of_year INTEGER, -- 1-12 for annually
    start_date DATE NOT NULL,
    end_date DATE,
    next_execution_date DATE NOT NULL,
    last_execution_date DATE,
    
    -- Work Details
    estimated_duration INTEGER, -- in minutes
    estimated_cost_amount BIGINT,
    estimated_cost_currency VARCHAR(3) DEFAULT 'XOF',
    checklist_items JSONB,
    required_skills TEXT[],
    safety_requirements TEXT[],
    
    -- Assignment
    assigned_contractor_id UUID,
    auto_assign BOOLEAN DEFAULT TRUE,
    
    -- Status
    is_active BOOLEAN DEFAULT TRUE,
    execution_count INTEGER DEFAULT 0,
    
    -- Effectiveness Tracking
    effectiveness_score DECIMAL(5,2),
    cost_savings DECIMAL(12,2),
    downtime_reduction INTEGER, -- in hours
    
    -- Metadata
    tags TEXT[],
    custom_fields JSONB,
    notes TEXT,
    
    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    
    -- Constraints
    FOREIGN KEY (assigned_contractor_id) REFERENCES contractors(id)
);

-- Indexes
CREATE INDEX idx_preventive_schedules_tenant_id ON preventive_maintenance_schedules(tenant_id);
CREATE INDEX idx_preventive_schedules_property_id ON preventive_maintenance_schedules(property_id);
CREATE INDEX idx_preventive_schedules_category ON preventive_maintenance_schedules(category);
CREATE INDEX idx_preventive_schedules_next_execution ON preventive_maintenance_schedules(next_execution_date);
CREATE INDEX idx_preventive_schedules_active ON preventive_maintenance_schedules(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_preventive_schedules_contractor ON preventive_maintenance_schedules(assigned_contractor_id);
```

### preventive_execution_records

Table tracking preventive maintenance execution history.

```sql
CREATE TABLE preventive_execution_records (
    -- Identity
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    schedule_id UUID NOT NULL,
    work_order_id UUID,
    
    -- Execution Information
    execution_date DATE NOT NULL,
    executed_by UUID NOT NULL,
    contractor_id UUID,
    
    -- Checklist Results
    checklist_results JSONB,
    issues_found JSONB,
    
    -- Duration and Cost
    actual_duration INTEGER, -- in minutes
    actual_cost_amount BIGINT,
    actual_cost_currency VARCHAR(3) DEFAULT 'XOF',
    
    -- Quality and Effectiveness
    quality_score DECIMAL(3,2),
    effectiveness_score DECIMAL(5,2),
    recommendations TEXT[],
    
    -- Documentation
    notes TEXT,
    photo_urls TEXT[],
    document_urls TEXT[],
    
    -- Status
    status VARCHAR(20) DEFAULT 'completed',
    
    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    FOREIGN KEY (schedule_id) REFERENCES preventive_maintenance_schedules(id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    FOREIGN KEY (contractor_id) REFERENCES contractors(id)
);

-- Indexes
CREATE INDEX idx_preventive_executions_tenant_id ON preventive_execution_records(tenant_id);
CREATE INDEX idx_preventive_executions_schedule_id ON preventive_execution_records(schedule_id);
CREATE INDEX idx_preventive_executions_execution_date ON preventive_execution_records(execution_date);
CREATE INDEX idx_preventive_executions_contractor ON preventive_execution_records(contractor_id);
```

### contractor_ratings

Table for tracking contractor ratings and feedback.

```sql
CREATE TABLE contractor_ratings (
    -- Identity
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL,
    
    -- References
    contractor_id UUID NOT NULL,
    work_order_id UUID NOT NULL,
    rated_by UUID NOT NULL,
    
    -- Rating Information
    overall_rating INTEGER NOT NULL CHECK (overall_rating >= 1 AND overall_rating <= 5),
    quality_rating INTEGER CHECK (quality_rating >= 1 AND quality_rating <= 5),
    timeliness_rating INTEGER CHECK (timeliness_rating >= 1 AND timeliness_rating <= 5),
    communication_rating INTEGER CHECK (communication_rating >= 1 AND communication_rating <= 5),
    professionalism_rating INTEGER CHECK (professionalism_rating >= 1 AND professionalism_rating <= 5),
    
    -- Feedback
    comments TEXT,
    would_recommend BOOLEAN,
    
    -- Audit Fields
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Constraints
    FOREIGN KEY (contractor_id) REFERENCES contractors(id),
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id),
    UNIQUE(work_order_id, rated_by)
);

-- Indexes
CREATE INDEX idx_contractor_ratings_tenant_id ON contractor_ratings(tenant_id);
CREATE INDEX idx_contractor_ratings_contractor_id ON contractor_ratings(contractor_id);
CREATE INDEX idx_contractor_ratings_work_order_id ON contractor_ratings(work_order_id);
CREATE INDEX idx_contractor_ratings_overall ON contractor_ratings(overall_rating);
```

## Multi-Tenancy Implementation

### Row Level Security (RLS)

```sql
-- Enable RLS on all tables
ALTER TABLE maintenance_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_orders ENABLE ROW LEVEL SECURITY;
ALTER TABLE contractors ENABLE ROW LEVEL SECURITY;
ALTER TABLE preventive_maintenance_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE preventive_execution_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE contractor_ratings ENABLE ROW LEVEL SECURITY;

-- Create RLS policies
CREATE POLICY tenant_isolation_maintenance_requests ON maintenance_requests
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation_work_orders ON work_orders
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation_contractors ON contractors
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation_preventive_schedules ON preventive_maintenance_schedules
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation_preventive_executions ON preventive_execution_records
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);

CREATE POLICY tenant_isolation_contractor_ratings ON contractor_ratings
    USING (tenant_id = current_setting('app.current_tenant_id')::UUID);
```

### Application-Level Tenant Context

```go
// Set tenant context in database session
func SetTenantContext(db *gorm.DB, tenantID domain.ID) *gorm.DB {
    return db.Exec("SET app.current_tenant_id = ?", tenantID.String())
}

// Middleware to set tenant context
func TenantContextMiddleware(db *gorm.DB) gin.HandlerFunc {
    return func(c *gin.Context) {
        tenantID, exists := c.Get("tenant_id")
        if !exists {
            c.AbortWithStatusJSON(401, gin.H{"error": "Tenant not identified"})
            return
        }
        
        // Set tenant context for this request
        c.Set("db", SetTenantContext(db, tenantID.(domain.ID)))
        c.Next()
    }
}
```

## Triggers and Functions

### Update Timestamps

```sql
-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    NEW.version = OLD.version + 1;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for all tables
CREATE TRIGGER update_maintenance_requests_updated_at 
    BEFORE UPDATE ON maintenance_requests 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_work_orders_updated_at 
    BEFORE UPDATE ON work_orders 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_contractors_updated_at 
    BEFORE UPDATE ON contractors 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_preventive_schedules_updated_at 
    BEFORE UPDATE ON preventive_maintenance_schedules 
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
```

### Contractor Performance Updates

```sql
-- Function to update contractor performance metrics
CREATE OR REPLACE FUNCTION update_contractor_performance()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.status = 'completed' AND OLD.status != 'completed' THEN
        UPDATE contractors 
        SET 
            completed_jobs = completed_jobs + 1,
            total_jobs = total_jobs + 1,
            last_active_at = NOW()
        WHERE id = NEW.assigned_contractor_id;
        
        -- Update on-time completion rate
        UPDATE contractors 
        SET on_time_completion = (
            SELECT (COUNT(*) FILTER (WHERE actual_end_date <= scheduled_end_date)::DECIMAL / COUNT(*)) * 100
            FROM work_orders 
            WHERE assigned_contractor_id = NEW.assigned_contractor_id 
            AND status = 'completed'
            AND scheduled_end_date IS NOT NULL
        )
        WHERE id = NEW.assigned_contractor_id;
    END IF;
    
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_contractor_performance_trigger
    AFTER UPDATE ON work_orders
    FOR EACH ROW EXECUTE FUNCTION update_contractor_performance();
```

### Work Order Number Generation

```sql
-- Function to generate work order numbers
CREATE OR REPLACE FUNCTION generate_work_order_number()
RETURNS TRIGGER AS $$
DECLARE
    category_code VARCHAR(10);
    sequence_num INTEGER;
BEGIN
    -- Get category code
    category_code := CASE NEW.category
        WHEN 'plumbing' THEN 'PLM'
        WHEN 'electrical' THEN 'ELE'
        WHEN 'hvac' THEN 'HVC'
        WHEN 'appliance' THEN 'APP'
        ELSE 'GEN'
    END;
    
    -- Get next sequence number
    SELECT COALESCE(MAX(CAST(SUBSTRING(work_order_number FROM '\d+$') AS INTEGER)), 0) + 1
    INTO sequence_num
    FROM work_orders
    WHERE work_order_number LIKE category_code || '-%'
    AND tenant_id = NEW.tenant_id;
    
    -- Generate work order number
    NEW.work_order_number := category_code || '-' || TO_CHAR(sequence_num, 'FM000000');
    
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER generate_work_order_number_trigger
    BEFORE INSERT ON work_orders
    FOR EACH ROW EXECUTE FUNCTION generate_work_order_number();
```

## Views

### Maintenance Summary View

```sql
CREATE VIEW maintenance_summary AS
SELECT 
    mr.id,
    mr.title,
    mr.status,
    mr.priority,
    mr.category,
    mr.property_id,
    mr.created_at,
    mr.requested_by,
    wo.id as work_order_id,
    wo.status as work_order_status,
    wo.assigned_contractor_id,
    c.company_name as contractor_name,
    wo.estimated_cost_amount,
    wo.actual_cost_amount,
    wo.scheduled_start_date,
    wo.actual_start_date,
    wo.actual_end_date
FROM maintenance_requests mr
LEFT JOIN work_orders wo ON mr.work_order_id = wo.id
LEFT JOIN contractors c ON wo.assigned_contractor_id = c.id;
```

### Contractor Performance View

```sql
CREATE VIEW contractor_performance AS
SELECT 
    c.id,
    c.company_name,
    c.email,
    c.status,
    c.rating,
    c.total_jobs,
    c.completed_jobs,
    c.on_time_completion,
    c.customer_satisfaction,
    COUNT(wo.id) as current_active_jobs,
    AVG(cr.overall_rating) as recent_rating,
    COUNT(cr.id) as total_ratings
FROM contractors c
LEFT JOIN work_orders wo ON c.id = wo.assigned_contractor_id AND wo.status IN ('assigned', 'in_progress')
LEFT JOIN contractor_ratings cr ON c.id = cr.contractor_id AND cr.created_at > NOW() - INTERVAL '90 days'
GROUP BY c.id, c.company_name, c.email, c.status, c.rating, c.total_jobs, c.completed_jobs, c.on_time_completion, c.customer_satisfaction;
```

## Partitioning Strategy

### Time-Based Partitioning for Large Tables

```sql
-- Partition maintenance_requests by month
CREATE TABLE maintenance_requests_y2024m01 PARTITION OF maintenance_requests
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

CREATE TABLE maintenance_requests_y2024m02 PARTITION OF maintenance_requests
    FOR VALUES FROM ('2024-02-01') TO ('2024-03-01');

-- Similar partitioning for work_orders
CREATE TABLE work_orders_y2024m01 PARTITION OF work_orders
    FOR VALUES FROM ('2024-01-01') TO ('2024-02-01');

-- Automated partition creation function
CREATE OR REPLACE FUNCTION create_monthly_partitions(table_name TEXT, start_date DATE, end_date DATE)
RETURNS VOID AS $$
DECLARE
    partition_date DATE;
    partition_name TEXT;
    next_partition_date DATE;
BEGIN
    partition_date := date_trunc('month', start_date);
    
    WHILE partition_date < end_date LOOP
        next_partition_date := partition_date + INTERVAL '1 month';
        partition_name := table_name || '_y' || EXTRACT(YEAR FROM partition_date) || 'm' || LPAD(EXTRACT(MONTH FROM partition_date)::TEXT, 2, '0');
        
        EXECUTE format('CREATE TABLE IF NOT EXISTS %I PARTITION OF %I FOR VALUES FROM (%L) TO (%L)',
                      partition_name, table_name, partition_date, next_partition_date);
        
        partition_date := next_partition_date;
    END LOOP;
END;
$$ LANGUAGE plpgsql;
```

## Database Administration

### Backup Strategy

```bash
#!/bin/bash
# Daily backup script

# Set variables
DB_NAME="maagi_maintenance"
BACKUP_DIR="/backups/maintenance"
DATE=$(date +%Y%m%d_%H%M%S)

# Create backup directory
mkdir -p $BACKUP_DIR

# Full database backup
pg_dump -h localhost -U postgres -d $DB_NAME -f "$BACKUP_DIR/maintenance_full_$DATE.sql"

# Schema-only backup
pg_dump -h localhost -U postgres -d $DB_NAME -s -f "$BACKUP_DIR/maintenance_schema_$DATE.sql"

# Compress backups
gzip "$BACKUP_DIR/maintenance_full_$DATE.sql"
gzip "$BACKUP_DIR/maintenance_schema_$DATE.sql"

# Keep only last 30 days
find $BACKUP_DIR -name "*.gz" -mtime +30 -delete
```

### Performance Monitoring

```sql
-- Query to identify slow queries
SELECT 
    query,
    calls,
    total_time,
    mean_time,
    stddev_time,
    rows
FROM pg_stat_statements 
WHERE query LIKE '%maintenance%' 
ORDER BY mean_time DESC 
LIMIT 10;

-- Index usage statistics
SELECT 
    schemaname,
    tablename,
    indexname,
    idx_tup_read,
    idx_tup_fetch,
    idx_scan
FROM pg_stat_user_indexes 
WHERE schemaname = 'maintenance'
ORDER BY idx_scan DESC;

-- Table size information
SELECT 
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size,
    pg_total_relation_size(schemaname||'.'||tablename) as size_bytes
FROM pg_tables 
WHERE schemaname = 'maintenance'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;
```

### Maintenance Tasks

```sql
-- Weekly maintenance script
DO $$
BEGIN
    -- Update table statistics
    ANALYZE maintenance_requests;
    ANALYZE work_orders;
    ANALYZE contractors;
    
    -- Vacuum tables to reclaim space
    VACUUM (ANALYZE, VERBOSE) maintenance_requests;
    VACUUM (ANALYZE, VERBOSE) work_orders;
    VACUUM (ANALYZE, VERBOSE) contractors;
    
    -- Reindex if needed
    REINDEX INDEX CONCURRENTLY idx_maintenance_requests_search;
END $$;
```

## Migration Scripts

### Initial Schema Migration

```sql
-- migrations/001_initial_schema.up.sql
BEGIN;

-- Create schema
CREATE SCHEMA IF NOT EXISTS maintenance;
SET search_path TO maintenance, public;

-- Create extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- Create tables (include all CREATE TABLE statements from above)
-- ... (table definitions)

-- Create indexes
-- ... (index definitions)

-- Create triggers
-- ... (trigger definitions)

-- Enable RLS
-- ... (RLS policies)

COMMIT;
```

### Example Data Migration

```sql
-- migrations/002_sample_data.up.sql
BEGIN;

SET search_path TO maintenance, public;

-- Insert sample contractors
INSERT INTO contractors (id, tenant_id, company_name, contact_person, email, phone, status, specialties, created_by, updated_by)
VALUES 
    (uuid_generate_v4(), 'sample-tenant-id', 'Pro Plumbing Services', 'John Doe', 'john@proplumbing.com', '+221771234567', 'active', ARRAY['plumbing'], 'system', 'system'),
    (uuid_generate_v4(), 'sample-tenant-id', 'Elite Electrical', 'Jane Smith', 'jane@eliteelectric.com', '+221771234568', 'active', ARRAY['electrical'], 'system', 'system');

COMMIT;
```

## Best Practices

1. **Use UUIDs**: For better distribution and to avoid conflicts
2. **Index Strategy**: Create indexes for common query patterns
3. **Partitioning**: Use time-based partitioning for large tables
4. **RLS**: Implement row-level security for multi-tenancy
5. **Triggers**: Use triggers sparingly and ensure they're performant
6. **Constraints**: Use database constraints to enforce data integrity
7. **Views**: Create views for complex queries used frequently
8. **Monitoring**: Regularly monitor query performance and index usage
9. **Backups**: Implement automated backup strategy
10. **Documentation**: Keep schema documentation up-to-date
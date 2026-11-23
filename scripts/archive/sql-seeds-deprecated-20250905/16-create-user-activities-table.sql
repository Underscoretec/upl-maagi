-- Create user_activities table
-- This table stores comprehensive user activity tracking and audit logs

CREATE TABLE IF NOT EXISTS user_management.user_activities (
    -- Entity fields (from domain.Entity)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version BIGINT NOT NULL DEFAULT 0,
    
    -- UserActivity specific fields
    user_id UUID NOT NULL,
    
    -- Activity Information
    action VARCHAR(255) NOT NULL,
    resource VARCHAR(255) NOT NULL,
    resource_id UUID,
    category VARCHAR(50) NOT NULL CHECK (category IN ('auth', 'property', 'rental', 'financial', 'maintenance', 'user', 'system', 'security', 'compliance', 'integration')),
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('info', 'warning', 'error', 'critical')),
    
    -- Activity Details
    description TEXT,
    changes JSONB DEFAULT '[]'::jsonb,
    old_values JSONB DEFAULT '{}'::jsonb,
    new_values JSONB DEFAULT '{}'::jsonb,
    
    -- Context Information
    ip_address INET,
    user_agent TEXT,
    session_id VARCHAR(255),
    request_id VARCHAR(255),
    
    -- Location and Device (JSONB fields)
    location JSONB,
    device_info JSONB,
    
    -- Timing Information
    duration BIGINT, -- Duration in nanoseconds (Go time.Duration)
    started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    
    -- Result Information
    status VARCHAR(20) NOT NULL DEFAULT 'started' CHECK (status IN ('started', 'completed', 'failed', 'cancelled')),
    error_message TEXT,
    error_code VARCHAR(100),
    
    -- Related Entities
    property_id UUID,
    lease_id UUID,
    invoice_id UUID,
    work_order_id UUID,
    
    -- Security Information
    risk_score DECIMAL(5,2) DEFAULT 0.0 CHECK (risk_score >= 0 AND risk_score <= 100),
    security_flags JSONB DEFAULT '[]'::jsonb,
    
    -- Metadata and Tags
    tags TEXT[] DEFAULT '{}',
    metadata JSONB DEFAULT '{}'::jsonb,
    
    -- Compliance and Audit
    compliance_flags TEXT[] DEFAULT '{}',
    audit_trail JSONB DEFAULT '[]'::jsonb
);

-- Create indexes for better performance
CREATE INDEX IF NOT EXISTS idx_user_activities_user_id ON user_management.user_activities(user_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_tenant_id ON user_management.user_activities(tenant_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_action ON user_management.user_activities(action);
CREATE INDEX IF NOT EXISTS idx_user_activities_resource ON user_management.user_activities(resource);
CREATE INDEX IF NOT EXISTS idx_user_activities_resource_id ON user_management.user_activities(resource_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_category ON user_management.user_activities(category);
CREATE INDEX IF NOT EXISTS idx_user_activities_severity ON user_management.user_activities(severity);
CREATE INDEX IF NOT EXISTS idx_user_activities_status ON user_management.user_activities(status);
CREATE INDEX IF NOT EXISTS idx_user_activities_session_id ON user_management.user_activities(session_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_started_at ON user_management.user_activities(started_at);
CREATE INDEX IF NOT EXISTS idx_user_activities_completed_at ON user_management.user_activities(completed_at);
CREATE INDEX IF NOT EXISTS idx_user_activities_risk_score ON user_management.user_activities(risk_score);

-- Composite indexes for common queries
CREATE INDEX IF NOT EXISTS idx_user_activities_user_category ON user_management.user_activities(user_id, category);
CREATE INDEX IF NOT EXISTS idx_user_activities_user_started_at ON user_management.user_activities(user_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_user_activities_tenant_started_at ON user_management.user_activities(tenant_id, started_at DESC);
CREATE INDEX IF NOT EXISTS idx_user_activities_category_severity ON user_management.user_activities(category, severity);

-- Related entity indexes
CREATE INDEX IF NOT EXISTS idx_user_activities_property_id ON user_management.user_activities(property_id) WHERE property_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_user_activities_lease_id ON user_management.user_activities(lease_id) WHERE lease_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_user_activities_invoice_id ON user_management.user_activities(invoice_id) WHERE invoice_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_user_activities_work_order_id ON user_management.user_activities(work_order_id) WHERE work_order_id IS NOT NULL;

-- GIN indexes for JSONB fields
CREATE INDEX IF NOT EXISTS idx_user_activities_changes_gin ON user_management.user_activities USING GIN (changes);
CREATE INDEX IF NOT EXISTS idx_user_activities_metadata_gin ON user_management.user_activities USING GIN (metadata);
CREATE INDEX IF NOT EXISTS idx_user_activities_security_flags_gin ON user_management.user_activities USING GIN (security_flags);
CREATE INDEX IF NOT EXISTS idx_user_activities_audit_trail_gin ON user_management.user_activities USING GIN (audit_trail);

-- GIN indexes for array fields
CREATE INDEX IF NOT EXISTS idx_user_activities_tags_gin ON user_management.user_activities USING GIN (tags);
CREATE INDEX IF NOT EXISTS idx_user_activities_compliance_flags_gin ON user_management.user_activities USING GIN (compliance_flags);

-- Add foreign key constraints if the related tables exist
DO $$
BEGIN
    -- Add foreign key to users table if it exists
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'users') THEN
        ALTER TABLE user_management.user_activities ADD CONSTRAINT fk_user_activities_user_id 
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
    END IF;
    
    -- Add foreign key to tenant.tenants table if it exists
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'tenant' AND table_name = 'tenants') THEN
        ALTER TABLE user_management.user_activities ADD CONSTRAINT fk_user_activities_tenant_id 
        FOREIGN KEY (tenant_id) REFERENCES tenant.tenants(id) ON DELETE CASCADE;
    END IF;

    -- Add foreign key to properties table if it exists
    IF EXISTS (SELECT 1 FROM information_schema.tables WHERE table_name = 'properties') THEN
        ALTER TABLE user_management.user_activities ADD CONSTRAINT fk_user_activities_property_id 
        FOREIGN KEY (property_id) REFERENCES properties(id) ON DELETE SET NULL;
    END IF;
EXCEPTION
    WHEN duplicate_object THEN
        -- Foreign key already exists, ignore
        NULL;
END $$;

-- Add comments for documentation
COMMENT ON TABLE user_management.user_activities IS 'Comprehensive user activity tracking and audit logs';
COMMENT ON COLUMN user_management.user_activities.action IS 'The action performed (e.g., create, update, delete, login)';
COMMENT ON COLUMN user_management.user_activities.resource IS 'The resource type (e.g., property, lease, invoice)';
COMMENT ON COLUMN user_management.user_activities.category IS 'Activity category for grouping and filtering';
COMMENT ON COLUMN user_management.user_activities.severity IS 'Severity level of the activity';
COMMENT ON COLUMN user_management.user_activities.changes IS 'JSON array of field changes';
COMMENT ON COLUMN user_management.user_activities.old_values IS 'JSON object of old field values';
COMMENT ON COLUMN user_management.user_activities.new_values IS 'JSON object of new field values';
COMMENT ON COLUMN user_management.user_activities.location IS 'JSON object with location information';
COMMENT ON COLUMN user_management.user_activities.device_info IS 'JSON object with device information';
COMMENT ON COLUMN user_management.user_activities.duration IS 'Activity duration in nanoseconds';
COMMENT ON COLUMN user_management.user_activities.risk_score IS 'Risk score from 0-100 based on security flags';
COMMENT ON COLUMN user_management.user_activities.security_flags IS 'JSON array of security flags';
COMMENT ON COLUMN user_management.user_activities.tags IS 'Array of tags for categorization';
COMMENT ON COLUMN user_management.user_activities.metadata IS 'JSON object for additional metadata';
COMMENT ON COLUMN user_management.user_activities.compliance_flags IS 'Array of compliance-related flags';
COMMENT ON COLUMN user_management.user_activities.audit_trail IS 'JSON array of audit trail entries';
-- +goose Up
-- +goose StatementBegin
-- Migration: Create renter activation system
-- Purpose: Passwordless activation codes for secure renter onboarding
-- Date: 2025-09-13

-- Step 1: Create activation status enum
CREATE TYPE rental.activation_status AS ENUM (
    'pending',     -- Activation code created, not yet used
    'activated',   -- Successfully activated by user
    'expired',     -- Code expired before use
    'revoked',     -- Administratively revoked
    'failed'       -- Activation attempt failed due to security
);

-- Step 2: Create renter activations table
CREATE TABLE rental.renter_activations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Relations
    renter_profile_id UUID NOT NULL REFERENCES rental.renter_profiles(id) ON DELETE CASCADE,
    user_id UUID NOT NULL, -- Links to user_management.users.id
    tenant_id UUID NOT NULL, -- Organization/Agency ID for tenant isolation
    
    -- Activation code (stored as bcrypt hash for security)
    activation_code_hash VARCHAR(255) NOT NULL,
    
    -- Expiration and limits
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    max_attempts INTEGER DEFAULT 3,
    attempt_count INTEGER DEFAULT 0,
    
    -- Status tracking
    status rental.activation_status DEFAULT 'pending',
    
    -- Activation details (populated on successful activation)
    activated_at TIMESTAMP WITH TIME ZONE,
    activation_ip INET,
    activation_user_agent TEXT,
    activation_location JSONB DEFAULT '{}', -- Geolocation data if available
    
    -- Security tracking
    last_attempt_at TIMESTAMP WITH TIME ZONE,
    last_attempt_ip INET,
    failed_attempts JSONB DEFAULT '[]', -- Array of failed attempt details
    
    -- Revocation details
    revoked_at TIMESTAMP WITH TIME ZONE,
    revoked_by UUID,
    revocation_reason TEXT,
    
    -- Metadata and configuration
    code_length INTEGER DEFAULT 16, -- For analytics
    delivery_method VARCHAR(50) DEFAULT 'email', -- 'email', 'sms', 'both'
    delivery_status JSONB DEFAULT '{}', -- Tracking email/SMS delivery
    
    -- Additional security measures
    requires_password_setup BOOLEAN DEFAULT TRUE,
    password_setup_completed BOOLEAN DEFAULT FALSE,
    two_factor_required BOOLEAN DEFAULT FALSE,
    
    -- Audit fields
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Metadata
    metadata JSONB DEFAULT '{}',
    
    -- Constraints
    CHECK (expires_at > created_at),
    CHECK (attempt_count <= max_attempts),
    CHECK (activated_at IS NULL OR activated_at <= expires_at),
    CHECK (code_length >= 8 AND code_length <= 64)
);

-- Step 3: Create activation attempts table for detailed security logging
CREATE TABLE rental.renter_activation_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Relations
    activation_id UUID NOT NULL REFERENCES rental.renter_activations(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    
    -- Attempt details
    attempted_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    attempt_ip INET NOT NULL,
    user_agent TEXT,
    success BOOLEAN NOT NULL,
    
    -- Security analysis
    is_suspicious BOOLEAN DEFAULT FALSE,
    risk_score INTEGER DEFAULT 0 CHECK (risk_score >= 0 AND risk_score <= 100),
    risk_factors JSONB DEFAULT '[]',
    
    -- Location and device tracking
    geolocation JSONB DEFAULT '{}',
    device_fingerprint VARCHAR(255),
    browser_info JSONB DEFAULT '{}',
    
    -- Rate limiting info
    rate_limit_exceeded BOOLEAN DEFAULT FALSE,
    rate_limit_reset_at TIMESTAMP WITH TIME ZONE,
    
    -- Failure details (for unsuccessful attempts)
    failure_reason VARCHAR(100),
    error_details JSONB DEFAULT '{}',
    
    -- Response time (for performance monitoring)
    processing_time_ms INTEGER,
    
    -- Metadata
    metadata JSONB DEFAULT '{}'
);

-- Step 4: Create activation notifications table
CREATE TABLE rental.renter_activation_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    
    -- Relations
    activation_id UUID NOT NULL REFERENCES rental.renter_activations(id) ON DELETE CASCADE,
    tenant_id UUID NOT NULL,
    
    -- Notification details
    notification_type VARCHAR(50) NOT NULL, -- 'activation_code', 'reminder', 'expiration_warning', 'security_alert'
    delivery_method VARCHAR(50) NOT NULL, -- 'email', 'sms'
    recipient VARCHAR(255) NOT NULL, -- Email address or phone number
    
    -- Delivery status
    status VARCHAR(50) DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'delivered', 'failed', 'bounced')),
    sent_at TIMESTAMP WITH TIME ZONE,
    delivered_at TIMESTAMP WITH TIME ZONE,
    
    -- Provider details
    provider VARCHAR(50), -- 'sendgrid', 'twilio', etc.
    provider_message_id VARCHAR(255),
    provider_response JSONB DEFAULT '{}',
    
    -- Failure tracking
    failure_reason TEXT,
    retry_count INTEGER DEFAULT 0,
    max_retries INTEGER DEFAULT 3,
    next_retry_at TIMESTAMP WITH TIME ZONE,
    
    -- Template info
    template_id VARCHAR(100),
    template_variables JSONB DEFAULT '{}',
    
    -- Audit
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    
    -- Metadata
    metadata JSONB DEFAULT '{}'
);

-- Step 5: Create indexes for performance and security queries

-- Primary activation table indexes
CREATE INDEX idx_renter_activations_renter_profile ON rental.renter_activations(renter_profile_id);
CREATE INDEX idx_renter_activations_user ON rental.renter_activations(user_id);
CREATE INDEX idx_renter_activations_tenant ON rental.renter_activations(tenant_id);
CREATE INDEX idx_renter_activations_status ON rental.renter_activations(status);
CREATE INDEX idx_renter_activations_expires ON rental.renter_activations(expires_at);
CREATE INDEX idx_renter_activations_created ON rental.renter_activations(created_at DESC);

-- Security and monitoring indexes
CREATE INDEX idx_renter_activations_pending ON rental.renter_activations(expires_at, status) WHERE status = 'pending';
CREATE INDEX idx_renter_activations_expired ON rental.renter_activations(expires_at) WHERE status = 'expired';
CREATE INDEX idx_renter_activations_failed_attempts ON rental.renter_activations(attempt_count) WHERE attempt_count >= max_attempts;

-- Activation attempts indexes
CREATE INDEX idx_activation_attempts_activation ON rental.renter_activation_attempts(activation_id);
CREATE INDEX idx_activation_attempts_tenant ON rental.renter_activation_attempts(tenant_id);
CREATE INDEX idx_activation_attempts_time ON rental.renter_activation_attempts(attempted_at DESC);
CREATE INDEX idx_activation_attempts_ip ON rental.renter_activation_attempts(attempt_ip);
CREATE INDEX idx_activation_attempts_suspicious ON rental.renter_activation_attempts(is_suspicious, risk_score) WHERE is_suspicious = TRUE;

-- Notifications indexes
CREATE INDEX idx_activation_notifications_activation ON rental.renter_activation_notifications(activation_id);
CREATE INDEX idx_activation_notifications_tenant ON rental.renter_activation_notifications(tenant_id);
CREATE INDEX idx_activation_notifications_status ON rental.renter_activation_notifications(status);
CREATE INDEX idx_activation_notifications_retry ON rental.renter_activation_notifications(next_retry_at, retry_count) WHERE status = 'failed' AND retry_count < max_retries;

-- Composite indexes for common queries
CREATE INDEX idx_renter_activations_tenant_status ON rental.renter_activations(tenant_id, status);
CREATE INDEX idx_activation_attempts_activation_time ON rental.renter_activation_attempts(activation_id, attempted_at DESC);

-- Step 6: Add table comments for documentation
COMMENT ON TABLE rental.renter_activations IS 'Passwordless activation codes for secure renter onboarding with comprehensive security tracking';
COMMENT ON TABLE rental.renter_activation_attempts IS 'Detailed log of all activation attempts for security analysis and monitoring';
COMMENT ON TABLE rental.renter_activation_notifications IS 'Tracking of activation code delivery via email/SMS with retry logic';

COMMENT ON COLUMN rental.renter_activations.activation_code_hash IS 'bcrypt hashed activation code for security - never store plain text';
COMMENT ON COLUMN rental.renter_activations.max_attempts IS 'Maximum allowed activation attempts before code becomes invalid';
COMMENT ON COLUMN rental.renter_activations.delivery_method IS 'How the activation code was delivered to the user';

COMMENT ON COLUMN rental.renter_activation_attempts.risk_score IS 'Computed risk score (0-100) based on attempt characteristics';
COMMENT ON COLUMN rental.renter_activation_attempts.is_suspicious IS 'Flagged as suspicious based on security rules';

-- Step 7: Create function for automatic cleanup of expired activations (optional)
CREATE OR REPLACE FUNCTION rental.cleanup_expired_activations()
RETURNS void AS $$
BEGIN
    -- Update expired activations
    UPDATE rental.renter_activations 
    SET status = 'expired', updated_at = NOW()
    WHERE status = 'pending' AND expires_at < NOW();
    
    -- Log cleanup for monitoring
    INSERT INTO rental.prospect_lifecycle_events (
        prospect_id, tenant_id, event_type, event_data, 
        triggered_by, source_system
    )
    SELECT 
        rp.prospect_id, ra.tenant_id, 
        'activation_cleanup_expired',
        json_build_object('expired_count', count(*)),
        null, 'system_cleanup'
    FROM rental.renter_activations ra
    JOIN rental.renter_profiles rp ON ra.renter_profile_id = rp.id
    WHERE ra.status = 'expired' AND ra.updated_at > NOW() - INTERVAL '1 minute'
    GROUP BY rp.prospect_id, ra.tenant_id;
END;
$$ LANGUAGE plpgsql;

-- +goose StatementEnd

-- +goose Down  
-- +goose StatementBegin
-- Rollback: Remove activation system

-- Drop function
DROP FUNCTION IF EXISTS rental.cleanup_expired_activations();

-- Drop tables in reverse order
DROP TABLE IF EXISTS rental.renter_activation_notifications;
DROP TABLE IF EXISTS rental.renter_activation_attempts;  
DROP TABLE IF EXISTS rental.renter_activations;

-- Drop enum types
DROP TYPE IF EXISTS rental.activation_status;

-- +goose StatementEnd
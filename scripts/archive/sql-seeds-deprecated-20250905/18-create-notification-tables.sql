-- Create notification module tables
-- This file creates all necessary tables for the notification system

-- First ensure we're in the correct schema
SET search_path TO notifications, public;

-- Create notification status enum
DO $$ BEGIN
    CREATE TYPE notifications.notification_status AS ENUM (
        'pending',
        'delivered', 
        'read',
        'failed',
        'expired',
        'cancelled'
    );
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create notification type enum
DO $$ BEGIN
    CREATE TYPE notifications.notification_type AS ENUM (
        'info',
        'success',
        'warning',
        'error',
        'property_alert',
        'listing_update',
        'viewing_reminder',
        'payment_reminder',
        'maintenance_request',
        'welcome',
        'password_reset',
        'account_verification',
        'system_alert'
    );
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create notification priority enum
DO $$ BEGIN
    CREATE TYPE notifications.notification_priority AS ENUM (
        'low',
        'medium',
        'high',
        'urgent'
    );
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create notification channel enum
DO $$ BEGIN
    CREATE TYPE notifications.notification_channel AS ENUM (
        'email',
        'sms',
        'in_app',
        'push',
        'webhook'
    );
EXCEPTION
    WHEN duplicate_object THEN null;
END $$;

-- Create main notifications table
CREATE TABLE IF NOT EXISTS notifications.notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    -- Notification properties
    type notifications.notification_type NOT NULL,
    priority notifications.notification_priority NOT NULL DEFAULT 'medium',
    channel notifications.notification_channel NOT NULL,
    status notifications.notification_status NOT NULL DEFAULT 'pending',
    
    -- Content
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    data JSONB DEFAULT '{}',
    
    -- Recipients
    recipient_id UUID NOT NULL,
    recipient_email VARCHAR(255),
    recipient_phone VARCHAR(50),
    
    -- Context
    context_type VARCHAR(100),
    context_id UUID,
    
    -- Delivery information
    delivered_at TIMESTAMP WITH TIME ZONE,
    read_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,
    
    -- Retry information
    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 3,
    next_retry_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,
    
    -- External references
    external_id VARCHAR(255),
    provider_response TEXT,
    
    -- Metadata
    batch_id VARCHAR(255)
);

-- Create indexes for notifications table
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_id ON notifications.notifications(tenant_id);
CREATE INDEX IF NOT EXISTS idx_notifications_recipient_id ON notifications.notifications(recipient_id);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications.notifications(status);
CREATE INDEX IF NOT EXISTS idx_notifications_channel ON notifications.notifications(channel);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications.notifications(type);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications.notifications(created_at);
CREATE INDEX IF NOT EXISTS idx_notifications_batch_id ON notifications.notifications(batch_id) WHERE batch_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_context ON notifications.notifications(context_type, context_id) WHERE context_type IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_retry ON notifications.notifications(status, next_retry_at) WHERE status = 'pending' AND next_retry_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications.notifications(recipient_id, tenant_id, status) WHERE status IN ('delivered', 'pending');

-- Create notification templates table
CREATE TABLE IF NOT EXISTS notifications.notification_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL,
    
    -- Template properties
    name VARCHAR(255) NOT NULL,
    type notifications.notification_type NOT NULL,
    channel notifications.notification_channel NOT NULL,
    subject VARCHAR(500),
    template TEXT NOT NULL,
    variables JSONB DEFAULT '[]',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    
    CONSTRAINT unique_template_name_tenant UNIQUE (name, tenant_id)
);

-- Create indexes for notification templates
CREATE INDEX IF NOT EXISTS idx_notification_templates_tenant_id ON notifications.notification_templates(tenant_id);
CREATE INDEX IF NOT EXISTS idx_notification_templates_type ON notifications.notification_templates(type);
CREATE INDEX IF NOT EXISTS idx_notification_templates_channel ON notifications.notification_templates(channel);
CREATE INDEX IF NOT EXISTS idx_notification_templates_active ON notifications.notification_templates(is_active) WHERE is_active = TRUE;
CREATE INDEX IF NOT EXISTS idx_notification_templates_default ON notifications.notification_templates(is_default, tenant_id) WHERE is_default = TRUE;

-- Create notification preferences table
CREATE TABLE IF NOT EXISTS notifications.notification_preferences (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Channel preferences
    email_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    sms_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    in_app_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    push_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Type preferences
    property_alerts BOOLEAN NOT NULL DEFAULT TRUE,
    listing_updates BOOLEAN NOT NULL DEFAULT TRUE,
    viewing_reminders BOOLEAN NOT NULL DEFAULT TRUE,
    payment_reminders BOOLEAN NOT NULL DEFAULT TRUE,
    maintenance_requests BOOLEAN NOT NULL DEFAULT TRUE,
    system_alerts BOOLEAN NOT NULL DEFAULT TRUE,
    
    -- Frequency preferences
    immediate_delivery BOOLEAN NOT NULL DEFAULT TRUE,
    daily_digest BOOLEAN NOT NULL DEFAULT FALSE,
    weekly_digest BOOLEAN NOT NULL DEFAULT FALSE,
    
    -- Time preferences
    quiet_hours_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    quiet_hours_start TIME,
    quiet_hours_end TIME,
    timezone VARCHAR(50) NOT NULL DEFAULT 'UTC',
    
    CONSTRAINT unique_preferences_user_tenant UNIQUE (user_id, tenant_id)
);

-- Create indexes for notification preferences
CREATE UNIQUE INDEX IF NOT EXISTS idx_notification_preferences_user_tenant ON notifications.notification_preferences(user_id, tenant_id);

-- Create device tokens table for push notifications
CREATE TABLE IF NOT EXISTS notifications.device_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    tenant_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Device information
    device_token VARCHAR(500) NOT NULL,
    platform VARCHAR(20) NOT NULL CHECK (platform IN ('ios', 'android', 'web')),
    app_version VARCHAR(50),
    device_name VARCHAR(255),
    
    -- Status
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_used_at TIMESTAMP WITH TIME ZONE,
    
    CONSTRAINT unique_device_token UNIQUE (device_token)
);

-- Create indexes for device tokens
CREATE INDEX IF NOT EXISTS idx_device_tokens_user_id ON notifications.device_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_device_tokens_tenant_id ON notifications.device_tokens(tenant_id);
CREATE INDEX IF NOT EXISTS idx_device_tokens_active ON notifications.device_tokens(is_active) WHERE is_active = TRUE;
CREATE UNIQUE INDEX IF NOT EXISTS idx_device_tokens_token ON notifications.device_tokens(device_token);

-- Create notification delivery logs table for analytics
CREATE TABLE IF NOT EXISTS notifications.notification_delivery_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    notification_id UUID NOT NULL REFERENCES notifications.notifications(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    -- Delivery information
    attempt_number INTEGER NOT NULL,
    status notifications.notification_status NOT NULL,
    provider VARCHAR(100),
    external_id VARCHAR(255),
    
    -- Timing
    started_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    duration_ms INTEGER,
    
    -- Results
    success BOOLEAN NOT NULL DEFAULT FALSE,
    error_message TEXT,
    provider_response JSONB,
    
    -- Metadata
    metadata JSONB DEFAULT '{}'
);

-- Create indexes for delivery logs
CREATE INDEX IF NOT EXISTS idx_delivery_logs_notification_id ON notifications.notification_delivery_logs(notification_id);
CREATE INDEX IF NOT EXISTS idx_delivery_logs_created_at ON notifications.notification_delivery_logs(created_at);
CREATE INDEX IF NOT EXISTS idx_delivery_logs_status ON notifications.notification_delivery_logs(status);
CREATE INDEX IF NOT EXISTS idx_delivery_logs_provider ON notifications.notification_delivery_logs(provider);

-- Create notification stats materialized view for analytics
CREATE MATERIALIZED VIEW IF NOT EXISTS notifications.notification_stats_daily AS
SELECT 
    DATE(created_at) as date,
    tenant_id,
    type,
    channel,
    status,
    COUNT(*) as count,
    COUNT(*) FILTER (WHERE status = 'delivered') as delivered_count,
    COUNT(*) FILTER (WHERE status = 'failed') as failed_count,
    COUNT(*) FILTER (WHERE status = 'read') as read_count,
    AVG(CASE WHEN delivered_at IS NOT NULL THEN EXTRACT(EPOCH FROM (delivered_at - created_at)) END) as avg_delivery_time_seconds
FROM notifications.notifications
GROUP BY DATE(created_at), tenant_id, type, channel, status;

-- Create index on materialized view
CREATE INDEX IF NOT EXISTS idx_notification_stats_daily_date ON notifications.notification_stats_daily(date);
CREATE INDEX IF NOT EXISTS idx_notification_stats_daily_tenant ON notifications.notification_stats_daily(tenant_id);

-- Create function to refresh stats (should be called daily)
CREATE OR REPLACE FUNCTION notifications.refresh_notification_stats()
RETURNS void AS $$
BEGIN
    REFRESH MATERIALIZED VIEW notifications.notification_stats_daily;
END;
$$ LANGUAGE plpgsql;

-- Create function to update updated_at timestamp
CREATE OR REPLACE FUNCTION notifications.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create triggers for updated_at
CREATE TRIGGER update_notifications_updated_at
    BEFORE UPDATE ON notifications.notifications
    FOR EACH ROW
    EXECUTE FUNCTION notifications.update_updated_at_column();

CREATE TRIGGER update_notification_templates_updated_at
    BEFORE UPDATE ON notifications.notification_templates
    FOR EACH ROW
    EXECUTE FUNCTION notifications.update_updated_at_column();

CREATE TRIGGER update_notification_preferences_updated_at
    BEFORE UPDATE ON notifications.notification_preferences
    FOR EACH ROW
    EXECUTE FUNCTION notifications.update_updated_at_column();

CREATE TRIGGER update_device_tokens_updated_at
    BEFORE UPDATE ON notifications.device_tokens
    FOR EACH ROW
    EXECUTE FUNCTION notifications.update_updated_at_column();

-- Insert default notification templates
INSERT INTO notifications.notification_templates (tenant_id, created_by, name, type, channel, subject, template, variables, is_default, is_active)
VALUES 
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'welcome_email', 'welcome', 'email', 'Welcome to MAAGI!', 
     '<!DOCTYPE html><html><head><meta charset="UTF-8"><title>Welcome to MAAGI</title></head><body><h1>Welcome {{.UserName}}!</h1><p>Your account has been created successfully.</p></body></html>',
     '["UserName", "Email", "LoginURL"]', TRUE, TRUE),
    
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'property_alert_email', 'property_alert', 'email', 'Property Alert',
     '<!DOCTYPE html><html><head><meta charset="UTF-8"><title>Property Alert</title></head><body><h1>Property Alert</h1><p>{{.AlertMessage}}</p><p>Property: {{.PropertyTitle}}</p></body></html>',
     '["AlertMessage", "PropertyTitle", "PropertyLocation", "PropertyURL"]', TRUE, TRUE),
    
    ('00000000-0000-0000-0000-000000000000', '00000000-0000-0000-0000-000000000000', 'payment_reminder_sms', 'payment_reminder', 'sms', '',
     'Payment reminder: {{.Amount}} due on {{.DueDate}} for {{.PropertyTitle}}. Pay now: {{.PaymentURL}}',
     '["Amount", "DueDate", "PropertyTitle", "PaymentURL"]', TRUE, TRUE)
ON CONFLICT (name, tenant_id) DO NOTHING;

-- Add comments to tables
COMMENT ON TABLE notifications.notifications IS 'Main notifications table storing all notification records';
COMMENT ON TABLE notifications.notification_templates IS 'Templates for generating notification content';
COMMENT ON TABLE notifications.notification_preferences IS 'User notification preferences and settings';
COMMENT ON TABLE notifications.device_tokens IS 'Device tokens for push notifications';
COMMENT ON TABLE notifications.notification_delivery_logs IS 'Delivery attempt logs for notifications';
COMMENT ON MATERIALIZED VIEW notifications.notification_stats_daily IS 'Daily aggregated notification statistics';

-- Grant permissions to application user
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'maagi_app') THEN
        GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA notifications TO maagi_app;
        GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA notifications TO maagi_app;
        GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA notifications TO maagi_app;
        GRANT SELECT ON notifications.notification_stats_daily TO maagi_app;
    END IF;
END $$;

-- Create indexes for performance
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_notifications_tenant_recipient_status 
    ON notifications.notifications(tenant_id, recipient_id, status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_notifications_pending_retry 
    ON notifications.notifications(channel, status, next_retry_at) 
    WHERE status = 'pending' AND next_retry_at <= NOW();

ANALYZE notifications.notifications;
ANALYZE notifications.notification_templates;
ANALYZE notifications.notification_preferences;
ANALYZE notifications.device_tokens;
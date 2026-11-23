-- +goose Up
-- +goose StatementBegin
-- Migration: Create notifications schema and table
-- Purpose: Store system notifications for users
-- Date: 2025-12-07

-- Create notifications schema if not exists
CREATE SCHEMA IF NOT EXISTS notifications;

-- Create notifications table
CREATE TABLE IF NOT EXISTS notifications.notifications (
    -- Base Entity fields
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL,
    updated_by UUID,

    -- Basic Information
    type VARCHAR(50) NOT NULL,
    priority VARCHAR(20) DEFAULT 'medium',
    channel VARCHAR(20) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',

    -- Content
    title VARCHAR(255) NOT NULL,
    message TEXT NOT NULL,
    data JSONB DEFAULT '{}',

    -- Recipients
    recipient_id UUID NOT NULL,
    recipient_email VARCHAR(255),
    recipient_phone VARCHAR(50),

    -- Context
    context_type VARCHAR(50),
    context_id UUID,

    -- Delivery Information
    delivered_at TIMESTAMP WITH TIME ZONE,
    read_at TIMESTAMP WITH TIME ZONE,
    expires_at TIMESTAMP WITH TIME ZONE,

    -- Retry Information
    attempts INTEGER DEFAULT 0,
    max_attempts INTEGER DEFAULT 3,
    next_retry_at TIMESTAMP WITH TIME ZONE,
    last_error TEXT,

    -- External References
    external_id VARCHAR(255),
    provider_response TEXT,

    -- Metadata
    batch_id VARCHAR(100)
);

-- Create indexes for common queries
CREATE INDEX IF NOT EXISTS idx_notifications_recipient_id ON notifications.notifications(recipient_id);
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_id ON notifications.notifications(tenant_id);
CREATE INDEX IF NOT EXISTS idx_notifications_recipient_tenant ON notifications.notifications(recipient_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_notifications_status ON notifications.notifications(status);
CREATE INDEX IF NOT EXISTS idx_notifications_channel ON notifications.notifications(channel);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications.notifications(type);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications.notifications(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notifications_context ON notifications.notifications(context_type, context_id) WHERE context_type IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_batch ON notifications.notifications(batch_id) WHERE batch_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_notifications_unread ON notifications.notifications(recipient_id, tenant_id, status) WHERE status IN ('pending', 'delivered');
CREATE INDEX IF NOT EXISTS idx_notifications_retry ON notifications.notifications(channel, status, next_retry_at) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_notifications_expired ON notifications.notifications(expires_at) WHERE expires_at IS NOT NULL AND status IN ('pending', 'delivered');

-- Add comments for documentation
COMMENT ON TABLE notifications.notifications IS 'System notifications for users across all channels';
COMMENT ON COLUMN notifications.notifications.type IS 'Type of notification: info, success, warning, error, property_alert, etc.';
COMMENT ON COLUMN notifications.notifications.priority IS 'Priority level: low, medium, high, urgent';
COMMENT ON COLUMN notifications.notifications.channel IS 'Delivery channel: email, sms, in_app, push, webhook';
COMMENT ON COLUMN notifications.notifications.status IS 'Delivery status: pending, delivered, read, failed, expired, cancelled';
COMMENT ON COLUMN notifications.notifications.context_type IS 'Related entity type: property, user, listing, etc.';
COMMENT ON COLUMN notifications.notifications.batch_id IS 'ID for grouping bulk notifications';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS notifications.notifications;
DROP SCHEMA IF EXISTS notifications;
-- +goose StatementEnd

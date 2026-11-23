-- +goose Up
-- +goose StatementBegin
-- Migration: Create notification_preferences table with RLS
-- Purpose: Store per-user notification channel/type/frequency preferences
-- Date: 2026-04-04

-- Table lives in the existing notifications schema
CREATE TABLE IF NOT EXISTS notifications.notification_preferences (
    -- Base Entity fields (from domain.AggregateRoot -> domain.Entity)
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',
    updated_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000',

    -- Owner
    user_id UUID NOT NULL,

    -- Channel preferences
    email_enabled BOOLEAN DEFAULT true,
    sms_enabled BOOLEAN DEFAULT false,
    in_app_enabled BOOLEAN DEFAULT true,
    push_enabled BOOLEAN DEFAULT true,

    -- Type preferences
    property_alerts BOOLEAN DEFAULT true,
    listing_updates BOOLEAN DEFAULT true,
    viewing_reminders BOOLEAN DEFAULT true,
    payment_reminders BOOLEAN DEFAULT true,
    maintenance_requests BOOLEAN DEFAULT true,
    system_alerts BOOLEAN DEFAULT true,

    -- Frequency preferences
    immediate_delivery BOOLEAN DEFAULT true,
    daily_digest BOOLEAN DEFAULT false,
    weekly_digest BOOLEAN DEFAULT false,

    -- Time preferences
    quiet_hours_enabled BOOLEAN DEFAULT false,
    quiet_hours_start VARCHAR(5),   -- HH:MM
    quiet_hours_end VARCHAR(5),     -- HH:MM
    timezone VARCHAR(50) DEFAULT 'UTC',

    -- Unique constraint: one preference set per user per tenant
    CONSTRAINT uq_prefs_user_tenant UNIQUE (user_id, tenant_id)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_notif_prefs_tenant_id
    ON notifications.notification_preferences(tenant_id);
CREATE INDEX IF NOT EXISTS idx_notif_prefs_user_tenant
    ON notifications.notification_preferences(user_id, tenant_id);

-- Row-Level Security: enforce tenant isolation
ALTER TABLE notifications.notification_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE notifications.notification_preferences FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON notifications.notification_preferences
    FOR ALL USING (tenant_id = app.current_tenant());

-- Comments
COMMENT ON TABLE notifications.notification_preferences
    IS 'Per-user notification preferences: channels, types, frequency, quiet hours';
COMMENT ON COLUMN notifications.notification_preferences.user_id
    IS 'The user these preferences belong to';
COMMENT ON COLUMN notifications.notification_preferences.quiet_hours_start
    IS 'Start of quiet hours in HH:MM format (local to timezone)';
COMMENT ON COLUMN notifications.notification_preferences.quiet_hours_end
    IS 'End of quiet hours in HH:MM format (local to timezone)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP POLICY IF EXISTS tenant_isolation ON notifications.notification_preferences;
ALTER TABLE notifications.notification_preferences DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS notifications.notification_preferences;
-- +goose StatementEnd

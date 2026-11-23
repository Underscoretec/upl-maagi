-- Migration: Create user_activities, user_communications, user_preferences tables
-- Purpose: Reconcile three user-management feature tables that the domain models
--          + repositories expected but that were never created by any prior
--          migration (the repos were dead-at-runtime; user_activities in
--          particular made the property/owner audit wrapper a silent no-op).
--          Columns derived from the gorm-tagged domain structs
--          (internal/modules/user/domain/{user_activity,user_communication,user_preferences}.go).
-- Date: 2026-09-17

-- +goose Up

-- ===========================================================================
-- user_management.user_preferences  (domain UserPreferences)
-- ===========================================================================
CREATE TABLE IF NOT EXISTS user_management.user_preferences (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID,
    updated_by    UUID,

    user_id       UUID NOT NULL,

    -- UI
    theme         VARCHAR(20)  DEFAULT 'light',
    language      VARCHAR(10)  DEFAULT 'fr',
    timezone      VARCHAR(50)  DEFAULT 'Africa/Dakar',
    date_format   VARCHAR(20)  DEFAULT 'DD/MM/YYYY',
    time_format   VARCHAR(10)  DEFAULT '24h',
    currency      VARCHAR(10)  DEFAULT 'XOF',

    -- Notification channels
    email_enabled BOOLEAN DEFAULT TRUE,
    sms_enabled   BOOLEAN DEFAULT FALSE,
    push_enabled  BOOLEAN DEFAULT TRUE,

    -- Email categories
    property_alerts      BOOLEAN DEFAULT TRUE,
    maintenance_alerts   BOOLEAN DEFAULT TRUE,
    financial_alerts     BOOLEAN DEFAULT TRUE,
    rental_alerts        BOOLEAN DEFAULT TRUE,
    marketing_emails     BOOLEAN DEFAULT FALSE,
    system_notifications BOOLEAN DEFAULT TRUE,

    -- Privacy
    profile_visibility VARCHAR(20) DEFAULT 'team',
    share_analytics    BOOLEAN DEFAULT TRUE,
    share_usage_data   BOOLEAN DEFAULT TRUE,

    -- Dashboard
    default_dashboard  VARCHAR(50) DEFAULT 'overview',
    dashboard_layout   JSONB,
    favorite_reports   TEXT[],

    -- Search/filter
    default_property_filters JSONB,
    saved_searches           JSONB,
    recent_searches          TEXT[],

    -- Work
    working_hours        JSONB,
    auto_assign_leads    BOOLEAN DEFAULT TRUE,
    max_concurrent_leads INTEGER DEFAULT 10,
    preferred_areas      TEXT[],

    -- Custom
    custom_fields JSONB,
    metadata      JSONB,

    CONSTRAINT unique_user_preferences_user UNIQUE (user_id)
);
CREATE INDEX IF NOT EXISTS idx_user_preferences_tenant_id ON user_management.user_preferences(tenant_id);
CREATE INDEX IF NOT EXISTS idx_user_preferences_user_id ON user_management.user_preferences(user_id);

ALTER TABLE user_management.user_preferences ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.user_preferences FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.user_preferences
    FOR ALL USING (tenant_id = app.current_tenant());

-- ===========================================================================
-- user_management.user_communications  (domain UserCommunication)
-- ===========================================================================
CREATE TABLE IF NOT EXISTS user_management.user_communications (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID,
    updated_by    UUID,

    user_id       UUID NOT NULL,

    type          VARCHAR(50) NOT NULL,
    channel       VARCHAR(20) NOT NULL,
    direction     VARCHAR(20) NOT NULL,
    status        VARCHAR(20) NOT NULL,

    subject       VARCHAR(500),
    content       TEXT,
    template      VARCHAR(255),
    variables     JSONB,

    from_address  VARCHAR(255),
    to_address    VARCHAR(255) NOT NULL,
    cc_addresses  TEXT[],
    bcc_addresses TEXT[],

    property_id   UUID,
    lease_id      UUID,
    work_order_id UUID,
    invoice_id    UUID,

    sent_at       TIMESTAMPTZ,
    delivered_at  TIMESTAMPTZ,
    read_at       TIMESTAMPTZ,
    clicked_at    TIMESTAMPTZ,
    bounced_at    TIMESTAMPTZ,

    failure_reason TEXT,
    retry_count    INTEGER DEFAULT 0,
    max_retries    INTEGER DEFAULT 3,
    next_retry_at  TIMESTAMPTZ,

    thread_id     VARCHAR(255),
    parent_id     UUID,
    priority      VARCHAR(20) DEFAULT 'normal',

    attachments   JSONB,
    tags          TEXT[],
    metadata      JSONB,

    external_id   VARCHAR(255),
    provider_id   VARCHAR(255),
    provider_type VARCHAR(100)
);
CREATE INDEX IF NOT EXISTS idx_user_communications_tenant_id ON user_management.user_communications(tenant_id);
CREATE INDEX IF NOT EXISTS idx_user_communications_user_id ON user_management.user_communications(user_id);
CREATE INDEX IF NOT EXISTS idx_user_communications_status ON user_management.user_communications(status);
CREATE INDEX IF NOT EXISTS idx_user_communications_thread_id ON user_management.user_communications(thread_id);
CREATE INDEX IF NOT EXISTS idx_user_communications_external_id ON user_management.user_communications(external_id);

ALTER TABLE user_management.user_communications ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.user_communications FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.user_communications
    FOR ALL USING (tenant_id = app.current_tenant());

-- ===========================================================================
-- user_management.user_activities  (domain UserActivity)
-- ===========================================================================
CREATE TABLE IF NOT EXISTS user_management.user_activities (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     UUID NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_by    UUID,
    updated_by    UUID,

    user_id       UUID NOT NULL,

    action        VARCHAR(255) NOT NULL,
    resource      VARCHAR(255) NOT NULL,
    resource_id   UUID,
    category      VARCHAR(50) NOT NULL,
    severity      VARCHAR(20) NOT NULL,

    description   TEXT,
    changes       JSONB,
    old_values    JSONB,
    new_values    JSONB,

    ip_address    VARCHAR(50),
    user_agent    TEXT,
    session_id    VARCHAR(255),
    request_id    VARCHAR(255),

    location      JSONB,
    device_info   JSONB,

    duration      BIGINT,
    started_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    completed_at  TIMESTAMPTZ,

    status        VARCHAR(20) NOT NULL,
    error_message TEXT,
    error_code    VARCHAR(100),

    property_id   UUID,
    lease_id      UUID,
    invoice_id    UUID,
    work_order_id UUID,

    risk_score    DOUBLE PRECISION DEFAULT 0,
    security_flags JSONB,

    tags          TEXT[],
    metadata      JSONB,

    compliance_flags TEXT[],
    audit_trail   JSONB
);
CREATE INDEX IF NOT EXISTS idx_user_activities_tenant_id ON user_management.user_activities(tenant_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_user_id ON user_management.user_activities(user_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_action ON user_management.user_activities(action);
CREATE INDEX IF NOT EXISTS idx_user_activities_resource ON user_management.user_activities(resource);
CREATE INDEX IF NOT EXISTS idx_user_activities_category ON user_management.user_activities(category);
CREATE INDEX IF NOT EXISTS idx_user_activities_severity ON user_management.user_activities(severity);
CREATE INDEX IF NOT EXISTS idx_user_activities_status ON user_management.user_activities(status);
CREATE INDEX IF NOT EXISTS idx_user_activities_session_id ON user_management.user_activities(session_id);
CREATE INDEX IF NOT EXISTS idx_user_activities_resource_id ON user_management.user_activities(resource_id);

ALTER TABLE user_management.user_activities ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_management.user_activities FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON user_management.user_activities
    FOR ALL USING (tenant_id = app.current_tenant());

-- +goose Down
DROP TABLE IF EXISTS user_management.user_activities;
DROP TABLE IF EXISTS user_management.user_communications;
DROP TABLE IF EXISTS user_management.user_preferences;

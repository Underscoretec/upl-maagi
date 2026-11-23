-- Migration: Add platform analytics snapshots and tenant usage analytics
-- Purpose: Enable platform-wide analytics tracking for Platform Admin dashboard
-- Date: 2025-09-30
-- Phase: 3 (Enhanced Monitoring & Analytics)

-- +goose Up
-- +goose StatementBegin

-- Create reporting schema if it doesn't exist
CREATE SCHEMA IF NOT EXISTS reporting;

-- Create platform analytics snapshots table
CREATE TABLE IF NOT EXISTS reporting.platform_analytics_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Tenant metrics
    total_tenants INTEGER NOT NULL DEFAULT 0,
    active_tenants INTEGER NOT NULL DEFAULT 0,
    new_tenants_today INTEGER DEFAULT 0,
    new_tenants_7d INTEGER DEFAULT 0,
    new_tenants_30d INTEGER DEFAULT 0,
    churned_tenants_30d INTEGER DEFAULT 0,
    tenant_growth_rate FLOAT,
    churn_rate FLOAT,

    -- User metrics
    total_users INTEGER NOT NULL DEFAULT 0,
    active_users_today INTEGER DEFAULT 0,
    active_users_7d INTEGER DEFAULT 0,
    active_users_30d INTEGER DEFAULT 0,
    avg_users_per_tenant FLOAT,

    -- Subscription metrics
    tenants_by_plan JSONB DEFAULT '{}'::jsonb,
    mrr DECIMAL(12, 2) DEFAULT 0.00,
    arr DECIMAL(12, 2) DEFAULT 0.00,

    -- Engagement metrics
    avg_session_duration_ms BIGINT,
    daily_active_users INTEGER DEFAULT 0,
    weekly_active_users INTEGER DEFAULT 0,
    monthly_active_users INTEGER DEFAULT 0,
    feature_adoption_rates JSONB DEFAULT '{}'::jsonb,

    -- Performance metrics
    avg_health_score FLOAT,
    tenants_with_issues INTEGER DEFAULT 0,
    avg_response_time_ms INTEGER,
    api_success_rate FLOAT,

    -- Platform activity
    total_properties INTEGER DEFAULT 0,
    total_listings INTEGER DEFAULT 0,
    total_transactions_30d INTEGER DEFAULT 0,
    total_reports_generated_30d INTEGER DEFAULT 0,

    -- Snapshot metadata
    snapshot_time TIMESTAMP NOT NULL DEFAULT NOW(),
    calculation_duration_ms INTEGER,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for platform analytics snapshots
CREATE INDEX IF NOT EXISTS idx_platform_analytics_snapshot_time
    ON reporting.platform_analytics_snapshots(snapshot_time DESC);
CREATE INDEX IF NOT EXISTS idx_platform_analytics_mrr
    ON reporting.platform_analytics_snapshots(mrr DESC);
CREATE INDEX IF NOT EXISTS idx_platform_analytics_total_tenants
    ON reporting.platform_analytics_snapshots(total_tenants DESC);

-- Ensure only one snapshot per hour (rounded)
CREATE UNIQUE INDEX IF NOT EXISTS idx_platform_analytics_hourly
    ON reporting.platform_analytics_snapshots(DATE_TRUNC('hour', snapshot_time));

-- Add table comments
COMMENT ON TABLE reporting.platform_analytics_snapshots IS 'Periodic snapshots of platform-wide analytics and KPIs';
COMMENT ON COLUMN reporting.platform_analytics_snapshots.tenants_by_plan IS 'JSON object with plan distribution: {"starter": 100, "pro": 50, "enterprise": 10}';
COMMENT ON COLUMN reporting.platform_analytics_snapshots.feature_adoption_rates IS 'JSON object with feature adoption percentages: {"properties": 85.5, "listings": 72.3, ...}';
COMMENT ON COLUMN reporting.platform_analytics_snapshots.mrr IS 'Monthly Recurring Revenue in USD';
COMMENT ON COLUMN reporting.platform_analytics_snapshots.arr IS 'Annual Recurring Revenue in USD';

-- Create tenant usage analytics table
CREATE TABLE IF NOT EXISTS reporting.tenant_usage_analytics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Usage metrics
    active_users_30d INTEGER DEFAULT 0,
    login_frequency FLOAT DEFAULT 0.0,
    data_volume_bytes BIGINT DEFAULT 0,
    api_calls_today INTEGER DEFAULT 0,
    api_calls_week INTEGER DEFAULT 0,
    api_calls_month INTEGER DEFAULT 0,

    -- Feature usage
    properties_created INTEGER DEFAULT 0,
    listings_published INTEGER DEFAULT 0,
    transactions_logged INTEGER DEFAULT 0,
    reports_generated INTEGER DEFAULT 0,
    feature_usage JSONB DEFAULT '{}'::jsonb,

    -- Engagement metrics
    engagement_score INTEGER CHECK (engagement_score >= 0 AND engagement_score <= 100),
    avg_session_duration_ms BIGINT,
    sessions_count_30d INTEGER DEFAULT 0,

    -- Growth indicators
    user_growth_rate FLOAT,
    activity_trend VARCHAR(20) CHECK (activity_trend IN ('increasing', 'stable', 'decreasing', 'unknown')),

    -- Snapshot date (one record per tenant per day)
    snapshot_date DATE NOT NULL,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for tenant usage analytics
CREATE INDEX IF NOT EXISTS idx_tenant_usage_tenant
    ON reporting.tenant_usage_analytics(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_usage_snapshot_date
    ON reporting.tenant_usage_analytics(snapshot_date DESC);
CREATE INDEX IF NOT EXISTS idx_tenant_usage_engagement_score
    ON reporting.tenant_usage_analytics(engagement_score DESC);
CREATE INDEX IF NOT EXISTS idx_tenant_usage_api_calls
    ON reporting.tenant_usage_analytics(api_calls_month DESC);

-- Ensure one record per tenant per day
CREATE UNIQUE INDEX IF NOT EXISTS idx_tenant_usage_tenant_date
    ON reporting.tenant_usage_analytics(tenant_id, snapshot_date);

-- Add table comments
COMMENT ON TABLE reporting.tenant_usage_analytics IS 'Daily usage analytics per tenant for tracking engagement and activity';
COMMENT ON COLUMN reporting.tenant_usage_analytics.feature_usage IS 'JSON object with feature-specific usage counts: {"properties_viewed": 150, "reports_run": 25, ...}';
COMMENT ON COLUMN reporting.tenant_usage_analytics.engagement_score IS 'Composite engagement score (0-100) based on usage patterns';
COMMENT ON COLUMN reporting.tenant_usage_analytics.login_frequency IS 'Average logins per day over the last 30 days';

-- Create function to auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION reporting.update_tenant_usage_analytics_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for auto-updating updated_at
DROP TRIGGER IF EXISTS tenant_usage_analytics_updated_at ON reporting.tenant_usage_analytics;
CREATE TRIGGER tenant_usage_analytics_updated_at
    BEFORE UPDATE ON reporting.tenant_usage_analytics
    FOR EACH ROW
    EXECUTE FUNCTION reporting.update_tenant_usage_analytics_updated_at();

-- Create view for latest platform analytics
CREATE OR REPLACE VIEW reporting.v_latest_platform_analytics AS
SELECT *
FROM reporting.platform_analytics_snapshots
WHERE snapshot_time = (
    SELECT MAX(snapshot_time)
    FROM reporting.platform_analytics_snapshots
);

COMMENT ON VIEW reporting.v_latest_platform_analytics IS 'Most recent platform analytics snapshot for quick dashboard queries';

-- Create view for latest tenant usage analytics
CREATE OR REPLACE VIEW reporting.v_latest_tenant_usage AS
SELECT *
FROM reporting.tenant_usage_analytics
WHERE snapshot_date = (
    SELECT MAX(snapshot_date)
    FROM reporting.tenant_usage_analytics
);

COMMENT ON VIEW reporting.v_latest_tenant_usage IS 'Most recent tenant usage analytics for all tenants';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop views
DROP VIEW IF EXISTS reporting.v_latest_tenant_usage;
DROP VIEW IF EXISTS reporting.v_latest_platform_analytics;

-- Drop trigger and function
DROP TRIGGER IF EXISTS tenant_usage_analytics_updated_at ON reporting.tenant_usage_analytics;
DROP FUNCTION IF EXISTS reporting.update_tenant_usage_analytics_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS reporting.idx_tenant_usage_api_calls;
DROP INDEX IF EXISTS reporting.idx_tenant_usage_engagement_score;
DROP INDEX IF EXISTS reporting.idx_tenant_usage_snapshot_date;
DROP INDEX IF EXISTS reporting.idx_tenant_usage_tenant;
DROP INDEX IF EXISTS reporting.idx_tenant_usage_tenant_date;

DROP INDEX IF EXISTS reporting.idx_platform_analytics_total_tenants;
DROP INDEX IF EXISTS reporting.idx_platform_analytics_mrr;
DROP INDEX IF EXISTS reporting.idx_platform_analytics_snapshot_time;
DROP INDEX IF EXISTS reporting.idx_platform_analytics_hourly;

-- Drop tables
DROP TABLE IF EXISTS reporting.tenant_usage_analytics;
DROP TABLE IF EXISTS reporting.platform_analytics_snapshots;

-- +goose StatementEnd

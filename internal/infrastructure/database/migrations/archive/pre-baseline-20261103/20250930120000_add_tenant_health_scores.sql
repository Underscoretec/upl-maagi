-- Migration: Add tenant health scores and platform health aggregates
-- Purpose: Enable multi-dimensional health tracking for Platform Admin dashboard
-- Date: 2025-09-30
-- Phase: 3 (Enhanced Monitoring & Analytics)

-- +goose Up
-- +goose StatementBegin

-- Create tenant health scores table for detailed health tracking
CREATE TABLE IF NOT EXISTS health_management.tenant_health_scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,

    -- Overall health metrics
    overall_score INTEGER NOT NULL CHECK (overall_score >= 0 AND overall_score <= 100),
    overall_status VARCHAR(20) NOT NULL CHECK (overall_status IN ('healthy', 'warning', 'critical', 'unknown')),

    -- Dimensional scores (0-100 each)
    performance_score INTEGER CHECK (performance_score >= 0 AND performance_score <= 100),
    resource_score INTEGER CHECK (resource_score >= 0 AND resource_score <= 100),
    activity_score INTEGER CHECK (activity_score >= 0 AND activity_score <= 100),
    security_score INTEGER CHECK (security_score >= 0 AND security_score <= 100),
    business_score INTEGER CHECK (business_score >= 0 AND business_score <= 100),

    -- Detailed metrics stored as JSONB for flexibility
    performance_details JSONB DEFAULT '{}'::jsonb,
    resource_details JSONB DEFAULT '{}'::jsonb,
    activity_details JSONB DEFAULT '{}'::jsonb,
    security_details JSONB DEFAULT '{}'::jsonb,
    business_details JSONB DEFAULT '{}'::jsonb,

    -- Trend analysis
    trend_direction VARCHAR(20) CHECK (trend_direction IN ('improving', 'stable', 'declining', 'unknown')),
    score_change_24h FLOAT,
    score_change_7d FLOAT,

    -- Calculation metadata
    calculated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    calculation_duration_ms INTEGER,
    data_points_used INTEGER,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for tenant health scores
CREATE INDEX IF NOT EXISTS idx_tenant_health_scores_tenant
    ON health_management.tenant_health_scores(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenant_health_scores_calculated_at
    ON health_management.tenant_health_scores(calculated_at DESC);
CREATE INDEX IF NOT EXISTS idx_tenant_health_scores_overall_score
    ON health_management.tenant_health_scores(overall_score);
CREATE INDEX IF NOT EXISTS idx_tenant_health_scores_status
    ON health_management.tenant_health_scores(overall_status);
CREATE INDEX IF NOT EXISTS idx_tenant_health_scores_trend
    ON health_management.tenant_health_scores(trend_direction);

-- Create unique constraint to prevent duplicate calculations for same tenant/time
CREATE UNIQUE INDEX IF NOT EXISTS idx_tenant_health_scores_tenant_calc_time
    ON health_management.tenant_health_scores(tenant_id, DATE_TRUNC('hour', calculated_at));

-- Add table comments
COMMENT ON TABLE health_management.tenant_health_scores IS 'Multi-dimensional health scores for tenants tracked over time';
COMMENT ON COLUMN health_management.tenant_health_scores.overall_score IS 'Weighted overall health score (0-100): Performance 40%, Resources 25%, Activity 20%, Security 10%, Business 5%';
COMMENT ON COLUMN health_management.tenant_health_scores.performance_details IS 'JSON object containing: avg_response_time, api_success_rate, db_query_time, page_load_speed, uptime_30d';
COMMENT ON COLUMN health_management.tenant_health_scores.resource_details IS 'JSON object containing: storage_used, storage_limit, bandwidth_used, api_calls_today, api_calls_limit';
COMMENT ON COLUMN health_management.tenant_health_scores.activity_details IS 'JSON object containing: active_users_today, active_users_7d, login_frequency, feature_adoption, data_entry_rate';
COMMENT ON COLUMN health_management.tenant_health_scores.security_details IS 'JSON object containing: failed_logins_24h, suspicious_activity, password_age, two_factor_enabled, last_security_scan';
COMMENT ON COLUMN health_management.tenant_health_scores.business_details IS 'JSON object containing: properties_managed, transactions_today, revenue_30d, growth_rate';

-- Create platform health aggregates table for cross-tenant analytics
CREATE TABLE IF NOT EXISTS health_management.platform_health_aggregates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Aggregate metrics
    total_tenants INTEGER NOT NULL DEFAULT 0,
    healthy_tenants INTEGER NOT NULL DEFAULT 0,
    warning_tenants INTEGER NOT NULL DEFAULT 0,
    critical_tenants INTEGER NOT NULL DEFAULT 0,
    unknown_tenants INTEGER NOT NULL DEFAULT 0,

    -- Average scores across platform
    average_health_score FLOAT NOT NULL DEFAULT 0.0,
    median_health_score FLOAT,

    -- Dimensional averages
    avg_performance_score FLOAT,
    avg_resource_score FLOAT,
    avg_activity_score FLOAT,
    avg_security_score FLOAT,
    avg_business_score FLOAT,

    -- Trend analysis
    trend_direction VARCHAR(20) CHECK (trend_direction IN ('improving', 'stable', 'declining', 'unknown')),
    score_change_24h FLOAT,
    score_change_7d FLOAT,

    -- Top/bottom performers
    top_performers JSONB DEFAULT '[]'::jsonb,
    bottom_performers JSONB DEFAULT '[]'::jsonb,

    -- Snapshot metadata
    snapshot_time TIMESTAMP NOT NULL DEFAULT NOW(),
    calculation_duration_ms INTEGER,

    -- Audit fields
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for platform health aggregates
CREATE INDEX IF NOT EXISTS idx_platform_health_aggregates_snapshot_time
    ON health_management.platform_health_aggregates(snapshot_time DESC);
CREATE INDEX IF NOT EXISTS idx_platform_health_aggregates_avg_score
    ON health_management.platform_health_aggregates(average_health_score);

-- Add table comments
COMMENT ON TABLE health_management.platform_health_aggregates IS 'Platform-wide health aggregates calculated periodically';
COMMENT ON COLUMN health_management.platform_health_aggregates.top_performers IS 'JSON array of top 10 tenants by health score with tenant_id, name, score';
COMMENT ON COLUMN health_management.platform_health_aggregates.bottom_performers IS 'JSON array of bottom 10 tenants requiring attention with tenant_id, name, score, issues';

-- Create function to auto-update updated_at timestamp
CREATE OR REPLACE FUNCTION health_management.update_tenant_health_scores_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for auto-updating updated_at
DROP TRIGGER IF EXISTS tenant_health_scores_updated_at ON health_management.tenant_health_scores;
CREATE TRIGGER tenant_health_scores_updated_at
    BEFORE UPDATE ON health_management.tenant_health_scores
    FOR EACH ROW
    EXECUTE FUNCTION health_management.update_tenant_health_scores_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop trigger and function
DROP TRIGGER IF EXISTS tenant_health_scores_updated_at ON health_management.tenant_health_scores;
DROP FUNCTION IF EXISTS health_management.update_tenant_health_scores_updated_at();

-- Drop indexes
DROP INDEX IF EXISTS health_management.idx_platform_health_aggregates_avg_score;
DROP INDEX IF EXISTS health_management.idx_platform_health_aggregates_snapshot_time;
DROP INDEX IF EXISTS health_management.idx_tenant_health_scores_trend;
DROP INDEX IF EXISTS health_management.idx_tenant_health_scores_status;
DROP INDEX IF EXISTS health_management.idx_tenant_health_scores_overall_score;
DROP INDEX IF EXISTS health_management.idx_tenant_health_scores_calculated_at;
DROP INDEX IF EXISTS health_management.idx_tenant_health_scores_tenant;
DROP INDEX IF EXISTS health_management.idx_tenant_health_scores_tenant_calc_time;

-- Drop tables
DROP TABLE IF EXISTS health_management.platform_health_aggregates;
DROP TABLE IF EXISTS health_management.tenant_health_scores;

-- +goose StatementEnd

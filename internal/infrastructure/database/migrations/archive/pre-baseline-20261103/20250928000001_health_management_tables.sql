-- +goose Up
-- +goose StatementBegin
-- Migration: Health Management Tables
-- Purpose: Create health monitoring and metrics tables for comprehensive system health tracking
-- Date: 2025-09-28

-- Create health_management schema
CREATE SCHEMA IF NOT EXISTS health_management;

-- Add descriptive comment for the schema
COMMENT ON SCHEMA health_management IS 'Health monitoring and metrics management for system-wide health tracking';

-- Create health_metrics table
CREATE TABLE IF NOT EXISTS health_management.health_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    metric_type VARCHAR(50) NOT NULL,
    metric_name VARCHAR(255) NOT NULL,
    value DECIMAL(15,6) NOT NULL,
    unit VARCHAR(50),
    labels JSONB DEFAULT '{}',
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    severity VARCHAR(50) DEFAULT 'info',
    threshold JSONB,
    status VARCHAR(50) DEFAULT 'healthy',
    message TEXT,
    details JSONB DEFAULT '{}',
    retention_period INTERVAL DEFAULT '90 days',
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version INTEGER DEFAULT 0
);

-- Create service_health_snapshots table
CREATE TABLE IF NOT EXISTS health_management.service_health_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    overall_status VARCHAR(50) DEFAULT 'unknown',
    health_score DECIMAL(5,2) DEFAULT 0,
    checks_total INTEGER DEFAULT 0,
    checks_passing INTEGER DEFAULT 0,
    checks_warning INTEGER DEFAULT 0,
    checks_critical INTEGER DEFAULT 0,
    uptime INTERVAL DEFAULT '0',
    last_health_check TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    component_statuses JSONB DEFAULT '[]',
    alerts_active JSONB DEFAULT '[]',
    performance_metrics JSONB DEFAULT '{}',
    dependencies JSONB DEFAULT '[]',
    tenant_id UUID NOT NULL REFERENCES tenant.organizations(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID NOT NULL,
    updated_by UUID NOT NULL,
    version INTEGER DEFAULT 0
);

-- Create indexes for health_metrics
CREATE INDEX IF NOT EXISTS idx_health_metrics_service_name ON health_management.health_metrics(service_name);
CREATE INDEX IF NOT EXISTS idx_health_metrics_metric_type ON health_management.health_metrics(metric_type);
CREATE INDEX IF NOT EXISTS idx_health_metrics_metric_name ON health_management.health_metrics(metric_name);
CREATE INDEX IF NOT EXISTS idx_health_metrics_timestamp ON health_management.health_metrics(timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_health_metrics_status ON health_management.health_metrics(status);
CREATE INDEX IF NOT EXISTS idx_health_metrics_severity ON health_management.health_metrics(severity);
CREATE INDEX IF NOT EXISTS idx_health_metrics_tenant_id ON health_management.health_metrics(tenant_id);
CREATE INDEX IF NOT EXISTS idx_health_metrics_service_metric ON health_management.health_metrics(service_name, metric_name);
CREATE INDEX IF NOT EXISTS idx_health_metrics_tenant_timestamp ON health_management.health_metrics(tenant_id, timestamp DESC);

-- Create composite index for efficient querying
CREATE INDEX IF NOT EXISTS idx_health_metrics_composite ON health_management.health_metrics(tenant_id, service_name, metric_name, timestamp DESC);

-- Create GIN index for JSONB labels for efficient label-based queries
CREATE INDEX IF NOT EXISTS idx_health_metrics_labels_gin ON health_management.health_metrics USING GIN(labels);

-- Create indexes for service_health_snapshots
CREATE INDEX IF NOT EXISTS idx_service_health_service_name ON health_management.service_health_snapshots(service_name);
CREATE INDEX IF NOT EXISTS idx_service_health_overall_status ON health_management.service_health_snapshots(overall_status);
CREATE INDEX IF NOT EXISTS idx_service_health_last_check ON health_management.service_health_snapshots(last_health_check DESC);
CREATE INDEX IF NOT EXISTS idx_service_health_tenant_id ON health_management.service_health_snapshots(tenant_id);
CREATE INDEX IF NOT EXISTS idx_service_health_tenant_service ON health_management.service_health_snapshots(tenant_id, service_name);

-- Create unique index to ensure one latest snapshot per service per tenant
CREATE UNIQUE INDEX IF NOT EXISTS idx_service_health_unique_latest
ON health_management.service_health_snapshots(tenant_id, service_name, last_health_check DESC);

-- Create GIN indexes for JSONB fields in service_health_snapshots
CREATE INDEX IF NOT EXISTS idx_service_health_alerts_gin ON health_management.service_health_snapshots USING GIN(alerts_active);
CREATE INDEX IF NOT EXISTS idx_service_health_components_gin ON health_management.service_health_snapshots USING GIN(component_statuses);
CREATE INDEX IF NOT EXISTS idx_service_health_dependencies_gin ON health_management.service_health_snapshots USING GIN(dependencies);

-- Create a partial index for active alerts
CREATE INDEX IF NOT EXISTS idx_service_health_active_alerts
ON health_management.service_health_snapshots(tenant_id, service_name)
WHERE jsonb_array_length(alerts_active) > 0;

-- Add check constraints for data validation
ALTER TABLE health_management.health_metrics
ADD CONSTRAINT chk_health_metrics_metric_type
CHECK (metric_type IN ('counter', 'gauge', 'histogram', 'summary', 'uptime', 'latency', 'error_rate', 'throughput'));

ALTER TABLE health_management.health_metrics
ADD CONSTRAINT chk_health_metrics_severity
CHECK (severity IN ('info', 'warning', 'critical', 'error'));

ALTER TABLE health_management.health_metrics
ADD CONSTRAINT chk_health_metrics_status
CHECK (status IN ('healthy', 'warning', 'critical', 'unknown', 'degraded'));

ALTER TABLE health_management.service_health_snapshots
ADD CONSTRAINT chk_service_health_status
CHECK (overall_status IN ('healthy', 'warning', 'critical', 'unknown', 'degraded'));

ALTER TABLE health_management.service_health_snapshots
ADD CONSTRAINT chk_service_health_score
CHECK (health_score >= 0 AND health_score <= 100);

ALTER TABLE health_management.service_health_snapshots
ADD CONSTRAINT chk_service_health_checks_positive
CHECK (checks_total >= 0 AND checks_passing >= 0 AND checks_warning >= 0 AND checks_critical >= 0);

-- Add helpful comments on tables and columns
COMMENT ON TABLE health_management.health_metrics IS 'Stores individual health metrics and measurements for system monitoring';
COMMENT ON COLUMN health_management.health_metrics.service_name IS 'Name of the service being monitored';
COMMENT ON COLUMN health_management.health_metrics.metric_type IS 'Type of metric (counter, gauge, histogram, etc.)';
COMMENT ON COLUMN health_management.health_metrics.metric_name IS 'Specific name of the metric being measured';
COMMENT ON COLUMN health_management.health_metrics.value IS 'Numeric value of the metric measurement';
COMMENT ON COLUMN health_management.health_metrics.labels IS 'Key-value pairs for metric labeling (JSON)';
COMMENT ON COLUMN health_management.health_metrics.threshold IS 'Alerting threshold configuration (JSON)';
COMMENT ON COLUMN health_management.health_metrics.details IS 'Additional metadata and context (JSON)';

COMMENT ON TABLE health_management.service_health_snapshots IS 'Stores aggregated health status snapshots for each service';
COMMENT ON COLUMN health_management.service_health_snapshots.service_name IS 'Name of the service for this health snapshot';
COMMENT ON COLUMN health_management.service_health_snapshots.overall_status IS 'Overall health status of the service';
COMMENT ON COLUMN health_management.service_health_snapshots.health_score IS 'Calculated health score (0-100)';
COMMENT ON COLUMN health_management.service_health_snapshots.component_statuses IS 'Health status of service components (JSON array)';
COMMENT ON COLUMN health_management.service_health_snapshots.alerts_active IS 'Currently active alerts for the service (JSON array)';
COMMENT ON COLUMN health_management.service_health_snapshots.performance_metrics IS 'Key performance indicators (JSON)';
COMMENT ON COLUMN health_management.service_health_snapshots.dependencies IS 'Status of service dependencies (JSON array)';

-- Create a function to automatically update the updated_at timestamp
CREATE OR REPLACE FUNCTION health_management.update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers to automatically update updated_at
CREATE TRIGGER update_health_metrics_updated_at
    BEFORE UPDATE ON health_management.health_metrics
    FOR EACH ROW EXECUTE FUNCTION health_management.update_updated_at_column();

CREATE TRIGGER update_service_health_updated_at
    BEFORE UPDATE ON health_management.service_health_snapshots
    FOR EACH ROW EXECUTE FUNCTION health_management.update_updated_at_column();

-- Create a function for health metric cleanup (for scheduled maintenance)
CREATE OR REPLACE FUNCTION health_management.cleanup_old_metrics(
    retention_days INTEGER DEFAULT 90,
    target_tenant_id UUID DEFAULT NULL
)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Delete metrics older than retention period
    IF target_tenant_id IS NOT NULL THEN
        DELETE FROM health_management.health_metrics
        WHERE tenant_id = target_tenant_id
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL;
    ELSE
        DELETE FROM health_management.health_metrics
        WHERE created_at < NOW() - (retention_days || ' days')::INTERVAL;
    END IF;

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create a function for service health snapshot cleanup
CREATE OR REPLACE FUNCTION health_management.cleanup_old_snapshots(
    retention_days INTEGER DEFAULT 30,
    target_tenant_id UUID DEFAULT NULL
)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Keep only the latest snapshot per service, but delete old ones beyond retention
    IF target_tenant_id IS NOT NULL THEN
        DELETE FROM health_management.service_health_snapshots
        WHERE tenant_id = target_tenant_id
        AND created_at < NOW() - (retention_days || ' days')::INTERVAL
        AND id NOT IN (
            SELECT DISTINCT ON (service_name) id
            FROM health_management.service_health_snapshots
            WHERE tenant_id = target_tenant_id
            ORDER BY service_name, last_health_check DESC
        );
    ELSE
        DELETE FROM health_management.service_health_snapshots
        WHERE created_at < NOW() - (retention_days || ' days')::INTERVAL
        AND id NOT IN (
            SELECT DISTINCT ON (tenant_id, service_name) id
            FROM health_management.service_health_snapshots
            ORDER BY tenant_id, service_name, last_health_check DESC
        );
    END IF;

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- +goose StatementBegin
-- Create a view for latest service health status
CREATE OR REPLACE VIEW health_management.latest_service_health AS
SELECT DISTINCT ON (tenant_id, service_name)
    id,
    service_name,
    overall_status,
    health_score,
    checks_total,
    checks_passing,
    checks_warning,
    checks_critical,
    last_health_check,
    jsonb_array_length(alerts_active) as active_alerts_count,
    tenant_id
FROM health_management.service_health_snapshots
ORDER BY tenant_id, service_name, last_health_check DESC;

COMMENT ON VIEW health_management.latest_service_health IS 'Latest health status for each service per tenant';
-- +goose StatementEnd

-- +goose StatementBegin
-- Create a view for system health overview
CREATE OR REPLACE VIEW health_management.system_health_overview AS
SELECT
    tenant_id,
    COUNT(*) as total_services,
    COUNT(CASE WHEN overall_status = 'healthy' THEN 1 END) as healthy_services,
    COUNT(CASE WHEN overall_status = 'warning' THEN 1 END) as warning_services,
    COUNT(CASE WHEN overall_status = 'critical' THEN 1 END) as critical_services,
    COUNT(CASE WHEN overall_status = 'unknown' THEN 1 END) as unknown_services,
    AVG(health_score) as overall_health_score,
    SUM(active_alerts_count) as total_active_alerts,
    MAX(last_health_check) as last_updated
FROM health_management.latest_service_health
GROUP BY tenant_id;

COMMENT ON VIEW health_management.system_health_overview IS 'System-wide health overview aggregated per tenant';
-- +goose StatementEnd

-- +goose StatementBegin
-- Final optimization: Analyze tables for query planner
ANALYZE health_management.health_metrics;
ANALYZE health_management.service_health_snapshots;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Drop the health_management schema and all its contents
DROP SCHEMA IF EXISTS health_management CASCADE;
-- +goose StatementEnd

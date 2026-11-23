-- Migration: Create audit management schema and tables
-- Purpose: Add comprehensive audit logging infrastructure for gRPC audit events
-- Date: 2025-09-12

-- +goose Up
-- +goose StatementBegin

-- Create audit management schema
CREATE SCHEMA IF NOT EXISTS audit_management;

-- Set schema permissions
GRANT USAGE ON SCHEMA audit_management TO CURRENT_USER;
GRANT CREATE ON SCHEMA audit_management TO CURRENT_USER;

-- Create audit events table with partitioning
CREATE TABLE IF NOT EXISTS audit_management.audit_events (
    -- Primary identification
    event_id UUID NOT NULL,
    correlation_id UUID,
    timestamp TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Service context (indexed for fast queries)
    service_name VARCHAR(100) NOT NULL DEFAULT '',
    method_name VARCHAR(100) NOT NULL DEFAULT '',
    protocol VARCHAR(10) NOT NULL DEFAULT '',
    
    -- User context (indexed for user-specific queries)
    user_id UUID,
    tenant_id UUID,
    session_id VARCHAR(255),
    
    -- Performance metrics (indexed for performance queries)
    duration_ms BIGINT,
    request_size_bytes BIGINT,
    response_size_bytes BIGINT,
    
    -- Status and errors (indexed for error analysis)
    status_code INTEGER,
    error_message TEXT,
    
    -- Full event data (JSONB for flexible queries and storage)
    event_data JSONB NOT NULL,
    
    -- Metadata for search and filtering
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT audit_events_pkey PRIMARY KEY (event_id, timestamp),
    CONSTRAINT audit_events_timestamp_check CHECK (timestamp >= '2025-01-01'::timestamptz AND timestamp <= '2030-12-31'::timestamptz)
) PARTITION BY RANGE (timestamp);

-- Create initial partitions for the next 3 months
DO $$
DECLARE
    start_date DATE;
    end_date DATE;
    partition_name TEXT;
    year_month TEXT;
BEGIN
    -- Create partition for current month
    start_date := date_trunc('month', CURRENT_DATE);
    end_date := start_date + INTERVAL '1 month';
    year_month := to_char(start_date, 'YYYY_MM');
    partition_name := 'audit_events_' || year_month;
    
    EXECUTE format('CREATE TABLE IF NOT EXISTS audit_management.%I PARTITION OF audit_management.audit_events FOR VALUES FROM (%L) TO (%L)', 
                   partition_name, start_date, end_date);

    -- Create partition for next month
    start_date := date_trunc('month', CURRENT_DATE) + INTERVAL '1 month';
    end_date := start_date + INTERVAL '1 month';
    year_month := to_char(start_date, 'YYYY_MM');
    partition_name := 'audit_events_' || year_month;
    
    EXECUTE format('CREATE TABLE IF NOT EXISTS audit_management.%I PARTITION OF audit_management.audit_events FOR VALUES FROM (%L) TO (%L)', 
                   partition_name, start_date, end_date);

    -- Create partition for month after next
    start_date := date_trunc('month', CURRENT_DATE) + INTERVAL '2 months';
    end_date := start_date + INTERVAL '1 month';
    year_month := to_char(start_date, 'YYYY_MM');
    partition_name := 'audit_events_' || year_month;
    
    EXECUTE format('CREATE TABLE IF NOT EXISTS audit_management.%I PARTITION OF audit_management.audit_events FOR VALUES FROM (%L) TO (%L)', 
                   partition_name, start_date, end_date);
END $$;

-- Create indexes for optimal query performance
-- Primary indexes for common query patterns
CREATE INDEX IF NOT EXISTS idx_audit_events_timestamp_desc 
ON audit_management.audit_events (timestamp DESC);

CREATE INDEX IF NOT EXISTS idx_audit_events_user_id_timestamp 
ON audit_management.audit_events (user_id, timestamp DESC) 
WHERE user_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_id_timestamp 
ON audit_management.audit_events (tenant_id, timestamp DESC) 
WHERE tenant_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_audit_events_service_method 
ON audit_management.audit_events (service_name, method_name);

CREATE INDEX IF NOT EXISTS idx_audit_events_correlation_id 
ON audit_management.audit_events (correlation_id) 
WHERE correlation_id IS NOT NULL;

-- Performance and error analysis indexes
CREATE INDEX IF NOT EXISTS idx_audit_events_status_code 
ON audit_management.audit_events (status_code) 
WHERE status_code IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_audit_events_duration 
ON audit_management.audit_events (duration_ms) 
WHERE duration_ms IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_audit_events_errors 
ON audit_management.audit_events (timestamp DESC) 
WHERE error_message IS NOT NULL;

-- JSONB indexes for flexible queries
CREATE INDEX IF NOT EXISTS idx_audit_events_event_data_gin 
ON audit_management.audit_events USING gin (event_data);

-- Specific JSONB path indexes for common queries
CREATE INDEX IF NOT EXISTS idx_audit_events_resource_type 
ON audit_management.audit_events USING btree ((event_data->'resource_context'->>'resource_type'));

CREATE INDEX IF NOT EXISTS idx_audit_events_resource_id 
ON audit_management.audit_events USING btree ((event_data->'resource_context'->>'resource_id'));

CREATE INDEX IF NOT EXISTS idx_audit_events_event_type 
ON audit_management.audit_events USING btree ((event_data->>'event_type'));

-- Create audit statistics view for quick analytics
CREATE OR REPLACE VIEW audit_management.audit_statistics_daily AS
SELECT 
    date_trunc('day', timestamp) as day,
    tenant_id,
    service_name,
    COUNT(*) as total_events,
    COUNT(DISTINCT user_id) as unique_users,
    COUNT(CASE WHEN status_code >= 400 THEN 1 END) as error_count,
    AVG(duration_ms) as avg_duration_ms,
    MIN(duration_ms) as min_duration_ms,
    MAX(duration_ms) as max_duration_ms,
    PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY duration_ms) as median_duration_ms,
    PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY duration_ms) as p95_duration_ms,
    PERCENTILE_CONT(0.99) WITHIN GROUP (ORDER BY duration_ms) as p99_duration_ms
FROM audit_management.audit_events
WHERE timestamp >= CURRENT_DATE - INTERVAL '30 days'
GROUP BY date_trunc('day', timestamp), tenant_id, service_name
ORDER BY day DESC, tenant_id, service_name;

-- Create audit trail view for resource-specific queries
CREATE OR REPLACE VIEW audit_management.audit_trail_view AS
SELECT 
    event_id,
    timestamp,
    service_name,
    method_name,
    user_id,
    tenant_id,
    event_data->'resource_context'->>'resource_type' as resource_type,
    event_data->'resource_context'->>'resource_id' as resource_id,
    event_data->'resource_context'->>'operation_type' as operation_type,
    status_code,
    duration_ms,
    event_data
FROM audit_management.audit_events
WHERE event_data->'resource_context' IS NOT NULL;

-- Add table comments for documentation
COMMENT ON TABLE audit_management.audit_events IS 'Comprehensive audit log for all system events including gRPC and REST API calls';
COMMENT ON COLUMN audit_management.audit_events.event_id IS 'Unique identifier for each audit event';
COMMENT ON COLUMN audit_management.audit_events.correlation_id IS 'Correlation ID for tracking related events across services';
COMMENT ON COLUMN audit_management.audit_events.timestamp IS 'Event occurrence timestamp (partitioned)';
COMMENT ON COLUMN audit_management.audit_events.service_name IS 'Name of the service that generated the event';
COMMENT ON COLUMN audit_management.audit_events.method_name IS 'Service method or endpoint that was called';
COMMENT ON COLUMN audit_management.audit_events.protocol IS 'Protocol used (grpc, rest, etc.)';
COMMENT ON COLUMN audit_management.audit_events.user_id IS 'ID of the user who triggered the event';
COMMENT ON COLUMN audit_management.audit_events.tenant_id IS 'Tenant ID for multi-tenant filtering';
COMMENT ON COLUMN audit_management.audit_events.session_id IS 'Session ID for request correlation';
COMMENT ON COLUMN audit_management.audit_events.duration_ms IS 'Request processing duration in milliseconds';
COMMENT ON COLUMN audit_management.audit_events.request_size_bytes IS 'Size of the request payload in bytes';
COMMENT ON COLUMN audit_management.audit_events.response_size_bytes IS 'Size of the response payload in bytes';
COMMENT ON COLUMN audit_management.audit_events.status_code IS 'HTTP or gRPC status code';
COMMENT ON COLUMN audit_management.audit_events.error_message IS 'Error message if the request failed';
COMMENT ON COLUMN audit_management.audit_events.event_data IS 'Complete audit event data in JSONB format';

-- Grant necessary permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON audit_management.audit_events TO CURRENT_USER;
GRANT SELECT ON audit_management.audit_statistics_daily TO CURRENT_USER;
GRANT SELECT ON audit_management.audit_trail_view TO CURRENT_USER;

-- Create function for automatic partition creation
CREATE OR REPLACE FUNCTION audit_management.create_monthly_partition(partition_date DATE)
RETURNS VOID AS $$
DECLARE
    start_date DATE;
    end_date DATE;
    partition_name TEXT;
    year_month TEXT;
BEGIN
    start_date := date_trunc('month', partition_date);
    end_date := start_date + INTERVAL '1 month';
    year_month := to_char(start_date, 'YYYY_MM');
    partition_name := 'audit_events_' || year_month;
    
    -- Check if partition already exists
    IF NOT EXISTS (
        SELECT 1 FROM information_schema.tables 
        WHERE table_schema = 'audit_management' 
        AND table_name = partition_name
    ) THEN
        EXECUTE format('CREATE TABLE audit_management.%I PARTITION OF audit_management.audit_events FOR VALUES FROM (%L) TO (%L)', 
                       partition_name, start_date, end_date);
        
        RAISE NOTICE 'Created partition % for date range % to %', partition_name, start_date, end_date;
    ELSE
        RAISE NOTICE 'Partition % already exists', partition_name;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Grant execute permission on the function
GRANT EXECUTE ON FUNCTION audit_management.create_monthly_partition(DATE) TO CURRENT_USER;

-- Create function for automatic old partition cleanup
CREATE OR REPLACE FUNCTION audit_management.cleanup_old_partitions(retention_months INTEGER DEFAULT 12)
RETURNS INTEGER AS $$
DECLARE
    partition_record RECORD;
    cutoff_date DATE;
    dropped_count INTEGER := 0;
BEGIN
    cutoff_date := date_trunc('month', CURRENT_DATE) - (retention_months || ' months')::INTERVAL;
    
    FOR partition_record IN
        SELECT schemaname, tablename
        FROM pg_tables
        WHERE schemaname = 'audit_management'
        AND tablename LIKE 'audit_events_%'
        AND tablename ~ '^audit_events_\d{4}_\d{2}$'
    LOOP
        -- Extract date from partition name and check if it's older than cutoff
        DECLARE
            partition_year INTEGER;
            partition_month INTEGER;
            partition_date DATE;
        BEGIN
            partition_year := substring(partition_record.tablename from 'audit_events_(\d{4})_\d{2}')::INTEGER;
            partition_month := substring(partition_record.tablename from 'audit_events_\d{4}_(\d{2})')::INTEGER;
            partition_date := make_date(partition_year, partition_month, 1);
            
            IF partition_date < cutoff_date THEN
                EXECUTE format('DROP TABLE IF EXISTS audit_management.%I', partition_record.tablename);
                RAISE NOTICE 'Dropped old partition: %', partition_record.tablename;
                dropped_count := dropped_count + 1;
            END IF;
        EXCEPTION
            WHEN OTHERS THEN
                RAISE WARNING 'Failed to process partition %: %', partition_record.tablename, SQLERRM;
        END;
    END LOOP;
    
    RETURN dropped_count;
END;
$$ LANGUAGE plpgsql;

-- Grant execute permission on the cleanup function
GRANT EXECUTE ON FUNCTION audit_management.cleanup_old_partitions(INTEGER) TO CURRENT_USER;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop functions
DROP FUNCTION IF EXISTS audit_management.cleanup_old_partitions(INTEGER);
DROP FUNCTION IF EXISTS audit_management.create_monthly_partition(DATE);

-- Drop views
DROP VIEW IF EXISTS audit_management.audit_trail_view;
DROP VIEW IF EXISTS audit_management.audit_statistics_daily;

-- Drop all partitions first
DO $$
DECLARE
    partition_record RECORD;
BEGIN
    FOR partition_record IN
        SELECT schemaname, tablename
        FROM pg_tables
        WHERE schemaname = 'audit_management'
        AND tablename LIKE 'audit_events_%'
    LOOP
        EXECUTE format('DROP TABLE IF EXISTS audit_management.%I', partition_record.tablename);
    END LOOP;
END $$;

-- Drop main table
DROP TABLE IF EXISTS audit_management.audit_events;

-- Drop schema
DROP SCHEMA IF EXISTS audit_management CASCADE;

-- +goose StatementEnd
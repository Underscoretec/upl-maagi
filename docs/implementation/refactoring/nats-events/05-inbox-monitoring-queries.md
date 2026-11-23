# Inbox Pattern Monitoring Queries

**Date**: 2025-11-08
**Status**: ✅ Production Ready
**Purpose**: SQL queries and monitoring strategies for inbox pattern in production

---

## Overview

This document provides comprehensive SQL queries and monitoring strategies for the inbox pattern implementation. Use these queries to monitor event processing, detect issues, and maintain system health.

---

## Quick Reference

### Metrics Endpoint
```bash
# Get comprehensive inbox metrics via REST API
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8080/api/v1/health/inbox

# Response includes:
# - total_processed: Total events processed
# - processed_last_hour: Events in last 60 minutes
# - processed_last_24h: Events in last 24 hours
# - by_handler: Breakdown by handler name
# - by_event_type: Breakdown by event type
# - storage_mb: Total table storage size
```

### Database Connection
```bash
# Connect to database for manual queries
podman exec -it maagi-postgres-dev psql -U maagi_user -d maagi_db

# Or use connection string
psql "postgresql://maagi_user:password123@localhost:5432/maagi_db"
```

---

## Core Monitoring Queries

### 1. Event Processing Volume

#### Total Events Processed
```sql
-- Get total count of all processed events
SELECT COUNT(*) as total_processed
FROM messaging.event_inbox;
```

#### Events by Time Period
```sql
-- Events processed in last hour
SELECT COUNT(*) as last_hour
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '1 hour';

-- Events processed in last 24 hours
SELECT COUNT(*) as last_24_hours
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '24 hours';

-- Events processed in last 7 days
SELECT COUNT(*) as last_week
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '7 days';

-- Events processed today
SELECT COUNT(*) as today
FROM messaging.event_inbox
WHERE processed_at >= CURRENT_DATE;
```

#### Hourly Processing Rate
```sql
-- Events per hour over last 24 hours
SELECT
    DATE_TRUNC('hour', processed_at) as hour,
    COUNT(*) as event_count
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '24 hours'
GROUP BY DATE_TRUNC('hour', processed_at)
ORDER BY hour DESC;
```

---

### 2. Handler Statistics

#### Events by Handler
```sql
-- Total events processed by each handler
SELECT
    handler_name,
    COUNT(*) as event_count,
    ROUND(COUNT(*) * 100.0 / SUM(COUNT(*)) OVER (), 2) as percentage
FROM messaging.event_inbox
GROUP BY handler_name
ORDER BY event_count DESC;
```

#### Handler Performance Over Time
```sql
-- Handler activity by hour
SELECT
    handler_name,
    DATE_TRUNC('hour', processed_at) as hour,
    COUNT(*) as event_count
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '24 hours'
GROUP BY handler_name, DATE_TRUNC('hour', processed_at)
ORDER BY handler_name, hour DESC;
```

#### Slowest Handlers (Requires Application Metrics)
```sql
-- Note: Processing time requires application-level metrics
-- This query shows volume which may indicate processing load
SELECT
    handler_name,
    COUNT(*) as total_events,
    COUNT(*) FILTER (WHERE processed_at >= NOW() - INTERVAL '1 hour') as last_hour,
    COUNT(*) FILTER (WHERE processed_at >= NOW() - INTERVAL '24 hours') as last_24h
FROM messaging.event_inbox
GROUP BY handler_name
ORDER BY total_events DESC;
```

---

### 3. Event Type Analysis

#### Events by Type
```sql
-- Total events by event type
SELECT
    event_type,
    COUNT(*) as event_count,
    ROUND(COUNT(*) * 100.0 / SUM(COUNT(*)) OVER (), 2) as percentage
FROM messaging.event_inbox
GROUP BY event_type
ORDER BY event_count DESC;
```

#### Event Type Trends
```sql
-- Event type distribution over last 7 days
SELECT
    event_type,
    DATE(processed_at) as date,
    COUNT(*) as event_count
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '7 days'
GROUP BY event_type, DATE(processed_at)
ORDER BY date DESC, event_count DESC;
```

#### Recent Event Types
```sql
-- Most recent events by type (last 100)
SELECT
    event_type,
    handler_name,
    tenant_id,
    processed_at
FROM messaging.event_inbox
ORDER BY processed_at DESC
LIMIT 100;
```

---

### 4. Tenant Analysis

#### Events by Tenant
```sql
-- Total events per tenant
SELECT
    tenant_id,
    COUNT(*) as event_count,
    COUNT(DISTINCT event_type) as unique_event_types,
    COUNT(DISTINCT handler_name) as unique_handlers,
    MIN(processed_at) as first_event,
    MAX(processed_at) as last_event
FROM messaging.event_inbox
GROUP BY tenant_id
ORDER BY event_count DESC;
```

#### Tenant Activity Timeline
```sql
-- Tenant activity over last 7 days
SELECT
    tenant_id,
    DATE(processed_at) as date,
    COUNT(*) as event_count
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '7 days'
GROUP BY tenant_id, DATE(processed_at)
ORDER BY tenant_id, date DESC;
```

---

### 5. Idempotency Detection

#### Duplicate Detection Attempts
```sql
-- Check for events that might have been attempted multiple times
-- Note: These won't be in the inbox table, but check outbox for clues
SELECT
    o.event_type,
    o.aggregate_id,
    COUNT(*) as publish_attempts,
    MAX(o.published_at) as last_published
FROM messaging.event_outbox o
WHERE o.published_attempts > 1
GROUP BY o.event_type, o.aggregate_id
ORDER BY publish_attempts DESC
LIMIT 50;
```

#### Recent Processing (Last 1000 Events)
```sql
-- Check for any patterns in recent events
SELECT
    message_id,
    handler_name,
    event_type,
    processed_at
FROM messaging.event_inbox
ORDER BY processed_at DESC
LIMIT 1000;
```

#### Handler-Event Combinations
```sql
-- Verify each message ID + handler combination appears only once (idempotency check)
SELECT
    message_id,
    handler_name,
    COUNT(*) as occurrences
FROM messaging.event_inbox
GROUP BY message_id, handler_name
HAVING COUNT(*) > 1;
-- Expected: 0 rows (no duplicates)
```

---

### 6. Storage and Performance

#### Table Size and Growth
```sql
-- Current table size
SELECT
    pg_size_pretty(pg_total_relation_size('messaging.event_inbox')) as total_size,
    pg_size_pretty(pg_relation_size('messaging.event_inbox')) as table_size,
    pg_size_pretty(pg_total_relation_size('messaging.event_inbox') - pg_relation_size('messaging.event_inbox')) as index_size;

-- Row count and average row size
SELECT
    COUNT(*) as row_count,
    pg_size_pretty(pg_total_relation_size('messaging.event_inbox')) as total_size,
    pg_size_pretty(pg_total_relation_size('messaging.event_inbox') / COUNT(*)) as avg_row_size
FROM messaging.event_inbox;
```

#### Storage Growth Rate
```sql
-- Estimate daily growth based on last 7 days
SELECT
    COUNT(*) as total_events_7_days,
    ROUND(COUNT(*) / 7.0) as avg_events_per_day,
    pg_size_pretty(pg_total_relation_size('messaging.event_inbox')) as current_size,
    pg_size_pretty((pg_total_relation_size('messaging.event_inbox') / COUNT(*)) * (COUNT(*) / 7.0) * 365) as estimated_yearly_growth
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '7 days';
```

#### Index Health
```sql
-- Check inbox table indexes
SELECT
    indexname,
    indexdef,
    pg_size_pretty(pg_relation_size(indexrelid::regclass)) as index_size
FROM pg_indexes
WHERE schemaname = 'messaging'
  AND tablename = 'event_inbox';
```

---

### 7. Data Quality Checks

#### Events with Empty Payloads
```sql
-- Check for any events with invalid or empty payloads
SELECT
    id,
    event_type,
    handler_name,
    CASE
        WHEN payload = '{}'::jsonb THEN 'empty_object'
        WHEN payload = '[]'::jsonb THEN 'empty_array'
        WHEN jsonb_typeof(payload) = 'null' THEN 'null'
        ELSE 'valid'
    END as payload_status,
    processed_at
FROM messaging.event_inbox
WHERE payload = '{}'::jsonb
   OR payload = '[]'::jsonb
   OR jsonb_typeof(payload) = 'null'
ORDER BY processed_at DESC
LIMIT 100;
```

#### Events with Missing Fields
```sql
-- Check for any records with NULL required fields (should be none)
SELECT
    id,
    CASE WHEN tenant_id IS NULL THEN 'missing_tenant_id' ELSE 'ok' END as tenant_check,
    CASE WHEN message_id IS NULL THEN 'missing_message_id' ELSE 'ok' END as message_check,
    CASE WHEN handler_name IS NULL THEN 'missing_handler' ELSE 'ok' END as handler_check,
    CASE WHEN event_type IS NULL THEN 'missing_event_type' ELSE 'ok' END as event_type_check
FROM messaging.event_inbox
WHERE tenant_id IS NULL
   OR message_id IS NULL
   OR handler_name IS NULL
   OR event_type IS NULL;
-- Expected: 0 rows (all fields required by schema)
```

---

### 8. Cleanup Candidates

#### Old Events (Cleanup Candidates)
```sql
-- Events older than 7 days (typical retention period)
SELECT
    COUNT(*) as old_event_count,
    MIN(processed_at) as oldest_event,
    MAX(processed_at) as newest_old_event,
    pg_size_pretty(SUM(pg_column_size(payload))) as total_payload_size
FROM messaging.event_inbox
WHERE processed_at < NOW() - INTERVAL '7 days';
```

#### Events by Age Bucket
```sql
-- Distribution of events by age
SELECT
    CASE
        WHEN processed_at >= NOW() - INTERVAL '1 day' THEN '< 1 day'
        WHEN processed_at >= NOW() - INTERVAL '7 days' THEN '1-7 days'
        WHEN processed_at >= NOW() - INTERVAL '30 days' THEN '7-30 days'
        WHEN processed_at >= NOW() - INTERVAL '90 days' THEN '30-90 days'
        ELSE '> 90 days'
    END as age_bucket,
    COUNT(*) as event_count,
    pg_size_pretty(SUM(pg_column_size(payload))) as total_size
FROM messaging.event_inbox
GROUP BY age_bucket
ORDER BY MIN(processed_at) DESC;
```

---

## Monitoring Dashboards

### Health Check Dashboard
```sql
-- Comprehensive health check query (run every 5 minutes)
WITH recent_events AS (
    SELECT COUNT(*) as last_hour
    FROM messaging.event_inbox
    WHERE processed_at >= NOW() - INTERVAL '1 hour'
),
total_events AS (
    SELECT COUNT(*) as total
    FROM messaging.event_inbox
),
handler_stats AS (
    SELECT
        COUNT(DISTINCT handler_name) as unique_handlers,
        COUNT(DISTINCT event_type) as unique_event_types
    FROM messaging.event_inbox
),
storage_stats AS (
    SELECT pg_total_relation_size('messaging.event_inbox') as size_bytes
)
SELECT
    t.total as total_events,
    r.last_hour as events_last_hour,
    h.unique_handlers,
    h.unique_event_types,
    pg_size_pretty(s.size_bytes) as storage_size,
    s.size_bytes / NULLIF(t.total, 0) as avg_bytes_per_event
FROM total_events t
CROSS JOIN recent_events r
CROSS JOIN handler_stats h
CROSS JOIN storage_stats s;
```

### Performance Dashboard
```sql
-- Performance metrics (run every hour)
SELECT
    DATE_TRUNC('hour', processed_at) as hour,
    COUNT(*) as events_processed,
    COUNT(DISTINCT tenant_id) as active_tenants,
    COUNT(DISTINCT event_type) as event_types,
    COUNT(DISTINCT handler_name) as handlers_used
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '24 hours'
GROUP BY DATE_TRUNC('hour', processed_at)
ORDER BY hour DESC;
```

---

## Alerting Queries

### Critical Alerts

#### No Recent Events (System Stall Detection)
```sql
-- Alert if no events processed in last hour (may indicate system issue)
SELECT
    CASE
        WHEN COUNT(*) = 0 THEN 'CRITICAL: No events processed in last hour'
        WHEN COUNT(*) < 10 THEN 'WARNING: Very low event volume'
        ELSE 'OK'
    END as alert_status,
    COUNT(*) as events_last_hour,
    NOW() - INTERVAL '1 hour' as check_period_start
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '1 hour';
```

#### Rapid Storage Growth
```sql
-- Alert if table growing too quickly (>100MB per day)
WITH growth AS (
    SELECT
        COUNT(*) as events_last_24h,
        pg_total_relation_size('messaging.event_inbox') as current_size
    FROM messaging.event_inbox
    WHERE processed_at >= NOW() - INTERVAL '24 hours'
)
SELECT
    CASE
        WHEN current_size > 100 * 1024 * 1024 THEN 'WARNING: Table exceeds 100MB'
        WHEN events_last_24h * 365 * (current_size / NULLIF(events_last_24h, 0)) > 1024 * 1024 * 1024 THEN 'WARNING: Projected annual growth >1GB'
        ELSE 'OK'
    END as alert_status,
    events_last_24h,
    pg_size_pretty(current_size) as current_size,
    pg_size_pretty(events_last_24h * 365 * (current_size / NULLIF(events_last_24h, 0))) as projected_annual_size
FROM growth;
```

### Warning Alerts

#### Handler Distribution Anomaly
```sql
-- Alert if a single handler is processing >80% of events
WITH handler_distribution AS (
    SELECT
        handler_name,
        COUNT(*) as event_count,
        ROUND(COUNT(*) * 100.0 / SUM(COUNT(*)) OVER (), 2) as percentage
    FROM messaging.event_inbox
    WHERE processed_at >= NOW() - INTERVAL '24 hours'
    GROUP BY handler_name
)
SELECT
    handler_name,
    event_count,
    percentage,
    CASE
        WHEN percentage > 80 THEN 'WARNING: Handler processing >80% of events'
        WHEN percentage > 50 THEN 'INFO: Handler dominant but acceptable'
        ELSE 'OK'
    END as alert_status
FROM handler_distribution
WHERE percentage > 50
ORDER BY percentage DESC;
```

---

## Production Monitoring Recommendations

### Metrics to Track

1. **Event Processing Rate**
   - Events per minute/hour
   - Target: Steady rate, no long gaps
   - Alert: No events for >10 minutes

2. **Handler Performance**
   - Events per handler
   - Handler distribution
   - Alert: Single handler >80% of traffic

3. **Storage Growth**
   - Table size (MB)
   - Growth rate (MB/day)
   - Alert: >100MB total or >10MB/day growth

4. **Data Quality**
   - Unique message IDs
   - Payload validity
   - Alert: Any duplicate message_id + handler combinations

### Recommended Monitoring Schedule

```bash
# Every 5 minutes: Basic health check
*/5 * * * * psql -c "SELECT COUNT(*) FROM messaging.event_inbox WHERE processed_at >= NOW() - INTERVAL '5 minutes';"

# Every hour: Performance metrics
0 * * * * psql -f /path/to/hourly_metrics.sql

# Daily: Storage and cleanup analysis
0 2 * * * psql -f /path/to/daily_cleanup_report.sql

# Weekly: Comprehensive health report
0 3 * * 0 psql -f /path/to/weekly_health_report.sql
```

### Integration with Monitoring Tools

#### Prometheus Metrics Export
```sql
-- Export metrics in Prometheus format (requires exporter)
-- Example metrics to expose:
-- - inbox_events_total
-- - inbox_events_by_handler
-- - inbox_storage_bytes
-- - inbox_processing_rate
```

#### Grafana Dashboard Queries
```sql
-- Time series for event processing rate
SELECT
    processed_at as time,
    COUNT(*) OVER (ORDER BY processed_at ROWS BETWEEN 59 PRECEDING AND CURRENT ROW) as events_per_minute
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '1 hour'
ORDER BY processed_at;
```

---

## Troubleshooting Queries

### Investigation: Missing Events
```sql
-- Compare outbox vs inbox to find events that were published but not processed
SELECT
    o.event_type,
    o.aggregate_id,
    o.published_at,
    i.processed_at,
    CASE
        WHEN i.id IS NULL THEN 'Not in inbox (may not have matching handler)'
        WHEN i.processed_at > o.published_at + INTERVAL '5 minutes' THEN 'Delayed processing'
        ELSE 'Normal'
    END as status
FROM messaging.event_outbox o
LEFT JOIN messaging.event_inbox i ON o.id::text = i.message_id
WHERE o.published_at >= NOW() - INTERVAL '1 hour'
  AND o.published_at IS NOT NULL
ORDER BY o.published_at DESC
LIMIT 100;
```

### Investigation: Handler Not Processing
```sql
-- Check if a specific handler has stopped processing events
-- Replace 'HandlerName' with actual handler name
SELECT
    handler_name,
    COUNT(*) as total_events,
    MAX(processed_at) as last_processed,
    NOW() - MAX(processed_at) as time_since_last
FROM messaging.event_inbox
WHERE handler_name = 'FinancialEventHandler.HandleStatementIssued'
GROUP BY handler_name;
```

### Investigation: Slow Processing
```sql
-- Find handlers with potential processing delays
-- (Requires comparing creation_at from outbox if available)
SELECT
    i.handler_name,
    i.event_type,
    COUNT(*) as event_count,
    AVG(EXTRACT(EPOCH FROM (i.processed_at - i.created_at))) as avg_processing_seconds
FROM messaging.event_inbox i
WHERE i.processed_at >= NOW() - INTERVAL '24 hours'
GROUP BY i.handler_name, i.event_type
ORDER BY avg_processing_seconds DESC;
```

---

## Performance Optimization

### Index Recommendations
```sql
-- Current indexes (should already exist)
CREATE UNIQUE INDEX IF NOT EXISTS idx_inbox_message_handler
ON messaging.event_inbox(message_id, handler_name);

-- Additional helpful indexes for queries
CREATE INDEX IF NOT EXISTS idx_inbox_processed_at
ON messaging.event_inbox(processed_at DESC);

CREATE INDEX IF NOT EXISTS idx_inbox_tenant_id
ON messaging.event_inbox(tenant_id);

CREATE INDEX IF NOT EXISTS idx_inbox_event_type
ON messaging.event_inbox(event_type);

CREATE INDEX IF NOT EXISTS idx_inbox_handler_name
ON messaging.event_inbox(handler_name);
```

### Query Performance Analysis
```sql
-- Analyze query performance for common patterns
EXPLAIN ANALYZE
SELECT COUNT(*)
FROM messaging.event_inbox
WHERE processed_at >= NOW() - INTERVAL '1 hour';

-- Check for missing index usage
SELECT
    schemaname,
    tablename,
    indexname,
    idx_scan as index_scans,
    idx_tup_read as tuples_read,
    idx_tup_fetch as tuples_fetched
FROM pg_stat_user_indexes
WHERE schemaname = 'messaging'
  AND tablename = 'event_inbox'
ORDER BY idx_scan;
```

---

## Data Retention and Cleanup

### Manual Cleanup (7-day retention)
```sql
-- Delete events older than 7 days (run during low-traffic period)
DELETE FROM messaging.event_inbox
WHERE processed_at < NOW() - INTERVAL '7 days';

-- Vacuum after large delete to reclaim space
VACUUM ANALYZE messaging.event_inbox;
```

### Cleanup with Safety Check
```sql
-- Safe cleanup with confirmation
BEGIN;

-- Show what will be deleted
SELECT
    COUNT(*) as events_to_delete,
    MIN(processed_at) as oldest,
    MAX(processed_at) as newest,
    pg_size_pretty(SUM(pg_column_size(payload))) as space_to_reclaim
FROM messaging.event_inbox
WHERE processed_at < NOW() - INTERVAL '7 days';

-- Uncomment to proceed with deletion
-- DELETE FROM messaging.event_inbox WHERE processed_at < NOW() - INTERVAL '7 days';
-- COMMIT;

ROLLBACK; -- Remove this line when ready to commit
```

---

## Appendix: Quick Command Reference

```bash
# Connect to database
podman exec -it maagi-postgres-dev psql -U maagi_user -d maagi_db

# Get metrics via API
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/health/inbox | jq

# Export query results to CSV
psql -c "COPY (SELECT * FROM messaging.event_inbox WHERE processed_at >= NOW() - INTERVAL '24 hours') TO STDOUT WITH CSV HEADER" > inbox_export.csv

# Count events by handler
psql -c "SELECT handler_name, COUNT(*) FROM messaging.event_inbox GROUP BY handler_name ORDER BY COUNT(*) DESC"

# Check table size
psql -c "SELECT pg_size_pretty(pg_total_relation_size('messaging.event_inbox'))"
```

---

**Document Version**: 1.0
**Last Updated**: 2025-11-08
**Status**: ✅ Production Ready

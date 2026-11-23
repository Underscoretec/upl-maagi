-- +goose Up
-- Migration: Add performance indexes for outbox pattern
-- Purpose: Optimize outbox queries for high-volume event processing
-- Date: 2025-10-25
-- Author: System (Transactional Outbox Pattern - Phase 6)

-- ============================================================================
-- Index for GetUnpublishedEvents query (most frequent query)
-- ============================================================================

-- Partial index for unpublished events only (WHERE published_at IS NULL)
-- This index is used by the outbox processor to fetch events for publishing
CREATE INDEX IF NOT EXISTS idx_outbox_unpublished
  ON messaging.event_outbox(created_at, id)
  WHERE published_at IS NULL;

COMMENT ON INDEX messaging.idx_outbox_unpublished IS
  'Optimizes GetUnpublishedEvents query (most frequent outbox query).
   Partial index covering only unpublished events (published_at IS NULL).
   Ordered by created_at for FIFO event processing.
   Expected 10-100x speedup on event fetching.';

-- ============================================================================
-- Index for cleanup queries
-- ============================================================================

-- Partial index for published events (WHERE published_at IS NOT NULL)
-- This index is used by the cleanup job to remove old published events
CREATE INDEX IF NOT EXISTS idx_outbox_cleanup
  ON messaging.event_outbox(published_at, created_at)
  WHERE published_at IS NOT NULL;

COMMENT ON INDEX messaging.idx_outbox_cleanup IS
  'Optimizes cleanup queries for removing old published events.
   Partial index covering only published events (published_at IS NOT NULL).
   Ordered by published_at to efficiently find events older than retention period.';

-- ============================================================================
-- Index for retry logic
-- ============================================================================

-- Partial index for failed/retrying events
-- This index helps identify events that have failed and need retry
CREATE INDEX IF NOT EXISTS idx_outbox_retries
  ON messaging.event_outbox(published_attempts, created_at)
  WHERE published_at IS NULL AND published_attempts > 0;

COMMENT ON INDEX messaging.idx_outbox_retries IS
  'Optimizes queries for failed events requiring retry.
   Partial index for unpublished events with retry attempts.
   Helps identify events that exceeded max retries for DLQ processing.';

-- ============================================================================
-- Index for tenant-based queries (optional, depending on usage)
-- ============================================================================

-- Index for tenant-specific event queries (useful for multi-tenant monitoring)
CREATE INDEX IF NOT EXISTS idx_outbox_tenant
  ON messaging.event_outbox(tenant_id, published_at, created_at);

COMMENT ON INDEX messaging.idx_outbox_tenant IS
  'Optimizes tenant-specific event queries and monitoring.
   Useful for multi-tenant dashboards showing per-tenant event metrics.
   Covers both published and unpublished events per tenant.';

-- ============================================================================
-- Index for event type queries (for monitoring/debugging)
-- ============================================================================

-- Index for event type analysis and debugging
CREATE INDEX IF NOT EXISTS idx_outbox_event_type
  ON messaging.event_outbox(event_type, created_at)
  WHERE published_at IS NULL;

COMMENT ON INDEX messaging.idx_outbox_event_type IS
  'Optimizes queries filtering by event type.
   Useful for monitoring specific event types and debugging.
   Partial index covering only unpublished events.';

-- ============================================================================
-- Performance statistics
-- ============================================================================

-- Analyze the table to update statistics after index creation
ANALYZE messaging.event_outbox;

-- Example queries that will benefit from these indexes:

-- 1. Get unpublished events (most frequent - outbox processor)
-- SELECT * FROM messaging.event_outbox
-- WHERE published_at IS NULL
-- ORDER BY created_at ASC
-- LIMIT 100;
-- Uses: idx_outbox_unpublished

-- 2. Cleanup old published events (cleanup job)
-- DELETE FROM messaging.event_outbox
-- WHERE published_at < (NOW() - INTERVAL '30 days');
-- Uses: idx_outbox_cleanup

-- 3. Find failed events for DLQ
-- SELECT * FROM messaging.event_outbox
-- WHERE published_at IS NULL
-- AND published_attempts >= 5;
-- Uses: idx_outbox_retries

-- 4. Tenant-specific monitoring
-- SELECT event_type, COUNT(*)
-- FROM messaging.event_outbox
-- WHERE tenant_id = 'some-uuid'
-- GROUP BY event_type;
-- Uses: idx_outbox_tenant

-- +goose Down
-- Rollback: Remove performance indexes

DROP INDEX IF EXISTS idx_outbox_unpublished;
DROP INDEX IF EXISTS idx_outbox_cleanup;
DROP INDEX IF EXISTS idx_outbox_retries;
DROP INDEX IF EXISTS idx_outbox_tenant;
DROP INDEX IF EXISTS idx_outbox_event_type;

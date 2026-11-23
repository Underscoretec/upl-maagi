-- Migration: Create messaging schema for transactional outbox/inbox patterns
-- Purpose: Enable at-least-once event delivery and idempotent event processing
-- Date: 2025-10-24
-- Pattern: Transactional Outbox/Inbox (Event Reliability)

-- +goose Up
-- Create messaging schema
CREATE SCHEMA IF NOT EXISTS messaging;

-- Event Outbox Table
-- Purpose: Store events that need to be published to NATS
-- Pattern: Transactional Outbox - events are saved in the same transaction as domain changes
CREATE TABLE IF NOT EXISTS messaging.event_outbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    aggregate_type VARCHAR(255) NOT NULL,
    aggregate_id UUID NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    event_version INT NOT NULL DEFAULT 1,
    payload JSONB NOT NULL,
    metadata JSONB DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    published_at TIMESTAMP NULL,
    published_attempts INT NOT NULL DEFAULT 0,
    last_error TEXT NULL,
    CONSTRAINT event_outbox_version_check CHECK (event_version > 0),
    CONSTRAINT event_outbox_attempts_check CHECK (published_attempts >= 0)
);

-- Index for efficient polling of unpublished events
CREATE INDEX idx_outbox_unpublished ON messaging.event_outbox(created_at)
WHERE published_at IS NULL;

-- Index for querying by tenant and aggregate
CREATE INDEX idx_outbox_tenant_aggregate ON messaging.event_outbox(tenant_id, aggregate_type, aggregate_id);

-- Index for monitoring failed publishing attempts
CREATE INDEX idx_outbox_failed_attempts ON messaging.event_outbox(published_attempts, created_at)
WHERE published_at IS NULL AND published_attempts > 0;

-- Event Inbox Table
-- Purpose: Track processed events for idempotency
-- Pattern: Inbox - prevent duplicate processing of the same event
CREATE TABLE IF NOT EXISTS messaging.event_inbox (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    message_id VARCHAR(255) UNIQUE NOT NULL,
    handler_name VARCHAR(255) NOT NULL,
    event_type VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    processed_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT event_inbox_message_id_check CHECK (LENGTH(message_id) > 0),
    CONSTRAINT event_inbox_handler_name_check CHECK (LENGTH(handler_name) > 0)
);

-- Unique constraint to prevent duplicate processing by handler
CREATE UNIQUE INDEX idx_inbox_message_handler ON messaging.event_inbox(message_id, handler_name);

-- Index for efficient message_id lookups (idempotency checks)
CREATE INDEX idx_inbox_message_id ON messaging.event_inbox(message_id);

-- Index for querying by tenant and event type
CREATE INDEX idx_inbox_tenant_event_type ON messaging.event_inbox(tenant_id, event_type, processed_at DESC);

-- Index for cleanup of old processed events (optional retention policy)
CREATE INDEX idx_inbox_processed_at ON messaging.event_inbox(processed_at);

-- Add comments for documentation
COMMENT ON SCHEMA messaging IS 'Messaging infrastructure for transactional outbox/inbox patterns';
COMMENT ON TABLE messaging.event_outbox IS 'Transactional outbox for reliable event publishing';
COMMENT ON TABLE messaging.event_inbox IS 'Event inbox for idempotent event processing';

COMMENT ON COLUMN messaging.event_outbox.aggregate_type IS 'Type of aggregate (e.g., User, Property, Tenant)';
COMMENT ON COLUMN messaging.event_outbox.aggregate_id IS 'ID of the aggregate instance';
COMMENT ON COLUMN messaging.event_outbox.event_type IS 'Type of event (e.g., UserRegistered, PropertyCreated)';
COMMENT ON COLUMN messaging.event_outbox.payload IS 'Event payload in JSON format';
COMMENT ON COLUMN messaging.event_outbox.metadata IS 'Additional metadata (correlation ID, causation ID, etc.)';
COMMENT ON COLUMN messaging.event_outbox.published_at IS 'Timestamp when event was successfully published (NULL = not yet published)';
COMMENT ON COLUMN messaging.event_outbox.published_attempts IS 'Number of failed publishing attempts';
COMMENT ON COLUMN messaging.event_outbox.last_error IS 'Error message from last failed publishing attempt';

COMMENT ON COLUMN messaging.event_inbox.message_id IS 'Unique message ID from NATS (for idempotency)';
COMMENT ON COLUMN messaging.event_inbox.handler_name IS 'Name of the handler that processed this event';
COMMENT ON COLUMN messaging.event_inbox.event_type IS 'Type of event processed';
COMMENT ON COLUMN messaging.event_inbox.payload IS 'Event payload that was processed';
COMMENT ON COLUMN messaging.event_inbox.processed_at IS 'Timestamp when event was processed';

-- +goose Down
-- Drop indexes
DROP INDEX IF EXISTS messaging.idx_inbox_processed_at;
DROP INDEX IF EXISTS messaging.idx_inbox_tenant_event_type;
DROP INDEX IF EXISTS messaging.idx_inbox_message_id;
DROP INDEX IF EXISTS messaging.idx_inbox_message_handler;
DROP INDEX IF EXISTS messaging.idx_outbox_failed_attempts;
DROP INDEX IF EXISTS messaging.idx_outbox_tenant_aggregate;
DROP INDEX IF EXISTS messaging.idx_outbox_unpublished;

-- Drop tables
DROP TABLE IF EXISTS messaging.event_inbox;
DROP TABLE IF EXISTS messaging.event_outbox;

-- Drop schema
DROP SCHEMA IF EXISTS messaging;

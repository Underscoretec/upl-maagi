-- +goose Up
-- Migration: Add PostgreSQL LISTEN/NOTIFY support for outbox pattern
-- Purpose: Eliminate polling overhead by using push-based event notifications
-- Date: 2025-10-25
-- Author: System (Transactional Outbox Pattern - Phase 6)

-- ============================================================================
-- Create notification function for outbox events
-- ============================================================================

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION notify_outbox_event()
RETURNS TRIGGER AS $$
BEGIN
    -- Send notification with event details
    -- Payload limited to 8KB by PostgreSQL
    PERFORM pg_notify(
        'outbox_events',                    -- Channel name
        json_build_object(
            'event_id', NEW.id,
            'event_type', NEW.event_type,
            'aggregate_type', NEW.aggregate_type,
            'tenant_id', NEW.tenant_id,
            'created_at', NEW.created_at
        )::text
    );
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd

-- Add comment for documentation
COMMENT ON FUNCTION notify_outbox_event() IS
  'Sends PostgreSQL notification when new unpublished event is inserted into outbox_events table.
   Enables zero-polling outbox processor via LISTEN/NOTIFY pattern.
   Triggered AFTER INSERT when published_at IS NULL.
   Notification channel: outbox_events
   Payload: JSON with event_id, event_type, aggregate_type, tenant_id, created_at';

-- ============================================================================
-- Attach trigger to outbox_events table
-- ============================================================================

-- Drop existing trigger if it exists
DROP TRIGGER IF EXISTS outbox_events_notify ON messaging.event_outbox;

-- Create trigger that fires after INSERT for unpublished events only
CREATE TRIGGER outbox_events_notify
    AFTER INSERT ON messaging.event_outbox
    FOR EACH ROW
    WHEN (NEW.published_at IS NULL)         -- Only notify for unpublished events
    EXECUTE FUNCTION notify_outbox_event();

-- Add comment for trigger
COMMENT ON TRIGGER outbox_events_notify ON messaging.event_outbox IS
  'Automatically sends PostgreSQL notification when new unpublished event is inserted.
   Enables push-based event processing via LISTEN/NOTIFY instead of polling.
   Fires only when published_at IS NULL (unpublished events).';

-- ============================================================================
-- Verification queries (for testing)
-- ============================================================================

-- Example: Test the trigger manually
-- INSERT INTO messaging.event_outbox (
--     id, event_type, aggregate_id, aggregate_type, tenant_id,
--     payload, created_at, published_at
-- ) VALUES (
--     gen_random_uuid(), 'TestEvent', gen_random_uuid(), 'TestAggregate',
--     '00000000-0000-0000-0000-000000000001',
--     '{"test": "data"}'::jsonb, NOW(), NULL
-- );

-- Example: Listen for notifications in psql
-- LISTEN outbox_events;
-- (Now INSERT a test event and you should receive a notification)

-- +goose Down
-- Rollback: Remove LISTEN/NOTIFY support

DROP TRIGGER IF EXISTS outbox_events_notify ON messaging.event_outbox;
DROP FUNCTION IF EXISTS notify_outbox_event();

-- Migration: Add DLQ status column and discard audit columns to event_outbox
-- Purpose: Enable explicit dead-letter state for failed outbox events so they are
--          visible to operators instead of being silently deleted after 24 hours.
--          Implements Bug #467 Option A (terminal-status column, no second table).
-- Date: 2026-05-18

-- +goose Up

ALTER TABLE messaging.event_outbox
    ADD COLUMN IF NOT EXISTS status VARCHAR(32) NOT NULL DEFAULT 'pending';

ALTER TABLE messaging.event_outbox
    ADD CONSTRAINT event_outbox_status_check
    CHECK (status IN ('pending', 'published', 'dead_letter', 'discarded'));

ALTER TABLE messaging.event_outbox
    ADD COLUMN IF NOT EXISTS dead_lettered_at TIMESTAMP NULL;

ALTER TABLE messaging.event_outbox
    ADD COLUMN IF NOT EXISTS discard_reason TEXT NULL;

ALTER TABLE messaging.event_outbox
    ADD COLUMN IF NOT EXISTS discarded_by UUID NULL;

ALTER TABLE messaging.event_outbox
    ADD COLUMN IF NOT EXISTS discarded_at TIMESTAMP NULL;

-- Index for dead-letter listing (operator's primary read query).
-- Partial index keeps it small — only covers the rows that need operator attention.
CREATE INDEX IF NOT EXISTS idx_outbox_dead_letter
    ON messaging.event_outbox(dead_lettered_at DESC, event_type)
    WHERE status = 'dead_letter';

-- Backfill: rows that were already successfully published get status='published'.
-- Everything else stays 'pending' — the new cleanup loop will promote truly-failed
-- rows to 'dead_letter' on the next tick.
UPDATE messaging.event_outbox
    SET status = 'published'
    WHERE published_at IS NOT NULL
      AND status = 'pending';

COMMENT ON COLUMN messaging.event_outbox.status IS
    'Terminal-state machine: pending -> published (success), pending -> dead_letter (retries exhausted), dead_letter -> discarded (operator decision).';

COMMENT ON COLUMN messaging.event_outbox.dead_lettered_at IS
    'Timestamp when the event was promoted to dead_letter. Used as the basis for the dead-letter retention policy (default 30 days).';

COMMENT ON COLUMN messaging.event_outbox.discard_reason IS
    'Operator-provided reason for discarding a dead-letter event. Required by POST /api/v1/outbox/dead-letter/:id/discard. Non-NULL once status=discarded.';

COMMENT ON COLUMN messaging.event_outbox.discarded_by IS
    'UUID of the user who issued the discard action. NULL until status=discarded.';

COMMENT ON COLUMN messaging.event_outbox.discarded_at IS
    'Timestamp of the discard action. NULL until status=discarded.';

-- +goose Down

DROP INDEX IF EXISTS messaging.idx_outbox_dead_letter;

ALTER TABLE messaging.event_outbox DROP COLUMN IF EXISTS discarded_at;

ALTER TABLE messaging.event_outbox DROP COLUMN IF EXISTS discarded_by;

ALTER TABLE messaging.event_outbox DROP COLUMN IF EXISTS discard_reason;

ALTER TABLE messaging.event_outbox DROP COLUMN IF EXISTS dead_lettered_at;

ALTER TABLE messaging.event_outbox DROP CONSTRAINT IF EXISTS event_outbox_status_check;

ALTER TABLE messaging.event_outbox DROP COLUMN IF EXISTS status;

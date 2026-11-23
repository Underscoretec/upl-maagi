-- +goose Up
-- Migration: Add reminder/overdue-notification tracking columns to task.tasks
-- Purpose: Home Phase 4's River sweep (tenant-timezone-aware due-soon reminders +
--   overdue surfacing) must be idempotent across repeated periodic runs — without
--   a persisted marker, every sweep would re-notify the same task. These two
--   nullable timestamps record "already notified" so the sweep only acts once per
--   task per occurrence.
-- Date: 2026-09-29

ALTER TABLE task.tasks
    ADD COLUMN IF NOT EXISTS reminder_sent_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS overdue_notified_at TIMESTAMPTZ;

COMMENT ON COLUMN task.tasks.reminder_sent_at IS 'Set by the River sweep when a due-soon reminder notification has been sent (tenant-timezone-aware "due today" window); prevents duplicate reminders across sweep runs.';
COMMENT ON COLUMN task.tasks.overdue_notified_at IS 'Set by the River sweep when an overdue notification has been sent; prevents duplicate overdue alerts across sweep runs.';

-- +goose Down
ALTER TABLE task.tasks
    DROP COLUMN IF EXISTS reminder_sent_at,
    DROP COLUMN IF EXISTS overdue_notified_at;

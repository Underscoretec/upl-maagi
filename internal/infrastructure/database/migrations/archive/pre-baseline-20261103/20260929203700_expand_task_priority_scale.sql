-- +goose Up
-- Migration: Expand task.tasks priority scale from {normal, urgent} to
--            {low, medium, high, critical}.
-- Purpose:   The two-value scale was too coarse. Move to a four-level ordered
--            scale (default medium). Existing rows are remapped: normal→medium,
--            urgent→critical.
-- Date:      2026-09-29

-- Drop the old CHECK before rewriting values so the UPDATE can't violate it.
ALTER TABLE task.tasks DROP CONSTRAINT IF EXISTS chk_tasks_priority;

-- Remap existing values to the new scale.
UPDATE task.tasks SET priority = 'medium'   WHERE priority = 'normal';
UPDATE task.tasks SET priority = 'critical' WHERE priority = 'urgent';

-- New default for future inserts that omit priority.
ALTER TABLE task.tasks ALTER COLUMN priority SET DEFAULT 'medium';

-- Re-add the CHECK for the new scale (column stays VARCHAR(10); all values fit).
ALTER TABLE task.tasks
    ADD CONSTRAINT chk_tasks_priority CHECK (priority IN ('low', 'medium', 'high', 'critical'));

-- +goose Down
-- Reverse: collapse back to the two-value scale (low→normal, medium→normal,
-- high→urgent, critical→urgent) so the old CHECK holds.
ALTER TABLE task.tasks DROP CONSTRAINT IF EXISTS chk_tasks_priority;

UPDATE task.tasks SET priority = 'normal' WHERE priority IN ('low', 'medium');
UPDATE task.tasks SET priority = 'urgent' WHERE priority IN ('high', 'critical');

ALTER TABLE task.tasks ALTER COLUMN priority SET DEFAULT 'normal';

ALTER TABLE task.tasks
    ADD CONSTRAINT chk_tasks_priority CHECK (priority IN ('urgent', 'normal'));

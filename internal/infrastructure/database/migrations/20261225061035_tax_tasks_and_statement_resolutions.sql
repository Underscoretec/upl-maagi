-- Migration: tax tasks, resolved statement differences and the owner note on a tax file (property tax redesign P0.5a).
-- Purpose:
--   * Tasks opened and closed by a module (a "source"), not by the person working on them: task.tasks gets
--     `source` (the module, `tax`), `source_key` (what the task is about, for example
--     `statement_file_missing:<statement id>`) and `source_params` (the values the screens word the task with).
--     One open task per source and key: a unique index on the tasks not done or cancelled.
--   * `time_spent_minutes`: the time an agent spent on a task (optional), for the expanded tax service report.
--   * Category `tax`.
--   * A DGI account statement row's difference is resolved with an outcome and a note, kept on the row.
--   * A tax file carries a note for the owner (why a payment is late, what the agency is doing), shown with the
--     reasons the register derives.
-- Date: 2026-12-25
-- migration_role-runnable (ALTER TABLE on tables migration_role owns; no data change).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE task.tasks
    ADD COLUMN IF NOT EXISTS source varchar(30),
    ADD COLUMN IF NOT EXISTS source_key varchar(200),
    ADD COLUMN IF NOT EXISTS source_params jsonb NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS time_spent_minutes integer CHECK (time_spent_minutes IS NULL OR time_spent_minutes >= 0);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks DROP CONSTRAINT IF EXISTS chk_tasks_category;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks ADD CONSTRAINT chk_tasks_category CHECK (category IN
    ('maintenance', 'owner_decision', 'collection', 'move_in_out', 'dispute', 'rental', 'general', 'tax'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks DROP CONSTRAINT IF EXISTS chk_tasks_source_key;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks ADD CONSTRAINT chk_tasks_source_key CHECK ((source IS NULL) = (source_key IS NULL));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS uq_tasks_open_source_key ON task.tasks (tenant_id, source, source_key)
    WHERE source IS NOT NULL AND status NOT IN ('done', 'cancelled');
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN task.tasks.source IS 'The module that opens and closes the task (tax); NULL for a task people manage.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN task.tasks.source_key IS 'What a sourced task is about (kind:record id); one open task per tenant, source and key.';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN task.tasks.source_params IS 'Values the screens word a sourced task with (owner name, dates, amounts).';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN task.tasks.time_spent_minutes IS 'Time an agent spent on the task, optional.';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_rows
    ADD COLUMN IF NOT EXISTS resolution_outcome text CHECK (resolution_outcome IS NULL OR resolution_outcome IN
        ('dgi_corrected', 'receipt_given_to_office', 'maagi_corrected', 'other')),
    ADD COLUMN IF NOT EXISTS resolution_note text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS resolved_by uuid,
    ADD COLUMN IF NOT EXISTS resolved_at timestamptz;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers
    ADD COLUMN IF NOT EXISTS owner_note text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS owner_note_updated_by uuid,
    ADD COLUMN IF NOT EXISTS owner_note_updated_at timestamptz;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tax.annual_dossiers
    DROP COLUMN IF EXISTS owner_note_updated_at,
    DROP COLUMN IF EXISTS owner_note_updated_by,
    DROP COLUMN IF EXISTS owner_note;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE tax.dgi_account_statement_rows
    DROP COLUMN IF EXISTS resolved_at,
    DROP COLUMN IF EXISTS resolved_by,
    DROP COLUMN IF EXISTS resolution_note,
    DROP COLUMN IF EXISTS resolution_outcome;
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM task.tasks WHERE category = 'tax';
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS task.uq_tasks_open_source_key;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks DROP CONSTRAINT IF EXISTS chk_tasks_source_key;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks DROP CONSTRAINT IF EXISTS chk_tasks_category;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks ADD CONSTRAINT chk_tasks_category CHECK (category IN
    ('maintenance', 'owner_decision', 'collection', 'move_in_out', 'dispute', 'rental', 'general'));
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE task.tasks
    DROP COLUMN IF EXISTS time_spent_minutes,
    DROP COLUMN IF EXISTS source_params,
    DROP COLUMN IF EXISTS source_key,
    DROP COLUMN IF EXISTS source;
-- +goose StatementEnd

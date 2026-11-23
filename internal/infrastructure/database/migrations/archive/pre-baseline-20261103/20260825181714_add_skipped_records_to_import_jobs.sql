-- +goose Up
-- +goose StatementBegin
-- Migration: Add skipped_records counter to import_jobs.
-- Purpose: Imports previously tracked only successful + failed record counts, so a
--          row that was intentionally NOT created (an idempotent duplicate, or a
--          collision the policy resolved by skipping) had to be tallied as a
--          success. That made successful+failed exceed the rows actually persisted
--          (e.g. the KCRA invoice re-import reported 1411 successful / 141 failed
--          for a table holding 1335). This explicit counter lets skips be reported
--          as skips so the totals reconcile: successful (created) + skipped
--          (duplicates) + failed (real errors) = total.
-- Date: 2026-08-25

ALTER TABLE import_management.import_jobs
ADD COLUMN IF NOT EXISTS skipped_records INTEGER NOT NULL DEFAULT 0;

COMMENT ON COLUMN import_management.import_jobs.skipped_records IS 'Rows intentionally not created: idempotent duplicates or policy-resolved collisions (neither successes nor failures).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE import_management.import_jobs DROP COLUMN IF EXISTS skipped_records;
-- +goose StatementEnd

-- Migration: payment exception notes and resolution
-- Purpose: the Approvals and exceptions queue keeps, per item, a note and whether someone marked it
--   resolved or dismissed. The resolution records the item's amount at the time: when the amount
--   changes (an owner's debt grows, say), the item is open again. A note or a resolution can exist
--   without an assignee, so the assignee columns become optional.
-- Date: 2026-12-07
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.payment_exception_assignments
    ALTER COLUMN assignee_id DROP NOT NULL,
    ALTER COLUMN assigned_by DROP NOT NULL,
    ADD COLUMN IF NOT EXISTS note            text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS note_by         uuid,
    ADD COLUMN IF NOT EXISTS note_at         timestamptz,
    ADD COLUMN IF NOT EXISTS resolution      text,
    ADD COLUMN IF NOT EXISTS resolved_amount bigint,
    ADD COLUMN IF NOT EXISTS resolved_by     uuid,
    ADD COLUMN IF NOT EXISTS resolved_at     timestamptz;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_exception_assignments
    DROP CONSTRAINT IF EXISTS chk_payment_exception_resolution;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.payment_exception_assignments
    ADD CONSTRAINT chk_payment_exception_resolution CHECK (resolution IS NULL OR resolution IN ('resolved', 'dismissed'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE financial.payment_exception_assignments
    DROP CONSTRAINT IF EXISTS chk_payment_exception_resolution,
    DROP COLUMN IF EXISTS note,
    DROP COLUMN IF EXISTS note_by,
    DROP COLUMN IF EXISTS note_at,
    DROP COLUMN IF EXISTS resolution,
    DROP COLUMN IF EXISTS resolved_amount,
    DROP COLUMN IF EXISTS resolved_by,
    DROP COLUMN IF EXISTS resolved_at;
-- +goose StatementEnd

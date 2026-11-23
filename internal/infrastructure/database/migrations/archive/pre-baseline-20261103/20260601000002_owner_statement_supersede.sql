-- +goose Up
-- Migration: Add supersede-tracking columns to owner.owner_statements
-- Purpose: Support the statement supersede path when a reversed payment was
--          included in an issued owner statement (Wave 2.5 of async-clearance).
-- Date: 2026-06-01

-- Drop the existing CHECK constraint on status (named by Phase 9 migration)
-- and recreate it with 'superseded' added. We use StatementBegin/End instead
-- of DO $$ blocks (project convention: no DO $$ in Goose migrations).

ALTER TABLE owner.owner_statements DROP CONSTRAINT IF EXISTS chk_owner_statement_status;

ALTER TABLE owner.owner_statements
    ADD CONSTRAINT chk_owner_statement_status
    CHECK (status IN (
        'draft', 'pending_review', 'finalized', 'sent', 'discarded', 'reopened',
        'issued', 'viewed', 'paid', 'disputed', 'cancelled',
        'superseded'
    ));

-- Add the 5 supersede-tracking columns
ALTER TABLE owner.owner_statements
    ADD COLUMN IF NOT EXISTS revision_number            INTEGER     NOT NULL DEFAULT 1,
    ADD COLUMN IF NOT EXISTS supersedes_statement_id    UUID        NULL REFERENCES owner.owner_statements(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS superseded_by_statement_id UUID        NULL REFERENCES owner.owner_statements(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS superseded_at              TIMESTAMPTZ NULL,
    ADD COLUMN IF NOT EXISTS supersede_reason           TEXT        NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_owner_statements_supersedes
    ON owner.owner_statements(supersedes_statement_id)
    WHERE supersedes_statement_id IS NOT NULL;

COMMENT ON COLUMN owner.owner_statements.revision_number IS
    'Monotonically increasing revision number per (owner_id, period). Starts at 1; a superseded revision generates a new statement at N+1.';
COMMENT ON COLUMN owner.owner_statements.supersedes_statement_id IS
    'Back-link to the original statement that this revision supersedes (NULL for first version).';
COMMENT ON COLUMN owner.owner_statements.superseded_by_statement_id IS
    'Forward-link to the corrected revision that supersedes this statement (NULL while current).';
COMMENT ON COLUMN owner.owner_statements.superseded_at IS
    'Timestamp at which this statement was superseded (NULL while current).';
COMMENT ON COLUMN owner.owner_statements.supersede_reason IS
    'Human-readable reason for superseding this statement, e.g. payment_reversed.';

-- +goose Down
DROP INDEX IF EXISTS owner.idx_owner_statements_supersedes;

ALTER TABLE owner.owner_statements
    DROP COLUMN IF EXISTS supersede_reason,
    DROP COLUMN IF EXISTS superseded_at,
    DROP COLUMN IF EXISTS superseded_by_statement_id,
    DROP COLUMN IF EXISTS supersedes_statement_id,
    DROP COLUMN IF EXISTS revision_number;

-- Restore the constraint without 'superseded'
ALTER TABLE owner.owner_statements DROP CONSTRAINT IF EXISTS chk_owner_statement_status;

ALTER TABLE owner.owner_statements
    ADD CONSTRAINT chk_owner_statement_status
    CHECK (status IN (
        'draft', 'pending_review', 'finalized', 'sent', 'discarded', 'reopened',
        'issued', 'viewed', 'paid', 'disputed', 'cancelled'
    ));

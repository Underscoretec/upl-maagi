-- Migration: Extend owner_statements with Phase 9 lifecycle fields
-- Purpose: Adds columns for the draft → pending_review → finalized → sent
--          lifecycle plus snapshot + annotations + deferrals.
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

-- Widen or add the status CHECK constraint.
DO $$
DECLARE
    v_constraint_name TEXT;
BEGIN
    SELECT conname INTO v_constraint_name
    FROM pg_constraint
    WHERE conrelid = 'owner.owner_statements'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) ILIKE '%status%';
    IF v_constraint_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE owner.owner_statements DROP CONSTRAINT %I', v_constraint_name);
    END IF;
END $$;

ALTER TABLE owner.owner_statements
    ADD CONSTRAINT chk_owner_statement_status
    CHECK (status IN ('draft','pending_review','finalized','sent','discarded','reopened',
                      'issued','viewed','paid','disputed','cancelled'));

-- Lifecycle timestamp / actor columns
ALTER TABLE owner.owner_statements
    ADD COLUMN IF NOT EXISTS opened_for_review_at   TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS opened_for_review_by   UUID,
    ADD COLUMN IF NOT EXISTS finalized_at           TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS finalized_by           UUID,
    ADD COLUMN IF NOT EXISTS sent_at                TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS sent_by                UUID,
    ADD COLUMN IF NOT EXISTS discarded_at           TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS discarded_by           UUID,
    ADD COLUMN IF NOT EXISTS discarded_reason       TEXT,
    ADD COLUMN IF NOT EXISTS reopened_at            TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS reopened_by            UUID,
    ADD COLUMN IF NOT EXISTS reopened_reason        TEXT,
    ADD COLUMN IF NOT EXISTS snapshot_line_items    JSONB,
    ADD COLUMN IF NOT EXISTS line_item_annotations  JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN IF NOT EXISTS deferred_line_item_ids JSONB NOT NULL DEFAULT '{}'::jsonb;

CREATE INDEX IF NOT EXISTS idx_owner_statements_tenant_status
    ON owner.owner_statements (tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_owner_statements_finalized_at
    ON owner.owner_statements (tenant_id, finalized_at)
    WHERE finalized_at IS NOT NULL;

COMMENT ON COLUMN owner.owner_statements.snapshot_line_items IS
    'Immutable line-item snapshot taken at finalization. Preserves the statement exactly as issued even if the underlying ledger is later adjusted.';

COMMENT ON COLUMN owner.owner_statements.line_item_annotations IS
    'Map of ledger_entry_id → {note} for admin annotations visible on the issued PDF.';

COMMENT ON COLUMN owner.owner_statements.deferred_line_item_ids IS
    'Ledger entry IDs the admin deferred from this statement to the next period. Does not delete the entries — only controls presentation.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE owner.owner_statements
    DROP COLUMN IF EXISTS deferred_line_item_ids,
    DROP COLUMN IF EXISTS line_item_annotations,
    DROP COLUMN IF EXISTS snapshot_line_items,
    DROP COLUMN IF EXISTS reopened_reason,
    DROP COLUMN IF EXISTS reopened_by,
    DROP COLUMN IF EXISTS reopened_at,
    DROP COLUMN IF EXISTS discarded_reason,
    DROP COLUMN IF EXISTS discarded_by,
    DROP COLUMN IF EXISTS discarded_at,
    DROP COLUMN IF EXISTS sent_by,
    DROP COLUMN IF EXISTS sent_at,
    DROP COLUMN IF EXISTS finalized_by,
    DROP COLUMN IF EXISTS finalized_at,
    DROP COLUMN IF EXISTS opened_for_review_by,
    DROP COLUMN IF EXISTS opened_for_review_at;

ALTER TABLE owner.owner_statements DROP CONSTRAINT IF EXISTS chk_owner_statement_status;

-- +goose StatementEnd

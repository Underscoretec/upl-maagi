-- +goose Up
-- Migration: Add Occurrence Type Field
-- Purpose: Differentiate between one-time and recurring calendar events/schedules
-- Date: 2025-11-24
-- Reference: ADR-004 in docs/implementation/agency/settings/ARCHITECTURE_DECISIONS.md

-- ============================================================================
-- Step 1: Add occurrence_type column to tenant_schedules
-- ============================================================================

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD COLUMN IF NOT EXISTS occurrence_type VARCHAR(20) DEFAULT 'recurring';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN messaging.tenant_schedules.occurrence_type IS 'Determines if this is a one-time event or recurring schedule. Values: one_time, recurring';
-- +goose StatementEnd

-- ============================================================================
-- Step 2: Add CHECK constraint to enforce valid values
-- ============================================================================

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ADD CONSTRAINT chk_tenant_schedules_occurrence_type
CHECK (occurrence_type IN ('one_time', 'recurring'));
-- +goose StatementEnd

-- ============================================================================
-- Step 3: Backfill existing records as 'recurring'
-- ============================================================================

-- +goose StatementBegin
UPDATE messaging.tenant_schedules
SET occurrence_type = 'recurring'
WHERE occurrence_type IS NULL;
-- +goose StatementEnd

-- ============================================================================
-- Step 4: Make column NOT NULL after backfill
-- ============================================================================

-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
ALTER COLUMN occurrence_type SET NOT NULL;
-- +goose StatementEnd

-- ============================================================================
-- Step 5: Create index for occurrence_type queries
-- ============================================================================

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_occurrence_type
ON messaging.tenant_schedules(occurrence_type)
WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_tenant_schedules_one_time_events
ON messaging.tenant_schedules(tenant_id, event_start_time, event_end_time)
WHERE occurrence_type = 'one_time' AND deleted_at IS NULL;
-- +goose StatementEnd

-- ============================================================================
-- Step 6: Add validation logic comment
-- ============================================================================

-- +goose StatementBegin
COMMENT ON CONSTRAINT chk_tenant_schedules_occurrence_type ON messaging.tenant_schedules IS 'Ensures occurrence_type is either one_time or recurring. Recurring events require valid cron_expression and register with cron scheduler. One-time events use event_start_time and do not register with cron scheduler.';
-- +goose StatementEnd

-- ============================================================================
-- Validation
-- ============================================================================

-- Verify occurrence_type column was added
-- +goose StatementBegin
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM information_schema.columns
        WHERE table_schema = 'messaging'
        AND table_name = 'tenant_schedules'
        AND column_name = 'occurrence_type'
    ) THEN
        RAISE EXCEPTION 'occurrence_type column was not added successfully';
    END IF;
END $$;
-- +goose StatementEnd

-- Log migration completion
-- +goose StatementBegin
DO $$
BEGIN
    RAISE NOTICE 'Occurrence type migration completed successfully';
    RAISE NOTICE 'Added occurrence_type column with CHECK constraint';
    RAISE NOTICE 'Created 2 indexes for occurrence_type queries';
    RAISE NOTICE 'Backfilled existing records as recurring';
END $$;
-- +goose StatementEnd

-- +goose Down
-- Remove indexes
-- +goose StatementBegin
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_one_time_events;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS messaging.idx_tenant_schedules_occurrence_type;
-- +goose StatementEnd

-- Remove CHECK constraint
-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP CONSTRAINT IF EXISTS chk_tenant_schedules_occurrence_type;
-- +goose StatementEnd

-- Remove column
-- +goose StatementBegin
ALTER TABLE messaging.tenant_schedules
DROP COLUMN IF EXISTS occurrence_type;
-- +goose StatementEnd

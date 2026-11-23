-- +goose Up
-- +goose StatementBegin
-- Migration: Add requested_at column to maintenance_requests
-- Purpose: Fix missing requested_at column that domain entity expects
-- Date: 2025-09-12

-- Add requested_at column to maintenance_requests table
DO $$
BEGIN
    -- Add requested_at field
    IF NOT EXISTS (SELECT 1 FROM information_schema.columns
                   WHERE table_schema = 'maintenance'
                   AND table_name = 'maintenance_requests'
                   AND column_name = 'requested_at') THEN
        ALTER TABLE maintenance.maintenance_requests
        ADD COLUMN requested_at TIMESTAMP WITH TIME ZONE DEFAULT NOW();

        -- Populate requested_at with created_at for existing records
        UPDATE maintenance.maintenance_requests
        SET requested_at = created_at
        WHERE requested_at IS NULL;
    END IF;
END $$;

-- Add index for performance on requested_at (commonly used in queries)
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requested_at
ON maintenance.maintenance_requests(requested_at);

-- Add comment for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.requested_at IS 'Timestamp when the maintenance request was submitted (separate from created_at for domain logic)';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_requested_at;
ALTER TABLE maintenance.maintenance_requests DROP COLUMN IF EXISTS requested_at;
-- +goose StatementEnd

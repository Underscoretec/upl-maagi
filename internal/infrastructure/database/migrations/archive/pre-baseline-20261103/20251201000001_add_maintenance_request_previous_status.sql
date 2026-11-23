-- +goose Up
-- +goose StatementBegin

-- Migration: Add previous_status column to maintenance_requests
-- Purpose: Support on_hold/resume workflow by storing the status before going on hold
-- Date: 2025-12-01

-- Add previous_status column for on_hold resumption
ALTER TABLE maintenance.maintenance_requests
ADD COLUMN IF NOT EXISTS previous_status VARCHAR(50);

-- Add index for queries filtering by previous status
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_previous_status
ON maintenance.maintenance_requests(previous_status)
WHERE previous_status IS NOT NULL;

-- Add descriptive comment
COMMENT ON COLUMN maintenance.maintenance_requests.previous_status
IS 'Stores the status before going on_hold, used for resumption. NULL when not on hold.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove index
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_previous_status;

-- Remove column
ALTER TABLE maintenance.maintenance_requests
DROP COLUMN IF EXISTS previous_status;

-- +goose StatementEnd

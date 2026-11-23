-- +goose Up
-- +goose StatementBegin
-- Migration: Add created_by and updated_by columns to maintenance_requests table
-- Purpose: Fix database schema mismatch with Go struct AggregateRoot fields
-- Date: 2025-09-12

-- Add missing audit columns to maintenance_requests table
ALTER TABLE maintenance.maintenance_requests 
ADD COLUMN IF NOT EXISTS created_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

ALTER TABLE maintenance.maintenance_requests 
ADD COLUMN IF NOT EXISTS updated_by UUID NOT NULL DEFAULT '00000000-0000-0000-0000-000000000000';

-- Add comments for documentation
COMMENT ON COLUMN maintenance.maintenance_requests.created_by IS 'ID of user who created the maintenance request';
COMMENT ON COLUMN maintenance.maintenance_requests.updated_by IS 'ID of user who last updated the maintenance request';

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_created_by 
ON maintenance.maintenance_requests(created_by);

CREATE INDEX IF NOT EXISTS idx_maintenance_requests_updated_by 
ON maintenance.maintenance_requests(updated_by);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove indexes
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_updated_by;
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_created_by;

-- Remove columns
ALTER TABLE maintenance.maintenance_requests 
DROP COLUMN IF EXISTS updated_by;

ALTER TABLE maintenance.maintenance_requests 
DROP COLUMN IF EXISTS created_by;

-- +goose StatementEnd
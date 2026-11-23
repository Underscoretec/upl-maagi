-- +goose Up
-- +goose StatementBegin
-- Migration: Rename reported_by column to requestor_id in maintenance_requests table
-- Purpose: Fix column name mismatch between database and Go struct
-- Date: 2025-09-12

-- Rename column to match Go struct field name
ALTER TABLE maintenance.maintenance_requests 
RENAME COLUMN reported_by TO requestor_id;

-- Update comment to reflect the new name
COMMENT ON COLUMN maintenance.maintenance_requests.requestor_id IS 'ID of user who requested the maintenance (tenant, owner, manager, etc.)';

-- Drop old index and create new one with updated column name
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_reported_by;
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_requestor_id 
ON maintenance.maintenance_requests(requestor_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Reverse the changes
DROP INDEX IF EXISTS maintenance.idx_maintenance_requests_requestor_id;
CREATE INDEX IF NOT EXISTS idx_maintenance_requests_reported_by 
ON maintenance.maintenance_requests(reported_by);

-- Rename column back
ALTER TABLE maintenance.maintenance_requests 
RENAME COLUMN requestor_id TO reported_by;

-- Restore original comment
COMMENT ON COLUMN maintenance.maintenance_requests.reported_by IS 'ID of user who reported the maintenance issue';

-- +goose StatementEnd
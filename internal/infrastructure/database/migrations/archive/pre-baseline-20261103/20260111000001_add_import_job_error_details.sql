-- +goose Up
-- Migration: Add error_details column to import_jobs
-- Purpose: Store processing error samples for API visibility
-- Date: 2026-01-11

ALTER TABLE import_management.import_jobs
ADD COLUMN IF NOT EXISTS error_details JSONB;

COMMENT ON COLUMN import_management.import_jobs.error_details IS 'First N processing error messages for debugging';

-- +goose Down
ALTER TABLE import_management.import_jobs
DROP COLUMN IF EXISTS error_details;

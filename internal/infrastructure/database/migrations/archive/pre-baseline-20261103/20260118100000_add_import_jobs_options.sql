-- Migration: Add options column to import_jobs table
-- Purpose: Store import-specific options like tax_year for tax record imports
-- Date: 2026-01-18

-- +goose Up
ALTER TABLE import_management.import_jobs
ADD COLUMN IF NOT EXISTS options JSONB;

ALTER TABLE import_management.import_jobs
ADD COLUMN IF NOT EXISTS error_details JSONB;

-- Add comment
COMMENT ON COLUMN import_management.import_jobs.options IS 'Import-specific options (e.g., tax_year for tax imports)';
COMMENT ON COLUMN import_management.import_jobs.error_details IS 'First N processing errors for debugging';

-- +goose Down
ALTER TABLE import_management.import_jobs
DROP COLUMN IF EXISTS options;

ALTER TABLE import_management.import_jobs
DROP COLUMN IF EXISTS error_details;

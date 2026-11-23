-- +goose Up
-- +goose StatementBegin
-- Migration: Fix import_jobs schema
-- Purpose: Add updated_by column and update type constraint for prospects
-- Date: 2025-11-02

-- Add updated_by column
ALTER TABLE import_management.import_jobs
ADD COLUMN IF NOT EXISTS updated_by UUID REFERENCES user_management.users(id) ON DELETE SET NULL;

-- Create index for updated_by
CREATE INDEX IF NOT EXISTS idx_import_jobs_updated_by ON import_management.import_jobs(updated_by);

-- Drop old type constraint
ALTER TABLE import_management.import_jobs
DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

-- Add new type constraint with 'prospects' instead of 'leases'
ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects'));

-- Add comment
COMMENT ON COLUMN import_management.import_jobs.updated_by IS 'User who last updated the import job';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback changes
ALTER TABLE import_management.import_jobs
DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'leases'));

DROP INDEX IF EXISTS import_management.idx_import_jobs_updated_by;

ALTER TABLE import_management.import_jobs
DROP COLUMN IF EXISTS updated_by;
-- +goose StatementEnd

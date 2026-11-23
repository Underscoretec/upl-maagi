-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'renters' to import_jobs type check constraint
-- Purpose: Allow importing renters via the bulk import system
-- Date: 2025-12-20

-- Drop the existing constraint
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

-- Add updated constraint with 'renters' and 'leases' included
ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore original constraint without renters/leases
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects'));

-- +goose StatementEnd

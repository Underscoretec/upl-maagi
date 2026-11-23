-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'tax_records' to import_jobs type constraint
-- Purpose: Allow importing tax records from CSV files
-- Date: 2026-01-17

-- Drop the existing constraint
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

-- Add updated constraint with tax_records type
ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore previous constraint without tax_records
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units'));

-- +goose StatementEnd

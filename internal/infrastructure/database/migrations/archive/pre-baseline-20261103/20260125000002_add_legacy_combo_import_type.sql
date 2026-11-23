-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'legacy_combo' to import_jobs type constraint
-- Purpose: Allow importing legacy system data (owners, properties, units, renters, leases) from a single CSV file
-- Date: 2026-01-25

-- Drop the existing constraint
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

-- Add updated constraint with legacy_combo type
ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore previous constraint without legacy_combo
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records'));

-- +goose StatementEnd

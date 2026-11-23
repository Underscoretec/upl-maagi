-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'documents' to import_jobs type constraint
-- Purpose: Allow importing ZIP archives containing documents linked to entities via manifest.csv
-- Date: 2026-02-16

-- Drop the existing constraint
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

-- Add updated constraint with documents type
ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore previous constraint without documents
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo'));

-- +goose StatementEnd

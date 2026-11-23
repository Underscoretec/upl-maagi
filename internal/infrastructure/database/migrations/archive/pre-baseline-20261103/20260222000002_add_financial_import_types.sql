-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'renter_payments' and 'owner_disbursements' to import_jobs type constraint
-- Purpose: Allow importing historical renter payments and owner disbursements via CSV/ZIP
-- Date: 2026-02-22

-- Drop the existing constraint
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

-- Add updated constraint with financial import types
ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'owner_disbursements'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore previous constraint without financial import types
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents'));

-- +goose StatementEnd

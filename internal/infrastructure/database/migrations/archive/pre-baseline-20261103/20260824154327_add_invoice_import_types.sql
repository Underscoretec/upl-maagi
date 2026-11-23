-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'invoices', 'renter_payments_invoice', and 'expenses' to the
--            import_jobs type constraint.
-- Purpose: The invoice-first re-import path needs the standalone Invoices import
--          ('invoices') and the invoice-native payments importer
--          ('renter_payments_invoice'); both have registered processors and
--          domain validity but were rejected by the DB check constraint. 'expenses'
--          was likewise accepted by the domain but missing from the constraint.
-- Date: 2026-08-24

ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore the previous constraint (without the invoice/expense import types).
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'owner_disbursements'));

-- +goose StatementEnd

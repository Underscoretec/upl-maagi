-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'renter_opening_balances' to the import_jobs type constraint.
-- Purpose: The dedicated pre-window opening-balance import (positive balance →
--          opening-balance arrears invoice; negative → on-ledger renter credit)
--          has a registered processor + domain validity but was rejected by the DB
--          check constraint (chk_import_jobs_type). See
--          docs/proposals/agency/bulk-import/legacy-migration/opening-balance-semantics.md.
-- Date: 2026-10-10

ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices', 'renter_opening_balances'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore the previous constraint (without renter_opening_balances).
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices'));

-- +goose StatementEnd

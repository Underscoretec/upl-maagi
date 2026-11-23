-- +goose Up
-- +goose StatementBegin
-- Migration: Add 'owner_opening_balances' to the import_jobs type constraint.
-- Purpose: The dedicated pre-window owner opening-balance import (A2 "solde propriétaires" →
--          owner-account credit/debit) has a registered processor + domain validity + orchestrator
--          job-type mapping (PRs #1217/#1218), but import_jobs rows were still rejected by the DB
--          check constraint (chk_import_jobs_type), which never listed the type — the sibling
--          'renter_opening_balances' was added (20261010094346) but 'owner_opening_balances' was not.
--          Mirrors that migration. See
--          docs/proposals/agency/bulk-import/legacy-migration/owner-opening-balances-import.md.
-- Date: 2026-10-31

ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices', 'renter_opening_balances', 'owner_opening_balances'));

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Restore the previous constraint (without owner_opening_balances).
ALTER TABLE import_management.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;

ALTER TABLE import_management.import_jobs
ADD CONSTRAINT chk_import_jobs_type
CHECK (type IN ('owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding', 'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments', 'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices', 'renter_opening_balances'));

-- +goose StatementEnd

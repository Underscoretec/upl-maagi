-- Migration: import job types for review items and owner advances
-- Purpose: the statement-line import splits a legacy file into expenses,
--   payouts, review items (lines the rules can't place) and historical owner
--   advances (loans paid outside a statement and their paybacks). The last two
--   are new import job types.
-- Date: 2026-11-21
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE import.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE import.import_jobs ADD CONSTRAINT chk_import_jobs_type CHECK (type IN (
    'owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding',
    'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments',
    'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices',
    'renter_opening_balances', 'owner_opening_balances', 'review_items', 'owner_advances'));
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE import.import_jobs DROP CONSTRAINT IF EXISTS chk_import_jobs_type;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE import.import_jobs ADD CONSTRAINT chk_import_jobs_type CHECK (type IN (
    'owners', 'properties', 'prospects', 'renters', 'leases', 'lease_onboarding',
    'properties_with_units', 'tax_records', 'legacy_combo', 'documents', 'renter_payments',
    'renter_payments_invoice', 'owner_disbursements', 'expenses', 'invoices',
    'renter_opening_balances', 'owner_opening_balances'));
-- +goose StatementEnd

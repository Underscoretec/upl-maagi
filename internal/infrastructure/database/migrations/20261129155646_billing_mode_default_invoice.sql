-- Migration: new leases and renter accounts default to invoice billing
-- Purpose: schedule billing (rental.rent_payments) is being retired; every lease
--   is created invoice-mode (LeaseService.CreateLease). The column defaults
--   follow, so no row can land in schedule mode by omission. Existing rows are
--   not changed.
-- Date: 2026-11-29
-- Idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE rental.leases ALTER COLUMN billing_mode SET DEFAULT 'invoice';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.renter_accounts ALTER COLUMN billing_mode SET DEFAULT 'invoice';
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN rental.leases.billing_mode IS 'Ledger-feeder mode for this lease. invoice (rent notices feed the ledger) for every lease created since 2026-11-29; schedule only on legacy leases (rental.rent_payments, being retired).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE rental.leases ALTER COLUMN billing_mode SET DEFAULT 'schedule';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.renter_accounts ALTER COLUMN billing_mode SET DEFAULT 'schedule';
-- +goose StatementEnd

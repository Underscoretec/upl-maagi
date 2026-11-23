-- Migration: Widen financial.ledger_entries.agency_bucket to include 'renter_credit'
-- Purpose: Renter-credit lifecycle — renter credits become a 5th on-ledger agency
--   bucket (mirror of deposit_liability), so credit creation/consumption posts a
--   self-balancing leg and the trust identity closes on the ledger alone. The
--   per-client detail stays in financial.renter_credit_entries. See
--   docs/proposals/agency/ledger/renter-credit-lifecycle.md.
-- Date: 2026-10-09

-- +goose Up
ALTER TABLE financial.ledger_entries
    DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;

ALTER TABLE financial.ledger_entries
    ADD CONSTRAINT chk_ledger_entries_agency_bucket
    CHECK (agency_bucket IS NULL OR agency_bucket IN ('cash', 'commission', 'deposit_liability', 'other', 'renter_credit'));

COMMENT ON COLUMN financial.ledger_entries.agency_bucket IS
    'Model B M2: sub-account of the single per-tenant agency account this leg affects (cash/commission/deposit_liability/other/renter_credit); NULL for non-agency legs.';

-- +goose Down
ALTER TABLE financial.ledger_entries
    DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;

-- Restore the pre-renter_credit four-bucket constraint.
ALTER TABLE financial.ledger_entries
    ADD CONSTRAINT chk_ledger_entries_agency_bucket
    CHECK (agency_bucket IS NULL OR agency_bucket IN ('cash', 'commission', 'deposit_liability', 'other'));

COMMENT ON COLUMN financial.ledger_entries.agency_bucket IS
    'Model B M2: sub-account of the single per-tenant agency account this leg affects (cash/commission/deposit_liability/other); NULL for non-agency legs.';

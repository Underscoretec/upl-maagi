-- Migration: Add agency_bucket to financial.ledger_entries
-- Purpose: Model B M2 — move the agency sub-account classification (formerly the
--   per-row AgencyAccountKind) onto the ledger entry, so a tenant has ONE agency
--   account whose per-bucket balances are projections over its legs. The column
--   is set only on agency legs; NULL elsewhere.
-- Date: 2026-10-08

-- +goose Up
ALTER TABLE financial.ledger_entries
    ADD COLUMN IF NOT EXISTS agency_bucket VARCHAR(32);

-- Only the four recognised buckets; non-agency legs stay NULL.
ALTER TABLE financial.ledger_entries
    ADD CONSTRAINT chk_ledger_entries_agency_bucket
    CHECK (agency_bucket IS NULL OR agency_bucket IN ('cash', 'commission', 'deposit_liability', 'other'));

-- Partial index supports the per-bucket balance projection
-- (SUM over account_id + agency_bucket, tenant-scoped).
CREATE INDEX IF NOT EXISTS idx_ledger_entries_agency_bucket
    ON financial.ledger_entries (tenant_id, account_id, agency_bucket)
    WHERE agency_bucket IS NOT NULL;

COMMENT ON COLUMN financial.ledger_entries.agency_bucket IS
    'Model B M2: sub-account of the single per-tenant agency account this leg affects (cash/commission/deposit_liability/other); NULL for non-agency legs.';

-- +goose Down
DROP INDEX IF EXISTS financial.idx_ledger_entries_agency_bucket;

ALTER TABLE financial.ledger_entries
    DROP CONSTRAINT IF EXISTS chk_ledger_entries_agency_bucket;

ALTER TABLE financial.ledger_entries
    DROP COLUMN IF EXISTS agency_bucket;

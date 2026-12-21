-- Migration: owner_bucket dimension on ledger legs (owner tax reserve, increment P0.3 step 2)
-- Purpose: money set aside for an owner's property tax stays in the agency client account and is
--   ring-fenced in the ledger (docs/proposals/owner/tax/property-tax-management-redesign.md 4.3).
--   An owner leg may carry owner_bucket = 'tax_reserve', the owner-side twin of agency_bucket.
--   A set-aside posts two owner legs in one transaction (category owner_tax_reserve): one that
--   leaves the owner's available funds (no bucket) and one that enters the reserve
--   (owner_bucket = 'tax_reserve'). A release posts the mirror (owner_tax_reserve_release).
--   The pair nets to zero, so the owner's total balance and financial.owner_accounts.balance are
--   unchanged; the reserve is the sum of the bucketed legs and has no stored balance.
-- Date: 2026-12-19
-- Additive, idempotent, migration_role-runnable.

-- +goose Up
-- +goose StatementBegin
ALTER TABLE financial.ledger_entries ADD COLUMN IF NOT EXISTS owner_bucket varchar(32);
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_entries_owner_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries ADD CONSTRAINT chk_ledger_entries_owner_bucket CHECK (
    owner_bucket IS NULL OR (owner_bucket IN ('tax_reserve') AND account_type = 'owner'));
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_ledger_entries_owner_bucket
    ON financial.ledger_entries (tenant_id, account_id, owner_bucket) WHERE owner_bucket IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
COMMENT ON COLUMN financial.ledger_entries.owner_bucket IS 'Sub-account of the owner this leg belongs to: tax_reserve (money ring-fenced for the owner''s property tax); NULL for the owner''s available funds and for non-owner legs.';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS financial.idx_ledger_entries_owner_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_entries_owner_bucket;
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE financial.ledger_entries DROP COLUMN IF EXISTS owner_bucket;
-- +goose StatementEnd

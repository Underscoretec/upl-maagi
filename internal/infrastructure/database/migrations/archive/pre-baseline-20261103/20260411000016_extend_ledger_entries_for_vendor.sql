-- Migration: Extend financial.ledger_entries for vendor account postings
-- Purpose: Phase 2 of the expense module needs to post ledger entries to
--          financial.vendor_accounts. This migration widens the existing
--          account_type CHECK to allow 'vendor' and adds indexes for the
--          new source_type values (expense_accrual, expense_payment, expense_void).
-- Date: 2026-04-11

-- +goose Up
-- +goose StatementBegin

-- 1. Widen account_type CHECK
--    The existing constraint is named 'chk_ledger_account_type' (verified via
--    pg_constraint query against the live database before writing this migration).
DO $$
DECLARE
    v_constraint_name TEXT;
BEGIN
    SELECT conname INTO v_constraint_name
    FROM pg_constraint
    WHERE conrelid = 'financial.ledger_entries'::regclass
      AND contype = 'c'
      AND pg_get_constraintdef(oid) ILIKE '%account_type%'
    LIMIT 1;

    IF v_constraint_name IS NOT NULL THEN
        EXECUTE format('ALTER TABLE financial.ledger_entries DROP CONSTRAINT %I', v_constraint_name);
    END IF;
END $$;

ALTER TABLE financial.ledger_entries
    ADD CONSTRAINT chk_ledger_account_type
    CHECK (account_type IN ('renter', 'owner', 'agency', 'vendor'));

-- 2. Source-type filter indexes for expense query paths
CREATE INDEX IF NOT EXISTS idx_ledger_entries_expense_accrual
    ON financial.ledger_entries (tenant_id, source_id)
    WHERE source_type = 'expense_accrual';

CREATE INDEX IF NOT EXISTS idx_ledger_entries_expense_payment
    ON financial.ledger_entries (tenant_id, source_id)
    WHERE source_type = 'expense_payment';

CREATE INDEX IF NOT EXISTS idx_ledger_entries_expense_void
    ON financial.ledger_entries (tenant_id, source_id)
    WHERE source_type = 'expense_void';

-- 3. Composite index for fast balanced-transaction lookups
--    (idx_ledger_entries_transaction already exists on transaction_id alone;
--     this adds tenant_id prefix for multi-tenant query plans)
CREATE INDEX IF NOT EXISTS idx_ledger_entries_tenant_transaction
    ON financial.ledger_entries (tenant_id, transaction_id);

-- 4. Composite for vendor-account ledger lookups
CREATE INDEX IF NOT EXISTS idx_ledger_entries_vendor_account
    ON financial.ledger_entries (tenant_id, account_id)
    WHERE account_type = 'vendor';

COMMENT ON CONSTRAINT chk_ledger_account_type ON financial.ledger_entries IS
    'Allowed ledger account types. Widened in Phase 2 expense module to include vendor.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS financial.idx_ledger_entries_vendor_account;
DROP INDEX IF EXISTS financial.idx_ledger_entries_tenant_transaction;
DROP INDEX IF EXISTS financial.idx_ledger_entries_expense_void;
DROP INDEX IF EXISTS financial.idx_ledger_entries_expense_payment;
DROP INDEX IF EXISTS financial.idx_ledger_entries_expense_accrual;

-- Revert account_type CHECK to the 3-value whitelist.
-- Note: does NOT delete any existing vendor-type rows — manual cleanup required
-- if the rollback needs to remove them before this constraint will accept.
ALTER TABLE financial.ledger_entries DROP CONSTRAINT IF EXISTS chk_ledger_account_type;
ALTER TABLE financial.ledger_entries
    ADD CONSTRAINT chk_ledger_account_type
    CHECK (account_type IN ('renter', 'owner', 'agency'));

-- +goose StatementEnd

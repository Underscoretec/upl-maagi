-- Migration: Add kind column to financial.agency_accounts
-- Purpose: P5 — track multiple agency account rows per tenant: one for
--          commission revenue (existing rows) and one for operational cash
--          (new row introduced by this migration). The cash account is the
--          debit leg for every owner payout, giving the agency a clear view
--          of its liquid cash position separate from accrued commission income.
--
-- Decision D3: one cash account per tenant (not per bank account).
--
-- Changes:
--   1. ADD COLUMN kind VARCHAR(32) NOT NULL DEFAULT 'commission_revenue'
--      Existing rows are silently backfilled to 'commission_revenue' by the
--      default — no data transformation required.
--   2. DROP the old UNIQUE(tenant_id) constraint (would block the second row).
--   3. ADD UNIQUE(tenant_id, kind) — each tenant can have exactly one row per kind.
--   4. ADD CHECK(kind IN ('commission_revenue','cash')) — reject unknown values.
--   5. INSERT a kind='cash' row for every tenant that does not have one yet.
--      Idempotent: WHERE NOT EXISTS guard — re-running is a no-op.
-- Date: 2026-05-17

-- +goose Up
-- +goose StatementBegin

-- Step 1: add the kind column (default backfills all existing rows to 'commission_revenue')
ALTER TABLE financial.agency_accounts
ADD COLUMN IF NOT EXISTS kind VARCHAR(32) NOT NULL DEFAULT 'commission_revenue';

-- Step 2: drop the old single-row-per-tenant unique constraint
ALTER TABLE financial.agency_accounts
DROP CONSTRAINT IF EXISTS uq_agency_account_tenant;

-- Step 3: add the new per-kind unique constraint
ALTER TABLE financial.agency_accounts
ADD CONSTRAINT uq_agency_account_tenant_kind UNIQUE (tenant_id, kind);

-- Step 4: restrict allowed kind values
ALTER TABLE financial.agency_accounts
ADD CONSTRAINT chk_agency_account_kind CHECK (kind IN ('commission_revenue', 'cash'));

-- Step 5: insert a cash row for each tenant that already has a
--         commission_revenue row but no cash row.  Uses the existing
--         commission_revenue row as the template for tenant_id, currency,
--         fiscal_year_start, created_by, and version.
INSERT INTO financial.agency_accounts (
    id,
    tenant_id,
    name,
    status,
    balance,
    currency,
    fiscal_year_start,
    kind,
    opened_at,
    notes,
    metadata,
    created_at,
    updated_at,
    created_by,
    version
)
SELECT
    gen_random_uuid(),
    cr.tenant_id,
    'Agency Cash Account',
    'active',
    jsonb_build_object('amount', 0, 'currency', cr.currency),
    cr.currency,
    cr.fiscal_year_start,
    'cash',
    NOW(),
    NULL,
    '{}'::jsonb,
    NOW(),
    NOW(),
    cr.created_by,
    1
FROM financial.agency_accounts cr
WHERE cr.kind = 'commission_revenue'
  AND NOT EXISTS (
      SELECT 1
      FROM financial.agency_accounts cash_row
      WHERE cash_row.tenant_id = cr.tenant_id
        AND cash_row.kind = 'cash'
  );

-- Step 6: add a helpful index on the new column
CREATE INDEX IF NOT EXISTS idx_agency_accounts_kind ON financial.agency_accounts(kind);

COMMENT ON COLUMN financial.agency_accounts.kind IS
    'Account kind: commission_revenue (accrued commission income) or cash (liquid funds used for owner payouts)';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Remove cash rows first (they were created by the Up migration)
DELETE FROM financial.agency_accounts WHERE kind = 'cash';

-- Drop index
DROP INDEX IF EXISTS financial.idx_agency_accounts_kind;

-- Drop constraints added in Up
ALTER TABLE financial.agency_accounts
DROP CONSTRAINT IF EXISTS chk_agency_account_kind;

ALTER TABLE financial.agency_accounts
DROP CONSTRAINT IF EXISTS uq_agency_account_tenant_kind;

-- Restore the original single-row-per-tenant constraint
ALTER TABLE financial.agency_accounts
ADD CONSTRAINT uq_agency_account_tenant UNIQUE (tenant_id);

-- Drop the kind column
ALTER TABLE financial.agency_accounts
DROP COLUMN IF EXISTS kind;

-- +goose StatementEnd

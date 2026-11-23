-- +goose Up
-- +goose StatementBegin
-- Migration: Add the deposit_liability agency account kind (Model B 2a)
-- Purpose:  A third agency account kind that holds agency-held renter security
--           deposits as a trust liability — kept separate from commission
--           revenue and the agency's own cash so the trust balance-sheet
--           identity holds. Mirrors 20260517000001 (which added 'cash').
-- Steps:
--   1. Replace the kind CHECK to allow 'deposit_liability'.
--   2. Provision one deposit_liability row per tenant that has a
--      commission_revenue row but no deposit_liability row yet (template from
--      the commission_revenue row). UNIQUE(tenant_id, kind) is preserved.
-- Date: 2026-10-07

ALTER TABLE financial.agency_accounts
    DROP CONSTRAINT IF EXISTS chk_agency_account_kind;

ALTER TABLE financial.agency_accounts
    ADD CONSTRAINT chk_agency_account_kind
    CHECK (kind IN ('commission_revenue', 'cash', 'deposit_liability'));

INSERT INTO financial.agency_accounts (
    id, tenant_id, name, status, balance, currency, fiscal_year_start,
    kind, opened_at, notes, metadata, created_at, updated_at, created_by, version
)
SELECT
    gen_random_uuid(),
    cr.tenant_id,
    'Agency Deposit Liability Account',
    'active',
    jsonb_build_object('amount', 0, 'currency', cr.currency),
    cr.currency,
    cr.fiscal_year_start,
    'deposit_liability',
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
      SELECT 1 FROM financial.agency_accounts dl
      WHERE dl.tenant_id = cr.tenant_id
        AND dl.kind = 'deposit_liability'
  );

COMMENT ON COLUMN financial.agency_accounts.kind IS
    'Account kind: commission_revenue (accrued commission income), cash (liquid funds for owner payouts), or deposit_liability (agency-held renter security deposits, a trust liability)';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM financial.agency_accounts WHERE kind = 'deposit_liability';

ALTER TABLE financial.agency_accounts
    DROP CONSTRAINT IF EXISTS chk_agency_account_kind;

ALTER TABLE financial.agency_accounts
    ADD CONSTRAINT chk_agency_account_kind
    CHECK (kind IN ('commission_revenue', 'cash'));
-- +goose StatementEnd

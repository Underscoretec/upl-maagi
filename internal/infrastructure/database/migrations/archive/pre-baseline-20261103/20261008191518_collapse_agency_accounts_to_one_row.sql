-- Migration: Collapse the three per-kind agency_accounts rows to one per tenant
-- Purpose: Model B M2 — a tenant now has a single agency account; cash and
--   deposit_liability are buckets on the ledger legs (agency_bucket), not
--   separate rows. This is balance-neutral: per-bucket balances are projected
--   from the bucket-tagged legs (SUM(balanceDelta) GROUP BY agency_bucket),
--   which reproduces the former per-kind agency_accounts.balance exactly
--   (verified on KCRA: cash/commission/deposit diff = 0).
-- Date: 2026-10-08
--
-- Runs as the migration role (RLS-bypassing, like the existing cross-tenant
-- backfills); ledger_entries.account_id is polymorphic (no FK to
-- agency_accounts), so repointing + deleting rows does not violate a constraint.

-- +goose Up

-- 1. Tag every historical agency leg with its bucket, derived from the account's
--    kind. New legs are already stamped by the projector/posters.
UPDATE financial.ledger_entries le
SET agency_bucket = CASE aa.kind
        WHEN 'cash' THEN 'cash'
        WHEN 'deposit_liability' THEN 'deposit_liability'
        ELSE 'commission'
    END
FROM financial.agency_accounts aa
WHERE le.account_id = aa.id
  AND le.account_type = 'agency'
  AND le.agency_bucket IS NULL;

-- 2. Repoint all agency legs onto the tenant's canonical (commission_revenue)
--    row. The bucket (step 1) now carries the cash/commission/deposit meaning.
UPDATE financial.ledger_entries le
SET account_id = canon.id
FROM financial.agency_accounts src
JOIN financial.agency_accounts canon
    ON canon.tenant_id = src.tenant_id
   AND canon.kind = 'commission_revenue'
WHERE le.account_id = src.id
  AND le.account_type = 'agency'
  AND src.kind <> 'commission_revenue';

-- 3. Delete the now-unreferenced non-canonical agency rows (cash,
--    deposit_liability). Their balances live on as the cash / deposit_liability
--    buckets, projected from the repointed legs.
DELETE FROM financial.agency_accounts
WHERE kind <> 'commission_revenue';

-- +goose Down
-- Irreversible: the per-kind rows and their scalar balances are not
-- reconstructable from the collapsed form (the balances are now projections over
-- bucket-tagged legs). Down recreates empty cash + deposit_liability rows per
-- tenant so the pre-migration row shape exists again; the agency_bucket tags on
-- legs are left in place (harmless) and balances are not restored.
INSERT INTO financial.agency_accounts
    (id, tenant_id, name, status, kind, balance, currency, fiscal_year_start, opened_at,
     created_at, updated_at, created_by, updated_by, version)
SELECT gen_random_uuid(), canon.tenant_id, 'Agency Cash Account', 'active', 'cash',
       jsonb_build_object('amount', 0, 'currency', canon.currency), canon.currency, 1, now(),
       now(), now(), canon.created_by, canon.updated_by, 1
FROM financial.agency_accounts canon
WHERE canon.kind = 'commission_revenue'
ON CONFLICT (tenant_id, kind) DO NOTHING;

INSERT INTO financial.agency_accounts
    (id, tenant_id, name, status, kind, balance, currency, fiscal_year_start, opened_at,
     created_at, updated_at, created_by, updated_by, version)
SELECT gen_random_uuid(), canon.tenant_id, 'Agency Deposit Liability Account', 'active', 'deposit_liability',
       jsonb_build_object('amount', 0, 'currency', canon.currency), canon.currency, 1, now(),
       now(), now(), canon.created_by, canon.updated_by, 1
FROM financial.agency_accounts canon
WHERE canon.kind = 'commission_revenue'
ON CONFLICT (tenant_id, kind) DO NOTHING;

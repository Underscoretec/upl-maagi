-- Migration: Backfill tenant.organizations.settings.regulatory_profile
-- Purpose: Production hotfix surfaced by bug #473 — every tenant created
--          before the payment-method catalog shipped has an empty
--          settings.regulatory_profile, which makes the catalog return
--          only universal payment methods (cash, bank_transfer,
--          bank_deposit, check, card, other = 6 items) instead of the
--          full 10 including regional mobile-money methods.
--
--          Strategy:
--            1. For tenants whose company_info.address.country matches a
--               row in tenant.regulatory_profiles.countries[], set the
--               profile's `region` value (e.g. 'west_africa').
--            2. For tenants whose country doesn't match any profile OR is
--               empty, default to 'west_africa' — current MAAGI customer
--               base is overwhelmingly West Africa; an admin can override
--               via the existing /api/v1/system-admin/regulatory-profiles
--               endpoint if a tenant turns out to be elsewhere.
--          Idempotent: only updates rows where settings->>'regulatory_profile'
--          IS NULL or empty string. Re-running is a no-op for already-set
--          tenants.
-- Date: 2026-05-14

-- +goose Up
-- +goose StatementBegin

-- Step 1: country-driven assignment for tenants with a known country.
UPDATE tenant.organizations o
SET    settings = jsonb_set(
                      COALESCE(o.settings, '{}'::jsonb),
                      '{regulatory_profile}',
                      to_jsonb(rp.region)
                  )
FROM   tenant.regulatory_profiles rp
WHERE  rp.is_active = true
  AND  o.company_info->'address'->>'country' = ANY(rp.countries)
  AND  COALESCE(o.settings->>'regulatory_profile', '') = '';

-- Step 2: fallback to 'west_africa' for tenants still without a profile
-- (unknown country, or no country set at all). Matches the platform's
-- current customer base.
UPDATE tenant.organizations
SET    settings = jsonb_set(
                      COALESCE(settings, '{}'::jsonb),
                      '{regulatory_profile}',
                      to_jsonb('west_africa'::text)
                  )
WHERE  COALESCE(settings->>'regulatory_profile', '') = '';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Note: Down is intentionally a no-op. Removing regulatory_profile from
-- existing tenants would re-introduce the bug we're fixing. To roll back
-- the migration logically, set regulatory_profile to '' on the affected
-- tenants manually via psql.
SELECT 1;
-- +goose StatementEnd

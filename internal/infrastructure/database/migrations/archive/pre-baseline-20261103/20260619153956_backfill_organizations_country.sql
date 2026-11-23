-- +goose Up
-- +goose StatementBegin
-- Migration: Backfill tenant.organizations.country from company_info.address.country
-- Purpose: PR-3 of the customizations framework MVP. Populates the country
--          column added in Phase 1 (migration 20260619063748) using best-effort
--          heuristics on existing data. Tenants whose country can be
--          DEDUCED safely from address.country text get the matching ISO
--          code; ambiguous tenants stay NULL — they'll be backfilled
--          manually via the Settings UI when a country picker lands.
--
-- Mapping strategy: conservative. The customizations framework's
-- CountryPackReader returns "no L1 contribution" cleanly when country is
-- NULL, so leaving a tenant NULL is BETTER than guessing wrong (which
-- would incorrectly pull pack defaults for the wrong jurisdiction).
--
-- Currently mapped:
--   Côte d'Ivoire / Cote d'Ivoire / Ivory Coast / CI / CIV → CI
--
-- NOT mapped (left NULL):
--   - Tenants with no address.country populated
--   - Country names other than CI variants (until packs for those
--     countries are seeded by subsequent migrations)
--
-- Down: clear all backfilled values. Manual edits via the API or future
-- Settings UI are NOT preserved by Down — operators who explicitly set
-- country after this ran would lose their selection on a rollback. The
-- rollback is meant for emergency revert during PR-3's rollout window,
-- not for routine operations.
-- Date: 2026-06-19
-- Proposal: docs/proposals/customizations/01-framework-proposal.md
--           §"Migration & backward compatibility"

UPDATE tenant.organizations
SET country = 'CI'
WHERE country IS NULL
  AND LOWER(TRIM(company_info -> 'address' ->> 'country')) IN (
        'côte d''ivoire',
        'cote d''ivoire',
        'ivory coast',
        'ci',
        'civ'
      );

-- Record how many rows we touched for the operator's runbook. This NOTICE
-- shows up in podman/docker logs when the migration runs.
DO $$
DECLARE
    ci_count INT;
    null_count INT;
BEGIN
    SELECT count(*) INTO ci_count FROM tenant.organizations WHERE country = 'CI';
    SELECT count(*) INTO null_count FROM tenant.organizations WHERE country IS NULL;
    RAISE NOTICE 'organizations.country backfill: % rows now CI; % rows still NULL (manual backfill needed)', ci_count, null_count;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Clear only the CI backfill from THIS migration. Rows manually set to
-- other countries (e.g. by an operator via the API after this migration
-- ran) are preserved by checking that country = 'CI'. This is a
-- best-effort revert — a true rollback of this migration plus subsequent
-- operator edits cannot be reconstructed without an audit log.
UPDATE tenant.organizations
SET country = NULL
WHERE country = 'CI';
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Migration: Rename country-specific regulatory profile IDs to match the
--            framework's pack-ID convention.
-- Purpose:   Enforces the convention established by
--            docs/proposals/customizations/02-country-adaptive-forms.md
--            §"Pack ID convention": country packs use the bare country
--            slug (`cote_d_ivoire`, `france`, `senegal`, `ghana`, `us`);
--            only regional / fallback packs keep the `_default` suffix
--            (`west_africa_default`, `north_america_default`).
--
--            Two shipped rows need renaming:
--              - `ivory_coast`     → `cote_d_ivoire`  (country name + convention)
--              - `france_default`  → `france`         (convention)
--
--            Regional packs (`west_africa_default`, `north_america_default`)
--            are UNCHANGED — their `_default` suffix carries semantic
--            meaning ("fallback when nothing more specific applies").
--
-- Safety:    Verified before writing this migration:
--              - No tenant's `settings.regulatory_profile` JSONB field
--                references `ivory_coast` or `france_default` directly
--                (all 58 tenants reference `west_africa` — the region
--                name, set by onboarding_service from profile.Region).
--                No JSONB updates are required.
--              - No foreign keys reference tenant.regulatory_profiles.id
--                (the tenant setting is a plain string inside JSONB, not
--                a FK).
--              - Historical seed migrations that INSERTed these IDs
--                remain valid — this migration is a one-shot rename
--                that runs after those.
--
--            Race window: between the two UPDATE statements below, the
--            regulatory_profiles table is in an intermediate state. Both
--            statements are wrapped in the same migration transaction
--            (Goose default), so concurrent CountryPackReader lookups
--            either see the old or new state, never a split.
--
-- Date:      2026-07-03
-- Proposal:  docs/proposals/customizations/02-country-adaptive-forms.md
--            §"Pack ID convention"
-- Related PR: #575 (v8 correctness pass — flagged this rename as a
--             pre-req to Phase M2)

UPDATE tenant.regulatory_profiles
SET id = 'cote_d_ivoire'
WHERE id = 'ivory_coast';

UPDATE tenant.regulatory_profiles
SET id = 'france'
WHERE id = 'france_default';

-- Defensive verification. If the expected rows were not renamed (e.g.
-- migration re-run after a manual rollback), the RAISE surfaces the
-- inconsistency in the goose log so an operator notices.
DO $$
DECLARE
    ci_count INT;
    fr_count INT;
    old_ci_count INT;
    old_fr_count INT;
BEGIN
    SELECT count(*) INTO ci_count      FROM tenant.regulatory_profiles WHERE id = 'cote_d_ivoire';
    SELECT count(*) INTO fr_count      FROM tenant.regulatory_profiles WHERE id = 'france';
    SELECT count(*) INTO old_ci_count  FROM tenant.regulatory_profiles WHERE id = 'ivory_coast';
    SELECT count(*) INTO old_fr_count  FROM tenant.regulatory_profiles WHERE id = 'france_default';
    IF ci_count = 0 OR fr_count = 0 OR old_ci_count > 0 OR old_fr_count > 0 THEN
        RAISE NOTICE 'Pack ID rename verification: cote_d_ivoire=%, france=%, ivory_coast(residual)=%, france_default(residual)=%',
            ci_count, fr_count, old_ci_count, old_fr_count;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Rollback restores the pre-v8-convention IDs. Safe if no code between
-- the up and down expected the new IDs — the seed migrations for those
-- pack rows use the old IDs, and the CountryPackReader looks packs up
-- by country array, not by ID.

UPDATE tenant.regulatory_profiles
SET id = 'ivory_coast'
WHERE id = 'cote_d_ivoire';

UPDATE tenant.regulatory_profiles
SET id = 'france_default'
WHERE id = 'france';
-- +goose StatementEnd

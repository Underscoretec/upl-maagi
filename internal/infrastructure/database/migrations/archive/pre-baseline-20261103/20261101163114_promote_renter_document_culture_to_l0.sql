-- +goose Up
-- +goose StatementBegin
-- Migration: CFG.2d — promote renter_document_culture to L0 (drop the redundant L1 copies).
-- Purpose:   docs/proposals/architecture/config-schema-consolidation/country-profiles-l1-consolidation.md §2d
--            ("move identical-everywhere keys to L0").
--
--            renter_document_culture's canonical home is the L0 registry knob
--            `documents.renter.default_locale` (customizations.DefaultRenterDocumentCulture =
--            "notice_first"). The seed migration 20261016220253 explicitly set
--            config.defaults.renter_document_culture = "notice_first" on the FR/OHADA packs — a value
--            IDENTICAL to the L0 default (it was seeded to make the implicit default EXPLICIT, not to
--            change any resolved value). After CFG.2a those copies live on config.country_profiles
--            (the west_africa region row + the CI country row).
--
--            Those L1 copies are pure duplication: RenterDocumentCultureResolver resolves
--            L2 -> L1 -> L0, and PostgresCountryPackReader.GetRenterDocumentCultureForTenant returns
--            ("", nil) ("this layer contributes nothing") when the key is absent, so the chain falls
--            through to the identical L0 default. Removing the L1 copies is therefore
--            BEHAVIOUR-NEUTRAL for the resolved value; it only changes the provenance label from
--            "country" to "default" (correct — the value genuinely comes from the platform default now)
--            and removes the dual-naming (L0 `documents.renter.default_locale` vs L1
--            `renter_document_culture`) by leaving a single source of truth at L0.
--
--            Guarded to strip ONLY copies equal to the default ("notice_first"): a genuine non-default
--            L1 override (e.g. a future Anglo "invoice_first" pack) is preserved. No such override
--            exists today (verified: only the WA region + CI rows carry it, both "notice_first").
--
--            charge_schedule is NOT promoted — its L0 default is empty by design ("markets differ")
--            and its L1 value is a jurisdiction-specific XOF barème; it correctly stays at L1.
--
--            migration_role-runnable: a plain UPDATE on config.country_profiles (UPDATE granted to
--            app_user by 20261031115203). Idempotent (re-run removes nothing once gone). Only existing
--            rows touched.
-- Date: 2026-11-01

UPDATE config.country_profiles
SET config = config #- '{defaults,renter_document_culture}'
WHERE config->'defaults'->>'renter_document_culture' = 'notice_first';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Restore the explicit L1 copies on the two seeded rows (mirrors seed 20261016220253).
UPDATE config.country_profiles
SET config = jsonb_set(
    jsonb_set(config, '{defaults}', COALESCE(config->'defaults', '{}'::jsonb), true),
    '{defaults,renter_document_culture}',
    to_jsonb('notice_first'::text),
    true
)
WHERE scope_level = 'region'  AND region = 'west_africa'
   OR scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

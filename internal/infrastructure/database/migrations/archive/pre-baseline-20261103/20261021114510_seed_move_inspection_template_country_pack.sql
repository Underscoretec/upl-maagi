-- +goose Up
-- +goose StatementBegin
-- Migration: Seed defaults.move_inspection_template on the FR/OHADA/FCFA
--            country packs (the L1 contribution to the move-in/move-out
--            inspection template).
-- Purpose:   Increment 2 of the configurable inspection template — prove the
--            L0 (platform) -> L1 (country pack) -> L2 (tenant) resolution end
--            to end. Read by
--            PostgresCountryPackReader.GetMoveInspectionTemplateForTenant via
--            config.defaults.move_inspection_template (the same JSONB slot
--            fee_catalog / payment_methods / currency / invoice_tax_line /
--            renter_document_culture already occupy under `defaults`), then
--            merged by SECTION over the L0 default by
--            customizations.MergeInspectionTemplate.
--
--            Only the `meters` section is set here; condition_scale and rooms
--            are left to inherit the L0 platform default (section replacement:
--            a non-empty section replaces, an absent section inherits). The
--            L0 default meters are electricity (kWh) / water (m3) / gas (m3).
--
--              - cote_d_ivoire — the CI-specific pack. Metered utilities in CI
--                are electricity (provider CIE) and water (provider SODECI);
--                cooking gas is bottled, not metered, so piped `gas` is dropped.
--                A CI tenant resolves to this pack (more specific than the
--                regional fallback) via GetMostSpecificByCountry and so gets
--                the CIE/SODECI provider labels.
--              - west_africa_default — the OHADA regional fallback. Drops the
--                piped `gas` meter (bottled gas is the regional norm) but sets
--                NO provider label, because the electricity/water utility
--                companies differ per country (Senelec/SDE in SN, Eneo/Camwater
--                in CM, ...). A non-CI West-Africa tenant resolves here.
--
--            Two-step jsonb_set (see 20261016220253_seed_renter_document_culture_country_pack.sql
--            for the full rationale): the inner jsonb_set ensures `defaults`
--            exists (COALESCE preserves any existing content) before the outer
--            jsonb_set adds move_inspection_template onto it. Idempotent via
--            create_missing=true; safe to re-run. migration_role-runnable: a
--            plain UPDATE against an existing table/column this role already has
--            UPDATE on (same grant surface the sibling seed migrations rely on).
--            Only rows that exist are touched (WHERE id IN (...)).
-- Date: 2026-10-21

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(
        config,
        '{defaults}',
        COALESCE(config->'defaults', '{}'::jsonb),
        true
    ),
    '{defaults,move_inspection_template}',
    '{"meters":[{"code":"electricity","unit":"kWh","label":"CIE"},{"code":"water","unit":"m3","label":"SODECI"}]}'::jsonb,
    true
)
WHERE id = 'cote_d_ivoire';

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(
        config,
        '{defaults}',
        COALESCE(config->'defaults', '{}'::jsonb),
        true
    ),
    '{defaults,move_inspection_template}',
    '{"meters":[{"code":"electricity","unit":"kWh"},{"code":"water","unit":"m3"}]}'::jsonb,
    true
)
WHERE id = 'west_africa_default';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tenant.regulatory_profiles
SET config = config #- '{defaults,move_inspection_template}'
WHERE id IN ('west_africa_default', 'cote_d_ivoire');
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Migration: Cluster the three cadastral fields (lot, ilot, parcelle) under
--            one titled sub-block on the property_address form for CI.
-- Purpose:   Renders as one visual "Cadastral information" group with
--            three inputs inside a fieldset+legend. The consumer's
--            grouping logic keys off consecutive fields sharing the same
--            group_key value — this migration writes
--            `country_forms.address.groups.cadastral_ci` on lot, ilot,
--            parcelle. street/landmark/commune/city/country stay ungrouped
--            (they read as standalone concepts).
-- Date:      2026-07-05
-- Depends:   20260705145900 (namespace rename must run first so labels
--            resolve; this migration is purely additive)
-- Proposal:  docs/proposals/customizations/02-country-adaptive-forms.md
--            §"Field-declaration vocabulary" (group_key)

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address,fields}',
    (
        SELECT jsonb_agg(
            CASE
                WHEN f->>'key' IN ('lot', 'ilot', 'parcelle')
                    THEN jsonb_set(f, '{group_key}', to_jsonb('country_forms.address.groups.cadastral_ci'::text))
                ELSE f
            END
            ORDER BY idx
        )
        FROM jsonb_array_elements(config->'ui_schemas'->'property_address'->'fields')
             WITH ORDINALITY AS elts(f, idx)
    )
)
WHERE id = 'cote_d_ivoire'
  AND config -> 'ui_schemas' -> 'property_address' -> 'fields' IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Strip group_key from the three cadastral fields.
UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address,fields}',
    (
        SELECT jsonb_agg(
            CASE
                WHEN f->>'key' IN ('lot', 'ilot', 'parcelle')
                    THEN f - 'group_key'
                ELSE f
            END
            ORDER BY idx
        )
        FROM jsonb_array_elements(config->'ui_schemas'->'property_address'->'fields')
             WITH ORDINALITY AS elts(f, idx)
    )
)
WHERE id = 'cote_d_ivoire'
  AND config -> 'ui_schemas' -> 'property_address' -> 'fields' IS NOT NULL;
-- +goose StatementEnd

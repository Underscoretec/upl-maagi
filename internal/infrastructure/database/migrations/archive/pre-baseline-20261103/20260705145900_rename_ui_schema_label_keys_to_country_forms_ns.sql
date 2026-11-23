-- +goose Up
-- +goose StatementBegin
-- Migration: Move ui_schema label keys from address.* into country_forms.address.*
-- Purpose:   The frontend i18n bundle already declares `common.address` as a
--            string ("Address" / "Adresse"). The M1 seed used bare `address.*`
--            label keys for the property_address schema, which collides with
--            that string at the same path — vue-i18n resolves the string,
--            never crawls into it, and every schema-driven label falls back
--            to the raw key.
--
--            Fix: move all label_key + hint_key values in the pack's
--            ui_schemas from `address.*` to `country_forms.address.*`.
--            The frontend's country_forms.json module then owns that
--            namespace exclusively (module name → top-level key per the
--            i18n-glob loader convention).
--
--            Rewrite is JSONB-level so it survives whichever pack cells are
--            populated (only property_address today; more schemas land in
--            subsequent migrations without needing to know about the
--            namespace).
-- Date:      2026-07-05
-- Proposal:  docs/proposals/customizations/02-country-adaptive-forms.md
--            §"Field-declaration vocabulary" (label keys)

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address,fields}',
    (
        SELECT jsonb_agg(
            CASE
                WHEN f ? 'label_key' AND f->>'label_key' LIKE 'address.%'
                    THEN jsonb_set(f, '{label_key}', to_jsonb('country_forms.' || (f->>'label_key')))
                ELSE f
            END
            ||
            CASE
                WHEN f ? 'hint_key' AND f->>'hint_key' LIKE 'address.%'
                    THEN jsonb_build_object('hint_key', 'country_forms.' || (f->>'hint_key'))
                ELSE '{}'::jsonb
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
-- Reverse the rename — strip the country_forms. prefix so labels go back
-- to bare address.*. Only affects the same fields; leaves anything that
-- was never prefixed alone.
UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address,fields}',
    (
        SELECT jsonb_agg(
            CASE
                WHEN f ? 'label_key' AND f->>'label_key' LIKE 'country_forms.address.%'
                    THEN jsonb_set(f, '{label_key}', to_jsonb(regexp_replace(f->>'label_key', '^country_forms\.', '')))
                ELSE f
            END
            ||
            CASE
                WHEN f ? 'hint_key' AND f->>'hint_key' LIKE 'country_forms.address.%'
                    THEN jsonb_build_object('hint_key', regexp_replace(f->>'hint_key', '^country_forms\.', ''))
                ELSE '{}'::jsonb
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

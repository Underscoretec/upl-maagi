-- +goose Up
-- +goose StatementBegin
-- Migration: Add ui_schemas.property_address to the cote_d_ivoire pack
-- Purpose: Phase M1 of the country-adaptive forms work
--          (docs/proposals/customizations/02-country-adaptive-forms.md).
--          Populates the first UI schema — property address — for Côte
--          d'Ivoire, matching the field list documented in the address
--          schema table (§"Address schema") of the country-adaptive-forms doc.
--
--          Fields (in this order):
--            street       — text,       optional
--            landmark     — text,       optional  (e.g. "En face de la
--                                                  pharmacie Sainte-Marie")
--            commune      — text,       required
--            lot          — text,       optional  (cadastral)
--            ilot         — text,       optional  (cadastral)
--            parcelle     — text,       optional  (cadastral)
--            city         — text,       required
--            country      — readonly_country, required, value="CI"
--
--          Uses jsonb_set for idempotency — re-running the migration
--          replaces the property_address block cleanly. Other schemas
--          under ui_schemas (property_tax_identifier, business_registration,
--          etc.) are NOT populated in this migration; each is a
--          separate migration in the same phase as they land.
--
--          `country` field carries value="CI" and input=readonly_country
--          so the frontend renders it as static text (localized country
--          name) instead of an editable input. This matches the pattern
--          in the framework proposal §"Country packs shape the UI".
--
--          Depends on: 20260703213602 (pack ID rename to cote_d_ivoire).
--          Goose ordering guarantees the rename runs first.
-- Date:    2026-07-03
-- Proposal: docs/proposals/customizations/02-country-adaptive-forms.md
--           §"Address schema"

-- Two-step approach to survive `jsonb_set` semantics on a missing
-- intermediate key:
--   1. If ui_schemas doesn't exist yet, seed it as an empty object.
--   2. Then jsonb_set replaces the property_address slot cleanly.
-- Both statements are idempotent — re-running the migration is safe.

UPDATE tenant.regulatory_profiles
SET config = config || jsonb_build_object('ui_schemas', '{}'::jsonb)
WHERE id = 'cote_d_ivoire'
  AND NOT (config ? 'ui_schemas');

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address}',
    '{
        "fields": [
            {
                "key": "street",
                "input": "text",
                "required": false,
                "label_key": "address.street"
            },
            {
                "key": "landmark",
                "input": "text",
                "required": false,
                "label_key": "address.landmark_ci",
                "hint_key": "address.landmark_ci.hint"
            },
            {
                "key": "commune",
                "input": "text",
                "required": true,
                "label_key": "address.commune_ci"
            },
            {
                "key": "lot",
                "input": "text",
                "required": false,
                "label_key": "address.lot_ci"
            },
            {
                "key": "ilot",
                "input": "text",
                "required": false,
                "label_key": "address.ilot_ci"
            },
            {
                "key": "parcelle",
                "input": "text",
                "required": false,
                "label_key": "address.parcelle_ci"
            },
            {
                "key": "city",
                "input": "text",
                "required": true,
                "label_key": "address.city"
            },
            {
                "key": "country",
                "input": "readonly_country",
                "required": true,
                "label_key": "address.country",
                "value": "CI"
            }
        ]
    }'::jsonb,
    true  -- create parent path if missing
)
WHERE id = 'cote_d_ivoire';

-- Log which row was touched for the operator's runbook.
DO $$
DECLARE
    field_count INT;
BEGIN
    SELECT jsonb_array_length(config -> 'ui_schemas' -> 'property_address' -> 'fields')
    INTO field_count
    FROM tenant.regulatory_profiles
    WHERE id = 'cote_d_ivoire';
    RAISE NOTICE 'cote_d_ivoire.ui_schemas.property_address populated with % fields', field_count;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove the property_address schema; other schemas under ui_schemas
-- (once populated by future migrations) are unaffected.
UPDATE tenant.regulatory_profiles
SET config = config #- '{ui_schemas,property_address}'
WHERE id = 'cote_d_ivoire';
-- +goose StatementEnd

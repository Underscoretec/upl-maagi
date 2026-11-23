-- +goose Up
-- +goose StatementBegin
-- Migration: Rename CI pack property_address field keys to match the Property
--            data model's vocabulary — so schema key IS the Property field
--            name (no hand-maintained mapping table on the frontend).
-- Purpose:   Field keys are the stable data identifier; localization belongs
--            on label_key / hint_key. The M1 seed used CI-specific French
--            vocabulary for the KEYS (commune, lot, ilot, parcelle) which
--            forced the frontend to keep a schema-key → form-field mapping.
--            That mapping was the duplication source.
--
--            Renames:
--              street    → address              (matches Property.Address)
--              commune   → municipality         (matches Property.Municipality)
--              lot       → lot_number           (matches Property.LotNumber)
--              ilot      → block                (matches Property.Block)
--              parcelle  → parcel               (matches Property.Parcel)
--
--            Left unchanged (already canonical or intentionally novel):
--              city, country, landmark
--
--            `landmark` is intentionally a novel pack-declared concept —
--            it lands in Property.LocationData JSONB bag (option B from
--            the M3 review). Not aliased onto Property.AddressDescription
--            because the semantics differ (landmark = nearby reference
--            point; address_description = description of the property).
--
--            Label / hint keys stay as-is: labels describe DISPLAY concepts
--            (an Ivorian operator sees "Commune", "Îlot", etc.) and don't
--            need to align with field keys.
-- Date:      2026-07-05
-- Depends:   20260705145900 (label-key namespace rename must have run)
--            20260705145901 (cadastral group_key)
-- Proposal:  docs/proposals/customizations/02-country-adaptive-forms.md
--            §"Field-declaration vocabulary" (stable keys, localized labels)

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address,fields}',
    (
        SELECT jsonb_agg(
            CASE f->>'key'
                WHEN 'street'   THEN jsonb_set(f, '{key}', to_jsonb('address'::text))
                WHEN 'commune'  THEN jsonb_set(f, '{key}', to_jsonb('municipality'::text))
                WHEN 'lot'      THEN jsonb_set(f, '{key}', to_jsonb('lot_number'::text))
                WHEN 'ilot'     THEN jsonb_set(f, '{key}', to_jsonb('block'::text))
                WHEN 'parcelle' THEN jsonb_set(f, '{key}', to_jsonb('parcel'::text))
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
-- Reverse the rename — back to the CI-specific French vocabulary the M1
-- seed originally shipped.
UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,property_address,fields}',
    (
        SELECT jsonb_agg(
            CASE f->>'key'
                WHEN 'address'      THEN jsonb_set(f, '{key}', to_jsonb('street'::text))
                WHEN 'municipality' THEN jsonb_set(f, '{key}', to_jsonb('commune'::text))
                WHEN 'lot_number'   THEN jsonb_set(f, '{key}', to_jsonb('lot'::text))
                WHEN 'block'        THEN jsonb_set(f, '{key}', to_jsonb('ilot'::text))
                WHEN 'parcel'       THEN jsonb_set(f, '{key}', to_jsonb('parcelle'::text))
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

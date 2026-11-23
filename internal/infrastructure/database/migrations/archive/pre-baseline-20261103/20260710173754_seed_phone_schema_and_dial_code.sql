-- +goose Up
-- +goose StatementBegin
-- Migration: Seed the `phone` UI schema + top-level default_dial_code on
--            active regulatory packs. First consumer of item #4 in the
--            customizations roadmap (phone as a country-adaptive form).
-- Purpose:   Two independent pack contributions land together here:
--
--            1) config.defaults.default_dial_code  (used by DialCodeResolver)
--               "+225" for CI, "+33" for FR. Frontend prepends this to
--               bare local numbers on submit; overseas users type full
--               E.164 (starting with +) and the value passes through
--               unchanged. No hardcoded fallback — packs without a dial
--               code force full E.164 input (deliberate; matches the
--               phone-mangler fix from item #1).
--
--            2) config.ui_schemas.phone  (used by UISchemaResolver, wired
--               in M1). A single `phone` field of input=phone with a
--               permissive validation pattern (E.164 OR local with
--               spaces/dashes). Labels/hints are country-specific — CI
--               and FR each get their own label_key + hint_key that
--               resolve into country_forms.json:
--                 phone.label_ci  "Téléphone" / "Phone"
--                 phone.hint_ci   "Format local ex. 07 12 34 56 78, ou +33 pour l'étranger"
--                 phone.label_fr, phone.hint_fr  (same shape for France)
--
--            The validation pattern accepts BOTH shapes so an Ivorian
--            agency onboarding a French diaspora owner can enter that
--            owner's actual +33 number without rejection.
-- Date:      2026-07-10
-- Depends:   20260703223726 (M1 property_address seed established
--            ui_schemas as {} on the pack).
-- Proposal:  docs/proposals/customizations/02-country-adaptive-forms.md

-- ─── Côte d'Ivoire ────────────────────────────────────────────────────────
UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{defaults,default_dial_code}',
    to_jsonb('+225'::text),
    true
)
WHERE id = 'cote_d_ivoire';

-- Ensure ui_schemas exists before we set the phone slot (jsonb_set with
-- create_missing=true does NOT create intermediate keys).
UPDATE tenant.regulatory_profiles
SET config = config || jsonb_build_object('ui_schemas', '{}'::jsonb)
WHERE id = 'cote_d_ivoire'
  AND NOT (config ? 'ui_schemas');

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,phone}',
    '{
        "fields": [
            {
                "key": "phone",
                "input": "phone",
                "required": false,
                "label_key": "country_forms.phone.label_ci",
                "hint_key": "country_forms.phone.hint_ci",
                "validation": {
                    "pattern": "^(\\+[0-9]{8,15}|[0-9][0-9 \\-]{7,19})$"
                }
            }
        ]
    }'::jsonb,
    true
)
WHERE id = 'cote_d_ivoire';

-- ─── France ───────────────────────────────────────────────────────────────
UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    COALESCE(config, '{}'::jsonb),
    '{defaults,default_dial_code}',
    to_jsonb('+33'::text),
    true
)
WHERE id = 'france';

UPDATE tenant.regulatory_profiles
SET config = config || jsonb_build_object('ui_schemas', '{}'::jsonb)
WHERE id = 'france'
  AND NOT (config ? 'ui_schemas');

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{ui_schemas,phone}',
    '{
        "fields": [
            {
                "key": "phone",
                "input": "phone",
                "required": false,
                "label_key": "country_forms.phone.label_fr",
                "hint_key": "country_forms.phone.hint_fr",
                "validation": {
                    "pattern": "^(\\+[0-9]{8,15}|[0-9][0-9 \\-]{7,19})$"
                }
            }
        ]
    }'::jsonb,
    true
)
WHERE id = 'france';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Symmetric revert — strip default_dial_code + ui_schemas.phone from
-- both packs. Leaves currency / fee_catalog / property_address intact.
UPDATE tenant.regulatory_profiles
SET config = config
    #- '{defaults,default_dial_code}'
    #- '{ui_schemas,phone}'
WHERE id IN ('cote_d_ivoire', 'france');
-- +goose StatementEnd

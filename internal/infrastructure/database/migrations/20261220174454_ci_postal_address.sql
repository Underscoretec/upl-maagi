-- Migration: the postal address in the Côte d'Ivoire country pack
-- Purpose: the postal_address UI schema (owner and renter onboarding redesign §3.7, increment O3b): a post
--   office box address ("08 BP 2422 Abidjan 08") with its parts zone, box and city, its print format, its
--   one-line reading for imports, asked of owners and organisation renters. The seeder is seed-once, so the
--   existing CI pack is updated here; fresh databases get it from configs/reference/country_profiles.json.
-- Date: 2026-12-20
-- Pure DML, idempotent (jsonb merge), migration_role-runnable, no-op where the pack is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || $pa${"postal_address": {"fields": [{"key": "zone", "input": "text", "required": false, "label_key": "country_forms.postal_address.zone", "hint_key": "country_forms.postal_address.zone_hint", "validation": {"pattern": "^[0-9]{1,2}$"}, "group_key": "country_forms.postal_address.group"}, {"key": "box", "input": "text", "required": true, "label_key": "country_forms.postal_address.box", "validation": {"pattern": "^[0-9]{1,6}$"}, "group_key": "country_forms.postal_address.group"}, {"key": "city", "input": "text", "required": true, "label_key": "country_forms.postal_address.city", "validation": {"max_length": 80}, "group_key": "country_forms.postal_address.group"}], "format": "{zone} BP {box} {city} {zone}", "parse": "(?i)^(?:(?P<zone>[0-9]{1,2}) )?B\\.? ?P\\.? ?(?P<box>[0-9]{1,6}) (?P<city>\\pL[\\pL '’.-]*?)(?: [0-9]{1,2})?$", "parties": ["owner", "renter_organization"]}}$pa$::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = config #- '{ui_schemas,postal_address}', version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- Migration: the postal address in the Côte d'Ivoire country pack, second shape
-- Purpose: the owner onboarding design (v2) asks the postal address as an address kind (PO box or street
--   address), address line 1 ("01 BP 2456" or "12 rue des Jardins"), an optional line 2 (apartment, floor,
--   care-of), a postal locality ("Abidjan 01") and a country (the agency's by default; region and postal
--   code for an address abroad), printed per kind. Replaces the zone/box/city shape of
--   20261220174454_ci_postal_address.sql (no data used it). The seeder is seed-once, so the existing CI
--   pack is updated here; fresh databases get it from configs/reference/country_profiles.json.
-- Date: 2026-12-20
-- Pure DML, idempotent (jsonb merge), migration_role-runnable, no-op where the pack is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || $pa${"postal_address": {"fields": [{"key": "kind", "input": "select", "required": true, "label_key": "country_forms.postal_address.kind", "options": [{"value": "po_box", "label_key": "country_forms.postal_address.kind_po_box", "translations": {"en": "PO box", "fr": "Boîte postale"}}, {"value": "street", "label_key": "country_forms.postal_address.kind_street", "translations": {"en": "Street address", "fr": "Adresse physique"}}]}, {"key": "line1", "input": "text", "required": true, "label_key": "country_forms.postal_address.line1", "hint_key": "country_forms.postal_address.line1_hint", "validation": {"max_length": 120}}, {"key": "line2", "input": "text", "required": false, "label_key": "country_forms.postal_address.line2", "hint_key": "country_forms.postal_address.line2_hint", "validation": {"max_length": 120}}, {"key": "locality", "input": "text", "required": true, "label_key": "country_forms.postal_address.locality", "hint_key": "country_forms.postal_address.locality_hint", "validation": {"max_length": 80}}, {"key": "region", "input": "text", "required": false, "label_key": "country_forms.postal_address.region", "validation": {"max_length": 80}, "applies_when": {"abroad": true}}, {"key": "postal_code", "input": "text", "required": false, "label_key": "country_forms.postal_address.postal_code", "validation": {"max_length": 20}, "applies_when": {"abroad": true}}, {"key": "country", "input": "country", "required": false, "label_key": "country_forms.postal_address.country", "hint_key": "country_forms.postal_address.country_hint", "validation": {"pattern": "^[A-Z]{2}$"}}], "format": "{line1}\n{line2}\n{postal_code} {locality}\n{region}", "format_by": "kind", "formats": {"po_box": "{line2}\n{line1} {postal_code} {locality}\n{region}", "street": "{line1}\n{line2}\n{postal_code} {locality}\n{region}"}, "parse": "(?i)^(?P<line1>(?:[0-9]{1,2} )?B\\.? ?P\\.? ?[0-9]{1,6}) (?P<locality>\\pL[\\pL0-9 '’.-]*)$", "parse_values": {"kind": "po_box"}, "parties": ["owner", "renter_organization"]}}$pa$::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Back to the first shape (zone, box, city).
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || $pa${"postal_address": {"fields": [{"key": "zone", "input": "text", "required": false, "label_key": "country_forms.postal_address.zone", "hint_key": "country_forms.postal_address.zone_hint", "validation": {"pattern": "^[0-9]{1,2}$"}, "group_key": "country_forms.postal_address.group"}, {"key": "box", "input": "text", "required": true, "label_key": "country_forms.postal_address.box", "validation": {"pattern": "^[0-9]{1,6}$"}, "group_key": "country_forms.postal_address.group"}, {"key": "city", "input": "text", "required": true, "label_key": "country_forms.postal_address.city", "validation": {"max_length": 80}, "group_key": "country_forms.postal_address.group"}], "format": "{zone} BP {box} {city} {zone}", "parse": "(?i)^(?:(?P<zone>[0-9]{1,2}) )?B\\.? ?P\\.? ?(?P<box>[0-9]{1,6}) (?P<city>\\pL[\\pL '’.-]*?)(?: [0-9]{1,2})?$", "parties": ["owner", "renter_organization"]}}$pa$::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- Migration: representative capacities in the Côte d'Ivoire country pack
-- Purpose: the capacity an owner's legal representative acts in (owner onboarding design v2): gérant,
--   co-gérant, président, PDG, directeur général, administrateur général, mandataire, other — the UI schema
--   representative_capacity (one select). The seeder is seed-once, so the existing CI pack is updated
--   here; fresh databases get it from configs/reference/country_profiles.json.
-- Date: 2026-12-20
-- Pure DML, idempotent (jsonb merge), migration_role-runnable, no-op where the pack is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || $rc${"representative_capacity": {"fields": [{"key": "capacity", "input": "select", "required": false, "label_key": "representative_capacity.label", "options": [{"value": "gerant", "label_key": "representative_capacity.gerant", "translations": {"en": "Manager (gérant)", "fr": "Gérant"}, "aliases": ["Gérante"]}, {"value": "cogerant", "label_key": "representative_capacity.cogerant", "translations": {"en": "Co-manager", "fr": "Co-gérant"}, "aliases": ["Co-gérante", "Cogérant"]}, {"value": "president", "label_key": "representative_capacity.president", "translations": {"en": "President", "fr": "Président"}, "aliases": ["Présidente"]}, {"value": "president_directeur_general", "label_key": "representative_capacity.president_directeur_general", "translations": {"en": "Chairman and CEO", "fr": "Président-directeur général"}, "aliases": ["PDG", "Présidente-directrice générale"]}, {"value": "directeur_general", "label_key": "representative_capacity.directeur_general", "translations": {"en": "Managing director", "fr": "Directeur général"}, "aliases": ["DG", "Directrice générale"]}, {"value": "administrateur_general", "label_key": "representative_capacity.administrateur_general", "translations": {"en": "General administrator", "fr": "Administrateur général"}, "aliases": ["Administratrice générale"]}, {"value": "mandataire", "label_key": "representative_capacity.mandataire", "translations": {"en": "Authorised agent", "fr": "Mandataire"}}, {"value": "other", "label_key": "representative_capacity.other", "translations": {"en": "Other", "fr": "Autre"}}]}]}}$rc$::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = config #- '{ui_schemas,representative_capacity}', version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

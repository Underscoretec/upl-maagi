-- Migration: the succession owner category in the Côte d'Ivoire country pack
-- Purpose: owner_category gains `succession` (Succession / Ayants droit; aliases Ayants droit, Hoirie)
--   (owner and renter onboarding redesign §3.5, increment O5). The seeder is seed-once, so the existing CI
--   pack's owner_category is replaced here; fresh databases get it from configs/reference/country_profiles.json.
-- Date: 2026-12-20
-- Pure DML, idempotent (jsonb merge), migration_role-runnable, no-op where the pack is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || '{
  "owner_category": {
    "fields": [
      {
        "key": "category",
        "input": "select",
        "required": true,
        "label_key": "party_categories.label",
        "options": [
          {
            "value": "individual",
            "label_key": "party_categories.individual",
            "translations": {
              "en": "Private individual",
              "fr": "Particulier"
            },
            "aliases": [
              "Individuel",
              "Personne physique"
            ]
          },
          {
            "value": "individual_enterprise",
            "label_key": "party_categories.individual_enterprise",
            "translations": {
              "en": "Sole proprietorship",
              "fr": "Entreprise individuelle"
            },
            "aliases": [
              "EI",
              "Entrepreneur individuel"
            ]
          },
          {
            "value": "company",
            "label_key": "party_categories.company",
            "translations": {
              "en": "Company",
              "fr": "Société"
            },
            "aliases": [
              "Entreprise",
              "Personne morale"
            ]
          },
          {
            "value": "nonprofit",
            "label_key": "party_categories.nonprofit",
            "translations": {
              "en": "Association / NGO",
              "fr": "Association / ONG"
            },
            "aliases": [
              "Association",
              "ONG"
            ]
          },
          {
            "value": "public_body",
            "label_key": "party_categories.public_body",
            "translations": {
              "en": "Public institution",
              "fr": "Organisme public"
            },
            "aliases": [
              "Gouvernement",
              "État",
              "Administration",
              "Ambassade"
            ]
          },
          {
            "value": "other_organization",
            "label_key": "party_categories.other_organization",
            "translations": {
              "en": "Other organization",
              "fr": "Autre organisation"
            },
            "aliases": [
              "Autre"
            ]
          },
          {
            "value": "succession",
            "label_key": "party_categories.succession",
            "translations": {
              "en": "Succession / Estate",
              "fr": "Succession / Ayants droit"
            },
            "aliases": [
              "Succession",
              "Ayants droit",
              "Ayant droit",
              "Hoirie"
            ]
          },
          {
            "value": "joint_tenancy",
            "label_key": "party_categories.joint_tenancy",
            "translations": {
              "en": "Joint ownership (indivision)",
              "fr": "Indivision"
            },
            "aliases": [
              "Indivision successorale"
            ],
            "hidden": true
          }
        ]
      }
    ]
  }
}'::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI' AND config->'ui_schemas' ? 'owner_category';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas,owner_category,fields,0,options}',
    (SELECT COALESCE(jsonb_agg(o), '[]'::jsonb) FROM jsonb_array_elements(config->'ui_schemas'->'owner_category'->'fields'->0->'options') o
     WHERE o->>'value' <> 'succession')),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI' AND config->'ui_schemas' ? 'owner_category';
-- +goose StatementEnd

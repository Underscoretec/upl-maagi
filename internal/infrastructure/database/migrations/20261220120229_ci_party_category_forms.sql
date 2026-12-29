-- Migration: owner and renter categories in the Côte d'Ivoire country pack
-- Purpose: the categories offered to new owners and renters (owner and renter onboarding redesign §4,
--   increment O1), as two UI schemas read through GET /api/v1/settings/ui-schemas/:name:
--     owner_category, renter_category — one `category` select: Particulier, Entreprise individuelle,
--       Société, Association / ONG, Organisme public, Autre organisation.
--   Each option carries its French and English labels and the aliases agencies use in files ("EI",
--   "ONG"); indivision is a hidden owner option: accepted on import, not offered on forms.
--   A country without them gets the platform's list in the forms.
--   The seeder is seed-once, so the existing CI pack is updated here; fresh databases get the same
--   schemas from configs/reference/country_profiles.json.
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
  },
  "renter_category": {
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
          }
        ]
      }
    ]
  }
}'::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = config #- '{ui_schemas,owner_category}' #- '{ui_schemas,renter_category}',
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- Migration: agency legal details and bank account forms for Côte d'Ivoire and France
-- Purpose: country-pack form schemas (config.ui_schemas) for the agency's legal
--   identity and its accounts, read through GET /api/v1/settings/ui-schemas/:name:
--     business_registration — legal form, share capital, registration numbers,
--       representative; also used for company renters.
--       CI: either the Identifiant Unique (IDU), which supersedes the others,
--       or the RCCM, DFE and NCC (required) with the CNPS number (optional);
--       the choice is a field and the numbers use applies_when on it. Plus the
--       post office box. FR: SIREN, RCS city, VAT number.
--     agency_licence — FR only: carte professionnelle, issuing CCI, financial
--       guarantee, liability insurance.
--     bank_account — CI: RIB parts (bank code, branch code, 12-digit account,
--       RIB key) plus optional IBAN and BIC; FR: IBAN and BIC.
--   Formats checked against real Ivorian RIBs (BNI, Orabank) and an RCCM.
--   The seeder is seed-once, so existing packs are updated here; fresh
--   databases get the same schemas from configs/reference/country_profiles.json.
-- Date: 2026-11-30
-- Pure DML, idempotent (jsonb merge), migration_role-runnable, no-op where a pack is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || '{
  "business_registration": {
    "fields": [
      {
        "key": "legal_form",
        "input": "select",
        "required": true,
        "label_key": "country_forms.business.legal_form",
        "options": [
          {
            "value": "entreprise_individuelle",
            "label_key": "country_forms.business.legal_forms.entreprise_individuelle",
            "translations": {
              "en": "Sole proprietorship",
              "fr": "Entreprise individuelle"
            }
          },
          {
            "value": "sarl",
            "label_key": "country_forms.business.legal_forms.sarl",
            "translations": {
              "en": "SARL",
              "fr": "SARL"
            }
          },
          {
            "value": "sarlu",
            "label_key": "country_forms.business.legal_forms.sarlu",
            "translations": {
              "en": "SARLU",
              "fr": "SARLU"
            }
          },
          {
            "value": "sa_conseil_administration",
            "label_key": "country_forms.business.legal_forms.sa_conseil_administration",
            "translations": {
              "en": "SA with a board of directors",
              "fr": "SA avec Conseil d''Administration"
            }
          },
          {
            "value": "sa_administrateur_general",
            "label_key": "country_forms.business.legal_forms.sa_administrateur_general",
            "translations": {
              "en": "SA with a general administrator",
              "fr": "SA avec Administrateur Général"
            }
          },
          {
            "value": "sas",
            "label_key": "country_forms.business.legal_forms.sas",
            "translations": {
              "en": "SAS",
              "fr": "SAS"
            }
          },
          {
            "value": "sasu",
            "label_key": "country_forms.business.legal_forms.sasu",
            "translations": {
              "en": "SASU",
              "fr": "SASU"
            }
          },
          {
            "value": "gie",
            "label_key": "country_forms.business.legal_forms.gie",
            "translations": {
              "en": "GIE",
              "fr": "GIE"
            }
          },
          {
            "value": "other",
            "label_key": "country_forms.business.legal_forms.other",
            "translations": {
              "en": "Other",
              "fr": "Autre"
            }
          }
        ]
      },
      {
        "key": "share_capital",
        "input": "number",
        "required": false,
        "label_key": "country_forms.business.share_capital",
        "hint_key": "country_forms.business.share_capital_hint_xof",
        "validation": {
          "min": 0
        }
      },
      {
        "key": "identification",
        "input": "select",
        "required": true,
        "label_key": "country_forms.business.identification_ci",
        "hint_key": "country_forms.business.identification_ci_hint",
        "group_key": "country_forms.business.groups.identification_ci",
        "options": [
          {
            "value": "idu",
            "label_key": "country_forms.business.identifications_ci.idu"
          },
          {
            "value": "separate",
            "label_key": "country_forms.business.identifications_ci.separate"
          }
        ]
      },
      {
        "key": "idu",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.idu_ci",
        "hint_key": "country_forms.business.idu_ci_hint",
        "group_key": "country_forms.business.groups.identification_ci",
        "applies_when": {
          "identification": "idu"
        },
        "validation": {
          "pattern": "^CI-[A-Z]{3}-[0-9]{4}-[A-Z]-[0-9]{4}$"
        }
      },
      {
        "key": "rccm",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.rccm_ci",
        "hint_key": "country_forms.business.rccm_ci_hint",
        "group_key": "country_forms.business.groups.identification_ci",
        "applies_when": {
          "identification": "separate"
        },
        "validation": {
          "pattern": "^CI-[A-Z]{3}(-[0-9A-Z]+){2,4}$"
        }
      },
      {
        "key": "dfe",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.dfe_ci",
        "hint_key": "country_forms.business.dfe_ci_hint",
        "group_key": "country_forms.business.groups.identification_ci",
        "applies_when": {
          "identification": "separate"
        }
      },
      {
        "key": "ncc",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.ncc_ci",
        "hint_key": "country_forms.business.ncc_ci_hint",
        "group_key": "country_forms.business.groups.identification_ci",
        "applies_when": {
          "identification": "separate"
        },
        "validation": {
          "pattern": "^[0-9]{7} ?[A-Z]$"
        }
      },
      {
        "key": "cnps",
        "input": "text",
        "required": false,
        "label_key": "country_forms.business.cnps_ci",
        "group_key": "country_forms.business.groups.identification_ci",
        "applies_when": {
          "identification": "separate"
        }
      },
      {
        "key": "postal_box",
        "input": "text",
        "required": false,
        "label_key": "country_forms.business.postal_box_ci",
        "hint_key": "country_forms.business.postal_box_ci_hint"
      },
      {
        "key": "licence_number",
        "input": "text",
        "required": false,
        "label_key": "country_forms.business.licence_number_ci",
        "hint_key": "country_forms.business.licence_number_ci_hint",
        "group_key": "country_forms.business.groups.licence_ci"
      },
      {
        "key": "licence_date",
        "input": "date",
        "required": false,
        "label_key": "country_forms.business.licence_date_ci",
        "group_key": "country_forms.business.groups.licence_ci"
      },
      {
        "key": "representative_name",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.representative_name",
        "group_key": "country_forms.business.groups.representative"
      },
      {
        "key": "representative_title",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.representative_title",
        "hint_key": "country_forms.business.representative_title_hint_ohada",
        "group_key": "country_forms.business.groups.representative"
      }
    ]
  },
  "bank_account": {
    "fields": [
      {
        "key": "account_name",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.account_holder"
      },
      {
        "key": "bank_code",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.bank_code_uemoa",
        "hint_key": "country_forms.bank.bank_code_uemoa_hint",
        "group_key": "country_forms.bank.groups.rib",
        "validation": {
          "pattern": "^[A-Z]{2}[0-9]{3}$"
        }
      },
      {
        "key": "branch_code",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.branch_code",
        "group_key": "country_forms.bank.groups.rib",
        "validation": {
          "pattern": "^[0-9]{5}$"
        }
      },
      {
        "key": "account_number",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.account_number",
        "group_key": "country_forms.bank.groups.rib",
        "validation": {
          "pattern": "^[0-9]{12}$"
        }
      },
      {
        "key": "rib_key",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.rib_key",
        "group_key": "country_forms.bank.groups.rib",
        "validation": {
          "pattern": "^[0-9]{2}$"
        }
      },
      {
        "key": "iban",
        "input": "text",
        "required": false,
        "label_key": "country_forms.bank.iban",
        "validation": {
          "pattern": "^CI[0-9]{2}( ?[A-Z0-9]){24}$"
        },
        "hint_key": "country_forms.bank.iban_ci_hint"
      },
      {
        "key": "swift_code",
        "input": "text",
        "required": false,
        "label_key": "country_forms.bank.swift_code",
        "validation": {
          "pattern": "^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$"
        },
        "hint_key": "country_forms.bank.swift_code_ci_hint"
      }
    ]
  }
}'::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || '{
  "business_registration": {
    "fields": [
      {
        "key": "legal_form",
        "input": "select",
        "required": true,
        "label_key": "country_forms.business.legal_form",
        "options": [
          {
            "value": "entreprise_individuelle",
            "label_key": "country_forms.business.legal_forms.entreprise_individuelle",
            "translations": {
              "en": "Sole proprietorship",
              "fr": "Entreprise individuelle"
            }
          },
          {
            "value": "eurl",
            "label_key": "country_forms.business.legal_forms.eurl",
            "translations": {
              "en": "EURL",
              "fr": "EURL"
            }
          },
          {
            "value": "sarl",
            "label_key": "country_forms.business.legal_forms.sarl",
            "translations": {
              "en": "SARL",
              "fr": "SARL"
            }
          },
          {
            "value": "sas",
            "label_key": "country_forms.business.legal_forms.sas",
            "translations": {
              "en": "SAS",
              "fr": "SAS"
            }
          },
          {
            "value": "sasu",
            "label_key": "country_forms.business.legal_forms.sasu",
            "translations": {
              "en": "SASU",
              "fr": "SASU"
            }
          },
          {
            "value": "sa",
            "label_key": "country_forms.business.legal_forms.sa",
            "translations": {
              "en": "SA",
              "fr": "SA"
            }
          },
          {
            "value": "sci",
            "label_key": "country_forms.business.legal_forms.sci",
            "translations": {
              "en": "SCI",
              "fr": "SCI"
            }
          },
          {
            "value": "other",
            "label_key": "country_forms.business.legal_forms.other",
            "translations": {
              "en": "Other",
              "fr": "Autre"
            }
          }
        ]
      },
      {
        "key": "share_capital",
        "input": "number",
        "required": false,
        "label_key": "country_forms.business.share_capital",
        "hint_key": "country_forms.business.share_capital_hint_eur",
        "validation": {
          "min": 0
        }
      },
      {
        "key": "siren",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.siren_fr",
        "validation": {
          "pattern": "^[0-9]{9}$"
        }
      },
      {
        "key": "rcs_city",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.rcs_city_fr",
        "hint_key": "country_forms.business.rcs_city_fr_hint"
      },
      {
        "key": "vat_number",
        "input": "text",
        "required": false,
        "label_key": "country_forms.business.vat_number_fr",
        "validation": {
          "pattern": "^FR[0-9A-Z]{2}[0-9]{9}$"
        }
      },
      {
        "key": "representative_name",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.representative_name",
        "group_key": "country_forms.business.groups.representative"
      },
      {
        "key": "representative_title",
        "input": "text",
        "required": true,
        "label_key": "country_forms.business.representative_title",
        "hint_key": "country_forms.business.representative_title_hint_fr",
        "group_key": "country_forms.business.groups.representative"
      }
    ]
  },
  "agency_licence": {
    "fields": [
      {
        "key": "card_number",
        "input": "text",
        "required": true,
        "label_key": "country_forms.licence.card_number_fr",
        "hint_key": "country_forms.licence.card_number_fr_hint"
      },
      {
        "key": "card_issuer",
        "input": "text",
        "required": true,
        "label_key": "country_forms.licence.card_issuer_fr",
        "hint_key": "country_forms.licence.card_issuer_fr_hint"
      },
      {
        "key": "guarantee_provider",
        "input": "text",
        "required": true,
        "label_key": "country_forms.licence.guarantee_provider_fr"
      },
      {
        "key": "guarantee_amount",
        "input": "number",
        "required": false,
        "label_key": "country_forms.licence.guarantee_amount_fr",
        "validation": {
          "min": 0
        }
      },
      {
        "key": "liability_insurer",
        "input": "text",
        "required": true,
        "label_key": "country_forms.licence.liability_insurer_fr"
      }
    ]
  },
  "bank_account": {
    "fields": [
      {
        "key": "account_name",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.account_holder"
      },
      {
        "key": "iban",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.iban",
        "validation": {
          "pattern": "^FR[0-9]{2}[0-9A-Z]{23}$"
        }
      },
      {
        "key": "swift_code",
        "input": "text",
        "required": true,
        "label_key": "country_forms.bank.swift_code",
        "validation": {
          "pattern": "^[A-Z]{6}[A-Z0-9]{2}([A-Z0-9]{3})?$"
        }
      }
    ]
  }
}'::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'FR';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = config #- '{ui_schemas,business_registration}' #- '{ui_schemas,agency_licence}' #- '{ui_schemas,bank_account}',
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code IN ('CI', 'FR');
-- +goose StatementEnd

-- Migration: one tax identity for owners and renters
-- Purpose: the tax number (Côte d'Ivoire: the NCC) of owners and renters (owner and renter onboarding
--   redesign §3.3, increment O3).
--   - rental.renters.tax_number: the tax number of an organisation or sole proprietor renter, asked where
--     it matters (lease withholding, withholding proofs). Not encrypted: it is public (printed on invoices
--     and tax authority receipts), like the agency's own NCC in its legal details.
--   - Owners keep their tax number on the tax profile only (tax.property_tax_accounts, encrypted there).
--   - The Côte d'Ivoire pack gains the UI schema party_tax_identity: the tax number's label and format
--     (NCC: seven digits and a letter), the same as the agency's NCC. The seeder is seed-once, so the
--     existing pack is updated here.
-- Date: 2026-12-20
-- migration_role-runnable (no superuser-only operations).

-- +goose Up
-- +goose StatementBegin
ALTER TABLE rental.renters ADD COLUMN IF NOT EXISTS tax_number varchar(40);
-- +goose StatementEnd

-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{ui_schemas}', COALESCE(config->'ui_schemas', '{}'::jsonb) || '{
  "party_tax_identity": {
    "fields": [
      {
        "key": "tax_number",
        "input": "text",
        "required": false,
        "label_key": "country_forms.business.ncc_ci",
        "hint_key": "country_forms.business.ncc_ci_hint",
        "validation": {
          "pattern": "^[0-9]{7} ?[A-Z]$"
        }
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
SET config = config #- '{ui_schemas,party_tax_identity}',
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose StatementBegin
ALTER TABLE rental.renters DROP COLUMN IF EXISTS tax_number;
-- +goose StatementEnd

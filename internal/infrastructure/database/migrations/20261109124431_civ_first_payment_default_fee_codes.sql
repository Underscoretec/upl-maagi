-- Migration: Trim the CI first-payment DEFAULT fee selection to the regulatory fees only.
-- Purpose: by default a CI first invoice should auto-include only the mandatory regulatory fees —
--   registration (proportional or fixed), the legalisation-track variant, and stamp duty — gated by
--   lease type / rent band / registration track via applies_when. The discretionary fees (agency,
--   application, key money) are OFF by default; an agency opts into them. Seeder is seed-once, so this
--   UPDATEs the already-seeded L1 pack; fresh envs get the same from country_profiles.json.
-- Date: 2026-11-09
--
-- Pure DML, idempotent, migration_role-runnable, no-op where the CI row is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,payment_profile,first_payment,fee_codes}',
      '["registration_fee","registration_fee_fixed","legalization_fee","stamp_duty"]'::jsonb),
    version = version + 1,
    updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd

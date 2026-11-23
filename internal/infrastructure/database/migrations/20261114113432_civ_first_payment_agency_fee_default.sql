-- Migration: CI first-payment default fee selection includes the agency fee, key money and charges
-- Purpose: decided 2026-11-14 — a CI first invoice (and proforma) bills the agency fee (honoraires),
--   negotiated key money (commercial) and the rental charges (charges locatives) by default, alongside
--   the regulatory fees (registration fixed/proportional, legalization track, stamp duty). The renewal
--   fee stays on the renewal selection only. Supersedes the 2026-11-09 trim that left the agency fee,
--   key money and charges for each agency to opt into. Key money and charges have no catalog amount
--   (operator input / 0): they appear only when an amount is entered, so a 0 line is never billed.
--   The seeder is seed-once, so this UPDATEs the already-seeded L1 pack; fresh envs get the same from
--   country_profiles.json. Tenants with their own (L2) selection keep it.
-- Date: 2026-11-14
--
-- Pure DML, idempotent, migration_role-runnable, no-op where the CI row is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,payment_profile,first_payment,fee_codes}',
      '["agency_fee","registration_fee","registration_fee_fixed","legalization_fee","stamp_duty","key_money","recurring_fees"]'::jsonb),
    version = version + 1,
    updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI'
  AND config #> '{defaults,payment_profile,first_payment,fee_codes}' IS DISTINCT FROM
      '["agency_fee","registration_fee","registration_fee_fixed","legalization_fee","stamp_duty","key_money","recurring_fees"]'::jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd

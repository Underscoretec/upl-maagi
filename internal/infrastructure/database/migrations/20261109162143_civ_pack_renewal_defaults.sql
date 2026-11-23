-- Migration: Add the CI country-pack L1 renewal defaults (config.defaults.renewal).
-- Purpose: give renewal its L1 default fee selection — the regulatory renewal fees — so a CI tenant with
--   no override inherits them (resolved L1 pack -> L2 tenant), mirroring the first-payment family.
--   Seeder is seed-once -> UPDATE the already-seeded pack; fresh envs get it from country_profiles.json.
-- Date: 2026-11-09
-- Pure DML, idempotent, migration_role-runnable, no-op where the CI row is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,renewal}',
      '{"fee_codes":["registration_fee","registration_fee_fixed","legalization_fee","stamp_duty","renewal_fee"]}'::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 1;
-- +goose StatementEnd

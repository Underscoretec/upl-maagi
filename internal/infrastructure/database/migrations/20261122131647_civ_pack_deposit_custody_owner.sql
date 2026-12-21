-- Migration: CI country-pack default holder of a new lease's security deposit (config.defaults.deposit_custody).
-- Purpose: in Côte d'Ivoire most agencies pass the deposit on to the owner, so a CI agency with no override
--   creates leases with the deposit held by the owner (knob leasing.deposit_custody_default; the agency can
--   override it). Seeder is seed-once -> UPDATE the already-seeded pack; fresh envs get it from country_profiles.json.
-- Date: 2026-11-22
-- Pure DML, idempotent, migration_role-runnable, no-op where the CI row is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,deposit_custody}', '"held_by_owner"'::jsonb),
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = config #- '{defaults,deposit_custody}',
    version = version + 1, updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

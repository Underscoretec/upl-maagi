-- Migration: PI-SPI is a default payment method in Côte d'Ivoire
-- Purpose: decided 2026-11-15 — PI-SPI (BCEAO instant payment, UEMOA) is enabled for CI by
--   default, next to Orange Money, Moov Money, Wave and MTN MoMo. Agencies still connect their own
--   PI-SPI credentials (Configuration → Integrations) before renters can pay with it online; this
--   default makes it a recognised method in CI (labels, recording, catalog).
--   The seeder is seed-once, so this appends to the already-seeded L1 pack; fresh envs get the same
--   from country_profiles.json. Tenants with their own (L2) method list keep it.
-- Date: 2026-11-15
--
-- Pure DML, idempotent, migration_role-runnable, no-op where the CI row is absent or already has it.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,payment_methods}',
      COALESCE(config #> '{defaults,payment_methods}', '[]'::jsonb) ||
      '[{"code": "pispi", "label_en": "PI-SPI instant payment", "label_fr": "Paiement instantané PI-SPI", "sort_order": 75}]'::jsonb),
    version = version + 1,
    updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI'
  AND NOT COALESCE(config #> '{defaults,payment_methods}', '[]'::jsonb) @> '[{"code": "pispi"}]'::jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,payment_methods}',
      (SELECT COALESCE(jsonb_agg(m), '[]'::jsonb)
         FROM jsonb_array_elements(config #> '{defaults,payment_methods}') m
        WHERE m->>'code' <> 'pispi')),
    version = version + 1,
    updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI'
  AND config #> '{defaults,payment_methods}' @> '[{"code": "pispi"}]'::jsonb;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
-- Migration: Seed defaults.charge_schedule on the FR/OHADA/FCFA country packs — the
--            move-out standard-charge schedule (barème) that pre-fills restoration
--            line amounts in the solde de tout compte.
-- Purpose:   s3 of docs/proposals/agency/move-out-inspection-and-settlement.md §5.
--            Read by PostgresCountryPackReader.GetChargeScheduleForTenant via
--            config.defaults.charge_schedule (same JSONB slot the other pack
--            defaults occupy), merged BY CODE over the L0 default (empty) and under
--            the tenant's L2 additions. Amounts are XOF (0-decimal → FCFA directly);
--            they are indicative standards the agency overrides per case.
--            Seeded for both cote_d_ivoire and west_africa_default.
-- Date: 2026-10-24
--
-- Two-step jsonb_set (ensure `defaults` exists, then set charge_schedule);
-- idempotent; migration_role-runnable (plain UPDATE). Only existing rows touched.

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(config, '{defaults}', COALESCE(config->'defaults', '{}'::jsonb), true),
    '{defaults,charge_schedule}',
    '[
      {"code":"key_replacement","label":"Remplacement de clé","default_amount":{"amount":25000,"currency":"XOF"}},
      {"code":"badge_replacement","label":"Remplacement de badge","default_amount":{"amount":15000,"currency":"XOF"}},
      {"code":"cleaning_standard","label":"Nettoyage standard","default_amount":{"amount":50000,"currency":"XOF"}},
      {"code":"painting_room","label":"Peinture (par pièce)","default_amount":{"amount":40000,"currency":"XOF"}},
      {"code":"plumbing_minor","label":"Plomberie (intervention)","default_amount":{"amount":25000,"currency":"XOF"}},
      {"code":"glazing","label":"Vitrerie (par vitre)","default_amount":{"amount":20000,"currency":"XOF"}},
      {"code":"locksmith","label":"Serrurerie","default_amount":{"amount":20000,"currency":"XOF"}}
    ]'::jsonb,
    true
)
WHERE id IN ('cote_d_ivoire', 'west_africa_default');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tenant.regulatory_profiles
SET config = config #- '{defaults,charge_schedule}'
WHERE id IN ('cote_d_ivoire', 'west_africa_default');
-- +goose StatementEnd

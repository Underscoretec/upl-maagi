-- Migration: Correct the CI (Côte d'Ivoire) first-invoice fee catalog calculation rules.
-- Purpose: application_fee -> 10% of monthly rent (was a flat 10 000); agency / stamp / renewal
--   labels corrected to the CIV business wording; add renewal_fee (2.5% of annual rent, both lease
--   types) and recurring_fees / "charges locatives" (fixed monthly amount billed per prepaid month
--   on the first invoice). The reference seeder is seed-once, so this UPDATEs the already-seeded L1
--   country pack; fresh envs get the same values from configs/reference/country_profiles.json.
-- Date: 2026-11-09
--
-- Pure DML, idempotent (re-running sets the same catalog), migration_role-runnable (writes only
-- config.country_profiles), and a no-op where the CI row is absent.

-- +goose Up
-- +goose StatementBegin
UPDATE config.country_profiles
SET config = jsonb_set(config, '{defaults,fee_catalog}', $json$[{"base":"monthly_rent","code":"agency_fee","currency":"XOF","default_kind":"percent_of_base","translations":{"en":"Agency fee","fr":"Honoraires Agence"},"display_order":210,"default_amount":"10000","commission_eligible":true},{"code":"application_fee","currency":"XOF","applies_when":{"billing_role":"first"},"default_kind":"percent_of_monthly_rent","translations":{"en":"Application fee","fr":"Frais de dossiers"},"display_order":220,"default_amount":"1000"},{"base":"monthly_rent_times_lease_months","code":"registration_fee","currency":"XOF","applies_when":{"any_of":[{"monthly_rent_gte":500000},{"lease_type":"commercial"}]},"default_kind":"percent_of_base","translations":{"en":"Registration fee","fr":"Frais d'enregistrement"},"display_order":240,"default_amount":"250"},{"code":"registration_fee_fixed","currency":"XOF","applies_when":{"all_of":[{"lease_type":"residential"},{"monthly_rent_lt":500000},{"first_payment_composition_choice":"enregistrement"}]},"default_kind":"fixed","translations":{"en":"Registration fee (fixed)","fr":"Frais d'enregistrement (forfait)"},"display_order":240,"default_amount":"25000"},{"code":"stamp_duty","currency":"XOF","applies_when":{"not":{"first_payment_composition_choice":"legalisation"}},"default_kind":"fixed_per_unit","translations":{"en":"Stamp duty","fr":"Frais de timbres"},"display_order":250,"default_amount":"500","default_quantity":15},{"code":"legalization_fee","currency":"XOF","applies_when":{"all_of":[{"lease_type":"residential"},{"monthly_rent_lt":500000},{"first_payment_composition_choice":"legalisation"}]},"default_kind":"fixed","translations":{"en":"Legalization fee","fr":"Frais de légalisation"},"display_order":230,"default_amount":"5000"},{"code":"key_money","currency":"XOF","applies_when":{"lease_type":"commercial"},"default_kind":"operator_input","translations":{"en":"Key money","fr":"Pas-de-porte"},"display_order":260,"default_amount":"0","commission_eligible":true},{"code":"renewal_fee","currency":"XOF","base":"annual_rent","applies_when":{"billing_role":"renewal"},"default_kind":"percent_of_base","translations":{"en":"Renewal fee","fr":"Honoraires de renouvellement"},"display_order":270,"default_amount":"250","commission_eligible":true},{"code":"recurring_fees","currency":"XOF","applies_when":{"billing_role":"first"},"default_kind":"fixed_per_prepaid_month","translations":{"en":"Rental charges","fr":"Charges locatives"},"display_order":120,"default_amount":"0"}]$json$::jsonb),
    version = version + 1,
    updated_at = now()
WHERE scope_level = 'country' AND country_code = 'CI';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Content correction: leave the corrected catalog in place on rollback (no prior snapshot restored).
SELECT 1;
-- +goose StatementEnd

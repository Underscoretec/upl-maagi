-- +goose Up
-- Migration: Replace the Côte d'Ivoire country-pack fee catalog with the G5
--            design catalog (correct calc kinds + applies_when predicates).
-- Purpose: The original seed (20260619152551) carried 3 fixed fees with the
--          wrong calc modes. G5 fee composition needs the real CIV structure:
--          agency fee = 100% of rent, application fee, registration fee (two
--          modes — flat 25k for residential <500k Enregistrement track, else
--          2.5% × rent × term for ≥500k / commercial), stamp duty, legalization
--          fee (Légalisation track), and operator-input key money (commercial).
--          The dual-mode registration is two applies_when-gated codes
--          (registration_fee / registration_fee_fixed) — the composition-rule
--          override "one code, two modes" is a documented follow-up.
--          notary_fee is dropped (absent from the agency worked scenarios).
--
--          Idempotent via jsonb_set. Consumed only by flag-gated first-invoice
--          composition + the settings UI, so safe while invoice_generation is
--          OFF. Existing tenants with an L2 fee_catalog/fee_codes override keep
--          it (this fixes the L1 default for new/un-overridden CIV tenants).
-- Date: 2026-08-18
-- Refs: docs/proposals/agency/financial/invoice/07-go-forward-generation.md §1.3;
--       docs/proposals/customizations/03-civ-agency-validation.md (Update G/H)

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(
        config,
        '{defaults,fee_catalog}',
        '[
          {"code":"agency_fee","translations":{"fr":"Frais d''agence","en":"Agency fee"},"default_kind":"percent_of_base","base":"monthly_rent","default_amount":"10000","currency":"XOF","commission_eligible":true,"display_order":210},
          {"code":"application_fee","translations":{"fr":"Frais de dossier","en":"Application fee"},"default_kind":"fixed","default_amount":"10000","currency":"XOF","display_order":220,"applies_when":{"billing_role":"first"}},
          {"code":"registration_fee","translations":{"fr":"Frais d''enregistrement","en":"Registration fee"},"default_kind":"percent_of_base","base":"monthly_rent_times_lease_months","default_amount":"250","currency":"XOF","display_order":240,"applies_when":{"any_of":[{"monthly_rent_gte":500000},{"lease_type":"commercial"}]}},
          {"code":"registration_fee_fixed","translations":{"fr":"Frais d''enregistrement (forfait)","en":"Registration fee (fixed)"},"default_kind":"fixed","default_amount":"25000","currency":"XOF","display_order":240,"applies_when":{"all_of":[{"lease_type":"residential"},{"monthly_rent_lt":500000},{"first_payment_composition_choice":"enregistrement"}]}},
          {"code":"stamp_duty","translations":{"fr":"Droit de timbre","en":"Stamp duty"},"default_kind":"fixed_per_unit","default_amount":"500","default_quantity":15,"currency":"XOF","display_order":250,"applies_when":{"not":{"first_payment_composition_choice":"legalisation"}}},
          {"code":"legalization_fee","translations":{"fr":"Frais de légalisation","en":"Legalization fee"},"default_kind":"fixed","default_amount":"5000","currency":"XOF","display_order":230,"applies_when":{"all_of":[{"lease_type":"residential"},{"monthly_rent_lt":500000},{"first_payment_composition_choice":"legalisation"}]}},
          {"code":"key_money","translations":{"fr":"Pas-de-porte","en":"Key money"},"default_kind":"operator_input","default_amount":"0","currency":"XOF","commission_eligible":true,"display_order":260,"applies_when":{"lease_type":"commercial"}}
        ]'::jsonb,
        true
    ),
    '{defaults,payment_profile,first_payment,fee_codes}',
    '["agency_fee","application_fee","registration_fee","registration_fee_fixed","stamp_duty","legalization_fee","key_money"]'::jsonb,
    true
)
WHERE id = 'cote_d_ivoire';

-- +goose Down
UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(
        config,
        '{defaults,fee_catalog}',
        '[
          {"code":"agency_fee","translations":{"fr":"Frais d''agence","en":"Agency fee"},"default_amount":"50000","currency":"XOF","default_kind":"fixed"},
          {"code":"registration_fee","translations":{"fr":"Frais d''enregistrement","en":"Registration fee"},"default_amount":"25000","currency":"XOF","default_kind":"fixed"},
          {"code":"notary_fee","translations":{"fr":"Frais de notaire","en":"Notary fee"},"default_amount":"30000","currency":"XOF","default_kind":"fixed"}
        ]'::jsonb,
        true
    ),
    '{defaults,payment_profile,first_payment,fee_codes}',
    '["agency_fee","registration_fee","notary_fee"]'::jsonb,
    true
)
WHERE id = 'cote_d_ivoire';

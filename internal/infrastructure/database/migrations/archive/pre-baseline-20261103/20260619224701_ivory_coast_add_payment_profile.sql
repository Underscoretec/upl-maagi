-- +goose Up
-- +goose StatementBegin
-- Migration: Add payment_profile defaults to the ivory_coast pack
-- Purpose: PR-4 rethink of the customizations Settings UI. The handler
--          now resolves payment cadence + first-payment composition
--          through the CountryPackReader so the operator-facing
--          /settings/customizations/financial page can render
--          "Inherited" vs "Custom" affordances per field.
--
--          Before this migration the pack only carried fee_catalog;
--          payment_profile was tenant-only at L2. Adding L1 defaults
--          here:
--            - Establishes "Inherited from country" semantics on the
--              cadence + first-payment fields
--            - Matches the existing L0 platform default
--              (DefaultPaymentProfile in rental/domain) so existing
--              tenants are not silently re-baselined: any tenant who
--              hasn't overridden these fields was already getting these
--              exact values from L0; PR-4 just relocates the source
--              from "code default" to "country pack default" with no
--              behavior change.
--
--          Idempotent via jsonb_set — re-running overwrites the
--          payment_profile slot if a prior run set it. The fee_catalog
--          and workflows sections are preserved.
-- Date: 2026-06-19
-- Proposal: docs/proposals/customizations/01-framework-proposal.md
--           §"Country packs — the new lever" / "First-payment composition"

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    config,
    '{defaults,payment_profile}',
    '{
        "basis": "advance",
        "frequency": "monthly",
        "due_day": 1,
        "due_day_overflow": "clamp",
        "grace_days": 3,
        "first_payment": {
            "deposit_months": 2,
            "prepaid_rent_months": 2,
            "fee_codes": ["agency_fee", "registration_fee", "notary_fee"]
        }
    }'::jsonb,
    true
)
WHERE id = 'ivory_coast';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tenant.regulatory_profiles
SET config = config #- '{defaults,payment_profile}'
WHERE id = 'ivory_coast';
-- +goose StatementEnd

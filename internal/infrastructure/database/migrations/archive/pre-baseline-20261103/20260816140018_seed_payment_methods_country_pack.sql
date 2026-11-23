-- +goose Up
-- +goose StatementBegin
-- Migration: Seed defaults.payment_methods on the West Africa country packs
-- Purpose: Payment Method Catalog Phase 2, Stage B (resolver-backed read
--          path — see docs/proposals/customizations/01-framework-proposal.md
--          §"Payment Method Catalog Phase 2 alignment" and
--          docs/implementation/agency/payments/payment-method-catalog-phase-2/
--          IMPLEMENTATION_PLAN.md).
--
--          Populates the L1 country-pack contribution to the payment-method
--          catalog: the four West-Africa-specific methods (orange_money,
--          moov_money, wave, mtn_momo), read by
--          PostgresCountryPackReader.GetPaymentMethodsForTenant via
--          config.defaults.payment_methods (same JSONB slot fee_catalog and
--          payment_profile already occupy under `defaults`).
--
--          Values are copied byte-for-byte from the embedded L0 YAML
--          (internal/modules/financial/application/services/assets/payment-methods.yaml)
--          so a tenant who previously saw these methods via the old L0
--          region: filter sees an IDENTICAL merged result once the resolver
--          replaces that filter with L0(region-filtered) -> L1(pack) -> L2
--          (tenant) merge-by-code. Stage B deliberately does NOT slim L0 or
--          retire the regions: field yet (that's Stage B1) — this migration
--          only ADDS a second, equivalent source for the same methods so L1
--          is ready before L0 is ever slimmed (mitigates the "L0 slim hides
--          a method during rollout" risk called out in the implementation
--          plan's risk table).
--
--          Idempotent via jsonb_set(..., create_missing=true): re-running
--          overwrites the payment_methods slot if a prior run set it. The
--          fee_catalog, payment_profile, and workflows sections are
--          preserved (jsonb_set only touches the one path).
--
--          Two-step jsonb_set: Postgres's jsonb_set create_missing=true only
--          creates the LAST element of the path — it will NOT synthesize an
--          absent intermediate object. west_africa_default's config has no
--          `defaults` key at all (only `workflows` — see
--          20260321000005_seed_west_africa_regulatory_profile.sql), so a
--          single jsonb_set(config, '{defaults,payment_methods}', ...) is a
--          silent no-op on that row (verified against dev: cote_d_ivoire,
--          which already had a `defaults` object from the payment_profile /
--          currency migrations, got seeded; west_africa_default did not).
--          The inner jsonb_set below first ensures `defaults` exists
--          (COALESCE preserves any existing content) so the outer jsonb_set
--          always has a real object to add payment_methods onto.
--
--          Two packs updated:
--            - west_africa_default — the OHADA regional fallback (seeded by
--              20260321000005_seed_west_africa_regulatory_profile.sql).
--            - cote_d_ivoire — the CI-specific pack (seeded as ivory_coast by
--              20260619152551_seed_ivory_coast_regulatory_profile.sql, later
--              renamed by 20260703213602_rename_country_pack_ids.sql). A CI
--              tenant resolves to this pack (more specific than the regional
--              fallback) via GetMostSpecificByCountry, so it needs the same
--              payment_methods slot for L1 to contribute anything to CI
--              tenants specifically.
--          Only rows that exist are touched (WHERE id IN (...) — no error if
--          either pack is absent in a given environment).
-- Date: 2026-08-16

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(
        config,
        '{defaults}',
        COALESCE(config->'defaults', '{}'::jsonb),
        true
    ),
    '{defaults,payment_methods}',
    '[
        {"code": "orange_money", "label_en": "Orange Money", "label_fr": "Orange Money", "sort_order": 40},
        {"code": "moov_money",   "label_en": "Moov Money",   "label_fr": "Moov Money",   "sort_order": 50},
        {"code": "wave",         "label_en": "Wave",         "label_fr": "Wave",         "sort_order": 60},
        {"code": "mtn_momo",     "label_en": "MTN MoMo",     "label_fr": "MTN MoMo",     "sort_order": 70}
    ]'::jsonb,
    true
)
WHERE id IN ('west_africa_default', 'cote_d_ivoire');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tenant.regulatory_profiles
SET config = config #- '{defaults,payment_methods}'
WHERE id IN ('west_africa_default', 'cote_d_ivoire');
-- +goose StatementEnd

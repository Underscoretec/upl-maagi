-- +goose Up
-- +goose StatementBegin
-- Migration: Seed defaults.renter_document_culture on the FR/OHADA/FCFA
--            country packs.
-- Purpose:   Gap B of docs/proposals/agency/renter-statements-and-document-culture.md
--            §2 — makes the system's current DE-FACTO behaviour (the avis,
--            not the invoice, is the renter-facing per-period document)
--            an EXPLICIT, resolvable L1 value instead of an unstated
--            assumption. Read by
--            PostgresCountryPackReader.GetRenterDocumentCultureForTenant via
--            config.defaults.renter_document_culture (same JSONB slot
--            fee_catalog / payment_methods / currency / invoice_tax_line
--            already occupy under `defaults`).
--
--            Value seeded is "notice_first" for both packs — IDENTICAL to
--            the L0 platform default (customizations.DefaultRenterDocumentCulture).
--            This is deliberate: Gap B's goal is to make the implicit
--            default EXPLICIT for the francophone/OHADA packs, not to
--            change any tenant's resolved value. A tenant (or a future
--            Anglo country pack) can still choose invoice_first via its own
--            L1 pack value or an L2 tenant override
--            (TenantSettings.RenterDocumentCulture) — this migration does
--            not touch those.
--
--            Two packs updated (mirrors 20260816140018_seed_payment_methods_country_pack.sql):
--              - west_africa_default — the OHADA regional fallback (seeded by
--                20260321000005_seed_west_africa_regulatory_profile.sql).
--              - cote_d_ivoire — the CI-specific pack (seeded as ivory_coast
--                by 20260619152551_seed_ivory_coast_regulatory_profile.sql,
--                later renamed by 20260703213602_rename_country_pack_ids.sql).
--                A CI tenant resolves to this pack (more specific than the
--                regional fallback) via GetMostSpecificByCountry.
--
--            Two-step jsonb_set (see the payment-methods migration's comment
--            for the full rationale): west_africa_default's config may have
--            no `defaults` key yet depending on environment — the inner
--            jsonb_set ensures `defaults` exists (COALESCE preserves any
--            existing content) before the outer jsonb_set adds
--            renter_document_culture onto it.
--
--            Idempotent via jsonb_set(..., create_missing=true); safe to
--            re-run. migration_role-runnable: a plain UPDATE against an
--            existing table/column this role already has UPDATE on (same
--            grant surface the payment-methods / currency / tax-line seed
--            migrations already rely on).
--
--            Only rows that exist are touched (WHERE id IN (...) — no error
--            if either pack is absent in a given environment).
-- Date: 2026-10-16

UPDATE tenant.regulatory_profiles
SET config = jsonb_set(
    jsonb_set(
        config,
        '{defaults}',
        COALESCE(config->'defaults', '{}'::jsonb),
        true
    ),
    '{defaults,renter_document_culture}',
    to_jsonb('notice_first'::text),
    true
)
WHERE id IN ('west_africa_default', 'cote_d_ivoire');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
UPDATE tenant.regulatory_profiles
SET config = config #- '{defaults,renter_document_culture}'
WHERE id IN ('west_africa_default', 'cote_d_ivoire');
-- +goose StatementEnd

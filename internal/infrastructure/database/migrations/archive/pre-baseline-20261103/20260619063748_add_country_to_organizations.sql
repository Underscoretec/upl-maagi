-- +goose Up
-- Migration: Add ISO 3166-1 alpha-2 country column to tenant.organizations
-- Purpose: Phase 1 of the customizations framework. Every tenant has a
--          canonical country at the row level, set at tenant creation and
--          immutable thereafter. Drives country-pack selection (L1) once
--          the resolver lands in Phase 3.
-- Date: 2026-06-19
-- Proposal: docs/proposals/customizations/01-framework-proposal.md
--           §"How a tenant picks its pack"

-- Nullable initially. Existing rows have no value; the backfill (Phase 3) and
-- the country picker at signup (Phase 2 UI work) populate it. Once the column
-- is populated everywhere, a follow-up migration can set NOT NULL.
ALTER TABLE tenant.organizations
    ADD COLUMN IF NOT EXISTS country VARCHAR(2);

-- ISO 3166-1 alpha-2: exactly 2 uppercase letters. Cheap CHECK; matches
-- the Address.Country field semantics. NULL allowed during the rollout window.
ALTER TABLE tenant.organizations
    ADD CONSTRAINT chk_organizations_country_iso_alpha2
    CHECK (country IS NULL OR country ~ '^[A-Z]{2}$');

-- Index supports the L1 selection query: pick the most-specific regulatory
-- profile whose countries[] array contains this tenant's country. Partial
-- index — only the populated rows participate, keeping it small until backfill
-- completes.
CREATE INDEX IF NOT EXISTS idx_organizations_country
    ON tenant.organizations(country)
    WHERE country IS NOT NULL;

COMMENT ON COLUMN tenant.organizations.country IS
    'ISO 3166-1 alpha-2 country code (e.g. CI, GH, SN). Set at tenant creation, immutable thereafter. Drives country-pack (L1) selection in the customizations resolver. See docs/architecture/customizations-resolver.md.';

-- +goose Down
DROP INDEX IF EXISTS tenant.idx_organizations_country;
ALTER TABLE tenant.organizations DROP CONSTRAINT IF EXISTS chk_organizations_country_iso_alpha2;
ALTER TABLE tenant.organizations DROP COLUMN IF EXISTS country;
